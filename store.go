package main

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"
	"time"
)

type sqlDB struct {
	db *sql.DB
}

const selectUsuario = `
SELECT u.id, u.usuario, u.nombre, u.rol, u.activo, u.debe_cambiar_password,
       u.oficialia_id, COALESCE(o.nombre, ''), u.creado_en
FROM usuarios u
LEFT JOIN oficialias o ON o.id = u.oficialia_id`

func escanearUsuario(sc interface{ Scan(...interface{}) error }, extra ...interface{}) (Usuario, error) {
	var u Usuario
	var ofID sql.NullInt64
	destino := []interface{}{&u.ID, &u.Usuario, &u.Nombre, &u.Rol, &u.Activo, &u.DebeCambiarPassword, &ofID, &u.OficialiaNombre, &u.CreadoEn}
	destino = append(destino, extra...)
	if err := sc.Scan(destino...); err != nil {
		return u, err
	}
	if ofID.Valid {
		v := ofID.Int64
		u.OficialiaID = &v
	}
	return u, nil
}

func (s *sqlDB) usuarioPorNombre(usuario string) (Usuario, string, error) {
	var hash string
	row := s.db.QueryRow(selectUsuario+" WHERE u.usuario = ?", usuario)
	u, err := escanearUsuario(row)
	if err != nil {
		return u, "", err
	}
	if err := s.db.QueryRow(`SELECT password_hash FROM usuarios WHERE id = ?`, u.ID).Scan(&hash); err != nil {
		return u, "", err
	}
	return u, hash, nil
}

func (s *sqlDB) usuarioPorID(id int64) (Usuario, error) {
	row := s.db.QueryRow(selectUsuario+" WHERE u.id = ?", id)
	return escanearUsuario(row)
}

func (s *sqlDB) passwordHashPorID(id int64) (string, error) {
	var hash string
	err := s.db.QueryRow(`SELECT password_hash FROM usuarios WHERE id = ?`, id).Scan(&hash)
	return hash, err
}

func (s *sqlDB) actualizarPassword(id int64, hash string) error {
	_, err := s.db.Exec(
		`UPDATE usuarios SET password_hash = ?, debe_cambiar_password = 0 WHERE id = ?`,
		hash, id,
	)
	return err
}

func (s *sqlDB) listarUsuarios() ([]Usuario, error) {
	filas, err := s.db.Query(selectUsuario + " ORDER BY u.nombre")
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	usuarios := []Usuario{}
	for filas.Next() {
		u, err := escanearUsuario(filas)
		if err != nil {
			return nil, err
		}
		usuarios = append(usuarios, u)
	}
	return usuarios, filas.Err()
}

func (s *sqlDB) crearUsuario(usuario, nombre, rol, hash string, oficialiaID *int64) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO usuarios (usuario, nombre, rol, password_hash, debe_cambiar_password, activo, oficialia_id)
		 VALUES (?, ?, ?, ?, 1, 1, ?)`,
		usuario, nombre, rol, hash, oficialiaID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *sqlDB) resetearPasswordUsuario(id int64, hash string) error {
	_, err := s.db.Exec(
		`UPDATE usuarios SET password_hash = ?, debe_cambiar_password = 1 WHERE id = ?`,
		hash, id,
	)
	return err
}

func (s *sqlDB) cambiarActivoUsuario(id int64, activo bool) error {
	_, err := s.db.Exec(`UPDATE usuarios SET activo = ? WHERE id = ?`, activo, id)
	return err
}

func (s *sqlDB) listarOficialias() ([]Oficialia, error) {
	filas, err := s.db.Query(`SELECT id, nombre, COALESCE(numero,''), COALESCE(telefono,''), COALESCE(correo,''), COALESCE(nombre_oficial,''), activo, creado_en FROM oficialias ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	oficialias := []Oficialia{}
	for filas.Next() {
		var o Oficialia
		if err := filas.Scan(&o.ID, &o.Nombre, &o.Numero, &o.Telefono, &o.Correo, &o.NombreOficial, &o.Activo, &o.CreadoEn); err != nil {
			return nil, err
		}
		oficialias = append(oficialias, o)
	}
	return oficialias, filas.Err()
}

func (s *sqlDB) crearOficialia(nombre string) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO oficialias (nombre) VALUES (?)`, nombre)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *sqlDB) oficialiaPorID(id int64) (Oficialia, error) {
	var o Oficialia
	err := s.db.QueryRow(`SELECT id, nombre, COALESCE(numero,''), COALESCE(telefono,''), COALESCE(correo,''), COALESCE(nombre_oficial,''), activo, creado_en FROM oficialias WHERE id = ?`, id).
		Scan(&o.ID, &o.Nombre, &o.Numero, &o.Telefono, &o.Correo, &o.NombreOficial, &o.Activo, &o.CreadoEn)
	return o, err
}

func (s *sqlDB) listarTipos() ([]TipoTramite, error) {
	filas, err := s.db.Query(`SELECT id, clave, nombre, activo FROM tipos_tramite ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	tipos := []TipoTramite{}
	for filas.Next() {
		var t TipoTramite
		if err := filas.Scan(&t.ID, &t.Clave, &t.Nombre, &t.Activo); err != nil {
			return nil, err
		}
		t.CadenasRequeridas = cadenasDeClave(t.Clave)
		if m, ok := metaDeClave(t.Clave); ok {
			t.Categoria = m.Categoria
			t.Area = m.Area
			t.AsuntoSugerido = m.Asunto
			t.Requisitos = m.Requisitos
		} else {
			t.Area = "normal"
			t.Requisitos = []string{}
		}
		tipos = append(tipos, t)
	}
	if err := filas.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(tipos, func(i, j int) bool {
		oi, iok := ordenPorClave[tipos[i].Clave]
		oj, jok := ordenPorClave[tipos[j].Clave]
		if iok && jok {
			return oi < oj
		}
		if iok != jok {
			return iok
		}
		return tipos[i].Nombre < tipos[j].Nombre
	})
	return tipos, nil
}

const selectTicket = `
SELECT t.id, t.folio, t.tipo_id, tt.nombre, tt.clave, t.asunto,
       COALESCE(t.cadena1, ''), COALESCE(t.cadena2, ''), t.estado,
       t.creado_por, u.nombre, t.oficialia_id, COALESCE(o.nombre, ''),
       t.asignado_a, COALESCE(asig.nombre, ''),
       t.area, COALESCE(t.curp, ''),
       t.creado_en, t.actualizado_en,
       t.recepcion, t.recibido_en, COALESCE(rec.nombre, ''),
       COALESCE(t.motivo_correccion, ''),
       (SELECT COUNT(*) FROM archivos a WHERE a.ticket_id = t.id) AS total_archivos
FROM tickets t
JOIN tipos_tramite tt ON tt.id = t.tipo_id
JOIN usuarios u ON u.id = t.creado_por
LEFT JOIN oficialias o ON o.id = t.oficialia_id
LEFT JOIN usuarios asig ON asig.id = t.asignado_a
LEFT JOIN usuarios rec ON rec.id = t.recibido_por`

func escanearTicket(sc interface{ Scan(...interface{}) error }) (Ticket, error) {
	var t Ticket
	var clave string
	var ofID, asigID sql.NullInt64
	var recibidoEn sql.NullTime
	err := sc.Scan(&t.ID, &t.Folio, &t.TipoID, &t.TipoNombre, &clave, &t.Asunto,
		&t.Cadena1, &t.Cadena2, &t.Estado, &t.CreadoPorID, &t.CreadoPorNombre,
		&ofID, &t.OficialiaNombre, &asigID, &t.AsignadoNombre,
		&t.Area, &t.Curp,
		&t.CreadoEn, &t.ActualizadoEn,
		&t.Recepcion, &recibidoEn, &t.RecibidoPorNombre,
		&t.MotivoCorreccion,
		&t.TotalArchivos)
	if err != nil {
		return t, err
	}
	if ofID.Valid {
		v := ofID.Int64
		t.OficialiaID = &v
	}
	if asigID.Valid {
		v := asigID.Int64
		t.AsignadoA = &v
	}
	if recibidoEn.Valid {
		v := recibidoEn.Time
		t.RecibidoEn = &v
	}
	t.CadenasRequeridas = cadenasDeClave(clave)
	return t, nil
}

func (s *sqlDB) listarTickets(area, q string, tipoID int64, estado string, oficialiaID, creadoPorID int64, pagina, porPagina int) ([]Ticket, int, error) {
	condiciones := []string{"t.area = ?"}
	args := []interface{}{area}
	if q != "" {
		condiciones = append(condiciones, "(t.folio LIKE ? OR t.asunto LIKE ? OR t.curp LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	if tipoID > 0 {
		condiciones = append(condiciones, "t.tipo_id = ?")
		args = append(args, tipoID)
	}
	if estado != "" {
		condiciones = append(condiciones, "t.estado = ?")
		args = append(args, estado)
	}
	if oficialiaID > 0 {
		condiciones = append(condiciones, "t.oficialia_id = ?")
		args = append(args, oficialiaID)
	}
	if creadoPorID > 0 {
		condiciones = append(condiciones, "t.creado_por = ?")
		args = append(args, creadoPorID)
	}
	where := " WHERE " + strings.Join(condiciones, " AND ")

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM tickets t`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if porPagina <= 0 {
		porPagina = 20
	}
	if pagina <= 0 {
		pagina = 1
	}
	offset := (pagina - 1) * porPagina

	consulta := selectTicket + where + " ORDER BY t.actualizado_en DESC LIMIT ? OFFSET ?"
	argsConsulta := append(append([]interface{}{}, args...), porPagina, offset)

	filas, err := s.db.Query(consulta, argsConsulta...)
	if err != nil {
		return nil, 0, err
	}
	defer filas.Close()

	tickets := []Ticket{}
	for filas.Next() {
		t, err := escanearTicket(filas)
		if err != nil {
			return nil, 0, err
		}
		tickets = append(tickets, t)
	}
	return tickets, total, filas.Err()
}

func (s *sqlDB) ticketPorID(id int64) (Ticket, error) {
	fila := s.db.QueryRow(selectTicket+" WHERE t.id = ?", id)
	return escanearTicket(fila)
}

func (s *sqlDB) archivosDeTicket(ticketID int64) ([]Archivo, error) {
	filas, err := s.db.Query(
		`SELECT a.id, a.ticket_id, a.nombre_original, a.tamano, a.sha256, u.nombre, a.creado_en
		 FROM archivos a JOIN usuarios u ON u.id = a.subido_por
		 WHERE a.ticket_id = ? ORDER BY a.creado_en`, ticketID,
	)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	archivos := []Archivo{}
	for filas.Next() {
		var a Archivo
		if err := filas.Scan(&a.ID, &a.TicketID, &a.NombreOriginal, &a.Tamano, &a.SHA256, &a.SubidoPorNombre, &a.CreadoEn); err != nil {
			return nil, err
		}
		archivos = append(archivos, a)
	}
	return archivos, filas.Err()
}

func (s *sqlDB) bitacoraDeTicket(ticketID int64) ([]BitacoraEntrada, error) {
	filas, err := s.db.Query(
		`SELECT b.id, b.ticket_id, u.nombre, b.accion, b.detalle, b.creado_en
		 FROM bitacora b JOIN usuarios u ON u.id = b.usuario_id
		 WHERE b.ticket_id = ? ORDER BY b.creado_en DESC`, ticketID,
	)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	entradas := []BitacoraEntrada{}
	for filas.Next() {
		var b BitacoraEntrada
		if err := filas.Scan(&b.ID, &b.TicketID, &b.UsuarioNombre, &b.Accion, &b.Detalle, &b.CreadoEn); err != nil {
			return nil, err
		}
		entradas = append(entradas, b)
	}
	return entradas, filas.Err()
}

func (s *sqlDB) rutaArchivo(ticketID, archivoID int64) (string, string, string, error) {
	var ruta, nombre, mime string
	err := s.db.QueryRow(
		`SELECT ruta, nombre_original, mime FROM archivos WHERE id = ? AND ticket_id = ?`,
		archivoID, ticketID,
	).Scan(&ruta, &nombre, &mime)
	return ruta, nombre, mime, err
}

func (s *sqlDB) crearTicket(tipoID int64, asunto string, cadena1, cadena2 *string, creadoPor int64, oficialiaID *int64) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	res, err := tx.Exec(
		`INSERT INTO tickets (folio, tipo_id, asunto, cadena1, cadena2, creado_por, oficialia_id)
		 VALUES ('', ?, ?, ?, ?, ?, ?)`,
		tipoID, asunto, cadena1, cadena2, creadoPor, oficialiaID,
	)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	folio := fmt.Sprintf("RC-%d-%06d", time.Now().Year(), id)
	if _, err := tx.Exec(`UPDATE tickets SET folio = ? WHERE id = ?`, folio, id); err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *sqlDB) insertarArchivo(ticketID int64, original, almacenado, ruta string, tamano int64, sha256, mime string, subidoPor int64) error {
	_, err := s.db.Exec(
		`INSERT INTO archivos (ticket_id, nombre_original, nombre_almacenado, ruta, tamano, sha256, mime, subido_por)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ticketID, original, almacenado, ruta, tamano, sha256, mime, subidoPor,
	)
	return err
}

func (s *sqlDB) tocarTicket(ticketID int64) error {
	_, err := s.db.Exec(`UPDATE tickets SET actualizado_en = NOW() WHERE id = ?`, ticketID)
	return err
}

func (s *sqlDB) cambiarEstado(ticketID int64, estado, motivo string) error {
	_, err := s.db.Exec(`UPDATE tickets SET estado = ?, motivo_correccion = ? WHERE id = ?`, estado, motivo, ticketID)
	return err
}

func (s *sqlDB) registrarBitacora(ticketID, usuarioID int64, accion, detalle string) error {
	_, err := s.db.Exec(
		`INSERT INTO bitacora (ticket_id, usuario_id, accion, detalle) VALUES (?, ?, ?, ?)`,
		ticketID, usuarioID, accion, detalle,
	)
	return err
}

func (s *sqlDB) actualizarTicketTexto(id int64, asunto string, cadena1, cadena2 *string) error {
	_, err := s.db.Exec(`UPDATE tickets SET asunto = ?, cadena1 = ?, cadena2 = ? WHERE id = ?`, asunto, cadena1, cadena2, id)
	return err
}

func (s *sqlDB) claveTipo(tipoID int64) (string, error) {
	var clave string
	err := s.db.QueryRow(`SELECT clave FROM tipos_tramite WHERE id = ?`, tipoID).Scan(&clave)
	return clave, err
}

func (s *sqlDB) tipoInfo(tipoID int64) (string, string, error) {
	var clave, nombre string
	err := s.db.QueryRow(`SELECT clave, nombre FROM tipos_tramite WHERE id = ?`, tipoID).Scan(&clave, &nombre)
	return clave, nombre, err
}

func (s *sqlDB) eliminarArchivoRow(ticketID, archivoID int64) error {
	_, err := s.db.Exec(`DELETE FROM archivos WHERE id = ? AND ticket_id = ?`, archivoID, ticketID)
	return err
}

func (s *sqlDB) asignarTicket(ticketID int64, asignadoA *int64) error {
	_, err := s.db.Exec(`UPDATE tickets SET asignado_a = ? WHERE id = ?`, asignadoA, ticketID)
	return err
}

func (s *sqlDB) listarComentarios(ticketID int64) ([]Comentario, error) {
	filas, err := s.db.Query(
		`SELECT c.id, c.ticket_id, c.usuario_id, u.nombre, u.rol, c.cuerpo, c.creado_en
		 FROM comentarios c JOIN usuarios u ON u.id = c.usuario_id
		 WHERE c.ticket_id = ? ORDER BY c.creado_en`, ticketID,
	)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	comentarios := []Comentario{}
	for filas.Next() {
		var c Comentario
		if err := filas.Scan(&c.ID, &c.TicketID, &c.UsuarioID, &c.UsuarioNombre, &c.UsuarioRol, &c.Cuerpo, &c.CreadoEn); err != nil {
			return nil, err
		}
		comentarios = append(comentarios, c)
	}
	return comentarios, filas.Err()
}

func (s *sqlDB) crearComentario(ticketID, usuarioID int64, cuerpo string) error {
	_, err := s.db.Exec(
		`INSERT INTO comentarios (ticket_id, usuario_id, cuerpo) VALUES (?, ?, ?)`,
		ticketID, usuarioID, cuerpo,
	)
	return err
}

func (s *sqlDB) tipoCurpID() (int64, error) {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM tipos_tramite WHERE clave = 'curp'`).Scan(&id)
	return id, err
}

func (s *sqlDB) crearCurp(tipoID int64, asunto, curp string, creadoPor int64, oficialiaID *int64) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	res, err := tx.Exec(
		`INSERT INTO tickets (folio, tipo_id, asunto, area, curp, creado_por, oficialia_id)
		 VALUES ('', ?, ?, 'curp', ?, ?, ?)`,
		tipoID, asunto, curp, creadoPor, oficialiaID,
	)
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return 0, err
	}
	folio := fmt.Sprintf("CURP-%d-%06d", time.Now().Year(), id)
	if _, err := tx.Exec(`UPDATE tickets SET folio = ? WHERE id = ?`, folio, id); err != nil {
		tx.Rollback()
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func (s *sqlDB) registrarEliminacion(ticketID int64, folio, tipoNombre, area string, eliminadoPor int64, eliminadoPorNombre, motivo string) error {
	_, err := s.db.Exec(
		`INSERT INTO eliminaciones (ticket_id, folio, tipo_nombre, area, eliminado_por, eliminado_por_nombre, motivo)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ticketID, folio, tipoNombre, area, eliminadoPor, eliminadoPorNombre, motivo,
	)
	return err
}

func (s *sqlDB) listarEliminaciones(q string, pagina, porPagina int) ([]Eliminacion, int, error) {
	where := ""
	args := []interface{}{}
	if q != "" {
		where = " WHERE (folio LIKE ? OR tipo_nombre LIKE ? OR eliminado_por_nombre LIKE ? OR motivo LIKE ?)"
		like := "%" + q + "%"
		args = append(args, like, like, like, like)
	}

	var total int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM eliminaciones`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	if porPagina <= 0 {
		porPagina = 20
	}
	if pagina <= 0 {
		pagina = 1
	}
	offset := (pagina - 1) * porPagina

	consulta := `SELECT id, ticket_id, folio, tipo_nombre, area, eliminado_por_nombre, motivo, creado_en
	             FROM eliminaciones` + where + ` ORDER BY creado_en DESC LIMIT ? OFFSET ?`
	args = append(args, porPagina, offset)

	filas, err := s.db.Query(consulta, args...)
	if err != nil {
		return nil, 0, err
	}
	defer filas.Close()

	items := []Eliminacion{}
	for filas.Next() {
		var e Eliminacion
		if err := filas.Scan(&e.ID, &e.TicketID, &e.Folio, &e.TipoNombre, &e.Area, &e.EliminadoPorNombre, &e.Motivo, &e.CreadoEn); err != nil {
			return nil, 0, err
		}
		items = append(items, e)
	}
	return items, total, filas.Err()
}

func (s *sqlDB) eliminarTicket(id int64) error {
	_, err := s.db.Exec(`DELETE FROM tickets WHERE id = ?`, id)
	return err
}

func (s *sqlDB) listarEntrega(recepcion, q string, oficialiaID int64) ([]Ticket, error) {
	condiciones := []string{"t.area = 'normal'", "t.estado = 'cerrado'", "t.recepcion = ?"}
	args := []interface{}{recepcion}
	if q != "" {
		condiciones = append(condiciones, "(t.folio LIKE ? OR t.asunto LIKE ? OR o.nombre LIKE ?)")
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	if oficialiaID > 0 {
		condiciones = append(condiciones, "t.oficialia_id = ?")
		args = append(args, oficialiaID)
	}
	where := " WHERE " + strings.Join(condiciones, " AND ")
	orden := " ORDER BY (o.nombre IS NULL), o.nombre, t.folio"
	if recepcion == "recibido" {
		orden = " ORDER BY t.recibido_en DESC"
	}
	filas, err := s.db.Query(selectTicket+where+orden, args...)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	tickets := []Ticket{}
	for filas.Next() {
		t, err := escanearTicket(filas)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, filas.Err()
}

func (s *sqlDB) marcarRecibido(ticketID, userID int64) (bool, error) {
	res, err := s.db.Exec(
		`UPDATE tickets SET recepcion = 'recibido', recibido_en = NOW(), recibido_por = ?
		 WHERE id = ? AND area = 'normal' AND estado = 'cerrado' AND recepcion = 'pendiente'`,
		userID, ticketID,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *sqlDB) desmarcarRecibido(ticketID int64) (bool, error) {
	res, err := s.db.Exec(
		`UPDATE tickets SET recepcion = 'pendiente', recibido_en = NULL, recibido_por = NULL
		 WHERE id = ? AND area = 'normal' AND recepcion = 'recibido'`,
		ticketID,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
