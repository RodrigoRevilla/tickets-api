package main

import (
	"database/sql"
	"log"
)

func migrar(db *sql.DB, cfg Config) error {
	tablas := []string{
		`CREATE TABLE IF NOT EXISTS oficialias (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			nombre VARCHAR(160) NOT NULL,
			activo TINYINT(1) NOT NULL DEFAULT 1,
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			UNIQUE KEY uk_oficialia_nombre (nombre)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		`CREATE TABLE IF NOT EXISTS usuarios (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			usuario VARCHAR(60) NOT NULL,
			nombre VARCHAR(160) NOT NULL,
			rol ENUM('oficialia','admin') NOT NULL DEFAULT 'oficialia',
			password_hash VARCHAR(255) NOT NULL,
			activo TINYINT(1) NOT NULL DEFAULT 1,
			debe_cambiar_password TINYINT(1) NOT NULL DEFAULT 0,
			oficialia_id BIGINT UNSIGNED NULL,
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			UNIQUE KEY uk_usuario (usuario)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		`CREATE TABLE IF NOT EXISTS tipos_tramite (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			clave VARCHAR(60) NOT NULL,
			nombre VARCHAR(160) NOT NULL,
			activo TINYINT(1) NOT NULL DEFAULT 1,
			PRIMARY KEY (id),
			UNIQUE KEY uk_clave (clave)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		`CREATE TABLE IF NOT EXISTS tickets (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			folio VARCHAR(30) NOT NULL,
			tipo_id BIGINT UNSIGNED NOT NULL,
			asunto VARCHAR(200) NOT NULL,
			descripcion TEXT NOT NULL,
			estado ENUM('abierto','en_revision','en_correccion','cerrado') NOT NULL DEFAULT 'abierto',
			creado_por BIGINT UNSIGNED NOT NULL,
			oficialia_id BIGINT UNSIGNED NULL,
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			actualizado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			UNIQUE KEY uk_folio (folio),
			KEY idx_tipo (tipo_id),
			KEY idx_estado (estado),
			KEY idx_creado_por (creado_por),
			CONSTRAINT fk_ticket_tipo FOREIGN KEY (tipo_id) REFERENCES tipos_tramite (id),
			CONSTRAINT fk_ticket_usuario FOREIGN KEY (creado_por) REFERENCES usuarios (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		`CREATE TABLE IF NOT EXISTS archivos (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			ticket_id BIGINT UNSIGNED NOT NULL,
			nombre_original VARCHAR(255) NOT NULL,
			nombre_almacenado VARCHAR(255) NOT NULL,
			ruta VARCHAR(500) NOT NULL,
			tamano BIGINT UNSIGNED NOT NULL,
			sha256 CHAR(64) NOT NULL,
			mime VARCHAR(120) NOT NULL DEFAULT 'application/pdf',
			subido_por BIGINT UNSIGNED NOT NULL,
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_ticket (ticket_id),
			KEY idx_sha256 (sha256),
			CONSTRAINT fk_archivo_ticket FOREIGN KEY (ticket_id) REFERENCES tickets (id) ON DELETE CASCADE,
			CONSTRAINT fk_archivo_usuario FOREIGN KEY (subido_por) REFERENCES usuarios (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		`CREATE TABLE IF NOT EXISTS bitacora (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			ticket_id BIGINT UNSIGNED NOT NULL,
			usuario_id BIGINT UNSIGNED NOT NULL,
			accion VARCHAR(120) NOT NULL,
			detalle VARCHAR(500) NOT NULL DEFAULT '',
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_ticket (ticket_id),
			CONSTRAINT fk_bitacora_ticket FOREIGN KEY (ticket_id) REFERENCES tickets (id) ON DELETE CASCADE,
			CONSTRAINT fk_bitacora_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}

	for _, ddl := range tablas {
		if _, err := db.Exec(ddl); err != nil {
			return err
		}
	}

	incrementales := []string{
		`ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS debe_cambiar_password TINYINT(1) NOT NULL DEFAULT 0`,
		`ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS oficialia_id BIGINT UNSIGNED NULL`,
		`ALTER TABLE usuarios MODIFY COLUMN rol ENUM('operador','oficialia','admin') NOT NULL DEFAULT 'oficialia'`,
		`UPDATE usuarios SET rol = 'oficialia' WHERE rol = 'operador'`,
		`ALTER TABLE usuarios MODIFY COLUMN rol ENUM('oficialia','admin') NOT NULL DEFAULT 'oficialia'`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS oficialia_id BIGINT UNSIGNED NULL`,
		`CREATE INDEX IF NOT EXISTS idx_usuario_oficialia ON usuarios (oficialia_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ticket_oficialia ON tickets (oficialia_id)`,
		`UPDATE tickets t JOIN usuarios u ON u.id = t.creado_por
		 SET t.oficialia_id = u.oficialia_id
		 WHERE t.oficialia_id IS NULL AND u.oficialia_id IS NOT NULL`,
		`ALTER TABLE tickets MODIFY COLUMN estado ENUM('abierto','en_revision','resuelto','en_correccion','cerrado') NOT NULL DEFAULT 'abierto'`,
		`UPDATE tickets SET estado = 'cerrado' WHERE estado = 'resuelto'`,
		`ALTER TABLE tickets MODIFY COLUMN estado ENUM('abierto','en_revision','en_correccion','cerrado') NOT NULL DEFAULT 'abierto'`,
	}
	for _, ddl := range incrementales {
		if _, err := db.Exec(ddl); err != nil {
			return err
		}
	}

	if err := sembrarTipos(db); err != nil {
		return err
	}
	if err := sembrarAdmin(db, cfg); err != nil {
		return err
	}
	return nil
}

func sembrarTipos(db *sql.DB) error {
	tipos := []struct {
		Clave  string
		Nombre string
	}{
		{"baja_duplicidad", "Bajas por duplicidad"},
		{"cambio_oficialia", "Cambio de oficialía"},
		{"cambio_municipio", "Cambio de municipio"},
		{"exportacion_sid", "Exportación a SID"},
	}
	for _, t := range tipos {
		_, err := db.Exec(
			`INSERT INTO tipos_tramite (clave, nombre) VALUES (?, ?)
			 ON DUPLICATE KEY UPDATE nombre = VALUES(nombre)`,
			t.Clave, t.Nombre,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func sembrarAdmin(db *sql.DB, cfg Config) error {
	var existe int
	err := db.QueryRow(`SELECT COUNT(*) FROM usuarios WHERE usuario = ?`, cfg.AdminUsuario).Scan(&existe)
	if err != nil {
		return err
	}
	if existe > 0 {
		return nil
	}
	hash, err := hashearPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	_, err = db.Exec(
		`INSERT INTO usuarios (usuario, nombre, rol, password_hash, activo, debe_cambiar_password)
		 VALUES (?, 'Administrador', 'admin', ?, 1, 0)`,
		cfg.AdminUsuario, hash,
	)
	if err != nil {
		return err
	}
	log.Printf("usuario administrador inicial creado: %s (cambia la contraseña por defecto)", cfg.AdminUsuario)
	return nil
}