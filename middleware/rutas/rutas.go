// Package rutas deja que un módulo sirva sus páginas con el nombre nuevo
// (/solicitudes, /pagos, /fuentes, /cumplimiento) sin registrar cada ruta dos
// veces: envuelve el handler del servidor, traduce el prefijo nuevo al viejo
// antes del ruteo de gin y marca el request. middleware/authcookie usa la
// marca para llevar a cada quien al nombre de su diseño (flamboyant.Ruta).
package rutas

import (
	"bufio"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/kiban-cloud/go-kiban-design-system/view/flamboyant"
)

// AceptarNombresNuevos envuelve el handler del módulo (el engine de gin):
//
//	http.ListenAndServe(":"+port, rutas.AceptarNombresNuevos(engine.Handler()))
//
// Un request con el nombre nuevo llega a las rutas de siempre con el path
// traducido al viejo; cualquier otro pasa tal cual. Los dos quedan marcados
// en el contexto (flamboyant.AceptaNombresNuevos).
func AceptarNombresNuevos(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		viejo, porNuevo := flamboyant.ConNombreViejo(r.URL.Path)
		ctx := flamboyant.ConRutas(r.Context(), porNuevo)
		if !porNuevo {
			h.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		r2 := r.Clone(ctx)
		r2.URL.Path = viejo
		if r2.URL.RawPath != "" {
			if raw, ok := flamboyant.ConNombreViejo(r2.URL.RawPath); ok {
				r2.URL.RawPath = raw
			} else {
				r2.URL.RawPath = ""
			}
		}
		h.ServeHTTP(&slashWriter{ResponseWriter: w, viejo: viejo}, r2)
	})
}

// slashWriter conserva el nombre nuevo en el redirect del slash final. gin
// (RedirectTrailingSlash) ve el path ya traducido, así que /solicitudes/
// salía con un 301 hacia /workfloo: el nombre viejo, y para flamboyant un
// segundo salto (el 308 de authcookie) de vuelta al nuevo. Sólo toca un
// redirect cuyo destino es el mismo path con el slash final puesto o quitado:
// cualquier otro (el 308 de authcookie al nombre viejo, el de un controller)
// pasa tal cual, si no un request sin flamboyant con el nombre nuevo daría
// vueltas.
type slashWriter struct {
	http.ResponseWriter
	viejo string
}

func (w *slashWriter) WriteHeader(code int) {
	if code >= 300 && code < 400 {
		h := w.Header()
		if nuevo, ok := slashConNombreNuevo(h.Get("Location"), w.viejo); ok {
			h.Set("Location", nuevo)
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

// slashConNombreNuevo traduce al nombre nuevo un destino que es viejo con el
// slash final cambiado (con su query, si la trae).
func slashConNombreNuevo(loc, viejo string) (string, bool) {
	if loc == "" {
		return "", false
	}
	u, err := url.Parse(loc)
	if err != nil || u.IsAbs() || u.Host != "" {
		return "", false
	}
	if u.Path == viejo || strings.TrimSuffix(u.Path, "/") != strings.TrimSuffix(viejo, "/") {
		return "", false
	}
	nuevo, ok := flamboyant.ConNombreNuevo(u.Path)
	if !ok {
		return "", false
	}
	u.Path, u.RawPath = nuevo, ""
	return u.String(), true
}

// Flush y Unwrap dejan pasar el streaming (SSE) y http.ResponseController:
// gin hace w.(http.Flusher) sobre el writer que recibe.
func (w *slashWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *slashWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Hijack deja pasar los websockets.
func (w *slashWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hj, ok := w.ResponseWriter.(http.Hijacker); ok {
		return hj.Hijack()
	}
	return nil, nil, http.ErrNotSupported
}
