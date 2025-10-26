package domain

import (
	"github.com/google/uuid"
	"payments/internal/adapter/orm/model"
)

type User struct {
	Id    uuid.UUID
	Name  string
	Email string
}

func NewUser() *User {
	return &User{}
}

func (d *User) GetUser() *User {
	return d
}

// Mapping

func (d *User) FromDB(src *model.User) *User {
	if src == nil {
		return nil
	}

	// base
	d.Id = src.ID
	d.Name = src.Name
	d.Email = src.Email

	return d
}

type CreateUserQry struct {
	Name  string
	Email string
}

func NewCreateUserQry() *CreateUserQry {
	return &CreateUserQry{}
}
