package mysql

import (
	"context"
	"database/sql"
	"time"
)

type DBConfig interface {
	DSN() string
}

func NewMySQLDatabase(ctx context.Context, config DBConfig) (*sql.DB, error) {
	db, err := sql.Open("mysql", config.DSN())
	if err != nil {
		return nil, err
	}
	if err = db.PingContext(ctx); err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)                  // максимум открытых соединений
	db.SetMaxIdleConns(10)                  // максимум простаивающих соединений
	db.SetConnMaxLifetime(1 * time.Hour)    // максимум времени жизни соединения
	db.SetConnMaxIdleTime(30 * time.Minute) // максимум времени простоя
	return db, nil
}
