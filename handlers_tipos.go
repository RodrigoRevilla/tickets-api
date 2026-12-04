package main

import "net/http"

func (s *Servidor) listarTipos(w http.ResponseWriter, r *http.Request) {
	tipos, err := s.db.listarTipos()
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los tipos de trámite.")
		return
	}
	responderOK(w, http.StatusOK, tipos)
}
