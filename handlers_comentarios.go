package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (s *Servidor) listarComentariosHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows || (err == nil && !puedeVerTicket(usuarioDeContexto(r), ticket)) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	comentarios, err := s.db.listarComentarios(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los comentarios.")
		return
	}
	responderOK(w, http.StatusOK, comentarios)
}

func (s *Servidor) crearComentarioHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows || (err == nil && !puedeVerTicket(actual, ticket)) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	if ticket.Estado == "cerrado" {
		responderError(w, http.StatusConflict, "oficio_cerrado", "El oficio está cerrado; no se pueden agregar comentarios.")
		return
	}
	var cuerpo struct {
		Cuerpo string `json:"cuerpo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	cuerpo.Cuerpo = strings.TrimSpace(cuerpo.Cuerpo)
	if cuerpo.Cuerpo == "" {
		responderError(w, http.StatusBadRequest, "comentario_vacio", "El comentario no puede estar vacío.")
		return
	}
	if len([]rune(cuerpo.Cuerpo)) > 2000 {
		responderError(w, http.StatusBadRequest, "comentario_largo", "El comentario es demasiado largo.")
		return
	}
	if err := s.db.crearComentario(id, actual.ID, cuerpo.Cuerpo); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo guardar el comentario.")
		return
	}
	_ = s.db.tocarTicket(id)

	comentarios, err := s.db.listarComentarios(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los comentarios.")
		return
	}
	responderOK(w, http.StatusCreated, comentarios)
}
