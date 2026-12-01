package authcookie_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kiban-cloud/go-kiban-design-system/middleware/authcookie"
	"github.com/kiban-cloud/go-kiban-design-system/view/feature"
	"github.com/kiban-cloud/go-kiban-design-system/view/layout"
)

// avisoDiseno corre el middleware con los feature flags, la cookie kiban_ui y
// la del aviso dados, y dice si la herramienta vio la bandera del aviso.
func avisoDiseno(t *testing.T, features []string, ui, aviso string) bool {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var on bool
	engine := gin.New()
	m := authcookie.New(fakeAuthorize{features: features}, "/login")
	engine.GET("/tool", m.Middleware(), func(c *gin.Context) {
		on = feature.Enabled(c.Request.Context(), layout.FlagAvisoNuevoDiseno)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/tool", nil)
	req.AddCookie(&http.Cookie{Name: authcookie.CookieSession, Value: "jwt"})
	req.AddCookie(&http.Cookie{Name: authcookie.CookieSpaceID, Value: "space"})
	if ui != "" {
		req.AddCookie(&http.Cookie{Name: layout.UICookie, Value: ui})
	}
	if aviso != "" {
		req.AddCookie(&http.Cookie{Name: layout.AvisoCookie, Value: aviso})
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
	return on
}

func TestMiddleware_AvisoDelDisenoNuevo(t *testing.T) {
	conFlag := []string{authcookie.FeatureShellFlamboyant}

	assert.True(t, avisoDiseno(t, conFlag, "", "1"), "pendiente y en el diseño de siempre")
	assert.True(t, avisoDiseno(t, conFlag, layout.UIClasico, "1"), "volvió al de siempre: le vuelve a tocar")
	assert.False(t, avisoDiseno(t, conFlag, "", ""), "sin la cookie del login, ya lo cerró")
	assert.False(t, avisoDiseno(t, conFlag, layout.UIFlamboyant, "1"), "ya está en el diseño nuevo")
	assert.False(t, avisoDiseno(t, nil, "", "1"), "la compañía no tiene el diseño nuevo")
}
