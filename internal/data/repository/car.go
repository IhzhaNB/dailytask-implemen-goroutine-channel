package repository

import (
	"context"
	"session-23/internal/data/entity"
	"session-23/internal/dto"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryCar struct {
	db *pgxpool.Pool
}

func NewRepositoryCar(db *pgxpool.Pool) *RepositoryCar {
	return &RepositoryCar{db: db}
}

// GetLatestCars - Ambil data mobil terbaru
func (s *RepositoryCar) GetLatestCars(ctx context.Context, limit int) ([]entity.Car, error) {
	const query = `
		SELECT id, brand, model, year, price, mileage, color, condition, first_name, last_name, address, country
		FROM cars
		ORDER BY id DESC
		LIMIT $1;
	`

	rows, err := s.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cars := make([]entity.Car, 0, limit)
	for rows.Next() {
		var car entity.Car
		if err := rows.Scan(
			&car.ID, &car.Brand, &car.Model, &car.Year, &car.Price, &car.Mileage,
			&car.Color, &car.Condition, &car.FirstName, &car.LastName,
			&car.Address, &car.Country,
		); err != nil {
			return nil, err
		}
		cars = append(cars, car)
	}

	return cars, rows.Err()
}

// GetTotalCars - Hitung total mobil
func (s *RepositoryCar) GetTotalCars(ctx context.Context) (int64, error) {
	const query = `SELECT COUNT(*) FROM cars;`
	var total int64
	if err := s.db.QueryRow(ctx, query).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

// GetPriceStats - Ambil statistik harga (min, max, avg)
func (s *RepositoryCar) GetPriceStats(ctx context.Context) (dto.PriceStats, error) {
	const query = `
		SELECT COALESCE(MIN(price),0), COALESCE(MAX(price),0), COALESCE(AVG(price),0)
		FROM cars;
	`
	var stats dto.PriceStats
	if err := s.db.QueryRow(ctx, query).Scan(&stats.Min, &stats.Max, &stats.Avg); err != nil {
		return dto.PriceStats{}, err
	}
	return stats, nil
}
