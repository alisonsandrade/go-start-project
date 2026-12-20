// Package domain provide a base model for all application
package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel is the base for all entities
// It replaces then standard gorm.Model to use UUID and logical isolation.
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate é um Hook do GORM interceptando a criação do registro.
// Ele garante que toda entidade ganhe um UUID automaticamente sem depender de
// extensões nativas do Postgres (como uuid-ossp), facilitando testes no SQLite.
func (base *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if base.ID == uuid.Nil {
		base.ID = uuid.New()
	}
	return nil
}
