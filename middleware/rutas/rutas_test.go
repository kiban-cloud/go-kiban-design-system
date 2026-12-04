package rutas_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/kiban-cloud/go-kiban-design-system/middleware/rutas"
	"github.com/kiban-cloud/go-kiban-design-system/view/flamboyant"
)

type visto struct {
	path, query      string
	acepta, porNuevo bool
}

func servir(t *testing.T, target string) (*httptest.ResponseRecorder, visto) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var v visto
	engine := gin.New()
	engine.GET("/workfloo/workfloos/:id", func(c *gin.Context) {
		ctx := c.Request.Context()
		v = visto{c.Request.URL.Path, c.Request.URL.RawQuery, flamboyant.AceptaNombresNuevos(ctx), flamboyant.PorNombreNuevo(ctx)}
		c.String(http.StatusOK, c.Param("id"))
	})
	rec := httptest.NewRecorder()
	rutas.AceptarNombresNuevos(engine.Handler()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec, v
}

func TestAceptarNombresNuevos_ElNombreNuevoLlegaALaRutaDeSiempre(t *testing.T) {
	rec, v := servir(t, "/solicitudes/workfloos/wf1?tab=2")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "wf1", rec.Body.String())
	assert.Equal(t, visto{"/workfloo/workfloos/wf1", "tab=2", true, true}, v)
}

func TestAceptarNombresNuevos_ElNombreViejoPasaTalCualYQuedaMarcado(t *testing.T) {
	rec, v := servir(t, "/workfloo/workfloos/wf1")

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, visto{"/workfloo/workfloos/wf1", "", true, false}, v)
}

func TestAceptarNombresNuevos_OtroPrefijoNoSeTraduce(t *testing.T) {
	rec, _ := servir(t, "/pagosx/workfloos/wf1")

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAceptarNombresNuevos_TraduceElPathCrudo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var raw string
	h := rutas.AceptarNombresNuevos(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		raw = r.URL.RawPath
	}))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/solicitudes/a%2Fb", nil))

	assert.Equal(t, "/workfloo/a%2Fb", raw)
}

// servirConSlash monta una ruta sin slash final y otra con él, como las
// raíces de los módulos, con el RedirectTrailingSlash de siempre de gin.
func servirConSlash(t *testing.T, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/workfloo", func(c *gin.Context) { c.String(http.StatusOK, "raiz") })
	engine.POST("/workfloo/execute/", func(c *gin.Context) { c.String(http.StatusOK, "execute") })
	engine.GET("/workfloo/destino", func(c *gin.Context) {
		// Un redirect propio del módulo hacia el nombre viejo (como el 308 de
		// authcookie sin flamboyant): no se toca.
		c.Redirect(http.StatusPermanentRedirect, "/workfloo/destino?x=1")
	})
	rec := httptest.NewRecorder()
	rutas.AceptarNombresNuevos(engine.Handler()).ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec
}

func TestAceptarNombresNuevos_ElSlashFinalConservaElNombreNuevo(t *testing.T) {
	rec := servirConSlash(t, http.MethodGet, "/solicitudes/?tab=2")

	assert.Equal(t, http.StatusMovedPermanently, rec.Code)
	assert.Equal(t, "/solicitudes?tab=2", rec.Header().Get("Location"))
}

func TestAceptarNombresNuevos_ElSlashQueFaltaConservaElNombreNuevo(t *testing.T) {
	rec := servirConSlash(t, http.MethodPost, "/solicitudes/execute")

	assert.Equal(t, http.StatusTemporaryRedirect, rec.Code)
	assert.Equal(t, "/solicitudes/execute/", rec.Header().Get("Location"))
}

func TestAceptarNombresNuevos_ElSlashFinalConElNombreViejoNoCambia(t *testing.T) {
	rec := servirConSlash(t, http.MethodGet, "/workfloo/")

	assert.Equal(t, http.StatusMovedPermanently, rec.Code)
	assert.Equal(t, "/workfloo", rec.Header().Get("Location"))
}

func TestAceptarNombresNuevos_UnRedirectAlMismoPathViejoNoSeTraduce(t *testing.T) {
	rec := servirConSlash(t, http.MethodGet, "/solicitudes/destino")

	assert.Equal(t, http.StatusPermanentRedirect, rec.Code)
	assert.Equal(t, "/workfloo/destino?x=1", rec.Header().Get("Location"))
}

func TestAceptarNombresNuevos_DejaPasarElFlush(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/workfloo/stream", func(c *gin.Context) {
		c.String(http.StatusOK, "a")
		c.Writer.Flush()
	})
	rec := httptest.NewRecorder()
	rutas.AceptarNombresNuevos(engine.Handler()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/solicitudes/stream", nil))

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, rec.Flushed)
}
