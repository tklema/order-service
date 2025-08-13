package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"order-service-go/internal/repository"

	"github.com/go-chi/chi/v5"
	_ "github.com/lib/pq"
)

type Handler struct {
	repositoryField *repository.Repository
}

// создание хэндлера по репозиторию
func NewHandler(repositoryVar *repository.Repository) *Handler {
	return &Handler{repositoryField: repositoryVar}
}

// функция на эндпоинте /order/{order_uid} для отображения информации о заказе
func (handlerVar *Handler) GetOrder(w http.ResponseWriter, r *http.Request) {
	orderUid := chi.URLParam(r, "order_uid")

	// засекаем время получения заказа из репозитория
	start := time.Now()

	// получаем заказ из репозитория
	order, err := handlerVar.repositoryField.GetOrderByOrderUid(orderUid)
	if err != nil {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}

	// выводим время получения заказа из репозитория
	duration := time.Since(start)
	log.Printf("GetOrder execution time: %v for order_uid: %s", duration, orderUid)

	// выдаем информацию о заказе
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}
