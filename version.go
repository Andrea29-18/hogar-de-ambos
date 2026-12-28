// Package casa expone la versión de la app, leída del archivo VERSION.
// Está en la raíz porque go:embed solo puede incluir archivos de la carpeta
// del paquete o de sus subcarpetas.
package casa

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var rawVersion string

// Version es la versión actual, por ejemplo "0.2.0". Se cambia en cada release.
var Version = strings.TrimSpace(rawVersion)
