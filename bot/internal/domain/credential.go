package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Credential struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ToolID    uuid.UUID `gorm:"type:uuid;not null;index"`
	Email     string    `gorm:"uniqueIndex"`
	KeyHash   string    `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (c *Credential) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}
