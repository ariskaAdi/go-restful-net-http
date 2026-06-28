package service

import (
	"ariskaAdi/go-restful-api/internal/dto"
	"context"
)

type UserService interface {
	Create(ctx context.Context, req dto.UserCreateRequest) (dto.WebResponse, error)
	Update(ctx context.Context, req dto.UserUpdateRequest) (dto.WebResponse, error)
	FindById(ctx context.Context, userId int64) (dto.WebResponse, error)
	FindAll(ctx context.Context) ([]dto.WebResponse, error)
	Delete(ctx context.Context, userId int64) error
}
