package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	id, err := result.LastInsertId()
	if err != nil {
		return core.User{}, err
	}
	user.ID = uint64(id)
	return user, nil
}

func (r *UserStorage) GetByID(ctx context.Context, ID uint64) (core.User, error) {
	var u core.User
	err := r.db.QueryRowContext(ctx, `SELECT * FROM users WHERE id = ?`, ID).
		Scan(&u.ID, &u.Login, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.User{}, fmt.Errorf("%w: user by id", core.ErrNotFound)
		}
		return core.User{}, err
	}
	return u, nil
}

func (r *UserStorage) GetByLogin(ctx context.Context, login string) (core.User, error) {
	var u core.User
	err := r.db.QueryRowContext(ctx, `SELECT * FROM users WHERE login = ?`, login).
		Scan(&u.ID, &u.Login, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return core.User{}, fmt.Errorf("%w: user by login", core.ErrNotFound)
		}
		return core.User{}, err
	}
	return u, nil
}
