package model

import (
	"manufacturing-api/internal/types"
	"time"
)

// Product maps to the existing products table.
type Product struct {
	ID          string            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProductName string            `gorm:"type:varchar(255);not null"`
	Description *string           `gorm:"type:text"`
	Status      types.Status      `gorm:"type:status;not null;default:'ACTIVE'"`
	CreatedAt   *time.Time        `gorm:"column:created_at;type:timestamptz;default:now();autoCreateTime:false"`
	UpdatedAt   *time.Time        `gorm:"column:updated_at;type:timestamptz;default:now();autoUpdateTime:false"`
	Materials   []ProductMaterial `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE"`
	Workflows   []ProductWorkflow `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE"`
}

func (Product) TableName() string { return "products" }

// ProductMaterial maps to the existing product_materials table.
type ProductMaterial struct {
	ID                 string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProductID          string     `gorm:"type:uuid;not null"`
	MaterialName       string     `gorm:"type:varchar(255);not null"`
	Unit               string     `gorm:"type:varchar(50);not null"`
	QuantityPerProduct float64    `gorm:"column:quantity_per_product;type:numeric(10,2);not null;default:1"`
	CreatedAt          *time.Time `gorm:"column:created_at;type:timestamptz;default:now();autoCreateTime:false"`
	UpdatedAt          *time.Time `gorm:"column:updated_at;type:timestamptz;default:now();autoUpdateTime:false"`
	Product            Product    `gorm:"foreignKey:ProductID;references:ID;constraint:OnDelete:CASCADE"`
}

func (ProductMaterial) TableName() string { return "product_materials" }

// ProductWorkflow maps to the existing product_workflows table.
type ProductWorkflow struct {
	ID                       string             `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ProductID                string             `gorm:"type:uuid;not null"`
	WorkflowName             string             `gorm:"type:varchar(255);not null"`
	SequenceNumber           int                `gorm:"not null"`
	OutputQuantityPerProduct *float64           `gorm:"column:output_quantity_per_product;type:numeric(10,2)"`
	OutputUnit               *string            `gorm:"column:output_unit;type:varchar(50)"`
	CreatedAt                *time.Time         `gorm:"column:created_at;type:timestamptz;default:now();autoCreateTime:false"`
	UpdatedAt                *time.Time         `gorm:"column:updated_at;type:timestamptz;default:now();autoUpdateTime:false"`
	Product                  Product            `gorm:"foreignKey:ProductID;references:ID;constraint:OnDelete:CASCADE"`
	Materials                []WorkflowMaterial `gorm:"foreignKey:ProductWorkflowID;constraint:OnDelete:CASCADE"`
}

func (ProductWorkflow) TableName() string { return "product_workflows" }

type WorkflowMaterial struct {
	ProductID         string          `gorm:"type:uuid;not null;primaryKey"`
	ProductWorkflowID string          `gorm:"type:uuid;not null;primaryKey"`
	ProductMaterialID string          `gorm:"type:uuid;not null;primaryKey"`
	ProductMaterial   ProductMaterial `gorm:"foreignKey:ProductMaterialID;references:ID"`
}

func (WorkflowMaterial) TableName() string { return "workflow_materials" }
