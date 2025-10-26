package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	// Use UUID as primary key for better distributed system compatibility
	ID    uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name  string    `gorm:"size:100;not null" json:"name"`
	Email string    `gorm:"size:100;uniqueIndex;not null" json:"email"` // Ensure email is unique
}

func NewUser() *User {
	return &User{}
}

func (u *User) Table() string {
	return "users"
}
