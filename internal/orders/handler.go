package orders

import (
	"log"
	"net/http"

	"github.com/harshdasila/ecom/internal/json"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) PlaceOrder(w http.ResponseWriter, req *http.Request) {
	var tempOrder createOrderParams
	if err := json.Read(req, &tempOrder); err != nil {
		log.Println("error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	createdOrder, err := h.service.PlaceOrder(req.Context(), tempOrder)
	if err != nil {
		log.Println("error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.Write(w, http.StatusCreated, createdOrder)
}
