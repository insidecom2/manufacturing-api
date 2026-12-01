package order

import (
	"errors"
	"math"
	"strings"
	"time"

	model "manufacturing-api/internal/platform/models"
	repo "manufacturing-api/internal/platform/repositories"
	"manufacturing-api/internal/types"

	"gorm.io/gorm"
)

var (
	ErrProductNotFound             = errors.New("product not found")
	ErrOrderNotFound               = errors.New("order not found")
	ErrInvalidOrderNumber          = errors.New("order number is required")
	ErrProductHasNoWorkflows       = errors.New("product has no workflows")
	ErrWorkflowOutputNotConfigured = errors.New("workflow output quantity and unit must be configured before creating an order")
)

type CreateOrderRequest struct {
	ProductID     string  `json:"product_id" validate:"required,uuid"`
	OrderNumber   string  `json:"order_number" validate:"required,max=20"`
	OrderQuantity float64 `json:"order_quantity" validate:"required,gt=0"`
}

type OrderWorkflowStepResponse struct {
	ID                string               `json:"id"`
	ProductWorkflowID string               `json:"product_workflow_id"`
	WorkflowName      string               `json:"workflow_name"`
	SequenceNumber    int                  `json:"sequence_number"`
	RequiredQuantity  float64              `json:"required_quantity"`
	OutputUnit        *string              `json:"output_unit"`
	CompletedQuantity float64              `json:"completed_quantity"`
	DefectQuantity    float64              `json:"defect_quantity"`
	Status            types.WorkflowStatus `json:"status"`
}

type OrderResponse struct {
	ID            string                      `json:"id"`
	ProductID     string                      `json:"product_id"`
	OrderNumber   string                      `json:"order_number"`
	OrderQuantity float64                     `json:"order_quantity"`
	Status        types.Status                `json:"status"`
	CreatedAt     *time.Time                  `json:"created_at"`
	WorkflowSteps []OrderWorkflowStepResponse `json:"workflow_steps"`
}

type OrderService struct {
	repo repo.OrderRepository
}

func NewOrderService(repository repo.OrderRepository) *OrderService {
	return &OrderService{repo: repository}
}

func (s *OrderService) Create(req CreateOrderRequest) (OrderResponse, error) {
	orderNumber := strings.TrimSpace(req.OrderNumber)
	if orderNumber == "" {
		return OrderResponse{}, ErrInvalidOrderNumber
	}

	product, err := s.repo.ProductForOrder(req.ProductID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return OrderResponse{}, ErrProductNotFound
		}
		return OrderResponse{}, err
	}
	if len(product.Workflows) == 0 {
		return OrderResponse{}, ErrProductHasNoWorkflows
	}

	order := &model.Order{
		ProductID:     product.ID,
		OrderNumber:   orderNumber,
		OrderQuantity: req.OrderQuantity,
		Status:        types.StatusActive,
	}
	steps := make([]model.WorkflowStep, 0, len(product.Workflows))
	for i, workflow := range product.Workflows {
		if workflow.OutputQuantityPerProduct == nil || workflow.OutputUnit == nil ||
			*workflow.OutputQuantityPerProduct <= 0 || strings.TrimSpace(*workflow.OutputUnit) == "" {
			return OrderResponse{}, ErrWorkflowOutputNotConfigured
		}

		status := types.WorkflowBlocked
		if i == 0 {
			status = types.WorkflowReady
		}
		steps = append(steps, model.WorkflowStep{
			ProductWorkflowID: workflow.ID,
			WorkflowName:      workflow.WorkflowName,
			SequenceNumber:    workflow.SequenceNumber,
			RequiredQuantity:  roundQuantity(req.OrderQuantity * *workflow.OutputQuantityPerProduct),
			CompletedQuantity: floatPointer(0),
			DefectQuantity:    floatPointer(0),
			Status:            status,
		})
	}

	created, err := s.repo.Create(order, steps)
	if err != nil {
		return OrderResponse{}, err
	}
	return toOrderResponse(created), nil
}

func (s *OrderService) Get(id string) (OrderResponse, error) {
	order, err := s.repo.Get(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return OrderResponse{}, ErrOrderNotFound
		}
		return OrderResponse{}, err
	}
	return toOrderResponse(order), nil
}

func (s *OrderService) List() ([]OrderResponse, error) {
	orders, err := s.repo.List()
	if err != nil {
		return nil, err
	}

	responses := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		responses = append(responses, toOrderResponse(order))
	}
	return responses, nil
}

func roundQuantity(value float64) float64 {
	return math.Round(value*100) / 100
}

func floatPointer(value float64) *float64 {
	return &value
}

func toOrderResponse(order model.Order) OrderResponse {
	response := OrderResponse{
		ID:            order.ID,
		ProductID:     order.ProductID,
		OrderNumber:   order.OrderNumber,
		OrderQuantity: order.OrderQuantity,
		Status:        order.Status,
		CreatedAt:     order.CreatedAt,
		WorkflowSteps: make([]OrderWorkflowStepResponse, 0, len(order.WorkflowSteps)),
	}
	for _, step := range order.WorkflowSteps {
		completed := float64(0)
		if step.CompletedQuantity != nil {
			completed = *step.CompletedQuantity
		}
		defects := float64(0)
		if step.DefectQuantity != nil {
			defects = *step.DefectQuantity
		}
		response.WorkflowSteps = append(response.WorkflowSteps, OrderWorkflowStepResponse{
			ID:                step.ID,
			ProductWorkflowID: step.ProductWorkflowID,
			WorkflowName:      step.WorkflowName,
			SequenceNumber:    step.SequenceNumber,
			RequiredQuantity:  step.RequiredQuantity,
			OutputUnit:        step.ProductWorkflow.OutputUnit,
			CompletedQuantity: completed,
			DefectQuantity:    defects,
			Status:            step.Status,
		})
	}
	return response
}
