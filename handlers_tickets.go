package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

const maxArchivoMB = 15

var errNoPDF = errors.New("el archivo no es un PDF valido")

func validarCadenas(requeridas int, c1, c2 string) (*string, *string, string) {
	c1 = strings.TrimSpace(c1)
	c2 = strings.TrimSpace(c2)
	switch requeridas {
	case 0:
		return nil, nil, ""
	case 1:
		if c1 == "" {
			return nil, nil, "La cadena es obligatoria para este tipo de trámite."
		}
		if !cadenaValida(c1) {
			return nil, nil, fmt.Sprintf("La cadena debe tener exactamente %d dígitos.", longitudCadena)
		}
		return &c1, nil, ""
	case 2:
		if c1 == "" || c2 == "" {
			return nil, nil, "Este trámite requiere las dos cadenas."
		}
		if !cadenaValida(c1) || !cadenaValida(c2) {
			return nil, nil, fmt.Sprintf("Cada cadena debe tener exactamente %d dígitos.", longitudCadena)
		}
		return &c1, &c2, ""
	default:
		return nil, nil, "Configuración de cadenas inválida."
	}
}

func (s *Servidor) listarTicketsHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	if actual.Rol == "curp" {
		responderError(w, http.StatusForbidden, "acceso_denegado", "Tu perfil no tiene acceso a los oficios.")
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tipoID, _ := strconv.ParseInt(r.URL.Query().Get("tipoId"), 10, 64)
	estado := r.URL.Query().Get("estado")
	pagina, _ := strconv.Atoi(r.URL.Query().Get("pagina"))
	porPagina, _ := strconv.Atoi(r.URL.Query().Get("porPagina"))
	if pagina <= 0 {
		pagina = 1
	}
	if porPagina <= 0 || porPagina > 100 {
		porPagina = 20
	}

	var oficialiaID, creadoPorID int64
	if actual.Rol == "admin" {
		oficialiaID, _ = strconv.ParseInt(r.URL.Query().Get("oficialiaId"), 10, 64)
	} else if actual.OficialiaID != nil {
		oficialiaID = *actual.OficialiaID
	} else {
		creadoPorID = actual.ID
	}

	tickets, total, err := s.db.listarTickets("normal", q, tipoID, estado, oficialiaID, creadoPorID, pagina, porPagina)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar la lista de tickets.")
		return
	}
	responderOK(w, http.StatusOK, Paginado{Items: tickets, Total: total, Pagina: pagina, PorPagina: porPagina})
}

func (s *Servidor) detalleTicketHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	if !puedeVerTicket(usuarioDeContexto(r), ticket) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	archivos, err := s.db.archivosDeTicket(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los documentos.")
		return
	}
	bitacora, err := s.db.bitacoraDeTicket(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar la bitácora.")
		return
	}
	comentarios, err := s.db.listarComentarios(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los comentarios.")
		return
	}
	responderOK(w, http.StatusOK, TicketDetalle{Ticket: ticket, Archivos: archivos, Bitacora: bitacora, Comentarios: comentarios})
}

func (s *Servidor) crearTicketHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	if actual.Rol == "curp" {
		responderError(w, http.StatusForbidden, "no_permitido", "Tu perfil solo puede registrar trámites de CURP.")
		return
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		responderError(w, http.StatusBadRequest, "formulario_invalido", "No se pudo leer el formulario.")
		return
	}
	tipoID, _ := strconv.ParseInt(r.FormValue("tipoId"), 10, 64)
	if tipoID <= 0 {
		responderError(w, http.StatusBadRequest, "datos_faltantes", "El tipo de trámite es obligatorio.")
		return
	}
	clave, asunto, err := s.db.tipoInfo(tipoID)
	if err != nil {
		responderError(w, http.StatusBadRequest, "tipo_invalido", "El tipo de trámite no existe.")
		return
	}
	if areaDeClave(clave) != "normal" {
		responderError(w, http.StatusBadRequest, "tipo_invalido", "Ese trámite no corresponde a esta sección.")
		return
	}
	cadena1, cadena2, msgCad := validarCadenas(cadenasDeClave(clave), r.FormValue("cadena1"), r.FormValue("cadena2"))
	if msgCad != "" {
		responderError(w, http.StatusBadRequest, "cadena_invalida", msgCad)
		return
	}

	var cabeceras []*multipart.FileHeader
	if r.MultipartForm != nil {
		cabeceras = r.MultipartForm.File["archivos"]
	}
	if len(cabeceras) == 0 {
		responderError(w, http.StatusBadRequest, "sin_documentos", "Debes adjuntar un documento PDF.")
		return
	}
	if err := s.validarCabeceras(cabeceras); err != nil {
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}

	ticketID, err := s.db.crearTicket(tipoID, asunto, cadena1, cadena2, actual.ID, actual.OficialiaID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo registrar el ticket.")
		return
	}

	if err := s.guardarArchivos(ticketID, actual.ID, cabeceras); err != nil {
		_ = os.RemoveAll(s.dirTicket(ticketID))
		_ = s.db.eliminarTicket(ticketID)
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}

	_ = s.db.registrarBitacora(ticketID, actual.ID, "Ticket creado", fmt.Sprintf("%d documento(s) adjunto(s)", len(cabeceras)))

	ticket, err := s.db.ticketPorID(ticketID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "Ticket creado pero no se pudo recuperar.")
		return
	}
	responderOK(w, http.StatusCreated, ticket)
}

func (s *Servidor) agregarArchivosHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	tk, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows || (err == nil && !puedeVerTicket(usuarioDeContexto(r), tk)) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if tk.Estado == "cerrado" {
		responderError(w, http.StatusConflict, "oficio_cerrado", "El oficio está cerrado y no puede modificarse.")
		return
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		responderError(w, http.StatusBadRequest, "formulario_invalido", "No se pudo leer el formulario.")
		return
	}
	var cabeceras []*multipart.FileHeader
	if r.MultipartForm != nil {
		cabeceras = r.MultipartForm.File["archivos"]
	}
	if len(cabeceras) == 0 {
		responderError(w, http.StatusBadRequest, "sin_documentos", "No se recibió ningún documento.")
		return
	}
	if err := s.validarCabeceras(cabeceras); err != nil {
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}
	if err := s.guardarArchivos(id, actual.ID, cabeceras); err != nil {
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}
	_ = s.db.tocarTicket(id)
	_ = s.db.registrarBitacora(id, actual.ID, "Documentos agregados", fmt.Sprintf("%d documento(s)", len(cabeceras)))

	ticket, err := s.db.ticketPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo recuperar el ticket.")
		return
	}
	responderOK(w, http.StatusOK, ticket)
}

func (s *Servidor) cambiarEstadoHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	var cuerpo struct {
		Estado string `json:"estado"`
		Nota   string `json:"nota"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	if !estadosValidos[cuerpo.Estado] {
		responderError(w, http.StatusBadRequest, "estado_invalido", "Estado no permitido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	if !puedeVerTicket(actual, ticket) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if ticket.Estado == "cerrado" {
		responderError(w, http.StatusConflict, "oficio_cerrado", "El oficio está cerrado y no puede modificarse.")
		return
	}
	if ticket.AsignadoA == nil || *ticket.AsignadoA != actual.ID {
		responderError(w, http.StatusForbidden, "no_tomado", "Primero debes tomar el oficio para cambiar su estado.")
		return
	}
	nota := strings.TrimSpace(cuerpo.Nota)
	if cuerpo.Estado == "en_correccion" && nota == "" {
		responderError(w, http.StatusBadRequest, "falta_motivo", "Debes indicar el error antes de mandar el oficio a corrección.")
		return
	}
	motivo := ""
	if cuerpo.Estado == "en_correccion" {
		motivo = nota
	}
	if err := s.db.cambiarEstado(id, cuerpo.Estado, motivo); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo actualizar el estado.")
		return
	}
	detalle := fmt.Sprintf("De %s a %s", ticket.Estado, cuerpo.Estado)
	if nota != "" {
		detalle += ". " + nota
	}
	_ = s.db.registrarBitacora(id, actual.ID, "Cambio de estado", detalle)

	actualizado, err := s.db.ticketPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo recuperar el ticket.")
		return
	}
	responderOK(w, http.StatusOK, actualizado)
}

func (s *Servidor) descargarArchivoHandler(w http.ResponseWriter, r *http.Request) {
	ticketID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	archivoID, err := strconv.ParseInt(chi.URLParam(r, "archivoId"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	tk, err := s.db.ticketPorID(ticketID)
	if err == sql.ErrNoRows || (err == nil && !puedeVerTicket(usuarioDeContexto(r), tk)) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El documento no existe.")
		return
	}
	ruta, nombre, mime, err := s.db.rutaArchivo(ticketID, archivoID)
	if err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El documento no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo obtener el documento.")
		return
	}
	f, err := os.Open(ruta)
	if err != nil {
		responderError(w, http.StatusNotFound, "archivo_no_disponible", "El archivo no se encuentra en el servidor.")
		return
	}
	defer f.Close()

	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nombreDescarga(nombre)))
	_, _ = io.Copy(w, f)
}

func nombreDescarga(nombre string) string {
	limpio := strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		if r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, nombre)
	if strings.TrimSpace(limpio) == "" {
		return "documento.pdf"
	}
	return limpio
}

func (s *Servidor) validarCabeceras(cabeceras []*multipart.FileHeader) error {
	if len(cabeceras) > 1 {
		return fmt.Errorf("solo se permite adjuntar un archivo por solicitud")
	}
	limite := int64(maxArchivoMB) * 1024 * 1024
	for _, fh := range cabeceras {
		if fh.Size > limite {
			return fmt.Errorf("«%s» pesa más de lo permitido. El máximo es %d MB por archivo.", fh.Filename, maxArchivoMB)
		}
		if !strings.HasSuffix(strings.ToLower(fh.Filename), ".pdf") {
			return fmt.Errorf("«%s» no es un archivo PDF", fh.Filename)
		}
	}
	return nil
}

func (s *Servidor) guardarArchivos(ticketID, usuarioID int64, cabeceras []*multipart.FileHeader) error {
	dir := s.dirTicket(ticketID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("no se pudo preparar el almacenamiento")
	}
	for _, fh := range cabeceras {
		if err := s.guardarUno(dir, ticketID, usuarioID, fh); err != nil {
			return err
		}
	}
	return nil
}

func (s *Servidor) guardarUno(dir string, ticketID, usuarioID int64, fh *multipart.FileHeader) error {
	src, err := fh.Open()
	if err != nil {
		return fmt.Errorf("no se pudo leer «%s»", fh.Filename)
	}
	defer src.Close()

	cabecera := make([]byte, 5)
	if _, err := io.ReadFull(src, cabecera); err != nil || !bytes.HasPrefix(cabecera, []byte("%PDF-")) {
		return fmt.Errorf("«%s» %s", fh.Filename, errNoPDF.Error())
	}

	nombreAlmacenado := nombreAleatorio() + ".pdf"
	ruta := filepath.Join(dir, nombreAlmacenado)
	dst, err := os.Create(ruta)
	if err != nil {
		return fmt.Errorf("no se pudo guardar «%s»", fh.Filename)
	}

	hasher := sha256.New()
	completo := io.MultiReader(bytes.NewReader(cabecera), src)
	tam, err := io.Copy(io.MultiWriter(dst, hasher), completo)
	dst.Close()
	if err != nil {
		_ = os.Remove(ruta)
		return fmt.Errorf("no se pudo guardar «%s»", fh.Filename)
	}

	suma := hex.EncodeToString(hasher.Sum(nil))
	if err := s.db.insertarArchivo(ticketID, fh.Filename, nombreAlmacenado, ruta, tam, suma, "application/pdf", usuarioID); err != nil {
		_ = os.Remove(ruta)
		return fmt.Errorf("no se pudo registrar «%s»", fh.Filename)
	}
	return nil
}

func (s *Servidor) dirTicket(ticketID int64) string {
	return filepath.Join(s.cfg.AlmacenDir, strconv.FormatInt(ticketID, 10))
}

func nombreAleatorio() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Servidor) editarTicketHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows || (err == nil && !puedeVerTicket(actual, ticket)) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	if ticket.Estado != "en_correccion" {
		responderError(w, http.StatusConflict, "no_editable", "El oficio solo puede editarse cuando está en corrección.")
		return
	}
	var cuerpo struct {
		Cadena1 string `json:"cadena1"`
		Cadena2 string `json:"cadena2"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}
	clave, err := s.db.claveTipo(ticket.TipoID)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo validar el tipo de trámite.")
		return
	}
	cadena1, cadena2, msgCad := validarCadenas(cadenasDeClave(clave), cuerpo.Cadena1, cuerpo.Cadena2)
	if msgCad != "" {
		responderError(w, http.StatusBadRequest, "cadena_invalida", msgCad)
		return
	}
	if err := s.db.actualizarTicketTexto(id, ticket.Asunto, cadena1, cadena2); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo guardar la corrección.")
		return
	}
	_ = s.db.registrarBitacora(id, actual.ID, "Oficio corregido", "Se editó la cadena")

	actualizado, err := s.db.ticketPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo recuperar el ticket.")
		return
	}
	responderOK(w, http.StatusOK, actualizado)
}

func (s *Servidor) reemplazarArchivoHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	archivoID, err := strconv.ParseInt(chi.URLParam(r, "archivoId"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows || (err == nil && !puedeVerTicket(actual, ticket)) {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	if ticket.Estado != "en_correccion" {
		responderError(w, http.StatusConflict, "no_editable", "Los documentos solo pueden reemplazarse cuando el oficio está en corrección.")
		return
	}

	rutaVieja, nombreViejo, _, err := s.db.rutaArchivo(id, archivoID)
	if err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El documento no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo ubicar el documento.")
		return
	}

	if err := r.ParseMultipartForm(16 << 20); err != nil {
		responderError(w, http.StatusBadRequest, "formulario_invalido", "No se pudo leer el formulario.")
		return
	}
	var cabeceras []*multipart.FileHeader
	if r.MultipartForm != nil {
		cabeceras = r.MultipartForm.File["archivo"]
	}
	if len(cabeceras) != 1 {
		responderError(w, http.StatusBadRequest, "sin_documento", "Debes adjuntar exactamente un documento PDF de reemplazo.")
		return
	}
	if err := s.validarCabeceras(cabeceras); err != nil {
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}

	dir := s.dirTicket(id)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo preparar el almacenamiento.")
		return
	}
	nombreNuevo := cabeceras[0].Filename
	if err := s.guardarUno(dir, id, actual.ID, cabeceras[0]); err != nil {
		responderError(w, http.StatusBadRequest, "documento_invalido", err.Error())
		return
	}

	if err := s.db.eliminarArchivoRow(id, archivoID); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo actualizar el documento.")
		return
	}
	_ = os.Remove(rutaVieja)
	_ = s.db.tocarTicket(id)
	_ = s.db.registrarBitacora(id, actual.ID, "Documento reemplazado", fmt.Sprintf("«%s» sustituido por «%s»", nombreViejo, nombreNuevo))

	archivos, err := s.db.archivosDeTicket(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudieron cargar los documentos.")
		return
	}
	responderOK(w, http.StatusOK, archivos)
}

func (s *Servidor) asignarTicketHandler(w http.ResponseWriter, r *http.Request) {
	actual := usuarioDeContexto(r)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		responderError(w, http.StatusBadRequest, "id_invalido", "Identificador inválido.")
		return
	}
	ticket, err := s.db.ticketPorID(id)
	if err == sql.ErrNoRows {
		responderError(w, http.StatusNotFound, "no_encontrado", "El ticket no existe.")
		return
	}
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo cargar el ticket.")
		return
	}
	if ticket.Estado == "cerrado" {
		responderError(w, http.StatusConflict, "oficio_cerrado", "El oficio está cerrado y no puede modificarse.")
		return
	}
	var cuerpo struct {
		AsignadoA *int64 `json:"asignadoA"`
	}
	if err := json.NewDecoder(r.Body).Decode(&cuerpo); err != nil {
		responderError(w, http.StatusBadRequest, "cuerpo_invalido", "Solicitud mal formada.")
		return
	}

	var detalle string
	if cuerpo.AsignadoA == nil {
		if ticket.AsignadoA == nil {
			responderError(w, http.StatusBadRequest, "sin_asignar", "El oficio no está asignado.")
			return
		}
		if *ticket.AsignadoA != actual.ID {
			responderError(w, http.StatusForbidden, "no_permitido", "Solo quien tomó el oficio puede liberarlo.")
			return
		}
		detalle = "Liberado"
	} else {
		destino, err := s.db.usuarioPorID(*cuerpo.AsignadoA)
		if err != nil || destino.Rol != "admin" || !destino.Activo {
			responderError(w, http.StatusBadRequest, "asignado_invalido", "El administrador indicado no es válido.")
			return
		}
		if destino.ID == actual.ID {
			detalle = "Tomado por " + destino.Nombre
		} else {
			detalle = "Asignado a " + destino.Nombre
		}
	}

	if err := s.db.asignarTicket(id, cuerpo.AsignadoA); err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo actualizar la asignación.")
		return
	}
	_ = s.db.registrarBitacora(id, actual.ID, "Asignación", detalle)

	actualizado, err := s.db.ticketPorID(id)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "error_interno", "No se pudo recuperar el ticket.")
		return
	}
	responderOK(w, http.StatusOK, actualizado)
}

func puedeVerTicket(u UsuarioContexto, t Ticket) bool {
	if t.Area == "curp" {
		switch u.Rol {
		case "admin", "curp":
			return true
		case "oficialia":
			return t.CreadoPorID == u.ID
		}
		return false
	}
	if u.Rol == "admin" {
		return true
	}
	if u.Rol == "curp" {
		return false
	}
	if u.OficialiaID != nil && t.OficialiaID != nil && *u.OficialiaID == *t.OficialiaID {
		return true
	}
	if u.OficialiaID == nil && t.CreadoPorID == u.ID {
		return true
	}
	return false
}
