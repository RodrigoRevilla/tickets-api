package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (s *Servidor) listarEliminacionesHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	porPagina, _ := strconv.Atoi(r.URL.Query().Get("porPagina"))
	if pagina <= 0 {
		pagina = 1
	}
	if porPagina <= 0 || porPagina > 100 {
		porPagina = 20
	}
	items, total, err := s.db.listarEliminaciones(q, pagina, porPagina)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el historial de eliminaciones.")
		return
	}
	responderOK(w, http.StatusOK, Paginado{Items: items, Total: total, Pagina: pagina, PorPagina: porPagina})
}

func (s *Servidor) eliminarTicketHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	var cuerpo struct {
		FolioConfirmacion string `json:"folioConfirmacion"`
		Motivo            string `json:"motivo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	cuerpo.Motivo = strings.TrimSpace(cuerpo.Motivo)
	if cuerpo.Motivo == "" {
		responderError(w, http.StatusBadRequest, "motivo_requerido", "Debes indicar el motivo de la eliminación.")
		return
	}
	if len(cuerpo.Motivo) > 500 {
		responderError(w, http.StatusBadRequest, "motivo_largo", "El motivo es demasiado largo (máx. 500 caracteres).")
		return
	}

	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El oficio no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el oficio.")
		return
	}

	if strings.TrimSpace(cuerpo.FolioConfirmacion) != ticket.Folio {
		responderError(w, http.StatusBadRequest, "folio_no_coincide", "El folio de confirmación no coincide con el del oficio.")
		return
	}

	if err := s.db.registrarEliminacion(ticket.ID, ticket.Folio, ticket.TipoNombre, ticket.Area, actual.ID, actual.Nombre, cuerpo.Motivo); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo registrar la eliminación.")
		return
	}

	if err := s.db.eliminarTicket(ticket.ID); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo eliminar el oficio.")
		return
	}

	_ = os.RemoveAll(s.dirTicket(ticket.ID))

	responderOK(w, http.StatusOK, map[string]interface{}{"eliminado": true, "folio": ticket.Folio})
}
