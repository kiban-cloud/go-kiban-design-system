package layout_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/kiban-cloud/go-kiban-design-system/view/ambiente"
	"github.com/kiban-cloud/go-kiban-design-system/view/feature"
	"github.com/kiban-cloud/go-kiban-design-system/view/flamboyant"
	"github.com/kiban-cloud/go-kiban-design-system/view/layout"
)

func TestSelectorGlobal(t *testing.T) {
	declarado := &layout.SandboxToggle{Enabled: true, ToggleHref: "/propio?tab=a"}
	for _, tc := range []struct {
		name   string
		modo   *ambiente.Modo
		toggle *layout.SandboxToggle
		href   string // vacío: sin selector
		header string
	}{
		{"pantalla sin selector propio, en producción",
			&ambiente.Modo{Disponible: true, URL: "/kiban-cloud/?a=1"}, nil, "/kiban-cloud/?a=1&amp;sandbox=true", "produccion"},
		{"pantalla sin selector propio, en sandbox",
			&ambiente.Modo{Disponible: true, Sandbox: true, URL: "/kiban-cloud/?sandbox=true"}, nil, "/kiban-cloud/?sandbox=false", "sandbox"},
		{"el selector de la herramienta conserva su destino",
			&ambiente.Modo{Disponible: true, Sandbox: true, URL: "/otra"}, declarado, "/propio?sandbox=false&amp;tab=a", "sandbox"},
		{"sin derecho de sandbox no hay selector", &ambiente.Modo{URL: "/x"}, declarado, "", "produccion"},
		{"sin el flag, el de la herramienta tal cual", nil, declarado, "/propio?tab=a", ""},
	} {
		for shell, ctx := range map[string]context.Context{
			"flamboyant": feature.Enable(context.Background(), flamboyant.Flag), "de antes": context.Background(),
		} {
			t.Run(tc.name+", shell "+shell, func(t *testing.T) {
				if tc.modo != nil {
					ctx = ambiente.Con(ctx, *tc.modo)
				}
				html := renderLayout(t, ctx, layout.Config{SandboxToggle: tc.toggle})
				if tc.href == "" {
					assert.NotContains(t, html, `class="mode-seg`)
					assert.NotContains(t, html, `role="switch"`)
				} else {
					assert.Contains(t, html, `href="`+tc.href+`"`)
				}
				if tc.header == "" {
					assert.NotContains(t, html, ambiente.Header)
				} else {
					assert.Contains(t, html, `hx-headers="{&#34;X-Kiban-Ambiente&#34;:&#34;`+tc.header+`&#34;}"`)
				}
			})
		}
	}
}
