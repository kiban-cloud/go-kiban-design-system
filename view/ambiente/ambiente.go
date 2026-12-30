// Package ambiente lleva en el contexto del request el ambiente de la consola
// (Producción o Sandbox), uno solo para todas las herramientas. Lo pone
// middleware/authcookie en una compañía con SANDBOX_PLATAFORMA; sin él, cada
// herramienta decide su modo como antes.
package ambiente

import "context"

const (
	// Cookie guarda el ambiente elegido en el selector del shell.
	Cookie = "kiban_ambiente"
	// Header lo manda cada página en sus peticiones htmx: una pestaña abierta en
	// un ambiente sigue en él aunque en otra se haya cambiado el selector.
	Header = "X-Kiban-Ambiente"

	Sandbox    = "sandbox"
	Produccion = "produccion"
)

type ctxKey struct{}

// Modo es el ambiente del request.
type Modo struct {
	Sandbox bool
	// Disponible dice si el usuario puede usar sandbox en esta herramienta. Sin
	// eso, el modo es producción y no hay selector.
	Disponible bool
	// URL es la página actual, a la que vuelve el selector de una pantalla que
	// no declara el suyo.
	URL string
}

// Nombre es el valor de la cookie y del header.
func Nombre(sandbox bool) string {
	if sandbox {
		return Sandbox
	}
	return Produccion
}

func Con(ctx context.Context, m Modo) context.Context {
	return context.WithValue(ctx, ctxKey{}, m)
}

// De devuelve el ambiente del request. ok es false cuando el selector no es
// global para esta compañía.
func De(ctx context.Context) (m Modo, ok bool) {
	m, ok = ctx.Value(ctxKey{}).(Modo)
	return m, ok
}
