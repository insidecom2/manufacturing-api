package repo

import (
	"errors"
	"fmt"

	model "manufacturing-api/internal/platform/models"
	"manufacturing-api/internal/types"

	"gorm.io/gorm"
)

var (
	ErrProductHasOrders      = errors.New("product has orders")
	ErrWorkflowHasOrderSteps = errors.New("product workflows are referenced by order workflow steps")
)

type ProductRepo struct {
	db *gorm.DB
}

type ProductMaterialInput struct {
	Key                string
	MaterialName       string
	Unit               string
	QuantityPerProduct float64
}

type ProductWorkflowInput struct {
	WorkflowName             string
	SequenceNumber           int
	OutputQuantityPerProduct float64
	OutputUnit               string
	MaterialKeys             []string
}

type ProductNestedInput struct {
	Materials []ProductMaterialInput
	Workflows []ProductWorkflowInput
}

type ProductUpdate struct {
	ProductName *string
	Description *string
	Status      *types.Status
}

type ProductRepository interface {
	Lists() ([]model.Product, error)
	Get(id string) (model.Product, error)
	Create(product *model.Product, nested ProductNestedInput) (model.Product, error)
	Update(id string, update ProductUpdate, nested *ProductNestedInput) (model.Product, error)
	Delete(id string) error
}

func NewProductRepo(db *gorm.DB) *ProductRepo {
	return &ProductRepo{
		db: db,
	}
}

func (r *ProductRepo) Lists() ([]model.Product, error) {
	var products []model.Product
	err := r.db.
		Preload("Materials").
		Preload("Workflows", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence_number ASC")
		}).
		Preload("Workflows.Materials.ProductMaterial").
		Order("created_at DESC").
		Find(&products).Error
	if err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepo) Get(id string) (model.Product, error) {
	var product model.Product
	err := r.db.
		Preload("Materials").
		Preload("Workflows", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence_number ASC")
		}).
		Preload("Workflows.Materials.ProductMaterial").
		First(&product, "id = ?", id).Error
	if err != nil {
		return model.Product{}, err
	}
	return product, nil
}

func (r *ProductRepo) Create(product *model.Product, nested ProductNestedInput) (model.Product, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(product).Error; err != nil {
			return err
		}
		return createNested(tx, product.ID, nested)
	})
	if err != nil {
		return model.Product{}, err
	}
	return r.Get(product.ID)
}

func (r *ProductRepo) Update(id string, update ProductUpdate, nested *ProductNestedInput) (model.Product, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if nested != nil {
			var count int64
			if err := tx.Model(&model.WorkflowStep{}).
				Joins("JOIN product_workflows ON product_workflows.id = order_workflow_steps.product_workflow_id").
				Where("product_workflows.product_id = ?", id).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return ErrWorkflowHasOrderSteps
			}
		}

		updates := map[string]any{
			"updated_at": gorm.Expr("NOW()"),
		}
		if update.ProductName != nil {
			updates["product_name"] = *update.ProductName
		}
		if update.Description != nil {
			updates["description"] = *update.Description
		}
		if update.Status != nil {
			updates["status"] = *update.Status
		}

		result := tx.Model(&model.Product{}).Where("id = ?", id).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if nested == nil {
			return nil
		}

		if err := tx.Where("product_id = ?", id).Delete(&model.ProductWorkflow{}).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ?", id).Delete(&model.ProductMaterial{}).Error; err != nil {
			return err
		}
		if err := createNested(tx, id, *nested); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return model.Product{}, err
	}
	return r.Get(id)
}

func (r *ProductRepo) Delete(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&model.Order{}).Where("product_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return ErrProductHasOrders
		}
		if err := tx.Where("product_id = ?", id).Delete(&model.ProductWorkflow{}).Error; err != nil {
			return err
		}

		result := tx.Delete(&model.Product{}, "id = ?", id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func createNested(tx *gorm.DB, productID string, nested ProductNestedInput) error {
	materials := make([]model.ProductMaterial, 0, len(nested.Materials))
	materialIDs := make(map[string]string, len(nested.Materials))
	for _, input := range nested.Materials {
		materials = append(materials, model.ProductMaterial{
			ProductID:          productID,
			MaterialName:       input.MaterialName,
			Unit:               input.Unit,
			QuantityPerProduct: input.QuantityPerProduct,
		})
	}
	if len(materials) > 0 {
		if err := tx.Omit("Product").Create(&materials).Error; err != nil {
			return err
		}
		for i, input := range nested.Materials {
			materialIDs[input.Key] = materials[i].ID
		}
	}

	workflows := make([]model.ProductWorkflow, 0, len(nested.Workflows))
	for _, input := range nested.Workflows {
		workflows = append(workflows, model.ProductWorkflow{
			ProductID:                productID,
			WorkflowName:             input.WorkflowName,
			SequenceNumber:           input.SequenceNumber,
			OutputQuantityPerProduct: &input.OutputQuantityPerProduct,
			OutputUnit:               &input.OutputUnit,
		})
	}
	if len(workflows) > 0 {
		if err := tx.Omit("Product", "Materials").Create(&workflows).Error; err != nil {
			return err
		}
	}

	links := make([]model.WorkflowMaterial, 0)
	for i, input := range nested.Workflows {
		for _, key := range input.MaterialKeys {
			materialID, exists := materialIDs[key]
			if !exists {
				return fmt.Errorf("workflow material key %q not found", key)
			}
			links = append(links, model.WorkflowMaterial{
				ProductID:         productID,
				ProductWorkflowID: workflows[i].ID,
				ProductMaterialID: materialID,
			})
		}
	}
	if len(links) > 0 {
		if err := tx.Omit("ProductMaterial").Create(&links).Error; err != nil {
			return err
		}
	}
	return nil
}
