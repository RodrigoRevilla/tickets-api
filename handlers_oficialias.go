package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-sql-driver/mysql"
)

func (s *Servidor) listarOficialiasHandler(w http.ResponseWriter, r *http.Request) {
	oficialias, err := s.db.listarOficialias()
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar las oficialías.")
		return
	}
	responderOK(w, http.StatusOK, oficialias)
}

func (s *Servidor) crearOficialiaHandler(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Nombre string `json:"nombre"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	cuerpo.Nombre = strings.TrimSpace(cuerpo.Nombre)
	if cuerpo.Nombre == "" {
		responderError(w, http.StatusBadRequest, "datos_faltantes", "El nombre de la oficialía es obligatorio.")
		return
	}

	id, err := s.db.crearOficialia(cuerpo.Nombre)
	if err != nil {
		var me *mysql.MySQLError
		if errorsAs(err, &me) && me.Number == 1062 {
			responderError(w, http.StatusConflict, "oficialia_duplicada", "Ya existe una oficialía con ese nombre.")
			return
		}
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo crear la oficialía.")
		return
	}

	oficialia, err := s.db.oficialiaPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "Oficialía creada pero no se pudo recuperar.")
		return
	}
	responderOK(w, http.StatusCreated, oficialia)
}
