package api

import (
	"encoding/json"
	"log"
	"net/http"

	"example/internal/api/dto"
	"example/internal/domain"
)

type OrdersService interface {
	Create(order *domain.Order) (*domain.Order, error)
	GetAll() ([]*domain.Order, error)
}

type OrderHandler struct {
	ordersService OrdersService
}

func NewOrderHandler(
	ordersService OrdersService,
) *OrderHandler {
	return &OrderHandler{ordersService: ordersService}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	orderDTO, err := parseRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

    order := dto.OrderToDomain(&orderDTO)
	createdOrder, err := h.ordersService.Create(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	createdOrderDTO := dto.OrderFromDomain(createdOrder)
	err = orderCreatedResponse(w, createdOrderDTO)
	if err != nil {
		log.Default().Print(err)
	}
}

func (h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.ordersService.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := dto.OrdersFromDomain(orders)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Default().Print(err)
	}
}

func parseRequest(r *http.Request) (dto.Order, error) {
	var newOrder dto.Order
	if err := json.NewDecoder(r.Body).Decode(&newOrder); err != nil {
		return dto.Order{}, err
	}
	return newOrder, nil
}

func orderCreatedResponse(w http.ResponseWriter, order *dto.Order) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err := json.NewEncoder(w).Encode(order)
	if err != nil {
		return err
	}
	return nil
}
