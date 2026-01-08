package usecase

import (
	"context"
	"fmt"
	"session-23/internal/data/entity"
	"session-23/internal/data/repository"
	"session-23/internal/dto"
	"time"
)

type ServiceCar struct {
	Repo repository.Repository
}

func NewServiceCar(repo *repository.Repository) *ServiceCar {
	return &ServiceCar{Repo: *repo}
}

// DashboardSerial - Tanpa goroutine (serial/sequential)
func (s *ServiceCar) DashboardSerial(ctx context.Context, limit int) (dto.DashboardResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// 1. Query data mobil (TUNGGU selesai dulu)
	cars, err := s.Repo.RepositoryCar.GetLatestCars(ctx, limit)
	if err != nil {
		return dto.DashboardResponse{}, fmt.Errorf("getLatestCars: %w", err)
	}

	// 2. Query total mobil (TUNGGU selesai dulu)
	total, err := s.Repo.RepositoryCar.GetTotalCars(ctx)
	if err != nil {
		return dto.DashboardResponse{}, fmt.Errorf("getTotalCars: %w", err)
	}

	// 3. Query statistik (TUNGGU selesai dulu)
	stats, err := s.Repo.RepositoryCar.GetPriceStats(ctx)
	if err != nil {
		return dto.DashboardResponse{}, fmt.Errorf("getPriceStats: %w", err)
	}

	// Total waktu = waktu query1 + query2 + query3
	return dto.DashboardResponse{
		TotalCars: total,
		Stats:     stats,
		Cars:      cars,
	}, nil
}

// DashboardConcurrent - Dengan goroutine & channel (concurrent)
func (s *ServiceCar) DashboardConcurrent(ctx context.Context, limit int) (dto.DashboardResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	// Buat 3 channel untuk 3 query berbeda
	carsCh := make(chan dto.ResultCars)
	totalCh := make(chan dto.ResultTotal)
	statsCh := make(chan dto.ResultStats)

	// JALANKAN 3 QUERY SECARA BERSAMAAN di goroutine terpisah
	go func() {
		cars, err := s.Repo.RepositoryCar.GetLatestCars(ctx, limit)
		carsCh <- dto.ResultCars{Data: cars, Err: err}
	}()

	go func() {
		total, err := s.Repo.RepositoryCar.GetTotalCars(ctx)
		totalCh <- dto.ResultTotal{Data: total, Err: err}
	}()

	go func() {
		stats, err := s.Repo.RepositoryCar.GetPriceStats(ctx)
		statsCh <- dto.ResultStats{Data: stats, Err: err}
	}()

	var (
		cars  []entity.Car
		total int64
		stats dto.PriceStats
	)

	// TUNGGU dan TERIMA hasil dari 3 channel
	for i := 0; i < 3; i++ {
		select {
		case <-ctx.Done():
			return dto.DashboardResponse{}, ctx.Err()

		case result := <-carsCh:
			if result.Err != nil {
				return dto.DashboardResponse{}, fmt.Errorf("getLatestCars: %w", result.Err)
			}
			cars = result.Data

		case result := <-totalCh:
			if result.Err != nil {
				return dto.DashboardResponse{}, fmt.Errorf("getTotalCars: %w", result.Err)
			}
			total = result.Data

		case result := <-statsCh:
			if result.Err != nil {
				return dto.DashboardResponse{}, fmt.Errorf("getPriceStats: %w", result.Err)
			}
			stats = result.Data
		}
	}

	// Total waktu = waktu query TERLAMA (bukan jumlah semua)
	return dto.DashboardResponse{
		TotalCars: total,
		Stats:     stats,
		Cars:      cars,
	}, nil
}
