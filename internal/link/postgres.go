package link

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (p *PostgresStorage) Save(ctx context.Context, l *Link) error {

	query := `INSERT INTO links (code, url, created_at, clicks) 
	VALUES ($1,$2,$3,$4)`

	_, err := p.db.ExecContext(ctx, query, l.Code, l.URL, l.CreatedAt, l.Clicks)

	if err != nil {

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrCodeExists
		}
		return err
	}
	return nil
}

func (p *PostgresStorage) GetByCode(ctx context.Context, code string) (*Link, error) {

	query := `SELECT code, url, created_at, clicks FROM links WHERE code = $1`

	var l Link
	err := p.db.QueryRowContext(ctx, query, code).Scan(
		&l.Code, &l.URL, &l.CreatedAt, &l.Clicks)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &l, nil

}

func (p *PostgresStorage) IncrementClicks(ctx context.Context, code string) error {

	query := `UPDATE links SET clicks = clicks + 1 WHERE code = $1`

	res, err := p.db.ExecContext(ctx, query, code)
	if err != nil {
		return err
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil

}
