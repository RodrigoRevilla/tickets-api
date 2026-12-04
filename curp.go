package main

import (
	"regexp"
	"strings"
)

var patronCurp = regexp.MustCompile(`^[A-Z]{4}[0-9]{6}[HM][A-Z]{5}[0-9A-Z][0-9]$`)

func normalizarCurp(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func curpValida(s string) bool {
	return patronCurp.MatchString(s)
}
