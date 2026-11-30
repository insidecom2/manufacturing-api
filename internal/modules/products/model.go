package products

import (
	"errors"
	"time"

	repo "manufacturing-api/internal/platform/repositories"
	"manufacturing-api/internal/types"
)

var (
	ErrProductNotFound              = errors.New("product not found")
	ErrDuplicateMaterialKey         = errors.New("duplicate material key")
	ErrDuplicateWorkflowMaterialKey = errors.New("workflow has a duplicate material key")
	ErrUnknownMaterialKey           = errors.New("workflow references unknown material key")
	ErrIncompleteNestedPayload      = errors.New("materials and workflows must be provided together")
	ErrEmptyUpdate                  = errors.New("no fields to update")
	ErrProductHasOrders             = errors.New("product has orders and cannot be deleted")
	ErrProductWorkflowsInUse        = errors.New("product workflows are referenced by order workflow steps")
	ErrInvalidWorkflowOutput        = errors.New("workflow output unit is required")
)

type MaterialRequest struct {
	Key                string  `json:"key" validate:"required,max=100"`
	MaterialName       string  `json:"material_name" validate:"required,max=255"`
	Unit               string  `json:"unit" validate:"required,max=50"`
	QuantityPerProduct float64 `json:"quantity_per_product" validate:"required,gt=0"`
}

type WorkflowRequest struct {
	WorkflowName             string   `json:"workflow_name" validate:"required,max=255"`
	SequenceNumber           int      `json:"sequence_number" validate:"required,gte=1"`
	OutputQuantityPerProduct float64  `json:"output_quantity_per_product" validate:"required,gt=0"`
	OutputUnit               string   `json:"output_unit" validate:"required,max=50"`
	MaterialKeys             []string `json:"material_keys" validate:"required,min=1,dive,required,max=100"`
}

type CreateProductRequest struct {
	ProductName string            `json:"product_name" validate:"required,max=255"`
	Description *string           `json:"description"`
	Status      types.Status      `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE"`
	Materials   []MaterialRequest `json:"materials" validate:"required,omitempty,dive"`
	Workflows   []WorkflowRequest `json:"workflows" validate:"required,omitempty,dive"`
}

type UpdateProductRequest struct {
	ProductName *string            `json:"product_name" validate:"omitempty,min=1,max=255"`
	Description *string            `json:"description"`
	Status      *types.Status      `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE"`
	Materials   *[]MaterialRequest `json:"materials" validate:"omitempty,dive"`
	Workflows   *[]WorkflowRequest `json:"workflows" validate:"omitempty,dive"`
}

type MaterialResponse struct {
	ID                 string  `json:"id"`
	MaterialName       string  `json:"material_name"`
	Unit               string  `json:"unit"`
	QuantityPerProduct float64 `json:"quantity_per_product"`
}

type WorkflowResponse struct {
	ID                       string             `json:"id"`
	WorkflowName             string             `json:"workflow_name"`
	SequenceNumber           int                `json:"sequence_number"`
	OutputQuantityPerProduct *float64           `json:"output_quantity_per_product"`
	OutputUnit               *string            `json:"output_unit"`
	Materials                []MaterialResponse `json:"materials"`
}

type ProductResponse struct {
	ID          string             `json:"id"`
	ProductName string             `json:"product_name"`
	Description *string            `json:"description"`
	Status      types.Status       `json:"status"`
	CreatedAt   *time.Time         `json:"created_at"`
	UpdatedAt   *time.Time         `json:"updated_at"`
	Materials   []MaterialResponse `json:"materials"`
	Workflows   []WorkflowResponse `json:"workflows"`
}

type ProductService struct {
	repo repo.ProductRepository
}
