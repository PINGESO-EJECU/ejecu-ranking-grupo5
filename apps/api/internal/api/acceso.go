package api

type reglaAcceso struct {
	Metodo  string
	Ruta    string
	Permiso string
}

var reglasAcceso = []reglaAcceso{
	{Metodo: "GET", Ruta: "/api/v1/rankings/productos", Permiso: "ranking:consultar"},
	{Metodo: "GET", Ruta: "/api/v1/rentabilidad/productos", Permiso: "rentabilidad:consultar"},
	{Metodo: "GET", Ruta: "/api/v1/rentabilidad/total", Permiso: "rentabilidad:consultar"},
}

func permisoPara(metodo, ruta string) (string, bool) {
	for _, regla := range reglasAcceso {
		if regla.Metodo == metodo && regla.Ruta == ruta {
			return regla.Permiso, true
		}
	}
	return "", false
}
