package repo

import (
	model "manufacturing-api/internal/platform/models"

	"gorm.io/gorm"
)

type OrderRepo struct {
	db *gorm.DB
}

type OrderRepository interface {
	ProductForOrder(id string) (model.Product, error)
	Create(order *model.Order, steps []model.WorkflowStep) (model.Order, error)
	Get(id string) (model.Order, error)
	List() ([]model.Order, error)
}

func NewOrderRepo(db *gorm.DB) *OrderRepo {
	return &OrderRepo{db: db}
}

func (r *OrderRepo) ProductForOrder(id string) (model.Product, error) {
	var product model.Product
	err := r.db.
		Preload("Workflows", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence_number ASC")
		}).
		First(&product, "id = ?", id).Error
	if err != nil {
		return model.Product{}, err
	}
	return product, nil
}

func (r *OrderRepo) Create(order *model.Order, steps []model.WorkflowStep) (model.Order, error) {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Omit("Product", "WorkflowSteps").Create(order).Error; err != nil {
			return err
		}

		for i := range steps {
			steps[i].ProductOrderID = order.ID
		}
		if len(steps) > 0 {
			if err := tx.Omit("Order", "ProductWorkflow").Create(&steps).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.Order{}, err
	}
	return r.Get(order.ID)
}

func (r *OrderRepo) Get(id string) (model.Order, error) {
	var order model.Order
	err := r.db.
		Preload("WorkflowSteps", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence_number ASC")
		}).
		Preload("WorkflowSteps.ProductWorkflow").
		First(&order, "id = ?", id).Error
	if err != nil {
		return model.Order{}, err
	}
	return order, nil
}

func (r *OrderRepo) List() ([]model.Order, error) {
	orders := make([]model.Order, 0)
	err := r.db.
		Preload("WorkflowSteps", func(db *gorm.DB) *gorm.DB {
			return db.Order("sequence_number ASC")
		}).
		Preload("WorkflowSteps.ProductWorkflow").
		Order("created_at DESC").
		Find(&orders).Error
	if err != nil {
		return nil, err
	}
	return orders, nil
}
