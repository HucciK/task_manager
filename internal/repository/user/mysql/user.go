package mysql

import (
	"context"
	"database/sql"
	"task_manager/internal/core"
)

type UserStorage struct {
	db *sql.DB
}

func NewUserStorage(db *sql.DB) *UserStorage {
	return &UserStorage{db: db}
}

func (r *UserStorage) Create(ctx context.Context, user core.User) (core.User, error) {
	result, err := r.db.ExecContext(ctx,
		`INSERT INTO users (login, password_hash, created_at) VALUES (?, ?, ?)`,
		user.Login, user.PasswordHash, user.CreatedAt,
	)
	if err != nil {
		return core.User{}, err
	}
	user.ID, err = result.LastInsertId()
	if err != nil {
		return core.User{}, err
	}
	return user, nil
}

func (r *UserStorage) GetByLogin(ctx context.Context, login string) (core.User, error) {
	var u core.User
	err := r.db.QueryRowContext(ctx, `SELECT id, login, password_hash, created_at FROM users WHERE login = ?`, login).
		Scan(&u.ID, &u.Login, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return core.User{}, err
	}
	return u, nil
}
