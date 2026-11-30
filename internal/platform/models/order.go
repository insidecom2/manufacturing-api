package model

import (
	"time"

	"manufacturing-api/internal/types"
)

// Order maps to the existing product_orders table.
type Order struct {
	ID            string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProductID     string         `gorm:"type:uuid;not null"`
	OrderNumber   string         `gorm:"type:varchar(20);not null"`
	OrderQuantity float64        `gorm:"type:numeric(10,2);not null"`
	Status        types.Status   `gorm:"type:status;not null;default:'ACTIVE'"`
	StartedAt     *time.Time     `gorm:"column:started_at;type:timestamptz"`
	CompletedAt   *time.Time     `gorm:"column:completed_at;type:timestamptz"`
	CreatedAt     *time.Time     `gorm:"column:created_at;type:timestamptz;default:now();autoCreateTime:false"`
	UpdatedAt     *time.Time     `gorm:"column:updated_at;type:timestamptz;default:now();autoUpdateTime:false"`
	Product       Product        `gorm:"foreignKey:ProductID;references:ID;constraint:OnDelete:CASCADE"`
	WorkflowSteps []WorkflowStep `gorm:"foreignKey:ProductOrderID;constraint:OnDelete:CASCADE"`
}

func (Order) TableName() string { return "product_orders" }

// WorkflowStep maps to the existing order_workflow_steps table.
type WorkflowStep struct {
	ID                string               `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProductOrderID    string               `gorm:"type:uuid;not null"`
	ProductWorkflowID string               `gorm:"type:uuid;not null"`
	WorkflowName      string               `gorm:"type:varchar(255);not null"`
	SequenceNumber    int                  `gorm:"not null"`
	RequiredQuantity  float64              `gorm:"type:numeric(12,2);not null"`
	CompletedQuantity *float64             `gorm:"type:numeric(12,2);default:0"`
	DefectQuantity    *float64             `gorm:"type:numeric(12,2);default:0"`
	Status            types.WorkflowStatus `gorm:"type:workflow_status;not null;default:'BLOCKED'"`
	StartedAt         *time.Time           `gorm:"column:started_at;type:timestamptz"`
	CompletedAt       *time.Time           `gorm:"column:completed_at;type:timestamptz"`
	CreatedAt         *time.Time           `gorm:"column:created_at;type:timestamptz;default:now();autoCreateTime:false"`
	UpdatedAt         *time.Time           `gorm:"column:updated_at;type:timestamptz;default:now();autoUpdateTime:false"`
	Order             Order                `gorm:"foreignKey:ProductOrderID;references:ID;constraint:OnDelete:CASCADE"`
	ProductWorkflow   ProductWorkflow      `gorm:"foreignKey:ProductWorkflowID;references:ID;constraint:OnDelete:CASCADE"`
}

func (WorkflowStep) TableName() string { return "order_workflow_steps" }
