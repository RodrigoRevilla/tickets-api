package main

import "regexp"

const longitudCadena = 20

var patronCadena = regexp.MustCompile(`^[0-9]{20}$`)

func cadenasDeClave(clave string) int {
	if t, ok := metaPorClave[clave]; ok {
		return t.Cadenas
	}
	switch clave {
	case "habilitacion_oficialia":
		return 0
	case "choque_cadenas":
		return 2
	default:
		return 1
	}
}

func cadenaValida(s string) bool {
	return patronCadena.MatchString(s)
}
