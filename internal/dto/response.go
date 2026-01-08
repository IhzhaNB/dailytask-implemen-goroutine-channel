package dto

import "session-23/internal/data/entity"

// PriceStats untuk statistik harga
type PriceStats struct {
	Min float64
	Max float64
	Avg float64
}

// DashboardResponse untuk response API dashboard
type DashboardResponse struct {
	TotalCars int64
	Stats     PriceStats
	Cars      []entity.Car
}

// Struct untuk channel result (untuk goroutine)
type ResultCars struct {
	Data []entity.Car
	Err  error
}

type ResultTotal struct {
	Data int64
	Err  error
}

type ResultStats struct {
	Data PriceStats
	Err  error
}
