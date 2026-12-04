package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
)

func (s *Servidor) login(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Usuario  string `json:"usuario"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	cuerpo.Usuario = strings.TrimSpace(cuerpo.Usuario)
	if cuerpo.Usuario == "" || cuerpo.Password == "" {
		responderError(w, http.StatusBadRequest, "datos_faltantes", "Usuario y contraseña son obligatorios.")
		return
	}

	usuario, hash, err := s.db.usuarioPorNombre(cuerpo.Usuario)
	if err == sql.ErrNoRows || !verificarPassword(cuerpo.Password, hash) {
		responderError(w, http.StatusUnauthorized, "credenciales_invalidas", "Usuario o contraseña incorrectos.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo procesar el inicio de sesión.")
		return
	}
	if !usuario.Activo {
		responderError(w, http.StatusForbidden, "usuario_inactivo", "La cuenta está deshabilitada.")
		return
	}

	token, err := generarToken(s.cfg, usuario)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_token", "No se pudo generar la sesión.")
		return
	}
	responderOK(w, http.StatusOK, LoginRespuesta{Token: token, Usuario: usuario})
}

func (s *Servidor) yo(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	usuario, err := s.db.usuarioPorID(actual.ID)
	if err != nil {
		responderError(w, http.StatusNotFound, "no_encontrado", "Usuario no encontrado.")
		return
	}
	responderOK(w, http.StatusOK, usuario)
}

func (s *Servidor) cambiarPassword(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	var cuerpo struct {
		Actual string `json:"actual"`
		Nueva  string `json:"nueva"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	if len(cuerpo.Nueva) < 8 {
		responderError(w, http.StatusBadRequest, "password_corta", "La nueva contraseña debe tener al menos 8 caracteres.")
		return
	}

	hash, err := s.db.passwordHashPorID(actual.ID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo verificar la contraseña.")
		return
	}
	if !verificarPassword(cuerpo.Actual, hash) {
		responderError(w, http.StatusBadRequest, "password_actual_invalida", "La contraseña actual no es correcta.")
		return
	}

	nuevoHash, err := hashearPassword(cuerpo.Nueva)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo actualizar la contraseña.")
		return
	}
	if err := s.db.actualizarPassword(actual.ID, nuevoHash); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo guardar la contraseña.")
		return
	}
	responderOK(w, http.StatusOK, map[string]bool{"actualizado": true})
}
