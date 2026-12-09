package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	loginMaxFallos    = 10
	loginVentana      = 5 * time.Minute
	loginBloqueoTotal = 10 * time.Minute
)

type intentoLogin struct {
	fallos       int
	ventana      time.Time
	bloqueoHasta time.Time
}

var (
	intentosMu sync.Mutex
	intentos   = map[string]*intentoLogin{}
	// Hash señuelo para igualar el tiempo de respuesta cuando el usuario no existe.
	hashSenuelo, _ = hashearPassword("senuelo-no-se-usa-para-iniciar-sesion")
)

func claveIntento(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func loginBloqueado(clave string) (bool, time.Duration) {
	intentosMu.Lock()
	defer intentosMu.Unlock()
	it := intentos[clave]
	if it == nil {
		return false, 0
	}
	if time.Now().Before(it.bloqueoHasta) {
		return true, time.Until(it.bloqueoHasta)
	}
	return false, 0
}

func registrarFalloLogin(clave string) {
	intentosMu.Lock()
	defer intentosMu.Unlock()
	ahora := time.Now()
	it := intentos[clave]
	if it == nil || ahora.After(it.ventana) {
		it = &intentoLogin{ventana: ahora.Add(loginVentana)}
		intentos[clave] = it
	}
	it.fallos++
	if it.fallos >= loginMaxFallos {
		it.bloqueoHasta = ahora.Add(loginBloqueoTotal)
		it.fallos = 0
		it.ventana = ahora.Add(loginVentana)
	}
}

func limpiarIntentos(clave string) {
	intentosMu.Lock()
	defer intentosMu.Unlock()
	delete(intentos, clave)
}

func (s *Servidor) login(w http.ResponseWriter, r *http.Request) {
	clave := claveIntento(r)
	if bloqueado, falta := loginBloqueado(clave); bloqueado {
		responderError(w, http.StatusTooManyRequests, "demasiados_intentos",
			fmt.Sprintf("Demasiados intentos fallidos. Espera %d minutos e inténtalo de nuevo.", int(falta.Minutes())+1))
		return
	}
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
	if err != nil && err != sql.ErrNoRows {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo procesar el inicio de sesión.")
		return
	}
	hashParaComparar := hash
	if err == sql.ErrNoRows || hashParaComparar == "" {
		hashParaComparar = hashSenuelo
	}
	passwordOk := verificarPassword(cuerpo.Password, hashParaComparar)
	if err == sql.ErrNoRows || !passwordOk {
		registrarFalloLogin(clave)
		responderError(w, http.StatusUnauthorized, "credenciales_invalidas", "Usuario o contraseña incorrectos.")
		return
	}
	if !usuario.Activo {
		registrarFalloLogin(clave)
		responderError(w, http.StatusForbidden, "usuario_inactivo", "La cuenta está deshabilitada.")
		return
	}
	limpiarIntentos(clave)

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
