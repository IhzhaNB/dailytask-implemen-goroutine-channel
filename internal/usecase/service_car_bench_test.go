package usecase

import (
	"context"
	"os"
	"session-23/internal/data/repository"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

var svc *ServiceCar

func TestMain(m *testing.M) {
	// Setup database connection for testing
	dsn := "user=postgres password=Al-Ga1988 dbname=car_dealership host=172.29.48.1 port=5432 sslmode=disable"

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	repo := repository.NewRepository(pool)
	svc = NewServiceCar(&repo)

	os.Exit(m.Run())
}

// Benchmark untuk serial execution
func BenchmarkDashboardSerial(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer() // Mulai hitung waktu
	for i := 0; i < b.N; i++ {
		_, err := svc.DashboardSerial(ctx, 20)
		if err != nil {
			b.Fatal(err)
		}
	}
}

// Benchmark untuk concurrent execution
func BenchmarkDashboardConcurrent(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer() // Mulai hitung waktu
	for i := 0; i < b.N; i++ {
		_, err := svc.DashboardConcurrent(ctx, 20)
		if err != nil {
			b.Fatal(err)
		}
	}
}
