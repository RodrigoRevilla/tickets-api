package main

import "time"

type Envelope struct {
	OK    bool        `json:"ok"`
	Data  interface{} `json:"data"`
	Error *ErrorAPI   `json:"error"`
}

type ErrorAPI struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Usuario struct {
	ID                  int64     `json:"id"`
	Usuario             string    `json:"usuario"`
	Nombre              string    `json:"nombre"`
	Rol                 string    `json:"rol"`
	Activo              bool      `json:"activo"`
	DebeCambiarPassword bool      `json:"debeCambiarPassword"`
	OficialiaID         *int64    `json:"oficialiaId"`
	OficialiaNombre     string    `json:"oficialiaNombre"`
	CreadoEn            time.Time `json:"creadoEn"`
}

type TipoTramite struct {
	ID                int64    `json:"id"`
	Clave             string   `json:"clave"`
	Nombre            string   `json:"nombre"`
	Activo            bool     `json:"activo"`
	CadenasRequeridas int      `json:"cadenasRequeridas"`
	Categoria         string   `json:"categoria"`
	Area              string   `json:"area"`
	AsuntoSugerido    string   `json:"asuntoSugerido"`
	Requisitos        []string `json:"requisitos"`
}

type Ticket struct {
	ID                int64     `json:"id"`
	Folio             string    `json:"folio"`
	TipoID            int64     `json:"tipoId"`
	TipoNombre        string    `json:"tipoNombre"`
	Asunto            string    `json:"asunto"`
	Cadena1           string    `json:"cadena1"`
	Cadena2           string    `json:"cadena2"`
	Estado            string    `json:"estado"`
	CreadoPorID       int64     `json:"creadoPorId"`
	CreadoPorNombre   string    `json:"creadoPorNombre"`
	OficialiaID       *int64    `json:"oficialiaId"`
	OficialiaNombre   string    `json:"oficialiaNombre"`
	AsignadoA         *int64    `json:"asignadoA"`
	AsignadoNombre    string    `json:"asignadoNombre"`
	CadenasRequeridas int       `json:"cadenasRequeridas"`
	Area              string    `json:"area"`
	Curp              string    `json:"curp"`
	CreadoEn          time.Time  `json:"creadoEn"`
	ActualizadoEn     time.Time  `json:"actualizadoEn"`
	TotalArchivos     int        `json:"totalArchivos"`
	Recepcion         string     `json:"recepcion"`
	RecibidoEn        *time.Time `json:"recibidoEn"`
	RecibidoPorNombre string     `json:"recibidoPorNombre"`
	MotivoCorreccion  string     `json:"motivoCorreccion"`
}

type GrupoEntrega struct {
	OficialiaID     *int64   `json:"oficialiaId"`
	OficialiaNombre string   `json:"oficialiaNombre"`
	Total           int      `json:"total"`
	Tickets         []Ticket `json:"tickets"`
}

type Archivo struct {
	ID              int64     `json:"id"`
	TicketID        int64     `json:"ticketId"`
	NombreOriginal  string    `json:"nombreOriginal"`
	Tamano          int64     `json:"tamano"`
	SHA256          string    `json:"sha256"`
	SubidoPorNombre string    `json:"subidoPorNombre"`
	CreadoEn        time.Time `json:"creadoEn"`
}

type BitacoraEntrada struct {
	ID            int64     `json:"id"`
	TicketID      int64     `json:"ticketId"`
	UsuarioNombre string    `json:"usuarioNombre"`
	Accion        string    `json:"accion"`
	Detalle       string    `json:"detalle"`
	CreadoEn      time.Time `json:"creadoEn"`
}

type Comentario struct {
	ID            int64     `json:"id"`
	TicketID      int64     `json:"ticketId"`
	UsuarioID     int64     `json:"usuarioId"`
	UsuarioNombre string    `json:"usuarioNombre"`
	UsuarioRol    string    `json:"usuarioRol"`
	Cuerpo        string    `json:"cuerpo"`
	CreadoEn      time.Time `json:"creadoEn"`
}

type TicketDetalle struct {
	Ticket      Ticket            `json:"ticket"`
	Archivos    []Archivo         `json:"archivos"`
	Bitacora    []BitacoraEntrada `json:"bitacora"`
	Comentarios []Comentario      `json:"comentarios"`
}

type LoginRespuesta struct {
	Token   string  `json:"token"`
	Usuario Usuario `json:"usuario"`
}

type Paginado struct {
	Items     interface{} `json:"items"`
	Total     int         `json:"total"`
	Pagina    int         `json:"pagina"`
	PorPagina int         `json:"porPagina"`
}

var estadosValidos = map[string]bool{
	"abierto":       true,
	"en_revision":   true,
	"en_correccion": true,
	"cerrado":       true,
}

var rolesValidos = map[string]bool{
	"oficialia": true,
	"admin":     true,
	"curp":      true,
}

type Eliminacion struct {
	ID                 int64     `json:"id"`
	TicketID           int64     `json:"ticketId"`
	Folio              string    `json:"folio"`
	TipoNombre         string    `json:"tipoNombre"`
	Area               string    `json:"area"`
	EliminadoPorNombre string    `json:"eliminadoPorNombre"`
	Motivo             string    `json:"motivo"`
	CreadoEn           time.Time `json:"creadoEn"`
}

type Oficialia struct {
	ID            int64     `json:"id"`
	Nombre        string    `json:"nombre"`
	Numero        string    `json:"numero"`
	Telefono      string    `json:"telefono"`
	Correo        string    `json:"correo"`
	NombreOficial string    `json:"nombreOficial"`
	Activo        bool      `json:"activo"`
	CreadoEn      time.Time `json:"creadoEn"`
}
