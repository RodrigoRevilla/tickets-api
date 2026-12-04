package main

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Puerto        string
	DSN           string
	AlmacenDir    string
	JWTSecreto    []byte
	JWTHoras      int
	AdminUsuario  string
	AdminPassword string
	CORSOrigen    string
	MaxArchivoMB  int64
}

func cargarConfig() Config {
	dsn := env("DB_DSN", "")
	if dsn == "" {
		usuario := env("DB_USER", "root")
		pass := env("DB_PASS", "")
		host := env("DB_HOST", "127.0.0.1")
		puerto := env("DB_PORT", "3306")
		nombre := env("DB_NAME", "tickets_rc")
		dsn = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&collation=utf8mb4_unicode_ci&loc=Local",
			usuario, pass, host, puerto, nombre)
	}

	return Config{
		Puerto:        env("PUERTO", "8080"),
		DSN:           dsn,
		AlmacenDir:    env("ALMACEN_DIR", "almacen"),
		JWTSecreto:    []byte(env("JWT_SECRETO", "cambia-este-secreto-en-produccion")),
		JWTHoras:      envInt("JWT_HORAS", 8),
		AdminUsuario:  env("ADMIN_USUARIO", "admin"),
		AdminPassword: env("ADMIN_PASSWORD", "admin1234"),
		CORSOrigen:    env("CORS_ORIGEN", "*"),
		MaxArchivoMB:  int64(envInt("MAX_ARCHIVO_MB", 25)),
	}
}

func env(clave, porDefecto string) string {
	if v, ok := os.LookupEnv(clave); ok && v != "" {
		return v
	}
	return porDefecto
}

func envInt(clave string, porDefecto int) int {
	if v, ok := os.LookupEnv(clave); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return porDefecto
}
