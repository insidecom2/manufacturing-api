package products

import (
	"errors"
	"strings"

	model "manufacturing-api/internal/platform/models"
	repo "manufacturing-api/internal/platform/repositories"
	"manufacturing-api/internal/types"

	"gorm.io/gorm"
)

func NewProductService(repo repo.ProductRepository) *ProductService {
	return &ProductService{
		repo: repo,
	}
}

func (s *ProductService) List() ([]ProductResponse, error) {
	products, err := s.repo.Lists()
	if err != nil {
		return nil, err
	}
	return toProductResponses(products), nil
}

func (s *ProductService) Get(id string) (ProductResponse, error) {
	product, err := s.repo.Get(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ProductResponse{}, ErrProductNotFound
		}
		return ProductResponse{}, err
	}
	return toProductResponse(product), nil
}

func (s *ProductService) Create(req CreateProductRequest) (ProductResponse, error) {
	nested, err := buildNested(req.Materials, req.Workflows)
	if err != nil {
		return ProductResponse{}, err
	}

	status := req.Status
	if status == "" {
		status = types.StatusActive
	}

	product := &model.Product{
		ProductName: req.ProductName,
		Description: req.Description,
		Status:      status,
	}

	created, err := s.repo.Create(product, nested)
	if err != nil {
		return ProductResponse{}, err
	}
	return toProductResponse(created), nil
}

func (s *ProductService) Update(id string, req UpdateProductRequest) (ProductResponse, error) {
	if req.ProductName == nil && req.Description == nil && req.Status == nil && req.Materials == nil && req.Workflows == nil {
		return ProductResponse{}, ErrEmptyUpdate
	}

	var nested *repo.ProductNestedInput
	if req.Materials != nil || req.Workflows != nil {
		if req.Materials == nil || req.Workflows == nil {
			return ProductResponse{}, ErrIncompleteNestedPayload
		}
		built, err := buildNested(*req.Materials, *req.Workflows)
		if err != nil {
			return ProductResponse{}, err
		}
		nested = &built
	}

	update := repo.ProductUpdate{
		ProductName: req.ProductName,
		Description: req.Description,
		Status:      req.Status,
	}

	updated, err := s.repo.Update(id, update, nested)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return ProductResponse{}, ErrProductNotFound
		case errors.Is(err, repo.ErrWorkflowHasOrderSteps):
			return ProductResponse{}, ErrProductWorkflowsInUse
		default:
			return ProductResponse{}, err
		}
	}
	return toProductResponse(updated), nil
}

func (s *ProductService) Delete(id string) error {
	err := s.repo.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return ErrProductNotFound
		case errors.Is(err, repo.ErrProductHasOrders):
			return ErrProductHasOrders
		default:
			return err
		}
	}
	return nil
}

func buildNested(materials []MaterialRequest, workflows []WorkflowRequest) (repo.ProductNestedInput, error) {
	nested := repo.ProductNestedInput{
		Materials: make([]repo.ProductMaterialInput, 0, len(materials)),
		Workflows: make([]repo.ProductWorkflowInput, 0, len(workflows)),
	}

	keys := make(map[string]struct{}, len(materials))
	for _, material := range materials {
		if _, exists := keys[material.Key]; exists {
			return repo.ProductNestedInput{}, ErrDuplicateMaterialKey
		}
		keys[material.Key] = struct{}{}
		nested.Materials = append(nested.Materials, repo.ProductMaterialInput{
			Key:                material.Key,
			MaterialName:       material.MaterialName,
			Unit:               material.Unit,
			QuantityPerProduct: material.QuantityPerProduct,
		})
	}

	for _, workflow := range workflows {
		outputUnit := strings.TrimSpace(workflow.OutputUnit)
		if outputUnit == "" {
			return repo.ProductNestedInput{}, ErrInvalidWorkflowOutput
		}
		seen := make(map[string]struct{}, len(workflow.MaterialKeys))
		for _, key := range workflow.MaterialKeys {
			if _, exists := keys[key]; !exists {
				return repo.ProductNestedInput{}, ErrUnknownMaterialKey
			}
			if _, exists := seen[key]; exists {
				return repo.ProductNestedInput{}, ErrDuplicateWorkflowMaterialKey
			}
			seen[key] = struct{}{}
		}
		nested.Workflows = append(nested.Workflows, repo.ProductWorkflowInput{
			WorkflowName:             workflow.WorkflowName,
			SequenceNumber:           workflow.SequenceNumber,
			OutputQuantityPerProduct: workflow.OutputQuantityPerProduct,
			OutputUnit:               outputUnit,
			MaterialKeys:             append([]string(nil), workflow.MaterialKeys...),
		})
	}
	return nested, nil
}

func toProductResponses(products []model.Product) []ProductResponse {
	responses := make([]ProductResponse, 0, len(products))
	for _, p := range products {
		responses = append(responses, toProductResponse(p))
	}
	return responses
}

func toProductResponse(p model.Product) ProductResponse {
	resp := ProductResponse{
		ID:          p.ID,
		ProductName: p.ProductName,
		Description: p.Description,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		Materials:   make([]MaterialResponse, 0, len(p.Materials)),
		Workflows:   make([]WorkflowResponse, 0, len(p.Workflows)),
	}

	for _, m := range p.Materials {
		resp.Materials = append(resp.Materials, MaterialResponse{
			ID:                 m.ID,
			MaterialName:       m.MaterialName,
			Unit:               m.Unit,
			QuantityPerProduct: m.QuantityPerProduct,
		})
	}

	for _, w := range p.Workflows {
		workflow := WorkflowResponse{
			ID:                       w.ID,
			WorkflowName:             w.WorkflowName,
			SequenceNumber:           w.SequenceNumber,
			OutputQuantityPerProduct: w.OutputQuantityPerProduct,
			OutputUnit:               w.OutputUnit,
			Materials:                make([]MaterialResponse, 0, len(w.Materials)),
		}
		for _, link := range w.Materials {
			workflow.Materials = append(workflow.Materials, MaterialResponse{
				ID:                 link.ProductMaterial.ID,
				MaterialName:       link.ProductMaterial.MaterialName,
				Unit:               link.ProductMaterial.Unit,
				QuantityPerProduct: link.ProductMaterial.QuantityPerProduct,
			})
		}
		resp.Workflows = append(resp.Workflows, workflow)
	}

	return resp
}
