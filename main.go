package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	cfg := cargarConfig()

	if err := os.MkdirAll(cfg.AlmacenDir, 0o750); err != nil {
		log.Fatalf("no se pudo crear el directorio de almacenamiento: %v", err)
	}

	baseDatos, err := abrirDB(cfg.DSN)
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer baseDatos.Close()

	if err := migrar(baseDatos, cfg); err != nil {
		log.Fatalf("error al migrar la base de datos: %v", err)
	}

	servidor := &Servidor{cfg: cfg, db: &sqlDB{db: baseDatos}}

	srv := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      servidor.rutas(),
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("servidor escuchando en http://localhost:%s", cfg.Puerto)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("servidor detenido: %v", err)
	}
}
