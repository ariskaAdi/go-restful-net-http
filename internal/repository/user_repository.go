package repository

import (
	"ariskaAdi/go-restful-api/internal/entity"
	"context"
	"database/sql"
)

type UserRepository interface {
	Save(ctx context.Context, tx *sql.Tx, user *entity.User) (*entity.User, error)
	Update(ctx context.Context, tx *sql.Tx, user *entity.User) (*entity.User, error)
	FindById(ctx context.Context, tx *sql.Tx, id int64) (*entity.User, error)
	FindAll(ctx context.Context, tx *sql.Tx) ([]*entity.User, error)
	Delete(ctx context.Context, tx *sql.Tx, id int64) error
}
