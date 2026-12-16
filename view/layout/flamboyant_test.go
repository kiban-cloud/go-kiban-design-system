package layout_test

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fsi18n "github.com/kiban-cloud/go-kiban-fullstack/pkg/i18n"

	"github.com/kiban-cloud/go-kiban-design-system/view/drawer"
	"github.com/kiban-cloud/go-kiban-design-system/view/feature"
	"github.com/kiban-cloud/go-kiban-design-system/view/icons"
	"github.com/kiban-cloud/go-kiban-design-system/view/layout"
)

func flamboyantCfg() layout.Config {
	return layout.Config{
		Title:        "Clientes",
		ProjectName:  "crm",
		SectionLabel: "clientes",
		User:         layout.User{Name: "Ana Pérez", Email: "ana@kiban.com"},
		SpaceID:      "space-123456",
		LogoutAction: "/crm/logout",
		ToolKey:      "customers",
		Tools:        []layout.Tool{{Key: "customers", Label: "CRM", Href: "/crm/customers", Icon: icons.BookOpen}},
	}
}

func renderLayout(t *testing.T, ctx context.Context, cfg layout.Config) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, layout.Layout(cfg).Render(ctx, &buf))
	return buf.String()
}

// shell recorta el HTML del shell flamboyant (desde fs-root hasta su primer
// <script>): Base trae CSS y JS compartidos que mencionan clases y textos de
// los dos shells.
func shell(t *testing.T, body string) string {
	t.Helper()
	i := strings.Index(body, `class="fs-root"`)
	require.NotEqual(t, -1, i, "no se pintó el shell flamboyant")
	j := strings.Index(body[i:], "<script")
	require.NotEqual(t, -1, j)
	return body[i : i+j]
}

func flags(names ...string) context.Context {
	return feature.Enable(context.Background(), names...)
}

func TestLayout_SinBanderasPintaElShellActual(t *testing.T) {
	body := renderLayout(t, context.Background(), flamboyantCfg())

	assert.Contains(t, body, `id="topbar-user-menu-trigger"`)
	assert.NotContains(t, body, `class="fs-root"`)
	assert.NotContains(t, body, `data-kiban-ui=`)
}

func TestLayout_ConLaBanderaPintaElShellFlamboyant(t *testing.T) {
	body := renderLayout(t, flags(layout.FlagShellFlamboyant), flamboyantCfg())

	assert.Contains(t, body, `class="fs-root"`)
	assert.NotContains(t, body, `id="topbar-user-menu-trigger"`)
}

func TestLayout_ElSwitchSoloApareceConSuBandera(t *testing.T) {
	sinSwitch := renderLayout(t, flags(layout.FlagShellFlamboyant), flamboyantCfg())
	assert.NotContains(t, sinSwitch, `data-kiban-ui=`)
}

func TestLayout_ShellActualOfreceProbarElNuevo(t *testing.T) {
	body := renderLayout(t, flags(layout.FlagShellFlamboyantSwitch), flamboyantCfg())

	assert.Contains(t, body, `data-kiban-ui="flamboyant"`)
	assert.Contains(t, body, "Probar el nuevo diseño")
	assert.NotContains(t, body, `class="fs-root"`)
}

func TestLayout_ShellFlamboyantOfreceVolverAlActual(t *testing.T) {
	body := renderLayout(t, flags(layout.FlagShellFlamboyant, layout.FlagShellFlamboyantSwitch), flamboyantCfg())

	assert.Contains(t, body, `data-kiban-ui="clasico"`)
	assert.Contains(t, body, "Volver al diseño actual")
}

func TestLayout_ElSwitchEscribeLaCookieDelMiddleware(t *testing.T) {
	body := renderLayout(t, context.Background(), flamboyantCfg())

	assert.Contains(t, body, "'"+layout.UICookie+"='")
}

func TestFlamboyant_TextosSiguenElIdiomaDelRequest(t *testing.T) {
	ctx := fsi18n.WithLanguage(flags(layout.FlagShellFlamboyant, layout.FlagShellFlamboyantSwitch), "en")
	body := shell(t, renderLayout(t, ctx, flamboyantCfg()))

	for _, en := range []string{"Pending", "Sign out", "Search spaces", "Back to the current design", `data-fs-i18n-collapse="Collapse menu"`, `data-fs-months="Jan,Feb,`} {
		assert.Contains(t, body, en)
	}
	for _, es := range []string{"Pendientes", "Cerrar sesi", "Buscar espacio", "Volver al dise"} {
		assert.NotContains(t, body, es)
	}
}

func TestFlamboyant_DesarrolladoresSoloConHrefEnDocs(t *testing.T) {
	ctx := flags(layout.FlagShellFlamboyant)
	cfg := flamboyantCfg()

	assert.NotContains(t, shell(t, renderLayout(t, ctx, cfg)), "Desarrolladores")

	cfg.Docs = layout.DocsMenu(ctx, layout.DocsOptions{DevelopersHref: "/kiban-cloud/developers"})
	body := shell(t, renderLayout(t, ctx, cfg))
	assert.Contains(t, body, "Desarrolladores")
	assert.Contains(t, body, `href="/kiban-cloud/developers"`)
}

func TestFlamboyant_DocsExtraDebajoDeDesarrolladores(t *testing.T) {
	ctx := flags(layout.FlagShellFlamboyant)
	cfg := flamboyantCfg()
	docs := layout.DocsMenu(ctx, layout.DocsOptions{DevelopersHref: "/kiban-cloud/developers"})
	extra := layout.Tool{Key: "mock-server", Label: "Mock server", Href: "https://develop.example/kiban-mock/_console", NewTab: true, FlamboyantIcon: "server"}
	cfg.Docs = append(docs[:len(docs)-1:len(docs)-1], extra, docs[len(docs)-1])

	body := shell(t, renderLayout(t, ctx, cfg))
	dev := strings.Index(body, "Desarrolladores")
	mock := strings.Index(body, ">Mock server<")
	cons := strings.Index(body, "Consultor")
	require.True(t, dev >= 0 && mock >= 0 && cons >= 0, "faltan entradas")
	assert.Less(t, dev, mock)
	assert.Less(t, mock, cons)
	assert.Regexp(t, `<a href="https://develop.example/kiban-mock/_console" target="_blank"`, body)
}

func TestFlamboyantModulo_NombreSegunIdioma(t *testing.T) {
	es, icon, ok := layout.FlamboyantModulo(context.Background(), "crm")
	require.True(t, ok)
	assert.Equal(t, "CRM", es)
	assert.Equal(t, "contact", icon)

	en, _, _ := layout.FlamboyantModulo(fsi18n.WithLanguage(context.Background(), "en"), "rekon")
	assert.Equal(t, "Payments", en)

	_, _, ok = layout.FlamboyantModulo(context.Background(), "otra")
	assert.False(t, ok)
}

func TestFlamboyantFecha_MesDelIdioma(t *testing.T) {
	d := time.Date(2026, time.August, 28, 9, 5, 0, 0, time.UTC)

	assert.Equal(t, "28 ago 2026 09:05", layout.FlamboyantFecha(context.Background(), d, true))
	assert.Equal(t, "28 Aug 2026", layout.FlamboyantFecha(fsi18n.WithLanguage(context.Background(), "en"), d, false))
}

func TestLocales_MismasClavesEnLosDosIdiomas(t *testing.T) {
	keys := func(path string) []string {
		b, err := os.ReadFile(path)
		require.NoError(t, err)
		var out []string
		for _, m := range regexp.MustCompile(`(?m)^"([^"]+)"\s*=`).FindAllStringSubmatch(string(b), -1) {
			out = append(out, m[1])
		}
		sort.Strings(out)
		return out
	}
	assert.Equal(t, keys("locales/es.toml"), keys("locales/en.toml"))
}

func TestModuleTile_ColorDelModuloOGris(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, layout.ModuleTile("rekon", 36, false).Render(context.Background(), &buf))
	assert.Contains(t, buf.String(), "#8000FF")
	assert.Contains(t, buf.String(), "<svg")

	buf.Reset()
	require.NoError(t, layout.ModuleTile("rekon", 36, true).Render(context.Background(), &buf))
	assert.NotContains(t, buf.String(), "#8000FF", "dim lo pinta en gris")

	buf.Reset()
	require.NoError(t, layout.ModuleIcon("klin").Render(context.Background(), &buf))
	assert.Contains(t, buf.String(), "<svg")
	assert.NotContains(t, buf.String(), "#00A884", "el color lo pone la pestaña")
	assert.Equal(t, "#00A884", layout.FlamboyantModuloColor("klin"))
}

func TestBase_ConfirmacionYDropzone(t *testing.T) {
	body := renderBase(t, layout.Config{Title: "T", ProjectName: "kiban"})

	assert.Contains(t, body, "htmx:confirm")
	assert.Contains(t, body, "data-kiban-confirm-title")
	assert.Contains(t, body, "issueRequest(true)")
	assert.Contains(t, body, "[data-kiban-dropzone-file]")
}

// Lo que pide la confirmación del proto: singular con uno solo, un nombre
// fijo cuando no hay casillas (borrar desde el panel) y «y N más».
func TestBase_ConfirmacionComoElProto(t *testing.T) {
	body := renderBase(t, layout.Config{Title: "T", ProjectName: "kiban"})

	assert.Contains(t, body, "data-kiban-confirm-title-one")
	assert.Contains(t, body, "data-kiban-confirm-ok-one")
	assert.Contains(t, body, "data-kiban-confirm-item")
	assert.Contains(t, body, "data-kiban-confirm-more")
	assert.Contains(t, body, "[&>li]:my-0.5", "renglones separados como kp-dg-list")
	assert.Contains(t, body, "w-[min(540px,calc(100%-32px))]", "ancho de la caja .fsp-guard")
	assert.Contains(t, body, `<div class="ml-12 mt-5`, "las acciones empiezan bajo el texto, no bajo el ícono")
}

// Los paneles se van animados (como entran) y abren al instante: el
// disparador con data-kiban-panel-open muestra una hoja de carga con CSS
// propio (sin esperar a que Tailwind genere clases) mientras llega el panel.
// «Seleccionar los N que coinciden»: el botón, el modo en el campo oculto y
// la confirmación que cuenta el total.
func TestBase_SeleccionarLosQueCoinciden(t *testing.T) {
	body := renderBase(t, layout.Config{Title: "T", ProjectName: "kiban"})

	assert.Contains(t, body, "[data-kiban-bulk-matching]")
	assert.Contains(t, body, "[data-kiban-bulk-all]")
	assert.Contains(t, body, "kibanBulkMatching(btn.form)", "la confirmación cuenta todos los que coinciden")
}

// El menú de filtros del proto: buscador, «Seleccionar todos» y «Limpiar».
func TestBase_MenuDeFiltros(t *testing.T) {
	body := renderBase(t, layout.Config{Title: "T", ProjectName: "kiban"})

	assert.Contains(t, body, "[data-kiban-filter-q]")
	assert.Contains(t, body, "[data-kiban-filter-all], [data-kiban-filter-none]")
	assert.Contains(t, body, "[data-kiban-filter-none]')")
	assert.Contains(t, body, "normalize('NFD')", "busca sin acentos")
}

func TestBase_PanelSalidaAnimadaYAperturaAlInstante(t *testing.T) {
	body := renderBase(t, layout.Config{Title: "T", ProjectName: "kiban"})

	assert.Contains(t, body, "@keyframes kiban-panel-out")
	assert.Contains(t, body, "[data-kiban-panel][data-closing] > [role=dialog]")
	assert.Contains(t, body, "data-kiban-panel-open")
	assert.Contains(t, body, ".kiban-panel-ph")
	assert.Contains(t, body, "[data-kiban-panel][data-instant]:not([data-closing]) > [role=dialog]", "el panel que reemplaza la hoja no vuelve a deslizarse, pero sí sale")
	assert.Contains(t, body, "'"+drawer.ClosePanelEvent+"'", "el servidor puede cerrar el panel con HX-Trigger")
	assert.Contains(t, body, "prefers-reduced-motion: reduce) { [data-kiban-panel] [role=dialog]")
}

// Un doble clic en la fila que abre un panel: el primer clic lo abre y el
// segundo cae en el fondo (la hoja de carga o el panel ya llegado). Ese
// segundo clic (event.detail > 1) no debe cerrarlo.
func TestBase_PanelNoSeCierraConElSegundoClicDeUnDobleClic(t *testing.T) {
	body := renderBase(t, layout.Config{Title: "T", ProjectName: "kiban"})

	assert.Contains(t, body, "function kibanPanelBackdropClick(e)", "el fondo decide si un clic lo cierra")
	assert.Contains(t, body, "return e.detail > 1;", "el segundo clic de un doble clic no cuenta")
	assert.Contains(t, body, "ph.querySelector('.kiban-panel-ph-bg').addEventListener('click', function (ev) { if (kibanPanelBackdropClick(ev)) return;", "tampoco en la hoja de carga")
}

// SubAction: el botón principal arriba del sub-nav, sólo en el shell
// flamboyant y sólo si viene.
func TestFlamboyant_SubAction(t *testing.T) {
	cfg := flamboyantCfg()
	cfg.SubItems = []layout.SubItem{{Key: "list", Label: "Clientes", Href: "/crm/customers"}}
	assert.NotContains(t, shell(t, renderLayout(t, flags(layout.FlagShellFlamboyant), cfg)), "fs-sub-cta")

	cfg.SubAction = &layout.SubAction{Label: "Nueva ejecución", Href: "/workfloo/nueva"}
	body := shell(t, renderLayout(t, flags(layout.FlagShellFlamboyant), cfg))
	assert.Contains(t, body, `class="fs-sub-cta"`)
	assert.Contains(t, body, "Nueva ejecución")
	assert.Contains(t, body, "data-nav-loader", "sin Attrs navega con el loader")
	assert.NotContains(t, renderLayout(t, context.Background(), cfg), `class="fs-sub-cta"`, "el shell de siempre lo ignora")
}

// Menú del avatar: cada renglón con el ícono que pide la herramienta; sin
// ícono o con uno que no existe, el de usuario. Novedades lleva el suyo.
func TestLayout_MenuDelAvatarConIconos(t *testing.T) {
	cfg := flamboyantCfg()
	cfg.UserMenuItems = []layout.UserMenuItem{
		{Label: "Facturación", Href: "/kiban-cloud/billing", Icon: "receipt"},
		{Label: "Usuarios", Href: "/kiban-cloud/users", Icon: "users"},
		{Label: "Perfil", Href: "/kiban-cloud/profile"},
		{Label: "Otro", Href: "/otro", Icon: "no-existe"},
	}
	menu := shell(t, renderLayout(t, flags(layout.FlagShellFlamboyant, layout.FlagNovedades), cfg))

	icono := func(href string) string {
		i := strings.Index(menu, `href="`+href+`" role="menuitem"`)
		require.NotEqual(t, -1, i, href)
		j := strings.Index(menu[i:], "</a>")
		return menu[i : i+j]
	}
	const usuario = `<circle cx="12" cy="8" r="5"/>`
	assert.Contains(t, icono("/kiban-cloud/billing"), `<path d="M12 17.5v-11"/>`)
	assert.Contains(t, icono("/kiban-cloud/users"), `<path d="M16 3.13a4 4 0 0 1 0 7.75"/>`)
	assert.Contains(t, icono("/kiban-cloud/profile"), usuario)
	assert.Contains(t, icono("/otro"), usuario)
	assert.Contains(t, icono(layout.NovedadesPath), `<path d="M20 3v4"/>`)
}

// Con foto de perfil, el avatar del encabezado y el del menú la pintan
// encima de las iniciales; sin foto, solo iniciales.
func TestFlamboyant_FotoDePerfilEnElAvatar(t *testing.T) {
	cfg := flamboyantCfg()
	cfg.User.Picture = "/kiban-cloud/avatar/u1?v=abc"
	body := shell(t, renderLayout(t, flags(layout.FlagShellFlamboyant), cfg))
	assert.Equal(t, 2, strings.Count(body, `<img src="/kiban-cloud/avatar/u1?v=abc" alt="" onerror="this.remove()">`), "botón del menú y cabecera del menú")
	assert.Contains(t, body, `>A<img`, "la inicial queda debajo, por si la foto no carga")

	sinFoto := shell(t, renderLayout(t, flags(layout.FlagShellFlamboyant), flamboyantCfg()))
	assert.NotContains(t, sinFoto, "/kiban-cloud/avatar/")
}
