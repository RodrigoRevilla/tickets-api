package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

func (s *Servidor) entregaPendientesHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	oficialiaID, _ := strconv.ParseInt(r.URL.Query().Get("oficialiaId"), 10, 64)
	tickets, err := s.db.listarEntrega("pendiente", q, oficialiaID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los oficios pendientes de entrega.")
		return
	}
	responderOK(w, http.StatusOK, agruparPorOficialia(tickets))
}

func (s *Servidor) entregaRecibidosHandler(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	oficialiaID, _ := strconv.ParseInt(r.URL.Query().Get("oficialiaId"), 10, 64)
	tickets, err := s.db.listarEntrega("recibido", q, oficialiaID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los oficios recibidos.")
		return
	}
	responderOK(w, http.StatusOK, tickets)
}

func (s *Servidor) entregaRecibirHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	var cuerpo struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	if len(cuerpo.IDs) == 0 {
		responderError(w, http.StatusBadRequest, "datos_faltantes", "No se indicó ningún oficio para recibir.")
		return
	}
	recibidos := 0
	for _, id := range cuerpo.IDs {
		ok, err := s.db.marcarRecibido(id, actual.ID)
		if err != nil {
			responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo registrar la recepción.")
			return
		}
		if ok {
			recibidos++
			_ = s.db.registrarBitacora(id, actual.ID, "Recepción física", "Recibido en entrega presencial")
		}
	}
	responderOK(w, http.StatusOK, map[string]int{"recibidos": recibidos})
}

func (s *Servidor) entregaDeshacerHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ok, err := s.db.desmarcarRecibido(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo revertir la recepción.")
		return
	}
	if !ok {
		responderError(w, http.StatusConflict, "no_aplicable", "Ese oficio no estaba marcado como recibido.")
		return
	}
	_ = s.db.registrarBitacora(id, actual.ID, "Recepción física", "Recepción revertida")
	responderOK(w, http.StatusOK, map[string]bool{"ok": true})
}

func agruparPorOficialia(tickets []Ticket) []GrupoEntrega {
	grupos := []GrupoEntrega{}
	indice := map[string]int{}
	for _, t := range tickets {
		clave := "sin"
		if t.OficialiaID != nil {
			clave = strconv.FormatInt(*t.OficialiaID, 10)
		}
		i, existe := indice[clave]
		if !existe {
			nombre := t.OficialiaNombre
			if nombre == "" {
				nombre = "Sin oficialía asignada"
			}
			grupos = append(grupos, GrupoEntrega{OficialiaID: t.OficialiaID, OficialiaNombre: nombre})
			i = len(grupos) - 1
			indice[clave] = i
		}
		grupos[i].Tickets = append(grupos[i].Tickets, t)
		grupos[i].Total++
	}
	return grupos
}
