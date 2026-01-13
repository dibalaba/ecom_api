package products

import (
	"log"
	"net/http"

	"github.com/dowta_dibalaba/ecom/internal/json"
)

type handler struct {
	Service Service
}

func NewHandler(service Service) *handler {

	return &handler{
		Service: service,
	}
}
func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	err := h.Service.ListProducts(r.Context())

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	products := struct {
		Products []string `json : "products"`
	}{}

	json.Write(w, http.StatusOK, products)
}
