package seed

// Place es un lugar inicial de la despensa con sus ubicaciones.
type Place struct {
	Name        string
	Description string
	Spots       []string
}

// Places: lugares iniciales de la despensa. Son una propuesta; cada hogar
// los renombra, borra o agrega desde la app.
var Places = []Place{
	{Name: "Alacena", Description: "En la cocina."},
	{Name: "Mueble largo", Description: "Cosas diversas."},
	{Name: "Refri", Spots: []string{"Congelador", "Repisas", "Puerta", "Cajón de verduras"}},
}
