package service

import (
	"ariskaAdi/go-restful-api/internal/dto"
	"ariskaAdi/go-restful-api/internal/entity"
	"ariskaAdi/go-restful-api/internal/repository"
	"ariskaAdi/go-restful-api/utils/exception"
	"ariskaAdi/go-restful-api/utils/helper"
	"context"
	"database/sql"
	"time"

	"github.com/go-playground/validator/v10"
)

type UserServiceImpl struct {
	UserRepository repository.UserRepository
	DB             *sql.DB
	Validate       *validator.Validate
}

func NewUserService(repository repository.UserRepository, DB *sql.DB, validate *validator.Validate) UserService {
	return &UserServiceImpl{
		UserRepository: repository,
		DB:             DB,
		Validate:       validate,
	}
}

func (s *UserServiceImpl) Create(ctx context.Context, req dto.UserCreateRequest) (dto.WebResponse, error) {

	err := s.Validate.Struct(req)
	helper.PanicIfError(err)

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	user := entity.User{
		Name:      req.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result, err := s.UserRepository.Save(ctx, tx, &user)
	helper.PanicIfError(err)

	return helper.ToUserResponse(*result), nil
}

func (s *UserServiceImpl) Update(ctx context.Context, req dto.UserUpdateRequest) (dto.WebResponse, error) {

	err := s.Validate.Struct(req)
	helper.PanicIfError(err)

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	user, err := s.UserRepository.FindById(ctx, tx, int64(req.Id))
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	user.Name = req.Name

	result, err := s.UserRepository.Update(ctx, tx, user)
	helper.PanicIfError(err)

	return helper.ToUserResponse(*result), nil
}

func (s *UserServiceImpl) FindById(ctx context.Context, userId int64) (dto.WebResponse, error) {

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	user, err := s.UserRepository.FindById(ctx, tx, userId)
	if err != nil {
		panic(exception.NewNotFoundError(err.Error()))
	}

	return helper.ToUserResponse(*user), nil
}

func (s *UserServiceImpl) FindAll(ctx context.Context) ([]dto.WebResponse, error) {

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	users, err := s.UserRepository.FindAll(ctx, tx)
	helper.PanicIfError(err)

	return helper.ToUserResponses(users), nil
}

func (s *UserServiceImpl) Delete(ctx context.Context, userId int64) error {

	tx, err := s.DB.Begin()
	helper.PanicIfError(err)
	defer helper.CommitOrRollback(tx)

	err = s.UserRepository.Delete(ctx, tx, userId)
	helper.PanicIfError(err)

	return nil
}
