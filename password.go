package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	pbkdfIteraciones = 120000
	pbkdfSalLen      = 16
	pbkdfClaveLen    = 32
)

func hashearPassword(password string) (string, error) {
	sal := make([]byte, pbkdfSalLen)
	if _, err := rand.Read(sal); err != nil {
		return "", err
	}
	dk := pbkdf2SHA256([]byte(password), sal, pbkdfIteraciones, pbkdfClaveLen)
	return fmt.Sprintf("pbkdf2$%d$%s$%s",
		pbkdfIteraciones,
		base64.RawStdEncoding.EncodeToString(sal),
		base64.RawStdEncoding.EncodeToString(dk),
	), nil
}

func verificarPassword(password, codificado string) bool {
	partes := strings.Split(codificado, "$")
	if len(partes) != 4 || partes[0] != "pbkdf2" {
		return false
	}
	iter, err := strconv.Atoi(partes[1])
	if err != nil {
		return false
	}
	sal, err := base64.RawStdEncoding.DecodeString(partes[2])
	if err != nil {
		return false
	}
	esperado, err := base64.RawStdEncoding.DecodeString(partes[3])
	if err != nil {
		return false
	}
	calculado := pbkdf2SHA256([]byte(password), sal, iter, len(esperado))
	return subtle.ConstantTimeCompare(calculado, esperado) == 1
}

func pbkdf2SHA256(password, sal []byte, iteraciones, claveLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hLen := prf.Size()
	numBloques := (claveLen + hLen - 1) / hLen
	dk := make([]byte, 0, numBloques*hLen)
	buf := make([]byte, 4)

	for bloque := 1; bloque <= numBloques; bloque++ {
		prf.Reset()
		prf.Write(sal)
		buf[0] = byte(bloque >> 24)
		buf[1] = byte(bloque >> 16)
		buf[2] = byte(bloque >> 8)
		buf[3] = byte(bloque)
		prf.Write(buf)
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for n := 2; n <= iteraciones; n++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(nil)
			for x := range t {
				t[x] ^= u[x]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:claveLen]
}

func generarPasswordAleatoria() string {
	const alfabeto = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz23456789"
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = alfabeto[int(b[i])%len(alfabeto)]
	}
	return string(b)
}

var errPasswordInvalida = errors.New("password invalida")
