package repo

import (
	"errors"

	model "manufacturing-api/internal/platform/models"
	"manufacturing-api/internal/types"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrWorkflowStepNotProcessable = errors.New("workflow step is not ready or in progress")
	ErrInvalidRequiredQuantity    = errors.New("workflow step required quantity must be greater than zero")
)

type WorkerRepo struct {
	db *gorm.DB
}

type WorkerRepository interface {
	GetProcessingWorkflowStep() (*model.WorkflowStep, error)
	UpdateCompleteWorkflowStep(id string) error
	UpdateStatusWorkflowStep(id string, status types.WorkflowStatus) error
}

func NewWorkerRepo(db *gorm.DB) *WorkerRepo {
	return &WorkerRepo{
		db: db,
	}
}

func (r *WorkerRepo) GetProcessingWorkflowStep() (*model.WorkflowStep, error) {
	var workflow model.WorkflowStep
	result := r.db.
		Model(&model.WorkflowStep{}).
		Select("order_workflow_steps.*").
		Joins("JOIN product_orders ON product_orders.id = order_workflow_steps.product_order_id").
		Where("order_workflow_steps.status IN (?, ?)", types.WorkflowReady, types.WorkflowInProgress).
		Order("product_orders.created_at ASC").
		Order("order_workflow_steps.sequence_number ASC").
		Order("order_workflow_steps.id ASC").
		Limit(1).
		Find(&workflow)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &workflow, nil
}

func (r *WorkerRepo) UpdateStatusWorkflowStep(id string, status types.WorkflowStatus) error {
	result := r.db.Model(&model.WorkflowStep{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":     status,
			"updated_at": gorm.Expr("NOW()"),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *WorkerRepo) UpdateCompleteWorkflowStep(id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var step model.WorkflowStep
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&step, "id = ?", id).Error; err != nil {
			return err
		}

		if step.Status == types.WorkflowCompleted {
			return nil
		}
		if step.Status != types.WorkflowReady && step.Status != types.WorkflowInProgress {
			return ErrWorkflowStepNotProcessable
		}
		if step.RequiredQuantity <= 0 {
			return ErrInvalidRequiredQuantity
		}

		completed := float64(0)
		if step.CompletedQuantity != nil {
			completed = *step.CompletedQuantity
		}

		nextCompleted := completed + 1
		if nextCompleted > step.RequiredQuantity {
			nextCompleted = step.RequiredQuantity
		}
		isComplete := nextCompleted >= step.RequiredQuantity

		updates := map[string]any{
			"completed_quantity": nextCompleted,
			"status":             types.WorkflowInProgress,
			"started_at":         gorm.Expr("COALESCE(started_at, NOW())"),
			"updated_at":         gorm.Expr("NOW()"),
		}
		if isComplete {
			updates["status"] = types.WorkflowCompleted
			updates["completed_at"] = gorm.Expr("NOW()")
		}

		if err := tx.Model(&model.WorkflowStep{}).Where("id = ?", step.ID).Updates(updates).Error; err != nil {
			return err
		}
		if !isComplete {
			return nil
		}

		var next model.WorkflowStep
		err := tx.
			Where("product_order_id = ? AND sequence_number > ?", step.ProductOrderID, step.SequenceNumber).
			Order("sequence_number ASC").
			Order("id ASC").
			First(&next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}

		return tx.Model(&model.WorkflowStep{}).
			Where("id = ? AND status = ?", next.ID, types.WorkflowBlocked).
			Updates(map[string]any{
				"status":     types.WorkflowReady,
				"updated_at": gorm.Expr("NOW()"),
			}).Error
	})
}
