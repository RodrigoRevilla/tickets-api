package main

import (
	"encoding/json"
	"net/http"
)

func responderOK(w http.ResponseWriter, status int, data interface{}) {
	escribir(w, status, Envelope{OK: true, Data: data, Error: nil})
}

func responderError(w http.ResponseWriter, status int, code, mensaje string) {
	escribir(w, status, Envelope{OK: false, Data: nil, Error: &ErrorAPI{Code: code, Message: mensaje}})
}

func escribir(w http.ResponseWriter, status int, cuerpo Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(cuerpo)
}
