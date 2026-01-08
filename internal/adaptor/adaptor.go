package adaptor

import (
	"encoding/json"
	"net/http"
	"session-23/internal/usecase"
	"strconv"
)

type AdaptorCar struct {
	Usecase usecase.ServiceCar
}

func NewAdaptorCar(usecase *usecase.ServiceCar) *AdaptorCar {
	return &AdaptorCar{Usecase: *usecase}
}

func (a *AdaptorCar) Dashboard(w http.ResponseWriter, r *http.Request) {
	// 1. Ambil parameter "limit" dari query string
	limitStr := r.URL.Query().Get("limit")
	limit := 10 // default value

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// 2. Tentukan mau pakai yang serial atau concurrent
	//    Untuk demo, kita pakai CONCURRENT (dengan goroutine)
	result, err := a.Usecase.DashboardConcurrent(r.Context(), limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Kirim response sebagai JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
