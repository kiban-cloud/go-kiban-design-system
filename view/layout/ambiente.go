package layout

import (
	"context"
	"net/url"
	"strconv"

	"github.com/a-h/templ"

	"github.com/kiban-cloud/go-kiban-design-system/view/ambiente"
)

// conAmbiente hace global el selector Producción | Sandbox (view/ambiente): sale
// en toda pantalla de quien puede usar sandbox en la herramienta, declare o no
// Config.SandboxToggle, y su enlace lleva siempre el ambiente al que cambia.
func conAmbiente(ctx context.Context, cfg Config) Config {
	m, ok := ambiente.De(ctx)
	if !ok {
		return cfg
	}
	if !m.Disponible {
		cfg.SandboxToggle = nil
		return cfg
	}
	t := SandboxToggle{ToggleHref: m.URL}
	if cfg.SandboxToggle != nil {
		t = *cfg.SandboxToggle
	}
	t.Enabled = m.Sandbox
	if u, err := url.Parse(t.ToggleHref); err == nil {
		q := u.Query()
		q.Set("sandbox", strconv.FormatBool(!t.Enabled))
		u.RawQuery = q.Encode()
		t.ToggleHref = u.String()
	}
	cfg.SandboxToggle = &t
	return cfg
}

// ambienteAttrs manda el ambiente de la página en sus peticiones htmx.
func ambienteAttrs(ctx context.Context) templ.Attributes {
	m, ok := ambiente.De(ctx)
	if !ok {
		return nil
	}
	return templ.Attributes{"hx-headers": `{"` + ambiente.Header + `":"` + ambiente.Nombre(m.Sandbox) + `"}`}
}
