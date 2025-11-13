package sqlitedb

import (
	"database/sql"
	"fmt"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "sqlite.New"
	db, err := sql.Open("sqlite", storagePath) //НЕ ЗАБЫТЬ ВКЛЮЧИТЬ В StoragePath ключа _pragma=foreign_keys(1)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", op, err)
	}
	return &Storage{db: db}, nil
}
