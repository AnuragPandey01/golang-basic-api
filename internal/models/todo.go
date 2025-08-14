package models

import (
	"github.com/google/uuid"
)

type Todo struct {
	BaseModel
	Title       string `json:"title" gorm:"not null"`
	Description string `json:"description"`
	Completed   bool   `json:"completed" gorm:"not null;default:false"`

	UserID uuid.UUID `json:"userId" gorm:"not null"`
}
