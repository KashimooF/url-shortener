package main

import (
	"context"
	"database/sql"
	_ "embed" // <-- Добавили пустой импорт для embed
	"fmt"
)

//go:embed migrations/001_create_links_table.sql
var createLinkTableSQL string

func ApplyMigrations(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, createLinkTableSQL)
	if err != nil {
		return fmt.Errorf("apply migration: %w", err)
	}
	return nil
}
