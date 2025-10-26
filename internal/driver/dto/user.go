package dto

import (
	"strings"

	"payments/internal/core/domain"
)

type CreateUserReq struct {
	Name  string `json:"name" binding:"required" example:"Alice"`
	Email string `json:"email" binding:"required,email" example:"alice@example.com"`
}

func (r *CreateUserReq) ToDomain() *domain.CreateUserQry {
	param := domain.NewCreateUserQry()

	param.Name = r.Name
	param.Email = strings.ToLower(r.Email)

	return param
}

type CreateUserResp struct {
	Id string `json:"id"`
}

func ToCreateUserResp(src *domain.User) *CreateUserResp {
	return &CreateUserResp{
		Id: src.Id.String(),
	}
}
