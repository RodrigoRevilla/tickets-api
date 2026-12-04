package main

import (
	"database/sql"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (s *Servidor) listarCurpHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	porPagina, _ := strconv.Atoi(r.URL.Query().Get("porPagina"))
	if pagina <= 0 {
		pagina = 1
	}
	if porPagina <= 0 || porPagina > 100 {
		porPagina = 20
	}

	var creadoPorID int64
	if actual.Rol == "oficialia" {
		creadoPorID = actual.ID
	}

	tickets, total, err := s.db.listarTickets("curp", q, 0, "", 0, creadoPorID, pagina, porPagina)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar la lista de trámites CURP.")
		return
	}
	responderOK(w, http.StatusOK, Paginado{Items: tickets, Total: total, Pagina: pagina, PorPagina: porPagina})
}

func (s *Servidor) detalleCurpHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows || (err == nil && (ticket.Area != "curp" || !puedeVerTicket(usuarioDeContexto(r), ticket))) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El trámite no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el trámite.")
		return
	}
	archivos, err := s.db.archivosDeTicket(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los documentos.")
		return
	}
	responderOK(w, http.StatusOK, TicketDetalle{Ticket: ticket, Archivos: archivos, Bitacora: []BitacoraEntrada{}, Comentarios: []Comentario{}})
}

func (s *Servidor) crearCurpHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	if actual.Rol != "oficialia" && actual.Rol != "curp" {
		responderError(w, http.StatusForbidden, "no_permitido", "No tienes permiso para registrar trámites CURP.")
		return
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		responderError(w, http.StatusBadRequest, "formulario_invalido", "No se pudo leer el formulario.")
		return
	}
	tipoID, _ := strconv.ParseInt(r.FormValue("tipoId"), 10, 64)
	if tipoID <= 0 {
		responderError(w, http.StatusBadRequest, "datos_faltantes", "El tipo de trámite es obligatorio.")
		return
	}
	clave, asunto, err := s.db.tipoInfo(tipoID)
	if err != nil {
		responderError(w, http.StatusBadRequest, "tipo_invalido", "El tipo de trámite no existe.")
		return
	}
	if areaDeClave(clave) != "curp" {
		responderError(w, http.StatusBadRequest, "tipo_invalido", "Ese trámite no corresponde al área de CURP.")
		return
	}
	curp := normalizarCurp(r.FormValue("curp"))
	if !curpValida(curp) {
		responderError(w, http.StatusBadRequest, "curp_invalida", "La CURP no tiene un formato válido (18 caracteres).")
		return
	}

	var cabeceras []*multipart.FileHeader
	if r.MultipartForm != nil {
		cabeceras = r.MultipartForm.File["archivos"]
	}
	if len(cabeceras) == 0 {
		responderError(w, http.StatusBadRequest, "sin_documentos", "Debes adjuntar un documento PDF.")
		return
	}
	if err := s.validarCabeceras(cabeceras); err != nil {
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}

	ticketID, err := s.db.crearCurp(tipoID, asunto, curp, actual.ID, actual.OficialiaID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo registrar el trámite.")
		return
	}

	if err := s.guardarArchivos(ticketID, actual.ID, cabeceras); err != nil {
		_ = os.RemoveAll(s.dirTicket(ticketID))
		_ = s.db.eliminarTicket(ticketID)
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}

	_ = s.db.registrarBitacora(ticketID, actual.ID, "Trámite CURP creado", fmt.Sprintf("%d documento(s) adjunto(s)", len(cabeceras)))

	ticket, err := s.db.ticketPorID(ticketID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "Trámite creado pero no se pudo recuperar.")
		return
	}
	responderOK(w, http.StatusCreated, ticket)
}
