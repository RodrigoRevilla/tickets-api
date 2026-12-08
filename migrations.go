package main

import (
	"database/sql"
	"log"
)

func migrar(db *sql.DB, cfg Config) error {
	tablas := []string{
		`CREATE TABLE IF NOT EXISTS oficialias (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			nombre VARCHAR(200) NOT NULL,
			numero VARCHAR(20) NULL,
			telefono VARCHAR(120) NULL,
			correo VARCHAR(300) NULL,
			nombre_oficial VARCHAR(200) NULL,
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
			descripcion TEXT NULL,
			cadena1 VARCHAR(40) NULL,
			cadena2 VARCHAR(40) NULL,
			area ENUM('normal','curp') NOT NULL DEFAULT 'normal',
			curp VARCHAR(18) NULL,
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

		`CREATE TABLE IF NOT EXISTS eliminaciones (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			ticket_id BIGINT UNSIGNED NOT NULL,
			folio VARCHAR(30) NOT NULL,
			tipo_nombre VARCHAR(160) NOT NULL,
			area VARCHAR(20) NOT NULL,
			eliminado_por BIGINT UNSIGNED NOT NULL,
			eliminado_por_nombre VARCHAR(160) NOT NULL,
			motivo VARCHAR(500) NOT NULL,
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_folio (folio)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,

		`CREATE TABLE IF NOT EXISTS comentarios (
			id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
			ticket_id BIGINT UNSIGNED NOT NULL,
			usuario_id BIGINT UNSIGNED NOT NULL,
			cuerpo VARCHAR(2000) NOT NULL,
			creado_en DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_ticket (ticket_id),
			CONSTRAINT fk_comentario_ticket FOREIGN KEY (ticket_id) REFERENCES tickets (id) ON DELETE CASCADE,
			CONSTRAINT fk_comentario_usuario FOREIGN KEY (usuario_id) REFERENCES usuarios (id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`,
	}

	for _, ddl := range tablas {
		if _, err := db.Exec(ddl); err != nil {
			return err
		}
	}

	incrementales := []string{
		`ALTER TABLE oficialias MODIFY COLUMN nombre VARCHAR(200) NOT NULL`,
		`ALTER TABLE oficialias ADD COLUMN IF NOT EXISTS numero VARCHAR(20) NULL`,
		`ALTER TABLE oficialias ADD COLUMN IF NOT EXISTS telefono VARCHAR(120) NULL`,
		`ALTER TABLE oficialias ADD COLUMN IF NOT EXISTS correo VARCHAR(300) NULL`,
		`ALTER TABLE oficialias ADD COLUMN IF NOT EXISTS nombre_oficial VARCHAR(200) NULL`,
		`ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS debe_cambiar_password TINYINT(1) NOT NULL DEFAULT 0`,
		`ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS oficialia_id BIGINT UNSIGNED NULL`,
		`ALTER TABLE usuarios MODIFY COLUMN rol ENUM('operador','oficialia','admin','curp') NOT NULL DEFAULT 'oficialia'`,
		`UPDATE usuarios SET rol = 'oficialia' WHERE rol = 'operador'`,
		`ALTER TABLE usuarios MODIFY COLUMN rol ENUM('oficialia','admin','curp') NOT NULL DEFAULT 'oficialia'`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS oficialia_id BIGINT UNSIGNED NULL`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS asignado_a BIGINT UNSIGNED NULL`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS cadena1 VARCHAR(40) NULL`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS cadena2 VARCHAR(40) NULL`,
		`ALTER TABLE tickets MODIFY COLUMN descripcion TEXT NULL`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS area ENUM('normal','curp') NOT NULL DEFAULT 'normal'`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS curp VARCHAR(18) NULL`,
		`CREATE INDEX IF NOT EXISTS idx_ticket_area ON tickets (area)`,
		`ALTER TABLE usuarios MODIFY COLUMN rol ENUM('oficialia','admin','curp') NOT NULL DEFAULT 'oficialia'`,
		`CREATE INDEX IF NOT EXISTS idx_ticket_asignado ON tickets (asignado_a)`,
		`CREATE INDEX IF NOT EXISTS idx_usuario_oficialia ON usuarios (oficialia_id)`,
		`CREATE INDEX IF NOT EXISTS idx_ticket_oficialia ON tickets (oficialia_id)`,
		`UPDATE tickets t JOIN usuarios u ON u.id = t.creado_por
		 SET t.oficialia_id = u.oficialia_id
		 WHERE t.oficialia_id IS NULL AND u.oficialia_id IS NOT NULL`,
		`ALTER TABLE tickets MODIFY COLUMN estado ENUM('abierto','en_revision','resuelto','en_correccion','cerrado') NOT NULL DEFAULT 'abierto'`,
		`UPDATE tickets SET estado = 'cerrado' WHERE estado = 'resuelto'`,
		`ALTER TABLE tickets MODIFY COLUMN estado ENUM('abierto','en_revision','en_correccion','cerrado') NOT NULL DEFAULT 'abierto'`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS motivo_correccion TEXT NULL`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS recepcion ENUM('pendiente','recibido') NOT NULL DEFAULT 'pendiente'`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS recibido_en DATETIME NULL`,
		`ALTER TABLE tickets ADD COLUMN IF NOT EXISTS recibido_por BIGINT UNSIGNED NULL`,
		`CREATE INDEX IF NOT EXISTS idx_ticket_recepcion ON tickets (recepcion)`,
	}
	for _, ddl := range incrementales {
		if _, err := db.Exec(ddl); err != nil {
			return err
		}
	}

	if err := sembrarTipos(db); err != nil {
		return err
	}
	if err := sembrarOficialias(db); err != nil {
		return err
	}
	if err := sembrarAdmin(db, cfg); err != nil {
		return err
	}
	return nil
}

func sembrarTipos(db *sql.DB) error {
	activas := make(map[string]bool)
	for _, t := range catalogoTipos {
		activas[t.Clave] = true
		if _, err := db.Exec(
			`INSERT INTO tipos_tramite (clave, nombre, activo) VALUES (?, ?, 1)
			 ON DUPLICATE KEY UPDATE nombre = VALUES(nombre), activo = 1`,
			t.Clave, t.Nombre,
		); err != nil {
			return err
		}
	}
	filas, err := db.Query(`SELECT clave FROM tipos_tramite WHERE activo = 1`)
	if err != nil {
		return err
	}
	obsoletas := []string{}
	for filas.Next() {
		var c string
		if err := filas.Scan(&c); err != nil {
			filas.Close()
			return err
		}
		if !activas[c] {
			obsoletas = append(obsoletas, c)
		}
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return err
	}
	for _, c := range obsoletas {
		if _, err := db.Exec(`UPDATE tipos_tramite SET activo = 0 WHERE clave = ?`, c); err != nil {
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
