package authcookie

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/kiban-cloud/go-kiban-design-system/view/ambiente"
	"github.com/kiban-cloud/go-kiban-design-system/view/layout"
)

const ambienteMaxAge = 30 * 24 * 60 * 60

// AplicarAmbiente deja en el contexto el ambiente de la consola. Decide, en este
// orden: el query `sandbox`, el header de la página que hace la petición htmx y
// la cookie. El query sólo cambia la cookie al navegar; en una petición htmx, el
// de una pestaña vieja cambiaría el de todas.
//
// kiban cloud no usa Middleware y la llama desde el suyo.
func AplicarAmbiente(c *gin.Context, disponible bool) {
	m := ambiente.Modo{Disponible: disponible, URL: layout.DefaultLogoHref + "/"}
	if c.Request.Method == http.MethodGet {
		m.URL = c.Request.URL.RequestURI()
	}
	if disponible {
		guardado, _ := c.Cookie(ambiente.Cookie)
		m.Sandbox = guardado == ambiente.Sandbox
		if h := c.GetHeader(ambiente.Header); h != "" {
			m.Sandbox = h == ambiente.Sandbox
		}
		if q, ok := c.GetQuery("sandbox"); ok {
			m.Sandbox, _ = strconv.ParseBool(strings.TrimSpace(q))
			if esNavegacion(c) && guardado != ambiente.Nombre(m.Sandbox) {
				guardarAmbiente(c, m.Sandbox)
			}
		}
	}
	c.Request = c.Request.WithContext(ambiente.Con(c.Request.Context(), m))
}

// CambiarAmbiente guarda el ambiente y lo aplica al request en curso. Es para la
// pantalla que cambia de modo sin pasar por el query del selector.
func CambiarAmbiente(c *gin.Context, sandbox bool) {
	m, ok := ambiente.De(c.Request.Context())
	if !ok || !m.Disponible {
		return
	}
	m.Sandbox = sandbox
	guardarAmbiente(c, sandbox)
	c.Request = c.Request.WithContext(ambiente.Con(c.Request.Context(), m))
}

func guardarAmbiente(c *gin.Context, sandbox bool) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: ambiente.Cookie, Value: ambiente.Nombre(sandbox), Path: "/", MaxAge: ambienteMaxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
		Secure: c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https",
	})
}

// esNavegacion distingue abrir una página de lo que ésta pide después (htmx,
// fetch, un iframe).
func esNavegacion(c *gin.Context) bool {
	dest := c.GetHeader("Sec-Fetch-Dest")
	return c.Request.Method == http.MethodGet && c.GetHeader("HX-Request") == "" && (dest == "" || dest == "document")
}

func tieneDerechoSandbox(rights []string) bool {
	for _, r := range rights {
		if strings.HasSuffix(r, "_SANDBOX") {
			return true
		}
	}
	return false
}
