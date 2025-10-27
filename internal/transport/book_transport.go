package transport

import (
	"aprende-golang/internal/model"
	"aprende-golang/internal/service"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type BookHandler struct {
	service *service.Service
}

func New(s *service.Service) *BookHandler {
	return &BookHandler{
		service: s,
	}
}

func (h *BookHandler) HandleBooks(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		libros, err := h.service.GetAllBooks()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-type", "application/json")
		json.NewEncoder(w).Encode(libros)

	case http.MethodPost:
		var libro model.Book
		if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		created, err := h.service.CreateBook(libro)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-type", "application/json")
		json.NewEncoder(w).Encode(created)

	default:
		http.Error(w, "Metodo no disponible", http.StatusMethodNotAllowed)

	}
}

func (h *BookHandler) HandleBooksByID(w http.ResponseWriter, r *http.Request) {
	IdStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(IdStr)
	if err != nil {
		http.Error(w, "no lo encontre", http.StatusBadRequest)
	}

	switch r.Method {
	case http.MethodGet:

		libro, err := h.service.GetBookByID(id)
		if err != nil {
			http.Error(w, "No se encontro libro", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(libro)

	case http.MethodPut:
		var libro model.Book
		if err := json.NewDecoder(r.Body).Decode(&libro); err != nil {
			http.Error(w, "input invalido", http.StatusBadRequest)
			return
		}

		updated, err := h.service.UpdateBook(id, libro)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)

	case http.MethodDelete:

		// La sintaxis habitual es esta , pero tambien se puede hacer de la siguiente forma
		//	err := h.service.DeleteBook(id)
		// if err != nil {
		// 	http.Error(w, err.Error() , http.StatusInternalServerError)
		// 	return
		// }

		if err := h.service.DeleteBook(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "motodo no disponible", http.StatusMethodNotAllowed)
	}

}
