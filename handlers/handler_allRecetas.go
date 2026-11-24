package handlers

import (
	db "ServidorTrabajoWeb/db/sqlc"
	"ServidorTrabajoWeb/views"

	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type AllRecetasHandler struct {
	queries *db.Queries
}

func NewAllRecetasHandler(q *db.Queries) *AllRecetasHandler {
	return &AllRecetasHandler{queries: q}
}

func (h *AllRecetasHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/allRecetas" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "Error al cargar las recetas", http.StatusBadRequest)
		return
	}

	recetas, err := h.queries.ListRecetaWithUsuario(r.Context())
	if err != nil {
		log.Printf("Error al listar recetas: %v\n", err)
		http.Error(w, "Error al cargar las recetas", http.StatusInternalServerError)
		return
	}

	componente := views.AllRecetas(recetas)
	if err := componente.Render(r.Context(), w); err != nil {
		log.Printf("Error al renderizar vista: %v\n", err)
	}
}
