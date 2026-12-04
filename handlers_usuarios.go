package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-sql-driver/mysql"
)

func (s *Servidor) listarUsuariosHandler(w http.ResponseWriter, r *http.Request) {
	usuarios, err := s.db.listarUsuarios()
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los usuarios.")
		return
	}
	responderOK(w, http.StatusOK, usuarios)
}

func (s *Servidor) crearUsuarioHandler(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Usuario     string `json:"usuario"`
		Nombre      string `json:"nombre"`
		Rol         string `json:"rol"`
		OficialiaID *int64 `json:"oficialiaId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	cuerpo.Usuario = strings.TrimSpace(cuerpo.Usuario)
	cuerpo.Nombre = strings.TrimSpace(cuerpo.Nombre)
	if cuerpo.Usuario == "" || cuerpo.Nombre == "" {
		responderError(w, http.StatusBadRequest, "datos_faltantes", "Usuario y nombre son obligatorios.")
		return
	}
	if !rolesValidos[cuerpo.Rol] {
		responderError(w, http.StatusBadRequest, "rol_invalido", "El rol indicado no es válido.")
		return
	}

	var oficialiaID *int64
	if cuerpo.Rol == "oficialia" && cuerpo.OficialiaID != nil {
		if _, err := s.db.oficialiaPorID(*cuerpo.OficialiaID); err != nil {
			responderError(w, http.StatusBadRequest, "oficialia_invalida", "La oficialía indicada no existe.")
			return
		}
		oficialiaID = cuerpo.OficialiaID
	}

	generada := generarPasswordAleatoria()
	hash, err := hashearPassword(generada)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo generar la contraseña.")
		return
	}

	id, err := s.db.crearUsuario(cuerpo.Usuario, cuerpo.Nombre, cuerpo.Rol, hash, oficialiaID)
	if err != nil {
		var me *mysql.MySQLError
		if errorsAs(err, &me) && me.Number == 1062 {
			responderError(w, http.StatusConflict, "usuario_duplicado", "Ya existe un usuario con ese nombre de acceso.")
			return
		}
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo crear el usuario.")
		return
	}

	usuario, err := s.db.usuarioPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "Usuario creado pero no se pudo recuperar.")
		return
	}
	responderOK(w, http.StatusCreated, map[string]interface{}{
		"usuario":          usuario,
		"passwordGenerada": generada,
	})
}

func (s *Servidor) resetearPasswordHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	if _, err := s.db.usuarioPorID(id); err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El usuario no existe.")
		return
	}

	generada := generarPasswordAleatoria()
	hash, err := hashearPassword(generada)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo generar la contraseña.")
		return
	}
	if err := s.db.resetearPasswordUsuario(id, hash); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo restablecer la contraseña.")
		return
	}
	responderOK(w, http.StatusOK, map[string]interface{}{"passwordGenerada": generada})
}

func (s *Servidor) cambiarActivoHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	var cuerpo struct {
		Activo bool `json:"activo"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	if id == actual.ID && !cuerpo.Activo {
		responderError(w, http.StatusBadRequest, "auto_desactivacion", "No puedes desactivar tu propia cuenta.")
		return
	}
	if _, err := s.db.usuarioPorID(id); err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El usuario no existe.")
		return
	}
	if err := s.db.cambiarActivoUsuario(id, cuerpo.Activo); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo actualizar el usuario.")
		return
	}
	usuario, err := s.db.usuarioPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo recuperar el usuario.")
		return
	}
	responderOK(w, http.StatusOK, usuario)
}
