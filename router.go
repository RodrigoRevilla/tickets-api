package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (s *Servidor) rutas() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(s.cors)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/login", s.login)

		r.Group(func(r chi.Router) {
			r.Use(s.requerirAuth)

			r.Get("/yo", s.yo)
			r.Patch("/yo/password", s.cambiarPassword)

			r.Get("/tipos", s.listarTipos)

			r.Get("/tickets", s.listarTicketsHandler)
			r.Post("/tickets", s.crearTicketHandler)
			r.Get("/tickets/{id}", s.detalleTicketHandler)
			r.Patch("/tickets/{id}", s.editarTicketHandler)
			r.Post("/tickets/{id}/archivos", s.agregarArchivosHandler)
			r.Put("/tickets/{id}/archivos/{archivoId}", s.reemplazarArchivoHandler)
			r.Get("/tickets/{id}/archivos/{archivoId}", s.descargarArchivoHandler)

			r.Group(func(r chi.Router) {
				r.Use(s.requerirAdmin)

				r.Patch("/tickets/{id}/estado", s.cambiarEstadoHandler)

				r.Get("/oficialias", s.listarOficialiasHandler)
				r.Post("/oficialias", s.crearOficialiaHandler)

				r.Get("/usuarios", s.listarUsuariosHandler)
				r.Post("/usuarios", s.crearUsuarioHandler)
				r.Patch("/usuarios/{id}/password", s.resetearPasswordHandler)
				r.Patch("/usuarios/{id}/activo", s.cambiarActivoHandler)
			})
		})
	})

	return r
}

func (s *Servidor) cors(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", s.cfg.CORSOrigen)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}