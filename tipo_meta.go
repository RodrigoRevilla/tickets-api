package main

type metaTipo struct {
	Clave      string
	Nombre     string
	Categoria  string
	Area       string
	Cadenas    int
	Asunto     string
	Requisitos []string
}

var catalogoTipos = []metaTipo{
	{
		Clave: "reg_cambio_ofic_mun", Nombre: "Cambio de oficialía o municipio",
		Categoria: "registros", Area: "normal", Cadenas: 1,
		Asunto: "Cambio de oficialía o cambio de municipio",
		Requisitos: []string{
			"Oficio con asunto \"Cambio de oficialía o cambio de municipio\", que incluya la cadena digital del registro.",
			"Fotocopia certificada del libro (si es en histórico).",
			"Copia del certificado de nacimiento.",
		},
	},
	{
		Clave: "reg_exportacion_sid", Nombre: "Exportación a SID",
		Categoria: "registros", Area: "normal", Cadenas: 1,
		Asunto: "Exportación a SID",
		Requisitos: []string{
			"Oficio con asunto \"Exportación a SID\", que incluya la cadena digital.",
			"Foto del libro.",
		},
	},
	{
		Clave: "reg_choque_cadenas", Nombre: "Choque de cadenas",
		Categoria: "registros", Area: "normal", Cadenas: 2,
		Asunto: "",
		Requisitos: []string{
			"No necesita oficio; preguntar en el grupo de tickets por mensaje.",
			"Se le tiene que asignar un BIS. Si después de revisar en todas sus localidades no aparece el registro, se procede a realizar un oficio de baja dirigido a Jurídico (revisar el procedimiento con Jurídico).",
		},
	},
	{
		Clave: "reg_baja_duplicidad", Nombre: "Baja por duplicidad o doble captura",
		Categoria: "registros", Area: "normal", Cadenas: 1,
		Asunto: "Baja de cadena por duplicidad y/o doble captura",
		Requisitos: []string{
			"Oficio con asunto \"Baja de cadena por duplicidad y/o doble captura\", especificando cuál registro se queda y cuál cadena se da de baja.",
			"Fotocopia certificada del libro.",
			"Acta de hechos.",
			"Nota: después de realizar la baja, deberá solicitar por oficio la activación de la CURP (ver trámites de CURP).",
		},
	},
	{
		Clave: "reg_baja_apocrifo", Nombre: "Baja por registro apócrifo o inexistencia en el libro",
		Categoria: "registros", Area: "normal", Cadenas: 0,
		Asunto: "",
		Requisitos: []string{
			"Oficio dirigido a Jurídico (revisar los requisitos directamente con Jurídico).",
			"Nota: después de realizar la baja, deberá solicitar por oficio la activación de la CURP (ver trámites de CURP).",
		},
	},
	{
		Clave: "reg_baja_nulidad", Nombre: "Baja por juicio de nulidad o reserva de acta primigenia",
		Categoria: "registros", Area: "normal", Cadenas: 0,
		Asunto: "",
		Requisitos: []string{
			"Oficio dirigido al Departamento de Archivo Central.",
			"Nota: después de realizar la baja, deberá solicitar por oficio la activación de la CURP (ver trámites de CURP).",
		},
	},
	{
		Clave: "reg_baja_error_captura", Nombre: "Baja por error de captura",
		Categoria: "registros", Area: "normal", Cadenas: 1,
		Asunto: "Baja de cadena por error de captura",
		Requisitos: []string{
			"Oficio con asunto \"Baja de cadena por error de captura\", que incluya la cadena digital.",
			"Acta de hechos.",
			"Certificado de nacimiento y/o defunción.",
			"Nota: después de realizar la baja, deberá solicitar por oficio la activación de la CURP (ver trámites de CURP).",
		},
	},
	{
		Clave: "reg_baja_inasistencia", Nombre: "Baja por inasistencia de contrayentes",
		Categoria: "registros", Area: "normal", Cadenas: 1,
		Asunto: "Baja por inasistencia de contrayentes",
		Requisitos: []string{
			"Oficio con asunto \"Baja por inasistencia de contrayentes\", que incluya la cadena digital.",
			"Acta de hechos.",
			"Certificado de nacimiento.",
			"Nota: después de realizar la baja, deberá solicitar por oficio la activación de la CURP (ver trámites de CURP).",
		},
	},
	{
		Clave: "reg_baja_error_defuncion", Nombre: "Baja por error en certificado de defunción",
		Categoria: "registros", Area: "normal", Cadenas: 1,
		Asunto: "Baja por error en certificado de defunción",
		Requisitos: []string{
			"Oficio con asunto \"Baja por error en certificado de defunción\", que incluya la cadena digital.",
			"Acta de hechos.",
			"Certificado de defunción.",
			"Nota: después de realizar la baja, deberá solicitar por oficio la activación de la CURP (ver trámites de CURP).",
		},
	},
	{
		Clave: "cta_cambio_oficialia", Nombre: "Cambio de oficialía (oficial)",
		Categoria: "cuentas", Area: "normal", Cadenas: 1,
		Asunto: "Cambio de oficialía",
		Requisitos: []string{
			"Oficio con asunto \"Cambio de oficialía o cambio de municipio\", que incluya la cadena digital del registro.",
			"Fotocopia certificada del libro (si es en histórico).",
			"Copia del certificado de nacimiento.",
			"Oficio de comisión de nueva oficialía.",
		},
	},
	{
		Clave: "cta_habilitacion_itinerante", Nombre: "Habilitación de oficialía itinerante",
		Categoria: "cuentas", Area: "normal", Cadenas: 0,
		Asunto: "Habilitación de oficialía itinerante",
		Requisitos: []string{
			"Oficio con asunto \"Habilitación de oficialía itinerante\", especificando el municipio y la oficialía que se desea habilitar.",
			"Foto del libro.",
		},
	},
	{
		Clave: "cta_reseteo_password", Nombre: "Reseteo de contraseña",
		Categoria: "cuentas", Area: "normal", Cadenas: 0,
		Asunto: "Reseteo de contraseña",
		Requisitos: []string{
			"Oficio con asunto \"Reseteo de contraseña\", firmado por el oficial y por el titular de la cuenta.",
		},
	},
	{
		Clave: "cta_habilitacion_equipo", Nombre: "Habilitación de equipo para acceso al sistema",
		Categoria: "cuentas", Area: "normal", Cadenas: 0,
		Asunto: "Cambio de equipo",
		Requisitos: []string{
			"Oficio con asunto \"Cambio de equipo\", que incluya el nombre del equipo de cómputo al cual se le dará acceso.",
		},
	},
	{
		Clave: "curp_reactivacion_uso", Nombre: "Reactivación de CURP por uso",
		Categoria: "curp", Area: "curp", Cadenas: 0,
		Asunto: "Reactivación de CURP por uso",
		Requisitos: []string{
			"Oficio con asunto \"Reactivación de CURP por uso\", dirigido al Jefe de la Unidad de Informática y Estadística (Lic. Rigoberto Méndez Infante), con atención al área de CURP (Lic. Nelly Mendoza Cabrera).",
			"Identificación oficial vigente del titular.",
			"Acta de nacimiento reciente y original.",
			"Comprobantes de uso de la CURP: 3 documentos donde conste el uso de la CURP a reactivar (ej.: constancia de estudios, IMSS, INFONAVIT, pasaporte, cédula profesional, etc.).",
			"CURP inactiva: impresión o dato de la clave que se desea reactivar.",
		},
	},
	{
		Clave: "curp_nueva_homonimia", Nombre: "Nueva CURP por homonimia",
		Categoria: "curp", Area: "curp", Cadenas: 0,
		Asunto: "Nueva CURP por homonimia",
		Requisitos: []string{
			"Oficio con asunto \"Nueva CURP por homonimia\", dirigido al Jefe de la Unidad de Informática y Estadística (Lic. Rigoberto Méndez Infante), con atención al área de CURP (Lic. Nelly Mendoza Cabrera).",
			"Identificación oficial vigente del titular y del familiar.",
			"Acta de nacimiento original para cotejo.",
			"Copias certificadas del libro de ambas personas (de Archivo Central o de la oficialía correspondiente).",
			"CURP actual, en caso de contar con una asignada previamente.",
		},
	},
	{
		Clave: "curp_asociacion", Nombre: "Asociación de CURP",
		Categoria: "curp", Area: "curp", Cadenas: 0,
		Asunto: "Asociación de CURP",
		Requisitos: []string{
			"Oficio con asunto \"Asociación de CURP\", dirigido al Jefe de la Unidad de Informática y Estadística (Lic. Rigoberto Méndez Infante), con atención al área de CURP (Lic. Nelly Mendoza Cabrera).",
			"El oficio debe indicar las dos CURP a asociar y cuál va a quedar activa.",
			"Acta de nacimiento en original.",
			"Copia de las dos CURP a asociar.",
			"Comprobantes de uso de la CURP: 3 documentos (ej.: constancia de estudios, IMSS, INFONAVIT, pasaporte, cédula profesional, etc.).",
		},
	},
	{
		Clave: "curp_react_defuncion_error", Nombre: "Reactivación de CURP por defunción (error del oficial)",
		Categoria: "curp", Area: "curp", Cadenas: 0,
		Asunto: "Reactivación de CURP por defunción por error del oficial",
		Requisitos: []string{
			"Oficio con asunto \"Reactivación de CURP por defunción por error del oficial\", dirigido al Jefe de la Unidad de Informática y Estadística (Lic. Rigoberto Méndez Infante), con atención al área de CURP (Lic. Nelly Mendoza Cabrera).",
			"Oficio de solicitud por parte del oficial.",
			"Acta de hechos.",
			"Fotocopia certificada de nacimiento y defunción de ambas personas (vivo y fallecido).",
			"Credencial de elector de ambos, vigente.",
		},
	},
	{
		Clave: "curp_react_defuncion_usuario", Nombre: "Reactivación de CURP por defunción (a solicitud del usuario)",
		Categoria: "curp", Area: "curp", Cadenas: 0,
		Asunto: "Reactivación de CURP por defunción a solicitud del usuario",
		Requisitos: []string{
			"Oficio con asunto \"Reactivación de CURP por defunción a solicitud del usuario\", dirigido al Jefe de la Unidad de Informática y Estadística (Lic. Rigoberto Méndez Infante), con atención al área de CURP (Lic. Nelly Mendoza Cabrera).",
			"Presentar el expediente de demanda ya finalizada.",
		},
	},
	{
		Clave: "curp_otro", Nombre: "Otro caso de CURP",
		Categoria: "curp", Area: "curp", Cadenas: 0,
		Asunto: "",
		Requisitos: []string{
			"Si se presenta algún otro caso de activación de CURP, deberá consultarlo con la encargada de CURP.",
			"Requisitos generales del usuario (según el caso): identificación oficial vigente, acta de nacimiento, CURP, acta de hechos y expediente de demanda.",
		},
	},
}

var metaPorClave = func() map[string]metaTipo {
	m := make(map[string]metaTipo, len(catalogoTipos))
	for _, t := range catalogoTipos {
		m[t.Clave] = t
	}
	return m
}()

var ordenPorClave = func() map[string]int {
	m := make(map[string]int, len(catalogoTipos))
	for i, t := range catalogoTipos {
		m[t.Clave] = i
	}
	return m
}()

func metaDeClave(clave string) (metaTipo, bool) {
	t, ok := metaPorClave[clave]
	return t, ok
}

func areaDeClave(clave string) string {
	if t, ok := metaPorClave[clave]; ok {
		return t.Area
	}
	return "normal"
}

func categoriaDeClave(clave string) string {
	if t, ok := metaPorClave[clave]; ok {
		return t.Categoria
	}
	return ""
}

func asuntoDeClave(clave string) string {
	if t, ok := metaPorClave[clave]; ok {
		return t.Asunto
	}
	return ""
}

func requisitosDeClave(clave string) []string {
	if t, ok := metaPorClave[clave]; ok {
		return t.Requisitos
	}
	return []string{}
}
