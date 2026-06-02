package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"probn-api/internal/models"
)

type ShporRepository struct {
	db *pgxpool.Pool
}

func NewShporRepository(db *pgxpool.Pool) *ShporRepository {
	return &ShporRepository{db: db}
}

func (r *ShporRepository) GetAll(ctx context.Context) ([]models.Shpor, error) {
	rows, err := r.db.Query(ctx, "SELECT id, title, description FROM shpors")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shpors []models.Shpor
	for rows.Next() {
		var s models.Shpor
		if err := rows.Scan(&s.ID, &s.Title, &s.Description); err != nil {
			return nil, err
		}
		shpors = append(shpors, s)
	}
	return shpors, nil
}
