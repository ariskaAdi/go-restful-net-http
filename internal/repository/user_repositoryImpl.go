package repository

import (
	"ariskaAdi/go-restful-api/internal/entity"
	"context"
	"database/sql"
	"time"
)

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, user *entity.User) (*entity.User, error) {

	SQL := `INSERT INTO users(name, created_at, updated_at) VALUES ($1, $2, $3) RETURNING id`

	row := tx.QueryRowContext(ctx, SQL, user.Name, user.CreatedAt, user.UpdatedAt)

	err := row.Scan(&user.Id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, user *entity.User) (*entity.User, error) {

	SQL := `UPDATE users SET name = $1, updated_at = $2 WHERE id = $3 RETURNING id`

	now := time.Now()
	user.UpdatedAt = now

	row := tx.QueryRowContext(ctx, SQL, user.Name, now, user.Id)

	err := row.Scan(&user.Id)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepositoryImpl) FindById(ctx context.Context, tx *sql.Tx, id int64) (*entity.User, error) {

	SQL := `SELECT id, name, created_at, updated_at FROM users WHERE id = $1`

	row := tx.QueryRowContext(ctx, SQL, id)

	user := &entity.User{}

	err := row.Scan(&user.Id, &user.Name, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepositoryImpl) FindAll(ctx context.Context, tx *sql.Tx) ([]*entity.User, error) {

	SQL := `SELECT id, name, created_at, updated_at FROM users`

	rows, err := tx.QueryContext(ctx, SQL)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []*entity.User

	for rows.Next() {
		var u entity.User
		if err := rows.Scan(&u.Id, &u.Name, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, &u)
	}

	return users, nil
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, id int64) error {

	SQL := `DELETE FROM users WHERE id = $1`

	_, err := tx.ExecContext(ctx, SQL, id)
	if err != nil {
		return err
	}

	return nil
}
