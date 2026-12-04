package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type claveContexto string

const claveUsuario claveContexto = "usuario"

type Servidor struct {
	cfg Config
	db  *sqlDB
}

func generarToken(cfg Config, u Usuario) (string, error) {
	ahora := time.Now()
	claims := jwt.MapClaims{
		"sub":     u.ID,
		"usuario": u.Usuario,
		"nombre":  u.Nombre,
		"rol":     u.Rol,
		"iat":     ahora.Unix(),
		"exp":     ahora.Add(time.Duration(cfg.JWTHoras) * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(cfg.JWTSecreto)
}

func (s *Servidor) requerirAuth(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		encabezado := r.Header.Get("Authorization")
		if !strings.HasPrefix(encabezado, "Bearer ") {
			responderError(w, http.StatusUnauthorized, "no_autorizado", "Falta el token de acceso.")
			return
		}
		cadena := strings.TrimPrefix(encabezado, "Bearer ")

		token, err := jwt.Parse(cadena, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errPasswordInvalida
			}
			return s.cfg.JWTSecreto, nil
		})
		if err != nil || !token.Valid {
			responderError(w, http.StatusUnauthorized, "token_invalido", "Sesión inválida o expirada.")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			responderError(w, http.StatusUnauthorized, "token_invalido", "Sesión inválida.")
			return
		}
		idFloat, _ := claims["sub"].(float64)

		u, err := s.db.usuarioPorID(int64(idFloat))
		if err != nil || !u.Activo {
			responderError(w, http.StatusUnauthorized, "sesion_invalida", "La cuenta no está disponible.")
			return
		}
		usuario := UsuarioContexto{
			ID:          u.ID,
			Usuario:     u.Usuario,
			Nombre:      u.Nombre,
			Rol:         u.Rol,
			OficialiaID: u.OficialiaID,
		}
		ctx := context.WithValue(r.Context(), claveUsuario, usuario)
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Servidor) requerirAdmin(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if usuarioDeContexto(r).Rol != "admin" {
			responderError(w, http.StatusForbidden, "acceso_denegado", "Requiere privilegios de administrador.")
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

type UsuarioContexto struct {
	ID          int64
	Usuario     string
	Nombre      string
	Rol         string
	OficialiaID *int64
}

func usuarioDeContexto(r *http.Request) UsuarioContexto {
	if u, ok := r.Context().Value(claveUsuario).(UsuarioContexto); ok {
		return u
	}
	return UsuarioContexto{}
}
