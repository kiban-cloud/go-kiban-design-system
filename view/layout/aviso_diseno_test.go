package layout_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kiban-cloud/go-kiban-design-system/view/layout"
)

const avisoID = `id="kiban-aviso-diseno"`

func TestLayout_AvisoDelDisenoNuevo(t *testing.T) {
	t.Run("pendiente en el diseño de siempre: aviso con probar y seguir", func(t *testing.T) {
		body := renderLayout(t, flags(layout.FlagShellFlamboyantSwitch, layout.FlagAvisoNuevoDiseno), flamboyantCfg())
		assert.Contains(t, body, avisoID)
		assert.Contains(t, body, "kiban estrena diseño")
		assert.Contains(t, body, "15 de diciembre de 2026")
		assert.Contains(t, body, "Seguir con el actual")
		assert.Contains(t, body, "data-kiban-aviso-cerrar")
	})
	t.Run("sin la bandera del aviso no sale", func(t *testing.T) {
		body := renderLayout(t, flags(layout.FlagShellFlamboyantSwitch), flamboyantCfg())
		assert.NotContains(t, body, avisoID)
	})
	t.Run("sin el diseño nuevo para la compañía no sale", func(t *testing.T) {
		body := renderLayout(t, flags(layout.FlagAvisoNuevoDiseno), flamboyantCfg())
		assert.NotContains(t, body, avisoID)
	})
	t.Run("en el diseño nuevo no sale", func(t *testing.T) {
		body := renderLayout(t, flags(layout.FlagShellFlamboyant, layout.FlagShellFlamboyantSwitch, layout.FlagAvisoNuevoDiseno), flamboyantCfg())
		assert.NotContains(t, body, avisoID)
	})
	t.Run("con el aviso en pantalla no se pide el modal de novedades", func(t *testing.T) {
		body := renderLayout(t, flags(layout.FlagShellFlamboyantSwitch, layout.FlagAvisoNuevoDiseno, layout.FlagNovedades), flamboyantCfg())
		assert.NotContains(t, body, layout.NovedadesModalPath)
		body = renderLayout(t, flags(layout.FlagShellFlamboyantSwitch, layout.FlagNovedades), flamboyantCfg())
		assert.Contains(t, body, layout.NovedadesModalPath)
	})
}

func TestLayout_ElCambioDeDisenoVaEnLaTopbarYNoEnElMenu(t *testing.T) {
	body := renderLayout(t, flags(layout.FlagShellFlamboyantSwitch), flamboyantCfg())
	i := strings.Index(body, `data-kiban-menu="topbar-user-menu"`)
	assert.NotEqual(t, -1, i)
	assert.Contains(t, body[:i], `data-kiban-ui="flamboyant"`, "la pastilla está antes del menú del avatar")
	assert.Contains(t, body, "Nuevo diseño disponible")
	assert.NotContains(t, body[i:strings.Index(body[i:], "</header>")+i], `data-kiban-ui=`, "el menú del avatar ya no lo lleva")

	fs := shell(t, renderLayout(t, flags(layout.FlagShellFlamboyant, layout.FlagShellFlamboyantSwitch), flamboyantCfg()))
	assert.Contains(t, fs, `data-kiban-ui="clasico"`)
	assert.NotContains(t, fs[strings.Index(fs, "usr-pop"):], `data-kiban-ui=`, "el menú del avatar flamboyant ya no lo lleva")
}
