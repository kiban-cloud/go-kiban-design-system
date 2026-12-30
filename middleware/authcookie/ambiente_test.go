package authcookie_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	domain_core_authorization_model "github.com/kiban-cloud/go-kiban/domain/authorization/model"

	"github.com/kiban-cloud/go-kiban-design-system/middleware/authcookie"
	"github.com/kiban-cloud/go-kiban-design-system/view/ambiente"
)

type authorizeConDerechos struct{ rights, features []string }

func (f authorizeConDerechos) AuthorizeWithSessionUseCase(_, _, _ string, _ bool, _ string) (domain_core_authorization_model.Authorization, error) {
	return domain_core_authorization_model.Authorization{Rights: f.rights, Features: f.features}, nil
}

func TestMiddleware_Ambiente(t *testing.T) {
	gin.SetMode(gin.TestMode)
	flag := []string{authcookie.FeatureSandboxPlataforma}
	derecho := []string{"PAYMENTS_READ", "PAYMENTS_READ_SANDBOX"}
	htmx := map[string]string{"HX-Request": "true"}
	for _, tc := range []struct {
		name     string
		features []string
		rights   []string
		method   string
		url      string
		cookie   string
		headers  map[string]string
		global   bool
		sandbox  bool
		guarda   string // valor que queda en la cookie; vacío: no se toca
	}{
		{name: "sin el flag no hay modo global", rights: derecho, url: "/tool?sandbox=true", cookie: "sandbox"},
		{name: "sin nada es producción", features: flag, rights: derecho, url: "/tool", global: true},
		{name: "la cookie decide", features: flag, rights: derecho, url: "/tool", cookie: "sandbox", global: true, sandbox: true},
		{name: "el selector cambia y guarda", features: flag, rights: derecho, url: "/tool?sandbox=true", global: true, sandbox: true, guarda: "sandbox"},
		{name: "volver a producción", features: flag, rights: derecho, url: "/tool?sandbox=false", cookie: "sandbox", global: true, guarda: "produccion"},
		{name: "el mismo modo no reescribe la cookie", features: flag, rights: derecho, url: "/tool?sandbox=true", cookie: "sandbox", global: true, sandbox: true},
		{name: "htmx no cambia el de las demás pestañas", features: flag, rights: derecho, url: "/tool?sandbox=true", headers: htmx, global: true, sandbox: true},
		{name: "un fetch tampoco", features: flag, rights: derecho, url: "/tool?sandbox=true", headers: map[string]string{"Sec-Fetch-Dest": "empty"}, global: true, sandbox: true},
		{name: "una pestaña vieja sigue en su ambiente", features: flag, rights: derecho, method: http.MethodPost, url: "/tool", cookie: "sandbox",
			headers: map[string]string{"HX-Request": "true", ambiente.Header: "produccion"}, global: true},
		{name: "sin derecho de sandbox se queda en producción", features: flag, rights: []string{"PAYMENTS_READ"}, url: "/tool?sandbox=true", cookie: "sandbox", global: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var modo ambiente.Modo
			var ok, antes bool
			m := authcookie.New(authorizeConDerechos{tc.rights, tc.features}, "/login")
			m.AntesDeSeguir = func(c *gin.Context) { _, antes = ambiente.De(c.Request.Context()) }
			engine := gin.New()
			engine.Any("/tool", m.Middleware(), func(c *gin.Context) { modo, ok = ambiente.De(c.Request.Context()) })
			method := tc.method
			if method == "" {
				method = http.MethodGet
			}
			req := httptest.NewRequest(method, tc.url, nil)
			req.AddCookie(&http.Cookie{Name: authcookie.CookieSession, Value: "jwt"})
			req.AddCookie(&http.Cookie{Name: authcookie.CookieSpaceID, Value: "space"})
			if tc.cookie != "" {
				req.AddCookie(&http.Cookie{Name: ambiente.Cookie, Value: tc.cookie})
			}
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)

			assert.Equal(t, tc.global, ok)
			assert.Equal(t, tc.global, antes, "AntesDeSeguir ya ve el ambiente")
			assert.Equal(t, tc.sandbox, modo.Sandbox)
			guardado := ""
			for _, ck := range rec.Result().Cookies() {
				if ck.Name == ambiente.Cookie {
					guardado = ck.Value
				}
			}
			assert.Equal(t, tc.guarda, guardado)
		})
	}
}

func TestCambiarAmbiente(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, "/x", nil)

	authcookie.CambiarAmbiente(c, true)
	assert.Empty(t, rec.Result().Cookies(), "sin modo global no hace nada")

	authcookie.AplicarAmbiente(c, true)
	authcookie.CambiarAmbiente(c, true)
	modo, _ := ambiente.De(c.Request.Context())
	assert.True(t, modo.Sandbox)
	assert.Contains(t, rec.Header().Get("Set-Cookie"), "kiban_ambiente=sandbox")
}
