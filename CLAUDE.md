# CLAUDE.md — go-kiban-design-system

Sistema de diseño compartido entre los proyectos kiban basados en HTMX + templ (rekon, crm, futuros). Provee componentes templ reusables, helpers de form binding, middlewares HTMX, y la shell de layout (sidebar, topbar, slide animation entre niveles 1/2 estilo GCP).

Este paquete **hereda** las reglas core compartidas con todos los proyectos Kiban (logging centralizado, manejo de errores, convenciones de tests) + agrega las específicas de abajo.

@../go-kiban-fullstack/CLAUDE.md

## Cuándo usar este paquete

**SIEMPRE** que vayas a crear un componente UI (templ, HTML, HTMX, CSS) en rekon o crm:

1. **Busca aquí primero.** Si el componente ya existe, importalo y úsalo.
2. **Si no existe pero tiene sentido reusar entre proyectos**, créalo en este paquete y consúmelo desde el proyecto.
3. **Sólo lo realmente específico** de un proyecto (vistas de páginas individuales, request structs, controllers, lógica de negocio) vive en el repo de ese proyecto.

## Cuándo NO

- Lógica de negocio, controllers HTTP, repositorios, usecases, modelos de dominio.
- Vistas de páginas concretas (ej. la página "lista de clientes" de crm).
- Configuración runtime de un proyecto.
- Cualquier cosa que no sea reutilizable entre proyectos.

## Módulo y dependencias

- **Módulo Go**: `github.com/kiban-cloud/go-kiban-design-system`
- **Versión Go**: 1.24+ (para el `tool` directive en `go.mod`).
- **Stack runtime**: templ + Gin + HTMX (CDN) + Tailwind (CDN, con tokens kiban en `view/layout/base.templ`) + intl-tel-input (CDN). Sin daisyUI por ahora — los componentes son hand-rolled con primitives de Tailwind.
- **Sin assets locales**. Todo lo externo (HTMX, intl-tel-input, Chart.js si fuera necesario) se carga vía CDN, pinned a versión específica.

## Estructura

```
view/
  render.go             Render(c, status, component) — emite text/html, idéntico en todos los consumidores
  layout/               shell HTML completa — dos shells: customer-facing Layout (Topbar + IconRail + SubNav) y AdminLayout (topbar + breadcrumbs, sin multi-tool nav)
    base.templ          <!doctype>, <head> con scripts/CSS, <body>, JS global (sidebar level switching, tooltips, intl-tel-input init, htmx, overlay/menu/nav-loader runtime). Carga la extensión htmx response-targets, monta `hx-ext="response-targets"` + `#global-error-banner` en el <body>, y limpia feedback (data-error-type/data-success-type) en htmx:beforeRequest — la infraestructura cliente del patrón htmxerror.
    types.go            Config, AdminConfig, User, Tool, SubItem, NavSection
    nav.templ           Topbar, IconRail (nivel 1), SubNav (nivel 2) — usados por Layout
    admin.templ         AdminLayout — topbar minimal con horizontal nav + user menu, breadcrumbs strip opcional
    icons.templ         (alternativa: ver view/icons/)
  avatar/               Circular profile picture con fallback de iniciales — usado por AdminLayout user menu
  breadcrumbs/          Breadcrumbs(items) — nav trail con separador "/", último item no-clickeable
  icons/                set compartido de iconos SVG (currentColor stroke)
  logo/                 marcas de marca kiban (SVG multi-color fill, paleta de marca baked-in; NO colorables vía text-*) — usadas por las dos shells de layout
  input/                text, password, number, phone (intl-tel-input wrapper), select, checkbox, checkbox_card, toggle, radio_card, textarea, hidden, date, month, file
  button/               Button(Options) — variant via Options.Variant; renders <button> or <a> (when Href set); Group + RenderGroup for footer/bar rows
  card/                 Card (chrome wrapper) + Section (sub-section divider)
  chip/                 Atomic chip pill — label, optional remove button, variants
  file_chip_input/      File input paired with chips (DataTransfer add/remove, invalid-flag)
  badge/                Variant (generic) + Status (shared code lookup) + VariantForCode helper
  flash/                Banner (generic) + Success / Error / Warning / Info wrappers
  accountblocked/       pantalla completa de cuenta de facturación suspendida/inactiva (Page + KindFor + bundle es/en propio); la sirve middleware/authcookie
  errormsg/             fragmentos de error HTMX (Banner/Validation/NotFound/Unauthorized/Forbidden) que respaldan el patrón htmxerror
  table/                Table (chrome) + Row (helper) + BulkActionBar (Tailwind group-has visibility) + Pagination + EmptyState
  drawer/               SidePanel (slide-in) + Modal (centered) + Confirm (preset). FooterActions reuse button.Group; open/close via window.kibanOpenOverlay / kibanCloseOverlay; Escape closes topmost visible.
  menu/                 Kebab-style action dropdown — icon trigger + panel of <button role="menuitem"> rows. Single-active behaviour (open one closes others); JS in base.templ.
  spinner/              loading indicator (CSS class `.ds-spinner` in base.templ)
  tooltip/              CSS tooltip (`data-tooltip="…"` in base.templ)
  tabs/                 in-page tabs — Strip (anchor-nav, underline style) + Panel/Body (CSS-only switching for pre-rendered tab bodies)
  detail_row/           label/value list pair — Row (single) + List (wraps multiple rows in a `<dl>`)
  stepper/              horizontal multi-stage progress (numbered dots + connectors; statuses: complete/active/incomplete)
  timeline/             vertical event timeline (status-coloured dot + label + optional date)
  comment_input/        textarea + chip-style file uploader + submit, all in one composition (used by klin's delivery comments; designed to be reused by future comment flows)
  feature/              Block(name) / Replace(name, before, after) — lo que depende de una funcionalidad todavía apagada (feature flag en producción, selector de fase + modo Comparar en kiban-proto); banderas en el contexto del request vía feature.With
  jsonviewer/           nested-accordion JSON viewer (object/array tree with per-node expand + master "Expandir todo"); native `<details>` for individual toggles, tiny JS only for the master button

binding/                form_binding.FieldErrors() — traduce validator errors → map[formField]mensaje en español
middleware/
  authcookie/           cookie auth (kiban_session + kiban_space_id), redirige a /login en caso de fallo, HX-Redirect para HTMX; con la cuenta suspendida/inactiva corta con 403 y la pantalla de view/accountblocked (HX-Refresh para HTMX)
  rutas/                el módulo sirve sus páginas con el nombre nuevo (/solicitudes, /pagos, /fuentes, /cumplimiento) además del viejo
htmx/                   helpers Go: IsRequest, Redirect, TriggerName
htmxerror/              wiring del patrón de errores HTMX: Setup + Respond + WithFormFallback + sentinels canónicos (re-exporta go-kiban-fullstack para que el consumidor no lo importe directo)
```

> Subpaquetes en **singular** cuando representan un tipo (`input`, `button`, `card`, `drawer`, `flash`, `spinner`, `tooltip`).
> Subpaquetes en **plural** cuando agrupan varios items (`icons`, `tabs`).

## Catálogo de componentes

Estado: `[done]` = implementado, `[planned]` = pendiente. Cuando implementes uno, actualiza esta tabla.

### Layout & navegación (`view/layout/`)

| Componente | Estado | Notas |
|---|---|---|
| `view.Render(c, status, component)` | done | En `view/render.go`. Consumido por crm + rekon. |
| `layout.Config` | done | Struct con Title, ProjectName, SectionLabel, User, SpaceID, ShellURL, LogoutAction, ToolKey, ActiveKey, Tools, Docs, SubItems. **`TopbarExtra templ.Component`** (opt-in): se renderiza en la topbar entre el toggle de sandbox y el botón Developers; el proyecto dueño pone el markup y sus rutas (kiban-proto: su selector de fase). Nil = nada. Cada proyecto crea un type alias local (`view_layout.PageData = layout.Config`) y un `enrich(data)` que añade los campos fijos (Tools, etc.) antes de pasar a `Layout`. **`CustomStylesheetHref string`** (opt-in): cuando no está vacío, `Base` emite un `<link rel="stylesheet">` como ÚLTIMA entrada del `<head>` para override de tokens/estilos — theming per-client (ej. el CSS por tenant del portal cliente de workfloo). El consumidor sirve el stylesheet (típicamente una ruta que streamea el CSS guardado); vacío = sin link. |
| `layout.Layout(cfg)` | done | Shell completa: HTML, head, scripts, topbar, sub-nav (siempre visible) + tools rail (toggleable), main content. Con la bandera `layout.FlagShellFlamboyant` prendida pinta el shell flamboyant (`flamboyant.templ`/`.go`, assets en `flamboyant/`); apagada, el de siempre. Mismo `Config` para los dos. |
| Shell flamboyant | done | El rediseño que viene de kiban-proto: lockup kiban, espacio como migaja con buscador, selector Producción \| Sandbox, menú lateral de una palabra por módulo con Pendientes arriba (panel del 50 %), pilar del módulo. Textos en `locales/` (`shell.*`); los que arma `flamboyant/shell.js` llegan por `data-fs-i18n-*` del `fs-root`, y los meses de `fechas.js` por `data-fs-months`. Desarrolladores sigue la regla de `DocsMenu`: sólo con Href en `cfg.Docs`. `FlamboyantModulo(ctx, key)` y `FlamboyantFecha(ctx, t, conHora)` para las vistas que se pintan dentro. El contenido va con relleno `p-4 md:p-8`. Con el shell flamboyant `Base` carga además el peso 600 de Be Vietnam Pro (`font-semibold` de títulos de tarjeta, píldoras y antetítulos; sin él el navegador lo pinta con el 700). |
| Switch de diseño | done | En la topbar de los dos shells y de `AdminLayout` (`switchDiseno`, `view/layout/aviso_diseno.go`), visible con `layout.FlagShellFlamboyantSwitch`, justo a la izquierda del avatar (kiban-proto#135); ya no va en el menú del avatar. En el diseño de siempre es la pastilla «Nuevo diseño disponible · Probarlo» (sólo ícono en celular); en el nuevo, «Volver al diseño actual». Escribe la cookie `layout.UICookie` (`kiban_ui` = `flamboyant` \| `clasico`, path `/`), la manda a kiban cloud (`POST layout.UIPreferencePath`, para guardarla en el usuario; si falla, sigue), borra la del aviso, vacía el cache de historial de htmx y recarga. La lee `middleware/authcookie`. Diseño de kiban-proto#133. |
| Aviso del diseño nuevo | done | Modal del shell de siempre y de `AdminLayout` (`avisoNuevoDiseno`) con la bandera `layout.FlagAvisoNuevoDiseno`: la prende `middleware/authcookie` cuando la compañía tiene `SHELL_FLAMBOYANT`, el usuario no está en el diseño nuevo y existe la cookie de sesión `layout.AvisoCookie` (`kiban_aviso_diseno=1`, la pone kiban cloud en cada login, sin HttpOnly). «Probar el nuevo diseño» cambia como el switch; la ×, «Seguir con el actual» y Escape borran la cookie en el navegador, así que vuelve en el siguiente login. Mientras está en pantalla no se pide el modal de novedades. Texto con la fecha en `shell.aviso.fecha`. Diseño de kiban-proto#133. |
| Novedades de kiban | done | Diseño de kiban-proto#89 (`view/layout/novedades.go`, `novedades.templ`). Con la bandera `layout.FlagNovedades` (la prende `middleware/authcookie` cuando la sesión trae el feature flag `NOVEDADES`, igual que `SHELL_FLAMBOYANT`), los dos shells agregan «Novedades» al final del menú del avatar (`NovedadesPath`, sin duplicarlo si la herramienta ya lo manda en `UserMenuItems`) y un cargador htmx que pide el modal de novedades a kiban cloud (`NovedadesModalPath?desde=<herramienta>`, la clave de herramienta sale de `Config.ToolKey`) y lo cuelga del `body`. Kiban cloud responde vacío si al usuario no le toca. En el changelog (`ActiveKey` = `NovedadesActiveKey`) no se pide. Textos `shell.novedades`. |
| `layout.ModuleTile(key, size, dim)` / `ModuleIcon(key)` / `FlamboyantModuloColor(key)` | done | Ícono de un módulo (customers, workfloo, link, rekon, klin, core, folo, home) en su cuadro de color, o sólo el ícono (color del texto; en una pestaña, `IconColor: FlamboyantModuloColor(key)`). `dim` lo pinta en gris. Lo usan la ficha del cliente, sus pestañas y sus estados vacíos. |
| `layout.IconTile(name, size)` | done | Un ícono del shell (`FlamboyantIcon(name)`) en el cuadro azul claro del encabezado de un panel, de `size` px, con el ícono a la mitad y trazo 2: para lo que no es un medio ni un módulo (la dispersión SPEI, un avión de papel). Se sumaron a `FlamboyantIcon` `clock`, `download`, `send` y `chevron-right` (el resumen de rekon). |
| `layout.InboxToggleAttrs(notificationsBaseURL)` | done | Atributos para que cualquier botón de la página abra y cierre el panel «Pendientes» del shell flamboyant, como la campana del menú (`data-fs-inbox-toggle` + `hx-get <base>/dropdown` a `#fs-inbox-list`). Vacío usa `DefaultNotificationsBaseURL`. Lo usa el «N por revisar» de `hero.Cycle`. |
| `Config.SubAction` (`layout.SubAction`) | done | Portado de kiban-proto (workfloo flamboyant). Botón principal a todo lo ancho arriba del sub-nav del shell flamboyant («Nueva ejecución»): navega a `Href` con el nav-loader, o `Attrs` lo vuelve un disparador htmx. El `SubNav` de siempre lo ignora. `FlamboyantIcon` suma los íconos de workfloo (`play`, `workflow`, `git-branch`, `split`, `trophy`…). |
| `layout.DocsMenu(ctx, opts)` | done | **El menú inferior del rail**, en `view/layout/docs.go`: Knowledge Center, Documentación API, Desarrolladores y Consultoría. Antes cada backend re-declaraba la lista en su propio `Docs(ctx)` — los mismos hrefs seis veces, con tres esquemas de clave i18n y dos repos con "Knowledge Center" como literal Go (nunca traducía). Ahora los seis hacen `data.Docs = dslayout.DocsMenu(ctx, opts)` y un item nuevo llega a todos con un bump del DS. Las etiquetas salen de `view/layout/locales/{es,en}.toml` (bundle propio del DS; el idioma lo pone en el ctx el middleware de locale del consumidor, así que se lee solo). `DocsOptions.DevelopersHref` vacío **omite** el item — es el estado correcto donde la sección todavía no sirve, porque un link a 404 es peor que ningún link. |
| `layout.Topbar(cfg)` | done | Hamburger izquierda + logo `logo.KibanCloud` (SVG, `w-32` = 128px; **siempre** linkea a `layout.DefaultLogoHref` = `/kiban-cloud`, host-relativo y global — NO usa `ShellURL`, así ningún proyecto cablea la URL del logo) + space chip + user menu con logout. (El botón "Developers" del topbar se retiró: `Config.DevelopersURL` estaba declarado pero ningún backend lo seteaba, así que nunca se renderizó. El acceso vive ahora en el menú inferior del rail — ver `layout.DocsMenu`.) |
| Space switcher (chip) | done | El chip de espacio en `Topbar` es un dropdown clickable cuando `len(cfg.Spaces) >= 2` + `cfg.SwitchSpaceAction != ""`. Cada item es un `<form method="POST" action={SwitchSpaceAction}>` con hidden `spaceId`; el proyecto consumidor valida acceso server-side antes de setear `kiban_space_id` cookie y redirigir. Con `len(cfg.Spaces) <= 1` cae a readonly. `cfg.CurrentSpaceName` decide el label visible (fallback al SpaceID literal o "—" si nada está set). Usa el mismo `kibanToggleMenu` y outside-click handler del menu kebab. |
| User menu (avatar dropdown) | done | Topbar avatar es un dropdown clickable vía `window.kibanToggleMenu('topbar-user-menu')` (NO hover — el patrón anterior con `group-hover:block` fallaba en el gap mt-1 entre trigger y panel). Mismo data-attr + JS handler que el `view/menu` kebab; ARIA-completo (`aria-haspopup/expanded/controls`, `role="menu"`/`menuitem`). **Flamboyant**: cada `UserMenuItem` lleva su ícono (`Icon`, nombre de `FlamboyantIcon`: `receipt`, `chart-pie`, `users`…); vacío o desconocido, `user`. Novedades lleva `sparkles`. El shell de siempre no pinta íconos. |
| Notifications bell (topbar) | done | Campana + badge de no-leídas + dropdown, junto al user menu. **Opt-in** vía `Config.NotificationsBaseURL` (vacío = sin campana). El DS sólo dibuja el chrome; los datos los sirve el backend dueño de ese path (kiban-cloud). Ver "Cómo conectar el bell de notificaciones" abajo. |
| `layout.IconRail(cfg)` | done | Tools rail con `icon + label` por entrada (kiban tools + docs en la parte inferior). w-56. Hidden por defecto, slide-in cuando el hamburger está activo. Tool activo resaltado. |
| `layout.SubNav(cfg)` | done | Sub-nav siempre visible (no se oculta nunca). Items de la sección activa. Item activo resaltado. |
| `layout.AdminConfig` | done | Struct para AdminLayout: `Title`, `ProjectName`, `HomeHref`, `User`, `LogoutAction`, `NavSections`, `ActiveSection`, `Breadcrumbs`. Distinto de `Config` — no carga el modelo multi-tool (Tools/Docs/SubItems). |
| `layout.NavSection` | done | Una entrada de la nav horizontal del topbar admin: `Key`, `Label`, `Href`. `Key` matchea `AdminConfig.ActiveSection` para resaltar. |
| `layout.AdminLayout(cfg)` | done | Shell minimal para apps admin/internal: topbar (logo `logo.KibanCloud` `w-32` = 128px, **siempre** link a `DefaultLogoHref` = `/kiban-cloud` + divider + `ProjectName` como label de la app, link a `HomeHref` o fallback `DefaultLogoHref` + horizontal nav + user menu) + breadcrumbs strip opcional + main. Reusa `Base()` para el chrome HTML; los blocks JS de Base que dependen de elementos del shell customer-facing (sidebar, sub-nav) son no-ops cuando esos elementos no existen. Para apps con 2-5 secciones top-level y autenticación propia, sin multi-tool switcher. Con `FlagShellFlamboyantSwitch` prendida el menú del usuario trae el switch de diseño (`data-kiban-ui`: «Probar el nuevo diseño» / «Volver al diseño actual» según `flamboyant.On`); la app que no pasa por `middleware/authcookie` prende las banderas ella misma. |
| Admin user menu | done | Dentro de `AdminLayout` topbar: avatar + nombre como trigger de un dropdown que muestra email + form de logout. Reusa los handlers JS de `view/menu` (kibanToggleMenu/kibanCloseMenu) sin código nuevo. ID fijo `admin-user-menu`. |
| Tools rail toggle (slide) | done | CSS-only en `base.templ` con `.sidebar-rail-slot` (width 0 ↔ 14rem). El hamburger toggla el atributo booleano `data-sidebar-rail-open` en el root; JS persiste en `localStorage[<ProjectName>-sidebar-rail-open]` (key namespaceada por proyecto). **Sólo en desktop (≥ md):** el mismo hamburger cambia de comportamiento en móvil (ver "Mobile nav drawer"). |
| Mobile nav drawer (< md) | done | **Responsive del shell.** Debajo de `md` (768px) el grupo rail + sub-nav (`.sidebar-nav-group`, envuelto en `Layout`) sale del flujo y se vuelve un drawer off-canvas que entra desde la izquierda sobre el contenido, con backdrop (`[data-sidebar-backdrop]`). El hamburger del topbar (`[data-sidebar-show-tools]`) togglea `data-sidebar-mobile-open` en el root; se cierra por click en backdrop, click en cualquier link de nav, Escape, o al pasar a ≥ md. En el drawer el tools rail va siempre expandido y ambos rails se apilan a ancho completo. Todo el CSS del drawer está scoped a `@media (max-width: 767px)` → el shell desktop queda 100% intacto. El JS decide rail-toggle (desktop) vs drawer (móvil) con `matchMedia('(max-width: 767px)')`. El mobile-open **no** se persiste (un drawer abierto entre navegaciones sería confuso). El topbar además compacta en móvil: logo `w-24 md:w-32`, chip de espacio `max-w-[32vw]` + `min-w-0`, botón Developers `hidden md:inline-block`, divisor pre-avatar `hidden md:block`. |
| Navigation loader (`#nav-loader`) | done | Overlay full-screen mostrado al hacer click en cualquier `<a data-nav-loader>` (los items del tool rail lo llevan automáticamente) **y al navegar una fila de tabla `[data-href]`** (la delegación de click de `data-href` lo dispara antes del `window.location` — así toda navegación list→detail vía `table.Row(href,…)` muestra el loader sin wiring por fila). Cubre el wait del navegador mientras la siguiente página carga. Skip para clicks con modificadores, target=_blank, anchors `#…`, y links HTMX. Auto-hide via `pageshow` para no quedarse pegado en restores de bfcache. |
| Tooltip CSS (`data-tooltip`) | done | Bubble dark-ink, instant on hover/focus, ignora pointer events. CSS en `base.templ`. |
| intl-tel-input init | done | JS en `base.templ` escanea `[data-phone-input]` al DOMContentLoaded y tras cada htmx swap; sincroniza hiddens (`data-tel-cc`, `data-tel-national`) con el widget. |
| Spinner CSS (`.ds-spinner`) | done | Spinner kiban-primary, 32×32, en `base.templ`. |

#### Cómo implementar el space switcher en un proyecto consumidor

El DS sólo dibuja la UI (chip + dropdown + form HTML). La lista de espacios, la validación de acceso y el manejo de cookies son responsabilidad del proyecto consumidor. Esta sección documenta el contrato y los patrones canónicos (vistos en `crm-backend` y `rekon-backend`).

**Lo que el DS provee** — tres campos en `layout.Config` que el consumidor llena por request:

- `Spaces []SpaceOption` — opciones del dropdown (cada una `{Id, Name}`)
- `CurrentSpaceName string` — label visible del chip (fallback al `SpaceID` literal o "—" cuando vacío)
- `SwitchSpaceAction string` — URL POST a la que cada item submite (con hidden `spaceId`)

Con `len(Spaces) >= 2 && SwitchSpaceAction != ""` el chip renderiza como dropdown clickable. Con cualquier otra combinación cae al chip readonly automáticamente.

**Lo que el consumidor debe implementar** — tres piezas:

1. **Fetcher**: un struct con un método `List(auth) ([]SpaceOption, error)` que llama `GET {KIBAN_CLOUD_URL}/v1/spaces` con `Authorization: Bearer <auth.Token>`. La forma canónica es vía `service_core_kibancloud_interface.IKibanCloudService.ForwardSessionMethods(url, http.MethodGet, auth.Token, nil)` de `go-kiban`. La response decodifica como `[{id, name}, …]`. Errores del fetch propagan; el caller los swallowea (ver "Edge cases" abajo).

2. **Endpoint POST `/<tool>/spaces/switch`**: handler que (a) lee `spaceId` del form, (b) re-fetchea la lista del Fetcher y valida que el target esté incluido (defensa server-side contra forms stale o revocación de permisos mid-sesión), (c) setea cookie `kiban_space_id` con el mismo path/expiry/SameSite que el auth middleware espera, (d) redirige (usar `ds_htmx.Redirect`) al entry point del tool (`/crm/customers`, `/rekon/payments`, etc.). En falla devolver `400/403/502` según corresponda — el DS no maneja error states del switcher porque el form es submit nativo del browser.

3. **PageData wiring**: al construir el `layout.Config` por request, poblar los tres campos. Si el fetch falla, `Spaces` queda `nil`/vacío — el DS cae al chip readonly automáticamente sin romper el render de la página.

**Recetas según el estilo de DI del proyecto:**

- **Inject-tag DI** (`crm-backend`): el `PageData(c, title, activeKey, fetcher)` helper en `controller_htmx/htmx_common.go` threadea el fetcher como argumento. Cada controller declara `SpacesFetcher controller_htmx_spaces.IFetcher \`inject:""\`` y se lo pasa al helper. El `Fetcher` + `Controller` viven en `internal/controller/http/htmx/spaces/`.

- **Manual DI** (`rekon-backend`): un helper `view_layout.PopulateSpaces(cfg, auth, fetcher) Config` se llama justo después de construir el literal `view_layout.PageData{…}` en cada `renderXxx`. El fetcher entra como campo del controller via su constructor. La interfaz `view_layout.SpacesFetcher` se declara en `view_layout/spaces.go` para evitar que `view_layout` dependa del paquete del controller. El `Fetcher` + `Controller` viven en `internal/controller/http/spaces/`.

Ambos patrones son equivalentes en outcome; usar el que matchee la convención DI del proyecto, no introducir un tercero.

**Convenciones cross-project:**

- **URL del switch**: siempre `/<tool>/spaces/switch` (p.ej. `/crm/spaces/switch`, `/rekon/spaces/switch`). La constante vive en el paquete del consumidor, no acá.
- **Re-validación server-side en el switch**: obligatoria. No confiar en el `spaceId` posteado — re-fetchear la lista permitida en el handler. Un tab abierto durante revocación de permisos no debe permitir "cambiar" a un space ya inaccesible.
- **DB scoping**: para que un cambio de cookie efectivamente cambie los datos, el repo layer del proyecto debe resolver su database name a partir de `auth.SpaceId` (`<companyId>_<spaceId>` es el patrón estándar via `repository_core.GetNameDataBase`). Sin esto, la cookie cambia pero el listado no.
- **Performance**: el fetch a `/v1/spaces` corre en cada page render por default. Si la latencia se vuelve sensible, cada proyecto puede agregar caching por session token — el DS no opina. No cachear en el DS.

**Edge cases que el contrato cubre por construcción:**

- Fetcher devuelve error → `Spaces` queda vacío → DS rinde chip readonly mostrando `CurrentSpaceName` (o el `SpaceID` literal como fallback). La página renderiza normal, sin error visible al usuario.
- `auth.SpaceId` activo no aparece en la lista fetcheada → `CurrentSpaceName` queda `""` → DS muestra el ObjectId crudo. Indicador de que kiban-cloud no devolvió el space activo del usuario (config issue upstream, no bug del consumidor).
- 0 o 1 espacios en la lista → DS rinde el chip readonly automáticamente (sin chevron, sin menu).
- `SwitchSpaceAction == ""` con `Spaces` poblado → DS fuerza el chip readonly aunque haya items, como guard defensivo contra submits a string vacío.

#### Cómo conectar el bell de notificaciones

El DS dibuja la campana, el badge y el panel; **los datos los sirve el backend** (kiban-cloud es el dueño hoy). Como todos los tools kiban viven en el mismo origen, cualquier backend puede apuntar su shell al path de kiban-cloud y obtener la campana en sus propias páginas — la cookie `kiban_session` compartida autentica los requests.

**Lo que el DS provee** — dos campos en `layout.Config`:

- `NotificationsBaseURL string` — path base de los endpoints. Vacío = sin campana. Los tools lo setean a `/kiban-cloud/notifications`.
- `NotificationsUnread int` — conteo inicial del badge (para que el número sea correcto en el primer paint; el poller lo refresca después).

**Lo que el backend debe servir** bajo `NotificationsBaseURL`:

- `GET <base>/dropdown` → el fragmento de lista del panel (lazy-load al abrir).
- `GET <base>/badge` → un `<span id="kiban-notif-badge" hx-swap-oob="true">` (el DS provee `layout.NotificationBadgeOOB(count)` para emitirlo). El bell lo pollea cada 30s.
- `GET <base>` → la página completa de notificaciones (target del link "Ver todas", se abre en pestaña nueva).

**Contrato de runtime**: el badge `#kiban-notif-badge` se rinde siempre (oculto cuando 0) para que el poller y las respuestas de mark-read/unread puedan reemplazarlo vía OOB swap. El toggle leído/no-leído de cada item es responsabilidad de la página, no del dropdown.

### Iconos (`view/icons/`)

| Componente | Estado |
|---|---|
| `icons.Home`, `icons.Users`, `icons.ShoppingBag`, `icons.GitMerge`, `icons.CreditCard`, `icons.Code`, `icons.Database`, `icons.BookOpen`, `icons.FileText` | done |
| `icons.ChevronDown`, `icons.Filter`, `icons.Sort`, `icons.More`, `icons.Close`, `icons.Hamburger`, `icons.Sidebar`, `icons.Plus` | done |
| `icons.Eye`, `icons.EyeOff` | done | Paired affordance icons used by `input.Password`'s visibility toggle. Also reusable as generic "view / preview" / "hide" buttons. Sized 18×18 to match `Close`. |
| `icons.Check`, `icons.Copy`, `icons.Info`, `icons.Alert` | done | `Check` para confirmaciones breves ("copiado", "guardado") — el set no tenía ninguna palomita. `Copy` (dos hojas superpuestas) para copiar al portapapeles; `Info` (círculo con «i») para notas y aclaraciones; **distinto de `Clipboard`**, que ya está tomado como glifo del conector FORM de workfloo. 20×20. |
| `icons.Download` | done | Bandeja con flecha hacia abajo: descargar un archivo (la auditoría de NIP de klin). 20×20. |
| `icons.Lock` | done | Candado: algo que ya no se puede editar (datos y CSV final bloqueados de klin internal). 20×20. |
| `icons.Settings` | done | Standard gear/cog. Affordance for "configurar / settings / preferencias" entries (home cards, sidebar items, kebab actions). 20×20 to match navigational icons. |
| `icons.FilePlus` | done | Hoja con «+»: empezar en blanco (la plantilla vacía de un flujo). 20×20. |
| `icons.Clipboard`, `icons.GitBranch`, `icons.Cpu`, `icons.Sliders`, `icons.Clock`, `icons.Tag` | done | Workfloo connector-picker glyphs for the basic node types (FORM, RULESET, API, VARIABLES, TIMER, LABEL). `GitMerge` (decision tree) + `FileText` (document/PDF) reused for the rest. 20×20. |
| `icons.Camera`, `icons.MessageSquare`, `icons.Shield`, `icons.Plug` | done | Workfloo LINK-service family glyphs: biometrics/OCR (`Camera`), messaging/contact (`MessageSquare`), risk/PLD/blocklist (`Shield`), and the generic connector fallback (`Plug`). 20×20. |

Convención: 20×20 viewBox=24, `stroke="currentColor"`, sin fill — colorables con clases `text-…` de Tailwind. Nombres sin prefijo `Icon` (el package ya lo aporta — `icons.Home` no `icons.IconHome`).

### Logo (`view/logo/`)

Marcas de marca kiban. **Distinto de `view/icons`**: los logos son SVGs multi-color con la paleta de marca baked-in (iso azul kiban `#0047FF` sólido, wordmark negro) — **NO** son colorables vía `text-*`. Cada mark toma un argumento `class` que se aplica al `<svg>` raíz para que el caller controle el tamaño (el `viewBox` preserva el aspect ratio); pasá un height + width-auto, ej. `logo.KibanCloud("h-7 w-auto")`. Las path data se portaron 1:1 desde kds (`src/components/Logo/Logos/`). **Los fills ya NO siguen a kds**: el isotipo se pintaba con dos tonos (`#0047FF` + `#0000CC`) heredados de un export viejo, y el set definitivo corregido del brand book (2026-07-22) es de un solo tono — además `#0000CC` no está en la paleta. La fuente de verdad de color es el brand book (skill `kiban-brand`), no kds.

**El componente del logo es SVG puro, sin anchor.** El click/link lo aporta la shell de layout (`Topbar`, `AdminLayout`) envolviendo el logo en un `<a>`. El destino es **siempre** `layout.DefaultLogoHref` (`/kiban-cloud`, host-relativo → mismo link en local/dev/qa/prod sin config por entorno), global e idéntico en todos los tools — el logo NO usa `Config.ShellURL` / `AdminConfig.HomeHref`, así ningún proyecto cablea la URL del logo. (`ShellURL` sigue usándose para el prefijo de los links del icon rail; `HomeHref` para el link del label `ProjectName` en `AdminLayout`.)

| Componente | Estado | Notas |
|---|---|---|
| `logo.KibanCloud(class string)` | done | Lockup completo "kiban cloud": iso azul kiban sólido + wordmark "kiban" (negro) + "cloud" (negro 60% opacity). viewBox `0 0 384 48` (ratio 8:1). `role="img"` + `aria-label="kiban cloud"`. Usado por `layout.Topbar` y `layout.AdminLayout` con `w-32` (128px → ~16px alto). Portado de kds `Logo/Logos/KibanCloud/KibanCloud.tsx`. |

Para agregar otra mark (ej. `Kiban` sin "cloud", o variantes white/de producto como `Klin`/`Rekon`), portá el SVG de kds 1:1 a un nuevo `templ` en este package con la misma firma `(class string)` y agregá la fila acá.

### Avatar (`view/avatar/`)

Foto de perfil circular con fallback de iniciales para cuando la URL es vacía, 404 o lenta. Hoy lo usa `AdminLayout` para el user menu del topbar.

**Patrón visual sin JS**: las iniciales siempre se renderizan en el background del span; cuando `Options.Src` está seteado, el `<img>` se posiciona absoluto encima con `object-cover` full-bleed. Si la imagen 404 o tarda, las iniciales se ven naturalmente — no hay handler `onerror`, no hay fallback dinámico.

| Componente | Estado | Notas |
|---|---|---|
| `avatar.Options` | done | `Src string` (URL imagen, vacío = solo iniciales), `Name string` (deriva iniciales + aria-label default), `Size string` (`sm` 24px / `md` 32px default / `lg` 40px), `AltText string` (override opcional del aria-label, default = Name), `Shape string` (`square` para entidades: cliente, empresa; vacío = circular), `Tone string` (vacío = azul, `success` = verde; p. ej. PM y PF; `auto`, sólo flamboyant: el color sale del nombre con `AutoTint`, la misma persona del mismo color en todas las pantallas), `Ring bool` (borde blanco de 2px en el propio avatar para pilas encimadas con `-ml-1.5`: en un envoltorio estático no se ve, porque el avatar es `relative` y tapa el aro del vecino). |
| `avatar.Avatar(o Options)` | done | Renderiza `<span>` circular con `bg-kiban-primary-soft text-kiban-primary`, iniciales centradas, `<img>` opcional encima. `overflow-hidden` corta la imagen al círculo. `shrink-0` protege el tamaño dentro de flex layouts (típico en topbars/listas). **Flamboyant**: iniciales en semibold, tonos del diseño nuevo y letra al 38 % del diámetro, como el proto (24px → 9px, 32px → 12px, 40px → 15px). |
| `avatar.AutoTint(key)` | done | Fondo y color de las iniciales de `Tone: "auto"` (FNV-1a de `key` sobre la paleta de 6 del proto: azul, verde, morado, naranja, gris azulado, rojo). Público para pilas que no usan `Avatar` (el Resumen de kiban cloud). |
| `avatar.Initials(name)` | done | Helper público — devuelve hasta 2 letras mayúsculas: `"Antonio Blancas"` → `"AB"`, `"Antonio"` → `"A"`, `""` → `"?"`. Útil cuando un consumer quiere las iniciales fuera del templ (ej. server-rendered notification list que muestra el icono inicialmente). |

### Copyable (`view/copyable/`)

| Componente | Estado | Notas |
|---|---|---|
| `copyable.ID(value string)` | done | Valor monoespaciado sobre gris con ícono de copiar (ids, referencias). Componente de flamboyant, sin versión de siempre. El clic lo atiende `base.templ` (`[data-kiban-copy]`): copia al portapapeles y deja `data-copied` 1.5 s (palomita y título «Copiado»). Textos en `view/copyable/locales`. `copyable.IDWith(Options{Value, Toast})`: con `Toast` además sale un aviso flotante unos segundos («ID copiado») vía `window.kibanToast(msg)` de `base.templ` (abajo al centro, encima de paneles). |
| `copyable.Field(o FieldOptions)` | done | Valor largo de sólo lectura en su caja gris con el ícono de copiar adentro, a la derecha (el link de pago de una orden, una URL de webhook); se parte para no desbordar. `FieldOptions{Value, Label, Muted, Mono}`: `Label` es el nombre accesible del botón (vacío, «Copiar» y el valor), `Muted` gris y tachado (igual se copia), `Mono` monoespaciado. Flamboyant, mismo clic que `ID`. |
| `copyable.Inline(o InlineOptions)` | done | Valor monoespaciado chico, sin caja, con el ícono de copiar al lado: el id en el subtítulo de un panel de detalle («· ID 991ab76c…»). Toma el gris del texto que lo rodea; sólo el ícono copia. `InlineOptions{Label, Value, CopyLabel, Sep}`: `Label` va antes del valor, `Sep` pone el punto gris que lo separa de lo anterior. Flamboyant. |

### Breadcrumbs (`view/breadcrumbs/`)

Trail de navegación: lista de `{Label, Href?}` con separador "/" entre items. Items con `Href` no-vacío son links; items con `Href = ""` se renderizan como texto plano (típicamente el último, página actual).

| Componente | Estado | Notas |
|---|---|---|
| `breadcrumbs.Item` | done | `Label string`, `Href string`. Convención: el último Item tiene `Href = ""` para que se vea como página actual (`text-kiban-ink font-medium aria-current="page"`); los anteriores con `Href` actúan como links de retroceso. Items intermedios sin `Href` se permiten — útil para segmentos no-navegables. |
| `breadcrumbs.Breadcrumbs(items)` | done | `<nav aria-label="Breadcrumb">` con `<ol>` flex-wrap. Lista vacía/`nil` no emite nada (útil en páginas sin jerarquía). Texto base muted (`kiban-ink3`); active en `kiban-ink + font-medium`; separador "/" en `kiban-ink4 select-none`. |

### Inputs (`view/input/`)

Convenciones del paquete (ver godoc de `types.go` para el detalle):
- Cada control emite `id="f-<name>"` y un `<label for="f-<name>">` correspondiente. Pasá `label=""` para omitir el `<label>` (útil cuando una sección o card más prominente ya cumple ese rol — el componente no emite el tag vacío).
- `errMsg != ""` → bordes rojos + mensaje en `text-red-600` debajo del control. `errMsg == "" && hint != ""` → mensaje en `text-kiban-ink3`. Nunca aparecen los dos a la vez.
- `required` es marcador visual (asterisco rojo). HTML5 `required` se omite a propósito — la validación vive server-side.
- HTMX se inyecta vía `attrs templ.Attributes` en componentes que lo soportan (Checkbox, CheckboxCard, RadioCard, Toggle); el design system se queda HTMX-agnóstico.

| Componente | Estado | Notas |
|---|---|---|
| `input.Text(name, label, value, errMsg, hint string, required bool)` | done | Texto plano. Mismo contrato error/hint descrito arriba. |
| Campos con flamboyant (`field_flamboyant.go`) | done | Con flamboyant prendido los campos siguen los `.fsp-fld` del proto: etiqueta de 12 px en gris `#474F66` (todos los que tienen label, de `Text` a `Chips`), 5 px entre etiqueta y campo, y el control de 36 px con 10 px de relleno a los lados (`Text`, `Number`, `Select`, `Date`, `Month`, `Textarea`, `Autocomplete`, `Phone`). Apagado, el campo de siempre. |
| `input.Password(name, label, value, errMsg, hint string, required bool, placeholder string)` | done | Como Text pero `type="password"` + `autocomplete="new-password"` (desde el 24-nov-2026: Chrome y Safari ignoran `off` en un password y llenaban la contraseña de kiban cloud en los secrets del vault; es el campo de un secreto que se define, nunca el del login, que en kibancloud es `view/credentials`). `placeholder` para renderizar el sentinel "••••••••" cuando ya hay un secreto guardado y el usuario puede dejar el campo en blanco para conservarlo. **Visibility toggle siempre on**: un botón con `icons.Eye`/`icons.EyeOff` dentro del input swappea el `type` entre `password` y `text` via el handler `[data-kiban-password-toggle]` en `view/layout/base.templ` (delegado a nivel document, así también funciona en password fields inyectados por HTMX swap). Para casos donde se quiere forzar el campo enmascarado (raro — confirm-prompt one-shot), renderizar un `<input type="password">` plano en lugar de usar este componente. |
| `input.Number(name, label, value, errMsg, hint string, required bool, min, max, step string)` | done | `type="number"`. `min`/`max`/`step` como strings para soportar decimales ("0.01") y permitir suprimir el atributo pasando `""`. `value` también string para round-trippar lo que el usuario tipeó tras un error de validación. |
| `input.Phone(label, ccName, ccValue, phoneName, phoneValue, errMsg string, required bool)` | done | Wrapper de intl-tel-input. Lleva las mismas clases de input que `Text` (borde/rounded/padding/text-sm + estado de error) y el `.iti` wrapper es `display:block; width:100%` (CSS en `base.templ`) para que se vea idéntico a los demás inputs. Renderiza `<input type="tel" data-tel-visible>` (sin `name`) + dos `<input type="hidden">` (`data-tel-cc` / `data-tel-national`). El init JS de `layout/base.templ` escanea `[data-phone-input]`. **El hidden de país (`data-tel-cc`) se emite con `+` (ej. `+52`)** — es el contrato del backend kiban (el React MF manda `+52`, y kiban-cloud/crm normalizan contra eso). `data-tel-initial` se pre-popula con `+<cc><national>` (tolera un cc ya prefijado con `+`) cuando ambos lados están seteados (edit). El input visible es **numérico-only**: `inputmode="numeric"` + `maxlength="12"` en el markup, y el `sync()` de `base.templ` sanea `visible.value` a sólo dígitos capados a 12 en cada `input`/`countrychange` (bloquea letras y >12 dígitos tanto en pantalla como en el hidden que sube al backend, alineado con la validación server `[0-9]{9,12}`). |
| `input.Code(name, label, value, errMsg string, length int, required bool)` | done | Input de código de un solo uso (NIP/OTP) de **longitud fija**: un campo centrado que sólo acepta `length` dígitos. Enforcement client-side nativo (a diferencia del resto de inputs, que dejan la validación al server): `maxlength` capa el tecleo y `pattern="\d{N}"` + HTML5 `required` bloquean el submit hasta tener exactamente N dígitos — sin JS. `length <= 0` → default 6. `inputmode="numeric"` + `autocomplete="one-time-code"` para el UX de OTP; `placeholder` muestra un bullet por dígito ("••••••"). Mismo contrato de error/label que Text (sin `hint`). Reusado por las pantallas NIP de workfloo (portal y ejecución interna). |
| `input.Select(name, label, value, errMsg, hint string, options []SelectOption, required bool)` | done | `options []SelectOption{Value, Label}`. Si necesitas placeholder, prepéndelo como una `SelectOption{Value: "", Label: "Selecciona…"}`. |
| `input.Date(name, label, value, errMsg, hint string, required bool)` | done | `<input type="date">`, mismo contrato que Text. |
| `input.Month(name, label, value, errMsg, hint string, required bool)` | done | `<input type="month">`. El browser muestra un picker mes/año (sin día); el value que sube en el form es `"YYYY-MM"`. Soporte ubicuo en Chrome/Edge/Safari/Firefox; browsers viejos caen a un text input libre, así que el server siempre debe validar la shape `YYYY-MM`. |
| `input.File(name, label, accept, hint string, required, multiple bool)` | done | `<input type="file">` con `file:` prefix kiban-styleado. `accept` (ej. `.csv,text/csv`) para restringir el picker; pasá `""` para aceptar todo. `required?={required}` se emite (HTML5) para que el browser bloquee submit sin archivo. `multiple?={multiple}` permite que el cuadro de diálogo del SO seleccione varios archivos en una sola apertura — pareá con `view/file_chip_input` cuando además querés chips + remove + agregar más en sucesivos picks. |
| `input.Hidden(name, value, id string)` | done | `<input type="hidden">`. Pasá `id=""` cuando no haga falta (la mayoría de los casos); poné `id` cuando el JS necesite leer/escribir el valor en runtime (ej. el script de geolocation que rellena lat/lng antes de submit). |
| `input.Textarea(name, label, value, errMsg, hint string, required bool, rows int, placeholder string, mono bool)` | done | `rows <= 0` → default 3. `placeholder` se emite siempre (vacío = no se muestra). `mono=true` swappea a `font-mono` para PEM blocks, listas de emails una-por-línea, etc. |
| `input.AutocompleteOptions` (struct) | done | Configura `Autocomplete`. Campos: `Name` (form input, required), `Label`, `Value` (current value — el visible input muestra el `Label` del item que matchea), `Items []SelectOption` (opciones existentes para filtrar), `ErrMsg`, `Hint`, `Required`, `Placeholder`, `AllowCreate` (cuando `true` y el texto tipeado no matchea ningún item exactamente, aparece una fila "Crear: «<typed>»" al final), `CreateLabel` (override del prefijo "Crear"). |
| `input.Autocomplete(opts AutocompleteOptions)` | done | Renderiza un visible `<input type="text">` + un hidden `<input type="hidden" name=…>` (lo que va al form-submit) + un `<ul>` dropdown de opciones filtradas. La JS en `view/layout/base.templ` (scoped a `[data-kiban-autocomplete]`) maneja filtrado en `input`, navegación con ↑/↓/Enter/Escape, click para seleccionar, blur con delay para cerrar, y la fila "Crear" cuando `AllowCreate=true`. Re-init en `htmx:afterSwap`. El form-submitted value es el hidden — el visible es UX puro. |
| `input.Checkbox(name, label string, value, enabled bool, attrs templ.Attributes, disabledHint string)` | done | Checkbox plano + label en línea. **`value="true"` obligatorio** — Gin no parsea "on" como bool. `disabledHint` se renderiza después del label en `text-kiban-ink4` solo cuando `!enabled` (útil para mostrar "— no configurado en …" en toggles disabled). Pasá `""` cuando no haga falta. **Flamboyant** (`flamboyant.On(ctx)`): checkbox cuadrado de 18 px, azul al marcar, con palomita y raya de estado parcial (`input.indeterminate`) pintadas encima. |
| `input.CheckboxCardWith(o CheckboxCardOptions)` | done | Una opción de una lista de casillas con el mismo `Name` (grupos, permisos de una persona): cada una manda su `Value` (a diferencia de `CheckboxCard`, que manda `true`). `Title`, `Help`, `Checked`, `Disabled`, `Attrs`. **Flamboyant**: la tarjeta `.b-cb` del proto (casilla cuadrada, título y ayuda en una línea, borde azul al marcar). Con el diseño de siempre, la tarjeta de `CheckboxCard`. |
| `input.CheckboxCard(name, title, help string, value, enabled bool, attrs templ.Attributes)` | done | Card-style: borde + padding + título arriba + helper text en muted abajo. Mismo contrato `value="true"`. `enabled=false` deshabilita y baja opacidad. Útil para listas de preferencias / settings cards. |
| `input.Toggle(name, label string, value, enabled bool, attrs templ.Attributes)` | done | Checkbox semántico, switch visual (Tailwind `peer-checked` para animar el tracker). Mismo contrato `value="true"` y `attrs` que Checkbox. |
| `input.ToggleWith(o ToggleOptions)` | done | Toggle con `Hint` (ayuda debajo del label). **Flamboyant**: renglón con el texto a la izquierda y el interruptor a la derecha; deshabilitado, el label se apaga y el Hint explica por qué. Con el diseño de siempre es exactamente `Toggle` (sin Hint). |
| `input.RadioCard(name, value, title, subtitle string, checked bool, attrs templ.Attributes)` | done | Card-style radio: borde clickeable, resalta `border-kiban-primary` + `bg-kiban-primary-soft` cuando el `<input>` está checked. Múltiples cards con el mismo `name` forman el group. `subtitle` opcional. `attrs` para HTMX cuando la selección dispara un partial re-render del form. **El highlight se pinta vía CSS `:has(input:checked)` en `view/layout/base.templ` scoped por `data-kiban-radio-card`** — así sigue el estado real del input, no la prop `checked` server-side. Crítico en flujos HTMX donde el click cambia el radio pero no re-renderiza la card (el trigger sólo swap-ea otra región): sin esto el highlight quedaría pegado al render inicial. |
| `input.RadioCardWith(o RadioCardOptions)` | done | RadioCard con `Icon` y `Tone` (vacío azul, `success` verde, `neutral` gris), `Tags` (etiquetas bajo el subtítulo: lo que incluye una plantilla) y `Big` (tarjeta más alta con el ícono arriba). **Flamboyant**: ícono en su cuadro de color, tarjeta marcada en azul, radio oculto. Con el diseño de siempre es exactamente `RadioCard` (el ícono no se muestra). `Tone: "purple"` (morado) y `Tone: "plate"`: placa blanca con borde para un logo (`Icon` = `<img>` del SIC en klin). |
| Chips de correos (`data-kiban-email-chips`, atributo, no componente) | done | **Flamboyant** (el `pa-parsed` del proto al invitar): un contenedor con `data-kiban-email-chips` que envuelve un `<textarea>` y un `[data-kiban-email-chips-out]` vacío muestra, mientras se escribe, un chip por correo (renglón, coma, punto y coma o espacio separan): gris si es nuevo, azul si está en `data-known` (JSON con los correos que ya existen) y rojo tachado si no tiene forma de correo. Sólo es aviso visual: el servidor valida. JS en `base.templ`; corre también al cargar y tras cada swap (un re-render con errores ya trae chips). |
| `input.Dropzone(o DropzoneOptions)` | done | Zona para soltar un archivo (flamboyant, carga masiva): el `<input type="file">` cubre la zona, así que soltar o hacer clic eligen el archivo sin JS propio. `Name`, `Accept`, `Title`, `Hint`, `Required`. Al elegir, `base.templ` muestra nombre y tamaño en `[data-kiban-dropzone-file]`. Como las capturas de la certificación del proto: `Or`/`Pick` («Arrastra la captura o *elígela*», Pick en azul), `Image` (ícono de imagen y miniatura de la imagen elegida), `Tall` (alto mínimo de 150 px) y `Change` (al elegir, la zona en verde, el nombre del archivo en lugar de `Title` y `Change` —«Cambiar archivo»— en lugar de `Hint`). `Multiple`: varios archivos; la zona dice cuántos y sus nombres (los archivos de una entrega de klin). |
| `input.Money(o MoneyOptions)` | done | Campo de monto con el signo adelante (`Prefix`, vacío «$») y la moneda atrás (`Currency`) en la misma caja. Texto con teclado decimal (acepta comas de miles), no `type=number`. Grande (56 px) para el monto de un alta; `Compact` es la caja de 36 px en línea. `Label` o `AriaLabel`, `Hint`/`Error` o `Below` (ayuda que repinta el servidor), `Required`, `Attrs`. `Max` + `MaxError`: un monto mayor deja el campo inválido (`setCustomValidity`), el pie de un `FormPanel` dice el error en rojo y no deja enviar. El tope también lo puede poner un radio marcado con `data-kiban-money-max-for=<name>`, `data-kiban-money-max` y `-max-error` (OXXO Pay, hasta $10,000). JS en `base.templ` (`[data-kiban-money]`). Sin versión de siempre. |
| `input.Picker(o PickerOptions)` | done | Elegir una opción de una lista larga con buscador arriba (el cliente de una orden, el banco de una transferencia): cada opción es una tarjeta (`PickerOption{Value, Title, Sub, Tile, Search}`) y la elegida se pinta azul. Son radios con el mismo `Name`: funciona sin JS. `Search` es el placeholder del buscador (vacío, sin buscador), que filtra en el navegador por título, línea y `Search` sin mayúsculas ni acentos, nunca esconde la elegida y no viaja con el form; `Empty` cuando nada coincide; `Columns: 2`; `Required`, `Error`, `Attrs` en cada radio; `ID` para repintarlo. Al pintarse, la lista se desplaza a la elegida. JS en `base.templ` (`[data-kiban-picker]`). Flamboyant. |
| `input.PickerOptions.Dense` / `PickerOption.Tone` | done | Portado de kiban-proto (workfloo flamboyant). `Dense`: tarjetas chicas de una línea en rejilla `auto-fill` de 200 px mínimo, sin tope de alto (el caso de prueba de cada paso de un flujo); ignora `Columns`. `Tone` (`success`/`danger`/`neutral`): punto de color antes del título y `data-tone` en el radio. Sin ellos el Picker pinta exactamente lo de siempre. |
| `input.PickerOption.Action` | done | Portado de kiban-proto#139 (Pruebas de workfloo: editar el caso de cada paso). Un botón chico a la derecha de la tarjeta (`templ.Component`; el lápiz o el ojo de un caso). Va **fuera** del `<label>` —un botón dentro de un label no es HTML válido y elegiría la opción— en una caja `relative` que pasa a ser la que filtra el buscador (`data-kiban-picker-item`); la tarjeta gana `pr-9` para dejarle lugar. Apretarlo no elige la opción. Sin `Action`, la tarjeta es la de siempre. `FlamboyantIcon` suma `pencil` (lucide) para el lápiz de editar. |
| `input.PickerOptions.Radio` | done | Portado de kiban-proto#146 (Pruebas de workfloo: el caso elegido y el caso abierto a la derecha son dos estados distintos). Muestra el círculo del radio al inicio de cada tarjeta (`accent-[#0047FF]`, una columna de 16 px más en la rejilla) y la elegida **ya no se pinta azul**: lo dice el radio, y el resto de la tarjeta queda libre para otro estado que pinta el módulo. Sin `Radio`, el radio sigue escondido y la elegida en azul. |
| `input.Chips(o ChipsOptions)` | done | Lista de valores como chips azules con × y, en la misma caja, el campo para agregar otro. Enter, coma, punto y coma, salir del campo o pegar varios agregan; × o Retroceso con el campo vacío quitan. Al form llega un solo hidden `Name` con los valores uno por renglón (mismo formato que un textarea de correos). `Type: "email"` pinta en rojo (con `InvalidTitle`) los que no tienen forma de correo; el servidor valida. `Values`, `Label`/`AriaLabel`, `Placeholder`/`AddPlaceholder`, `RemoveLabel`, `Error`/`Hint`. A diferencia de `data-kiban-email-chips`, aquí los chips son el campo. JS en `base.templ` (`[data-kiban-chips]`). |
| `input.Pills(o PillsOptions)` | done | Una opción entre pocas en píldoras (mes a reportar, base de una entrega, atajos de periodo). `Name`, `Label` (aria del grupo), `Options []PillOption{Value, Label, Attrs}`, `Selected`, `Required`, `Error` (píldoras en rojo). **Flamboyant**: píldora que se pinta azul al marcarse; con el diseño de siempre, radios en fila.  `Disabled` las deja a la vista sin poder cambiarlas (no viajan en el form). |

### Botones (`view/button/`)

Primitiva única para todo control "botón o link" del kit: variantes `primary` / `secondary` / `danger` / `icon`, soporte de iconos (string registry o `templ.Component` arbitrario), modo anchor cuando `Options.Href` está seteado, y `Group` para componer rows de acciones (drawer footers, bulk bars, action sheets) con defaults de variante por slot.

| Componente | Estado | Notas |
|---|---|---|
| `button.Button(p Options)` | done | Único template. `Options.Variant`: `primary` (default), `secondary`, `danger`, `icon`. (`destructive` se normaliza a `danger` por compatibilidad.) Cuando `Options.Href != ""`, renderiza `<a>` y silenciosamente ignora `IsSubmit`/`IsReset`/`Form`/`Disabled` (no aplican a anchors). Atajo `Icon` + `IconPosition` para glifos del registro interno; para iconos nuevos u otros SVGs usar `IconComponent: icons.Algo()` (u otro `templ.Component`). Variante `icon`: usar `AriaLabel` (o `Title`). `danger-outline`: peligro con borde (descartar, quitar), el rojo sólido queda para borrar. **Flamboyant** (`flamboyant.On(ctx)`): 13 px, borde gris claro, hover azul tenue; el de ícono es cuadrado de 34 px sin borde. `Size: "lg"`: el botón grande de crear de la barra de un listado (14 px, 16 px a los lados, 36 px de alto). `Size: "sm"`: el bajo de la franja de selección (5 px arriba y abajo, ícono de 14 px). Los dos sólo cambian en flamboyant y no aplican a `icon`. `BuildClass` sigue dando las clases de siempre. |
| `button.Split(cfg SplitOptions)` | done | Split button: acción primaria + caret que abre **variantes de esa misma acción** ("Guardar" / "Guardar y cerrar" / "Guardar y nuevo"). Para un menú de comandos no relacionados usá `menu.Menu`. Los items son `<button type="submit">` con `name`/`value`, así el server distingue la variante leyendo el campo posteado — sin JS propio. El dropdown reusa el MISMO handler compartido del kebab (`window.kibanToggleMenu`/`kibanCloseMenu` en `view/layout/base.templ`, keyed por `cfg.ID`), heredando outside-click, Escape, single-active y el re-anclado `fixed` que escapa contenedores con scroll. Sin `Items` degrada a un `Button` normal, así el call site puede gatear las variantes por permisos sin ramificar. `SplitItem.OnClick` corre ANTES del cierre: devolver `false` ahí aborta el submit (patrón `confirm()`). La flecha lleva `data-kiban-split-trigger`: en un form con `data-kiban-submit-requiere-completo` se deshabilita (y cierra su menú) junto con el botón principal. |
| `button.Group` (struct) | done | `PrimaryAction *Options` (rightmost, default variant `primary`) + `SecondaryActions []Options` (a la izquierda en orden, default variant `secondary`). Método `IsEmpty()` para que renderers skipeen el chrome cuando no hay nada que mostrar. Reusado por `drawer.SidePanelConfig.FooterActions`, `drawer.ModalConfig.FooterActions`, `drawer.ConfirmConfig.PrimaryAction`, `table.BulkActionBarConfig.Actions`. |
| `button.RenderGroup(g Group)` | done | Renderiza un Group como `flex gap-3 justify-end` (secondaries izquierda, primary derecha). Emite nada cuando `g.IsEmpty()`. Per-slot defaults aplicados automáticamente vía `WithDefaultVariant`. |
| `button.WithDefaultVariant(o, def)` | done | Helper público que devuelve `o` con `Variant` reemplazado por `def` cuando el original viene vacío. Útil cuando un componente del DS quiere consumir `Options` y aplicar sus propios defaults sin forzar al caller a repetir el variant. |

`Options`: `Label`, `Icon`, `IconPosition`, `IconComponent templ.Component` (opcional; si no es nil, sustituye al registro de `Icon` y permite cualquier icono de `view/icons` u otro fragmento templ), `Variant`, `Href` (cuando ≠ "" → renderiza `<a>` en vez de `<button>`), `AllowDataURL bool` (opt-in para que `Href` pueda ser un `data:` URL — el default usa `templ.URL` que sanitiza schemes fuera del allowlist `http`/`https`/`mailto`/`tel`; cuando es `true` se pasa por `templ.SafeURL`, el caller asume la responsabilidad de la seguridad y debe construir la URL server-side desde data confiable. Pareá con `Attrs["download"]="<filename>"` para forzar descarga), `IsSubmit`, `IsReset`, `OnClick` (raw inline JS — patrón típico `kibanCloseOverlay('id')`), `Disabled`, `ExtraClass`, `Form`, `AriaLabel`, `Title`, `Attrs templ.Attributes`. HTMX y cualquier atributo extra van en `Attrs` (mismo patrón que `view/input`). Helpers públicos: `button.BuildClass`, `button.NonEmptyAttrs`, `button.WithDefaultVariant`.

### Display (`view/card/`, `view/badge/`, `view/flash/`, `view/spinner/`, `view/tooltip/`)

Convenciones del grupo:
- **Variantes** comparten vocabulario en card / badge / flash: `success` (emerald), `warning` (amber), `danger` (red), `info` (kiban-primary tint), `neutral` (kiban-surface). En `flash` el destructivo se llama `error` por consistencia con el sentimiento de los banners; el resto de los componentes usan `danger`. Strings vacíos caen al default razonable (`neutral` para badge, `info` para flash, sin variant para card).
- **HTMX-agnóstico**: ninguno de estos componentes inyecta atributos hx-*. Si un caso de uso requiere HTMX (swap parcial de un Card después de una mutación, etc.), envuelve el componente en un `<div hx-*>` o un `<section id>` al lado del callsite.

#### `view/card/`

| Componente | Estado | Notas |
|---|---|---|
| `card.Card(variant string)` | done | Chrome blanca: `bg-white border border-kiban-border rounded-md p-6 space-y-5`. `variant` swappa el color del borde (`success`/`warning`/`danger`/`info`); el body se queda neutral — para mensajes de estado loud usá `flash.*`. Acepta cualquier contenido como templ children. Si necesitás `id` (HTMX target, anchor link, CSS selector), envolvé el `Card` en un `<section id="…">`. |
| `card.Section(title, subtitle string)` | done | Sub-sección DENTRO de un `Card`. Header (heading + subtitle opcional) + body via templ children. Cuando hay 2+ Sections como hijos directos del mismo Card, las que no son first-child reciben `pt-4 border-t border-kiban-border` automáticamente vía Tailwind `first:`. Para card de UNA sola sección no uses Section — `Card { contenido inline }` ya alcanza. Subtitle es plain text; para subtítulos con HTML rico (links, asteriscos coloreados) renderizalos inline en el body. |
| `card.Step(o StepOptions)` | done | Sección de formulario con título. **Flamboyant**: tarjeta numerada de los paneles; el número lo pone `base.templ` según los pasos visibles y se pinta azul y pasa a palomita cuando el paso está completo (`Required`: names que deben tener valor válido; vacío, cualquier campo lleno); `NoProgress` lo deja siempre gris (los paneles de kiban cloud del proto no marcan avance). `NoNumber` la deja sin número: la tarjeta única de un panel de edición. Fuera de un panel (páginas de configuración) lo pone el servidor: `Number` es el número del círculo y `Done` lo pinta completo (círculo azul con palomita, aunque venga `NoNumber`; no cuenta en la numeración de un panel). Con el diseño de siempre es un `Card` con el mismo encabezado que usaban las secciones a mano: sólo título, título con ayuda (`HintText` o `Hint` con marcado) o título con algo a la derecha (`Right`). `Card` también tiene variante flamboyant (radio 10 px, borde `#CDD3DF`). Fuera de un panel (una página con pasos, la auditoría de klin), el contenedor de los pasos lleva `data-kiban-steps` y `base.templ` los numera y completa igual. |
| `card.Empty(o EmptyOptions)` | done | Estado vacío flamboyant dentro de una sección: borde punteado, `Icon` (ya en su cuadro, p. ej. `layout.ModuleTile`), `Title`, `Text`; children son acciones opcionales. La ficha del cliente lo usa para las integraciones que todavía no llegan. |
| `card.Strip(items []StripItem)` | done | Franja gris de cifras arriba de una lista flamboyant (la `.b-strip` del proto: «7 activas · 1 con invitación pendiente»). `StripItem{Value, Label, Tone, Extra}`: número en negritas (`Tone` `warn` ámbar, `ok` verde), etiqueta y algo al final (un enlace «¿por qué?»). Sin cifras no pinta nada. |
| `card.Stats(items []StatOptions)` | done | Cifras de un resultado en tarjetas (flamboyant; el resultado de la carga masiva del proto): `StatOptions{Value, Label, Icon, Tone}`, tono `success`/`warning`/`danger` (vacío, azul) en el cuadro del ícono. Tres por renglón, una en móvil; sin cifras no pinta nada. |
| `card.Kpis(items []KpiOptions)` | done | Cifras de arriba de una pantalla flamboyant (Por cobrar, Vencido sin pagar…): el estado de la pantalla, no el resultado de una acción como `Stats`. `KpiOptions{Label, Icon, Value, Unit, Detail, Featured}`: etiqueta en versalitas con ícono, valor grande con su unidad en chico, línea de detalle y `Featured` en fondo azul kiban. Tres por renglón desde 1000 px; sin cifras no pinta nada. |
| `card.Balance(o BalanceOptions)` / `BalanceGrid(narrow)` / `BalanceLine(o)` / `BalanceLink(label, href, attrs)` | done | Cuadro del saldo de una cuenta en flamboyant (rekon Retiros y Dispersión): `Tile` y `Title`/`Sub`, el saldo (`Amount` + `Currency`; `Zero` en gris) y abajo un pie (`Foot` + `Action`) o un renglón por saldo agrupado (`Lines`, cada uno un `BalanceLine` con su acción; sin `Currency` toma la del cuadro). `Live` lo pinta azul con la píldora `LiveLabel`. `Key` va en `data-kiban-balance`. `BalanceGrid` es la fila (≥ 280 px cada uno; `narrow`, uno solo de hasta 380 px); `BalanceLink` el enlace del pie (`attrs` para abrir un panel con htmx). |
| `card.Bento(o BentoOptions)` / `BentoGrid()` | done | Tarjeta de una pieza en la página de inicio de un módulo flamboyant (el resumen de rekon): franja, ícono y título en el `Color` de la pieza (`Soft` su tinte), `Text`, píldora `Pending`, dos `Kpis` (`BentoKpi{Value, Label}`), la tendencia (`Trend` con `chart.Spark`, `TrendUnit`, `Axis`), la lista de lo que hay que revisar (`LiveTitle` + `Live []BentoRow{Title, Sub, When, Href, Attrs}`) y el pie (`Open` en el color de la pieza + `Links`). `Big` es la grande (cifras a la izquierda de la tendencia, dos columnas desde md); `Cols` las columnas en xl (2, 3, 4 o 6). `BentoGrid`: 1 columna, 2 desde md, 6 desde xl. |
| `BentoOptions.Rows` / `BentoOptions.Body` | done | Portado de kiban-proto (resumen de workfloo flamboyant). `Rows: 2` ocupa dos filas en xl (`xl:row-span-2`) y alarga la tendencia de la grande. `Body` ocupa el lugar de la tendencia (un `chart.Stack`, un `chart.Rank`, un «sin datos»). Con `flamboyant.On(ctx)` y sin `Kpis` no se pinta la rejilla vacía de cifras; apagado, como siempre. |
| `card.PanelSection(title)` | done | Tarjeta blanca con título dentro del cuerpo gris de un panel lateral flamboyant (el `.fsp-card` del proto); children es el contenido. Sin título sólo la tarjeta. A diferencia de `Section`, que divide un `Card`, es su propia superficie. |
| `card.Note(tone, text)` | done | Aviso corto dentro de una tarjeta, debajo de sus datos («Se retira todo el saldo»): `tone` `warning` ámbar; cualquier otro, azul. Sin ícono y no se cierra (a diferencia de `flash.Banner`). |
| `card.Callout(o CalloutOptions)` | done | Resultado o aclaración con ícono de una tarjeta de panel (el `.fsp-res` del proto: «Llegó a tu cuenta principal», «El timbrado falló»). `CalloutOptions{Tone, Text, Check, Attrs}`: tono `ok` verde, `warn` ámbar, `bad` rojo, cualquier otro `info` azul; `Check` cambia el ícono de aviso por palomita; `Attrs` van en el contenedor (p. ej. `role="status"`). Dentro de un `PanelSection` toma margen arriba. |
| `card.Preview(attrs)` / `PreviewBody(o PreviewOptions)` | done | Caja punteada con el resumen de lo que se va a mandar o cobrar, como lo verá quien lo recibe (el `.rk-preview` del proto). `attrs` en la caja (un id y los `hx-*` si el servidor la repinta mientras se llena el form); children casi siempre `PreviewBody`: `Eyebrow` (quién cobra), `Amount` grande con `Currency` y renglones `PreviewRow{Label, Value, Mono}`. `aria-live="polite"`. |

#### `view/badge/`

| Componente | Estado | Notas |
|---|---|---|
| `badge.Variant(label, variant, size string)` | done | Pill genérico. `variant`: `success`/`warning`/`danger`/`info`/`neutral` (vacío = `neutral`). `size`: `sm` (`px-2 py-1 text-xs`, default para celdas de tabla) o `md` (`px-3 py-1 text-sm`, headers de detail). Siempre que el código de status sea project-only, llamá `Variant` directo y mapeá el código a un variant en el callsite. **Flamboyant** (`flamboyant.On(ctx)`): píldora redonda con un punto del color del texto. |
| `badge.VariantWith(o Options)` | done | `Variant` con opciones (`Label`, `Variant`, `Size`, `NoDot`). `NoDot` quita el punto de la píldora flamboyant (estados de la lista de flujos); CRM sigue con punto. Con el diseño de siempre es igual a `Variant`. |
| `badge.Status(code, label, size string)` | done | Wrapper de conveniencia para los códigos compartidos por más de un proyecto kiban. Llama `VariantForCode(code)` y delega a `Variant`. Códigos cubiertos hoy: `PAID/PENDING/EXPIRED/CANCELLED` (lifecycle de pagos), `VALIDATED/TO_VALIDATE` (validación de payment-methods), `ACTIVE/COMPLETED/PROCESSING/FAILED/REJECTED/DRAFT` (varios). Códigos desconocidos caen a `neutral` (no rompen el render). |
| `badge.VariantForCode(code) string` | done | Lookup compartido `code → variant`. Públicamente accesible para que un proyecto pueda combinar el lookup con su propio override. **Sólo agregar códigos que se reutilicen en >1 proyecto** — los códigos project-only viven en mappings locales en cada proyecto. |

#### `view/flash/`

| Componente | Estado | Notas |
|---|---|---|
| `flash.Banner(variant, msg string)` | done | Banner full-width genérico. `variant`: `success`/`error`/`warning`/`info` (vacío = `info`). `msg` es plain text — si necesitás HTML (links, formato), renderizá inline el div con las clases del variant correspondiente. |
| `data-kiban-dirty-form` (atributo, no componente) | done | Marcá un `<form>` con este atributo y su submit arranca deshabilitado hasta que algún valor difiera del que llegó del servidor; volver un campo a su valor original lo deshabilita de nuevo. Deshabilita por JS (no server-side) para que un fallo del script deje el form usable en vez de bloqueado. Se re-arma en `htmx:afterSwap` con una foto nueva. Para elegir qué botón controla, marcalo con `data-kiban-dirty-submit`; sin eso agarra todo `button[type="submit"]` del form. Handler en `view/layout/base.templ`. |
| `flash.Alert(o flash.Options)` | done | Banner con acción adentro y control del cierre. `Options{Variant, Message, Dismissible, ActionLabel, ActionHref, ActionAttrs}`. **`Dismissible` es false por default**: un banner que explica por qué algo no se puede hacer no es una notificación — cerrarlo esconde la única explicación de la pantalla. El temporizador de auto-cierre sigue a `Dismissible`. Con `ActionHref` sale un `<a>`; con `ActionAttrs` y sin href, un `<button>` (acción htmx sin enlace a ninguna parte). |
| `flash.Success(msg string)` | done | Wrapper tipado: confirmaciones post-mutación ("Cliente guardado", "Pago registrado", …). |
| `flash.Error(msg string)` | done | Wrapper tipado: operaciones fallidas y bloqueos ("No tienes permiso", "No pudimos guardar", …). |
| `flash.Warning(msg string)` | done | Wrapper tipado: warnings suaves donde el usuario puede continuar pero debería leer algo ("Banco Donde no está configurado todavía", …). |
| `flash.Info(msg string)` | done | Wrapper tipado: mensajes informativos neutrales — el catch-all cuando nada salió mal pero hay algo que comunicar. |

Banners son **dismissibles client-side**: cada banner lleva un × a la derecha y un handler delegado en `view/layout/base.templ` lo remueve del DOM al click. No hay localStorage — el dismiss es puramente visual: si el siguiente HTMX swap (o page render) trae de vuelta el `FlashSuccess`/`FlashError` desde el state del server, el banner reaparece. Controllers no necesitan código para soportar esto; el contrato de "render server-side, dismiss client-side" es transparente.

#### Spinner / Tooltip (CSS-only, no templ helpers)

| Componente | Estado | Notas |
|---|---|---|
| `spinner` (CSS class `.ds-spinner`) | done | Definida en `view/layout/base.templ`. Uso: `<div class="ds-spinner" role="status"></div>`. No hay templ helper — la clase CSS es la API. |
| `tooltip` | done | Patrón CSS-only: añade `data-tooltip="texto"` a cualquier elemento. CSS en `base.templ`. |
| `kiban-prose` (CSS class) | done | Estiliza HTML generado a partir de markdown (catalog descriptions, comentarios largos, etc.). Tailwind's `@tailwindcss/typography` (`prose`) plugin no está cargado en la config CDN; esta clase rellena el hueco con reglas para h1/h2/h3 (font-heading + sizing tipo doc), `p`, `ul`/`ol`/`li`, `a`, `strong`, `code`, `pre`, `blockquote`, `hr`. Usage: envolvé el output de goldmark en `<div class="kiban-prose">…@templ.Raw(html)…</div>`. CSS en `base.templ`. |

### Chip (`view/chip/`)

Atomic pill primitive — a small label-shaped tag with an optional close "×" button. Use it anywhere a list of removable labels makes sense: file uploaders (via `view/file_chip_input/`), filter pills, multi-select readouts, tag inputs.

**What it is NOT:**
- Not a [badge](#viewbadge): badges are status displays, chips are interactive/removable.
- Not a [button](#viewbutton): the chip body is non-interactive; only the optional remove button is clickable.
- Not a standalone widget: chips are always rendered as items inside a parent that owns the list state. The chip itself emits markup only; the consumer wires the remove click to whatever JS / HTMX contract removes the chip.

The chip's remove button (when `Removable=true`) emits `<button type="button" data-chip-remove>` so a parent's delegated click listener can find it without per-chip wiring. Consumers can attach extra attributes via `Options.RemoveAttrs` (e.g., `data-remove="<key>"` to identify which chip).

| Componente | Estado | Notas |
|---|---|---|
| `chip.Options` (struct) | done | `Label string` (required), `Subtext string` (optional muted secondary line, e.g. file size), `Title string` (native tooltip), `Variant string` (`""`/`"default"`, `"danger"`, `"info"`, `"success"`, `"warning"`; unknown values fall back to default), `Removable bool` (renders the × button), `RemoveAttrs templ.Attributes` (spread onto the remove `<button>`), `RemoveAriaLabel string` (override default Spanish "Quitar"), `Attrs templ.Attributes` (spread onto the outer `<span>`). |
| `chip.Chip(opts)` | done | Renders an `<span>` pill. Variant tokens come from `helpers.go` so adding a new variant is one map entry, not a templ rewrite. Used today by `view/file_chip_input` for the file selection list; the markup is mirrored 1:1 by JS in `view/layout/base.templ` (when chips are added client-side, the JS injects equivalent markup — keep them in lockstep when changing styling). |

### File chip input (`view/file_chip_input/`)

A `<input type="file">` paired with a chip-style readout of the selected files (one `chip.Chip` per file). Selecting more files appends instead of replacing (DataTransfer trick), each chip has a × that drops just that file, and oversize files render as `danger` chips with a tooltip + the consumer's submit button auto-disabled until they're removed.

**Use when** you need a multi-file (or single-file) picker with per-file remove + cumulative add behavior. **Don't use** for inline-image fields, single-shot upload-and-go flows, or anywhere the chip readout would be visual noise (a single `[input.File]` is simpler).

**Architecture:**
- The component emits markup only: an `[input.File]` plus a sibling `<ul data-chip-list>`. The chip list starts empty server-side; JS populates it from the user's pick.
- The DataTransfer / dedup / per-chip-remove / disable-on-invalid JS lives in `view/layout/base.templ`, scoped to `[data-kiban-file-chip-input]`. Re-runs on `DOMContentLoaded` and `htmx:afterSwap`, mirroring the rest of the design system's init pattern.
- Each instance is identified by a unique `[data-kiban-file-chip-input]` value (defaulting to `Options.ID`). Multiple instances on the same page work without collisions.

**Caller integration:**
- Wrap the field in a `<form>` (or HTMX equivalent). The component does not render the form; it's a sub-widget.
- For "disable submit while invalid file present", the consumer's submit button must carry `data-kiban-file-chip-submit="<id>"` (where `<id>` matches `Options.ID`). Without that attribute the JS still renders chips correctly; only the disable-while-invalid auto-wire is skipped.
- File inputs can't be pre-populated server-side (browser security), so there's no "round-trip on validation error" affordance — the user re-picks on form re-render.

| Componente | Estado | Notas |
|---|---|---|
| `file_chip_input.Options` (struct) | done | `Name string` (required, the form field), `Label string` (above the picker; empty omits), `ID string` (wrapper id + JS lookup key; defaults to `kiban-file-chip-input`), `Hint string` (under the picker; empty auto-builds from MaxSize + Multiple), `Accept string` (native `accept` filter), `Multiple bool`, `Required bool`, `MaxSizeBytes int64` (per-file cap; over-cap chips render `danger` and disable submit), `FileVariant string` (override the chip variant for valid files; default neutral). |
| `file_chip_input.Field(opts)` | done | Renders the wrapper + `[input.File]` + empty chip list. Composed by `view/comment_input` internally — comment_input.Field is the higher-level "comment with attachments" widget, file_chip_input.Field is the picker primitive used anywhere else. |

### Tables (`view/table/`)

| Componente | Estado | Notas |
|---|---|---|
| `table.PaginationConfig` | done | Struct con Page, HasPrev, HasNext, PageURL func(int) string, Target, Indicator, **flamboyant**: `PageSizes`/`PageSize`/`PageSizeURL` (filas por página), `Lead` (a la izquierda del pie, p. ej. «1–10 de 121 clientes» o la zona horaria) y `Pages` (total de páginas: «2 / 13» entre las flechas), `NextVariant` (`""`/`"secondary"` = ambos outlined, default project-wide; `"primary"` = legacy solid kiban-primary "Siguiente", opt-in). Caller construye con un closure sobre su `pageURL` local para preservar filtros entre páginas. |
| `table.Pagination(cfg)` | done | Anterior/Siguiente botones HTMX. **Flamboyant**: «Página N», «Filas» (con `PageSizes`) y las flechas; con `Lead` (un componente, p. ej. la zona horaria) ese va a la izquierda y «Página N» pasa entre las flechas, como el pie de flujos del proto. Estados disabled-styled cuando edge. `cfg.PageURL` callback para que el caller maneje filter state. Default visual: ambos botones outlined secondary; `cfg.NextVariant = "primary"` para opt-in al look solid azul. |
| `table.EmptyState(title, hint)` | done | Card centrada con border-top, "Aún no tenemos X qué mostrar". `hint` opcional. |
| `table.Table(cfg TableConfig)` | done | **Responsive:** el `<table>` va envuelto en `overflow-x-auto`, así una tabla ancha nunca desborda la página — scrollea dentro de su caja. `cfg.MinWidth` controla el piso de ancho SOLO en móvil (`< md`): `""`=default `min-w-[40rem]` (640px) para que una lista típica de 4-6 columnas scrollee en celular en vez de aplastarse; `"0"`=sin piso (llena el contenedor, para tablas de 2-3 columnas cortas); cualquier valor Tailwind (ej. `"56rem"`) como piso custom. El piso siempre lleva `md:min-w-0` → **desktop nunca cambia** (incluidas tablas en drawers angostos). Chrome estándar (border-t + table). `cfg.Headers []string` (plain text por ahora; sortable headers con chevron-down se agregan después). `cfg.HeaderAlignRight []bool` opcional — slice paralelo a `Headers`; cuando el índice está marcado en `true` el `<th>` correspondiente usa `text-right` en vez del default `text-left`. Pensado para columnas de acciones cuya celda body ya está alineada a la derecha (kebab menus, button rows). `nil` o slice corto = todo `text-left` (los callers existentes no se rompen). `cfg.HeaderNoWrap bool` opcional — cuando es `true` cada `<th>` lleva `whitespace-nowrap`, evitando que títulos multi-palabra como "Fecha de creación" wrappen en columnas estrechas. Útil cuando las celdas body son `whitespace-nowrap` y la asimetría visual con headers wrappeando se vuelve obvia. `cfg.BulkSelect=true` prepende un `<th>` con checkbox "select all" que togglea todos los `input[name=ids]` siblings via inline JS. Body via templ children: el caller renderiza sus `<tr>` o, mejor, usa `@table.Row(href, bulkValue)` para el chrome estándar. |
| `table.Row(href, bulkValue string)` | done | `<tr>` con `border-b + hover:bg-kiban-primary-soft`. Cuando `href != ""` agrega `data-href` + `cursor-pointer` (la JS de `view/layout/base.templ` intercepta clicks y navega; los clicks en `a/button/input/textarea/select/label` no disparan navigation, así no compite con anchors anidados). Cuando `bulkValue != ""` prepende un `<td><input type="checkbox" name="ids" value={bulkValue}>` — combinar con `Table.BulkSelect=true` para el toggle de header. |
| `table.RowWith(o RowOptions)` | done | `Row` con `Attrs` (p. ej. `hx-get` para abrir un panel en vez de navegar) y `BulkLabel`: el nombre de la fila en el `data-label` de su casilla, que la confirmación de borrado lista. `BulkDisabled` (con `BulkValue` vacío): la casilla deshabilitada (cuadro gris, como el proto) con el motivo de título, para filas que no se pueden elegir sin que se corra la columna. **Flamboyant**: `cursor-pointer` con `Href` o `Attrs`. La celda de la casilla lleva `data-kiban-bulk-cell`: su clic sólo selecciona, no dispara el `hx-get` de la fila. |
| Encabezados ordenables (`TableConfig.Sort` / `SortAttrs`) | done | **Flamboyant**: `Sort []HeaderSort{Href, Dir}` con el mismo índice que `Headers`; `Href` es la lista con el orden que sigue al clic y `Dir` (`asc`/`desc`/vacío) el orden actual de esa columna (ícono y `aria-sort`). `SortAttrs` es el htmx común (target, swap, push-url, indicator); con él, cada enlace pide su propio `Href` con `hx-get`. El orden lo hace el servidor sobre todos los datos, no la página. |
| Confirmación flamboyant (`data-kiban-confirm-*`) | done | En vez de `hx-confirm`: un botón htmx con `data-kiban-confirm-title` (y `-text`, `-ok`, `-cancel`) abre un diálogo propio en `htmx:confirm` (la caja `.fsp-guard` del proto: 540 px, ícono de aviso en círculo y acciones alineadas con el texto, como la confirmación al cerrar un panel). Con `data-kiban-confirm-list="ids"` lista el `data-label` de las casillas marcadas con ese name en su form (5 y «+N», o el texto de `-more` con `{n}`: «y {n} más»); sin casillas, `-item` es el único renglón (el nombre de lo que se borra desde su panel). `{n}` en el título y en `-ok` se reemplaza por el número; con un solo elemento se usan `-title-one` y `-ok-one` si vienen («¿Eliminar este cliente?»). `data-kiban-confirm-tone="info"` es para una acción que no destruye nada (retirar, generar llaves): ícono de aviso morado, botón azul y el foco en confirmar (por defecto, bote de basura, botón rojo y foco en cancelar). `data-kiban-confirm-strong` pone en negritas ese pedazo del texto. `drawer.HtmxConfirm` arma estos atributos. JS en `base.templ`. |
| Ubicación (`data-kiban-geo`, atributo, no componente) | done | Un botón o form htmx con `data-kiban-geo` manda la ubicación del navegador en el request (`latitude`/`longitude`, o los nombres de `data-kiban-geo-lat`/`-lng`): la pide al cargar la página o al llegar por htmx, si hay algún elemento marcado. Sin permiso del usuario el request sale sin ella y el servidor dice qué falta. La exigen los retiros de rekon. JS en `base.templ`. |
| `table.BulkActionBar(cfg BulkActionBarConfig)` | done | Barra de acciones que aparece sobre la tabla cuando hay selecciones. **Visibilidad puramente Tailwind** (sin JS, sin `<style>` por instancia): la barra usa `hidden group-has-[input[name=ids]:checked]/bulk:flex`. **Contrato del caller**: envolver el form que contiene tabla + barra en `<form class="group/bulk">` para que el variant nombrado resuelva. `cfg.Message` muestra texto muted a la izquierda; `cfg.Actions button.Group` renderiza primary + secondaries a la derecha (mismo `button.Group` que drawer). **Flamboyant**: franja azul con conteo en vivo (`CountOne`/`CountMany`) y «Quitar selección»; con `SelectAllMatching` («Seleccionar los {n} que coinciden») y `Matching` (el total del filtro) ofrece pasar la acción a todos los registros del filtro: pone `all_matching=1` en el form (el servidor resuelve los registros con los filtros), y conteo y confirmación dicen el total. Desmarcar o «Quitar selección» lo deshace. |
| `filterbar.Bar(cfg Config)` / `filterbar.State` / `filterbar.Counts` | done | **Flamboyant**: barra de búsqueda y filtros en línea de una lista (form GET con htmx; children a la derecha). Cada `Filter` es una píldora con su menú (`Multi`: casillas; si no, radio). Como el proto: `Option.Count` + `HasCount` muestran cuántos quedarían con esa opción; `Option.Icon` va antes del texto (el logo de un SIC, el punto de un estado); `Option.Hint` en gris junto al texto (de qué servicio es una funcionalidad); `Filter.Note` aclara arriba de las opciones y `Filter.Empty` se ve cuando no hay ninguna (un filtro que depende de otro); `Filter.Numeric` cambia las opciones por un número con condición (=, >, <, entre), atajos y «Aplicar»: lo tecleado no pide la lista hasta aplicar, y sus tres campos ocultos sólo viajan con valor; `Filter.Search` pone un buscador en el menú (filtra en el navegador sin acentos; `Empty` con `{q}`); `Config.MenuSelectAll` / `MenuClear` son el pie del menú (una sola petición). La píldora dice «Tipo», «Tipo: Moral» o, con varias marcadas, `Config.ManySelected` con `{n}` («Estatus: 2 seleccionados», el texto por defecto). La barra no se vuelve a pintar: en una respuesta parcial, `State(cfg, true)` trae los campos ocultos y `Counts(cfg)` los números (oob; el id lleva el valor en hex). JS en `base.templ` (`[data-kiban-filter]`). |
| `filterbar.Filter.Text` (`filterbar.Text`) | done | Portado de kiban-proto. Filtro de texto libre (un ID, un folio): campo + «Aplicar» + «Quitar filtro» (`Config.MenuClear`); viaja sólo al aplicar (botón o Enter) por un oculto que se deshabilita vacío. `Mono` lo pinta en monoespaciado. JS en `base.templ` (`[data-kiban-txt]`), inerte sin el filtro. Con `flamboyant.On(ctx)`: `Search.Name` vacío quita el buscador y el form lleva `hx-sync="this:queue last"`; apagado, la barra de siempre. |

### Drawer / overlay (`view/drawer/`)

Convenciones del paquete:
- **Open / close** vía `window.kibanOpenOverlay(id)` / `kibanCloseOverlay(id)` (definidos en `view/layout/base.templ`). El caller cablea su trigger con `onclick="kibanOpenOverlay('the-id')"`; el componente se ocupa del close (close button + backdrop click + Escape global).
- **Escape** cierra solo el overlay topmost visible (por orden de `[data-kiban-overlay]:not(.hidden)` en el DOM) — multiple overlays apilados se cierran uno a la vez, igual que el comportamiento nativo del browser.
- **Sizes** compartidos: `sm` (max-w-sm) / `md` (max-w-md, default) / `lg` (max-w-lg) / `xl` (max-w-xl) / `2xl` (max-w-2xl) / `3xl` (max-w-3xl) / `4xl` (max-w-4xl) / `5xl` (max-w-5xl) / `6xl` (max-w-6xl) / `7xl` (max-w-7xl). String vacío cae a `md` (excepto Confirm, que cae a `sm`). Los tamaños `2xl`/`3xl` están pensados para modals con contenido en grid (ej. el picker de plantillas/connectors de workfloo) donde `xl` deja cada celda demasiado angosta; `4xl`–`7xl` para experiencias multi-columna de editor (ej. la wizard RULESET con 4 columnas). Preferir `lg` o menor para modals de short-form.
- **Z-index**: SidePanel = 40, Modal/Confirm = 50.
- **Footer actions** vía `button.Group{PrimaryAction *Options, SecondaryActions []Options}` (definido en `view/button/`, ver sección de arriba). PrimaryAction renderiza a la derecha (default variant `primary`); SecondaryActions a la izquierda en orden, default variant `secondary`. Si no hay acciones (`Group.IsEmpty()`), no se renderiza el footer.
- **Variantes** del row alineadas con `button.Button`: `primary` (kiban-primary), `secondary` (outline border-kiban-border), `danger` (red-600 — usar para confirms destructivos).

#### Componentes

| Componente | Estado | Notas |
|---|---|---|
| `drawer.SidePanel(cfg SidePanelConfig)` | done | Slide-in desde la derecha. `cfg.ID` + `Title` + `Size` + `FooterActions button.Group`. Body via templ children, padding `px-6 py-4` aplicado al body (caller no se preocupa por el gutter). Patrón típico para filter-drawers: el caller renderiza un `<form id="filter-form">` en el body y la PrimaryAction usa `IsSubmit:true` + `Form:"filter-form"` + `OnClick:"kibanCloseOverlay('id')"` para submit-and-dismiss. |
| `drawer.FormPanel(cfg FormPanelConfig)` | done | Panel de formulario flamboyant: el panel ES el `<form>`. Se pinta abierto (htmx lo agrega al body, o llega con la página si se entra por URL: `Standalone`). Encabezado con `Tile`, `Eyebrow` y título en vivo (`TitleFrom`: names que lo arman; `TitlePlaceholder`), cuerpo gris claro para `card.Step`, pie con `SummaryPending`/`SummaryReady` según la validación del navegador y `Actions`. `Guard` pide confirmar al cerrar con cambios (descartar, seguir, guardar y cerrar; «guardar y cerrar» deshabilitado si el botón principal lo está). «Con cambios» es que el form difiere de la foto que se tomó al abrir el panel (marcar y desmarcar la misma casilla no cuenta, y un swap de htmx dentro del form cuenta siempre, salvo dentro de un contenedor con `data-kiban-swap-compare`, donde se compara con la foto: un formulario auxiliar que se abre y se cierra, como el caso de prueba en línea de Pruebas); un campo sin `name` (un buscador que sólo filtra) o con `data-nodirty`, propio o de un contenedor, no entra en la foto ni cuenta como cambio; con `Guard.Dirty` el encabezado muestra junto a cerrar «● Cambios sin guardar» en cuanto hay un cambio (`data-dirty` del panel, sólo CSS). `Half` = 50 %; si no, 95 %. Sin nada que falte, un campo con un error propio con mensaje (`setCustomValidity`: un monto arriba del tope de `input.Money`) pone ese mensaje en el pie, en rojo (`data-error`). `TitleInput` (`Name`, `Value`, `Placeholder`, `Help` para lectores de pantalla, `Required`) pone el título como un campo del form que se edita en el encabezado, con el `Eyebrow` de label (el nombre de un secret o de un caso de prueba); reemplaza a `Title`/`TitleFrom`. `SummaryClean` es el texto del pie mientras no se haya tocado nada («Sin cambios» en una edición). `SummaryMissing` (`One`/`Many`/`And` y `Parts` con sus `Names`) cambia el pie pendiente por lo que falta de verdad, contando los obligatorios vacíos de cada parte mientras se llena el form: «Faltan la URL del proceso y 4 capturas», «Falta 1 captura» (el pie de la certificación del proto). Un grupo de radios falta mientras no haya uno elegido. `MissingPart.From` (selector), en vez de `Names`, lee los campos a contar del `data-kiban-missing-names` (names separados por coma) de ese elemento del form: para campos que dependen de una elección y se repintan («Faltan el nombre y 2 credenciales» del vault). Ese mismo atributo lo respeta `data-kiban-submit-requiere-completo`, para obligatorios sin `required` (como `input.Password`). Un contenedor con `data-kiban-require-one="<name>"` exige al menos una casilla marcada con ese name (los roles de un grupo, como el `check()` del proto) y, con `data-kiban-pending="…"` en el contenedor del primer campo que falta, ese texto reemplaza a `SummaryPending` («Elige al menos un rol»); el pie dice, en orden, lo que falta por contar, ese texto, el error propio en rojo o `SummaryPending`. `PrimarySplit` (un `button.SplitOptions`) reemplaza al botón principal por uno dividido con variantes de la acción («Crear», «Crear y cerrar»…). `Static` sin animación (re-render con errores). Todo el comportamiento en `base.templ` (`[data-kiban-panel]`). Dentro del panel los campos toman el borde y los tonos flamboyant por CSS, y al enfocarse el borde azul (textarea y select con halo, como `.fsp-in` del proto). **Salida animada**: cerrar (×, fondo, Escape, Cancelar, descartar) desliza el panel y desvanece el fondo antes de quitarlo (`data-closing`); con «reducir movimiento», sin animación. **Apertura al instante**: el disparador htmx con `data-kiban-panel-open` (`"half"` para el de 50 %) muestra al momento una hoja de carga con CSS propio (`.kiban-panel-ph`, no Tailwind) y el panel que llega la reemplaza sin volver a deslizarse (`data-instant`); clic en el fondo o Escape cancelan la petición. **`drawer.ClosePanelEvent`**: `c.Header("HX-Trigger", drawer.ClosePanelEvent)` cierra con la misma salida el panel desde el que se hizo la acción, cuando la respuesta cambia otra parte de la página. **Apilado**: un panel que abre sobre otro (htmx los agrega al final del body, `hx-target="body"` + `hx-swap="beforeend"`) no oscurece el fondo y es 5vw más angosto que el de abajo (95 → 90 → 85; sobre uno de 50 %, 45 → 40; uno de 50 % sobre uno ancho conserva su ancho; en móvil, pantalla completa). Su fondo transparente tapa la pantalla: clic fuera, Escape y la X cierran sólo el de arriba, en orden de pila; la hoja de carga se apila igual. El panel lleva `data-half` cuando es de 50 %. Sólo CSS en `base.templ`. |
| `drawer.ViewPanel(cfg ViewPanelConfig)` | done | Panel de consulta flamboyant (la ficha del cliente, el detalle de un pago): mismo encabezado (`Tile`, `Eyebrow`, `Title`, `Subtitle`, `HeaderActions`) y mismo cierre que `FormPanel` (comparten `panelHeader`), sin form. `TitleSuffix` va tras el título, chico y gris (la moneda de un monto). Pie opcional como el de `FormPanel`: `FooterLeft` (una acción que destruye), `FooterStatus` (texto gris) y `Actions` (`button.Group`); sin ninguno no hay pie, y un botón con `data-kiban-panel-close` cierra el panel. Cuerpo gris claro por children (`card.PanelSection`). `Half`, `CloseHref`, `Standalone` y `Static` como en `FormPanel`. `Guard *FormPanelGuard` (opcional): el aviso de cambios sin guardar si se escribió en un form del cuerpo (un comentario a medias; la foto de cambios mira todos los forms del panel, no sólo el primero); sin `SaveClose` no hay «Guardar y cerrar». Lo usa el detalle de la entrega de klin. |
| `FormPanelConfig.Tabs` (`drawer.PanelTab`) | done | Portado de kiban-proto (paneles de nodo del editor de workfloo). Pestañas centradas en el encabezado (`Key`, `Label`, `Badge`, `Count`): la primera va elegida y cada una muestra el `[data-kiban-panel-pane]` de su `Key` (el llamador pinta `hidden` en los demás). Vacío, sin pestañas. Con `flamboyant.On(ctx)` el encabezado se envuelve en móvil (`max-md:flex-wrap`). |
| `drawer.Modal(cfg ModalConfig)` | done | Centrado, backdrop oscuro (`bg-black/40`). Mismos campos que SidePanel (incluido `FooterActions button.Group`) + `Icon templ.Component` opcional renderizado a la izquierda del título (caller pasa el block fully styled — patrón típico kiban: `<div class="w-8 h-8 rounded-full bg-kiban-primary-soft text-kiban-primary flex items-center justify-center"><svg…/></div>`). Para flujos HTMX-form-bound (modal con submit): wrapeá el `@drawer.Modal(...)` entero en un `<form hx-post=… hx-on::after-request="if(event.detail.successful){ kibanCloseOverlay('id'); }">`. |
| `drawer.Confirm(cfg ConfirmConfig)` | done | Preset de Modal con shape fijo: title (opcional) + message + cancel/confirm buttons. Default size `sm`. `cfg.PrimaryAction button.Options` es el botón de confirm; setear `Variant:"danger"` para deletes. Cancel se cablea automáticamente al `kibanCloseOverlay(id)`; label default "Cancelar". Para "are you sure?"-level simple usar `hx-confirm` nativo de HTMX; usar Confirm cuando se necesita styling kiban + HTMX wiring custom + título largo. |
| `drawer.HtmxConfirm{Title, Text, Strong, OK, Cancel, Tone}.Attrs()` | done | Los `data-kiban-confirm-*` de la confirmación flamboyant para un botón con `hx-post` (o cualquier petición htmx), en vez del `confirm()` del navegador. `Tone`: `ConfirmToneDanger` (por defecto, borrar) o `ConfirmToneInfo` (acción que no destruye: botón azul, foco en confirmar). `Strong` va en negritas dentro de `Text`. Para listas se suman los `-list`/`-item`/`-title-one`/`-ok-one`/`-more` al mapa. |

### Menu (`view/menu/`)

Kebab-style action menu para tablas y filas con varias acciones. El trigger es un botón con icono (reusa `button.Button` con `Variant:"icon"` + `IconComponent: icons.More()`); el panel es un dropdown `absolute right-0 top-full` con items renderizados como `<button role="menuitem">`. JS toggle/close + outside-click + Escape viven en `view/layout/base.templ` (`window.kibanToggleMenu`, `window.kibanCloseMenu`).

**Single-active**: abrir un menú cierra cualquier otro menú abierto en la página (matching native OS menu behaviour). Click fuera de cualquier `[data-kiban-menu]` cierra todos los abiertos. Escape cierra los menús primero, antes que cualquier overlay (para que cerrar el menú no dismisse el modal subyacente).

**Cierre automático tras click**: cada item agrega `window.kibanCloseMenu(id)` después del `OnClick` del consumer, así no hay que recordar cerrarlo manualmente.

**ID por instancia**: `cfg.ID` debe ser único en la página (ej. `apikey-menu-<rowID>`). Las funciones JS keyean por ese ID para encontrar trigger + panel.

| Componente | Estado | Notas |
|---|---|---|
| `menu.Config` (struct) | done | `ID string` (required, único en la página), `AriaLabel string` (aria-label del trigger, ej. "Acciones para {nombre}"), `Items []MenuItem`. Si `Items` está vacío, `Menu` no renderiza nada (consumer puede pasar lista vacía sin chequear). |
| `menu.MenuItem` (struct) | done | El `<span>` de la etiqueta lleva `data-kiban-menu-label` para que un item que muta su propio texto (el "copiado" de un copy-to-clipboard) lo encuentre sin depender del orden del markup. `KeepOpen bool` suprime el cierre automático: para un item cuyo feedback vive DENTRO del panel (un "copiar" que se vuelve un check por un momento) — con el cierre por default el panel desaparece antes de que se vea. El item pasa a ser dueño del cierre (`window.kibanCloseMenu('<id>')`); el click-afuera y Escape siguen funcionando igual. `Label string`, `OnClick string` (raw inline JS — el menú agrega `kibanCloseMenu` al final salvo `KeepOpen`), `Variant string` (`""`/`"default"` → `text-kiban-ink`; `"danger"` → `text-red-600` para destructivos), `Icon templ.Component` opcional a la izquierda, `Attrs templ.Attributes` para HTMX/data-* (mismo patrón que `button.Options.Attrs`). |
| `menu.Menu(cfg Config)` | done | Renderiza `<div class="relative inline-block" data-kiban-menu={id}>` con el trigger button + panel oculto. Panel se posiciona `absolute right-0 top-full mt-1 z-30`; asegurate de que el call-site tenga espacio a la derecha o abajo. Si `cfg.Items` está vacío, no emite nada. |

### Tabs (`view/tabs/`)

In-page tabs primitive — distinto de `layout.SubNav` (level-2 nav del shell que usa el estilo pill). Tabs usan underline-style para "switch view inside this page", pills mean "switch tools/sections in the app". Mantener visualmente diferenciados evita confundir state in-page con navegación global.

**Visual contract (polished SaaS look)**: el strip está envuelto en un `<div class="border-b border-kiban-border">` que dibuja un raíl gris de **1 px** a lo ancho del contenedor. El tab activo tiene un subrayado de **1 px** color `kiban-primary` (mismo grosor que el raíl) ajustado al ancho del label vía un `<span class="inline-block">` interno. Tabs inactivos preservan `border-transparent` 1 px para que la fila no se desplace verticalmente al cambiar el active. Gap entre tabs: `gap-3` (12 px). Active label en `kiban-primary` + `font-medium`; inactive en `kiban-ink3` con `hover:text-kiban-ink`. La regla de "mismo grosor de borde entre raíl y subrayado" está blindada por `TestStrip_ContainerBaselineMatchesActiveBorderWidth` — no bumpear uno sin el otro.

| Componente | Estado | Notas |
|---|---|---|
| `tabs.TabItem` (struct) | done | Una entrada del strip. Required: `Key string` (matched against activeKey), `Label string`, `Href string` (URL canónica para fallback de browser nav). Affordances opcionales: `Icon templ.Component` (slot a la izquierda del label, mismo patrón que `button.Options.IconComponent`), `Count int` + `HasCount bool` (badge pill a la derecha — el toggle explícito permite que un `0` real se renderice como "Inbox (0)" sin ambigüedad sentinel-vs-zero), `Disabled bool` (saca el `href`, mete `aria-disabled="true"` + `pointer-events-none` + `opacity-50`), `Title string` (atributo `title=""` nativo — útil para explicar el por qué cuando `Disabled=true`). Escape hatch HTMX: `Attrs templ.Attributes` (spread sobre el `<a>` para flujos `hx-get` / `hx-target` / `hx-push-url`). |
| `tabs.Strip(items []TabItem, activeKey string)` | done | Renderiza el strip con el visual contract descrito arriba. Active state es 100% caller-driven: si ningún `Key` matchea `activeKey`, no se resalta nada. Múltiples instancias en la misma página son seguras (cada `<a>` lleva su propio `href`/Attrs). **Responsive:** el contenedor lleva `overflow-x-auto` y cada tab `shrink-0 whitespace-nowrap`, así un strip con muchos tabs scrollea horizontalmente en móvil en vez de desbordar la página (verificado con 8 tabs a 375px; el `-mb-px` del baseline no genera scroll vertical). |
| `tabs.PanelConfig` (struct) | done | Input para `tabs.Panel` — el primitive de tabs in-page con switching CSS-only (sin network round-trip, a diferencia de `Strip` que navega via anchor hrefs). Campos: `ID string` (único en la página — la JS en `base.templ` keyea por ID para scopear handlers), `ActiveKey string` (tab visible al primer paint), `Tabs []TabHeader` (entries del strip en orden de display). |
| `tabs.TabHeader` (struct) | done | Una entrada del strip de `Panel`: `Key`, `Label`, `HasError` (punto rojo), `Icon templ.Component` opcional a la izquierda del label (flamboyant: `layout.ModuleIcon`) con `IconColor` (su color en la pestaña activa), y `Count` + `HasCount` (píldora con el número; el toggle deja mostrar un 0 real). Sin Href / Disabled: `Panel` es para switching CSS-only. **Flamboyant**: la tira de kiban-proto (subrayado bajo el label, ícono y contador que se tiñen sólo en la pestaña activa vía `group-data-[kiban-tabs-active]`) dentro de una tarjeta de radio 10 px; el cuerpo sin padding lateral propio. |
| `tabs.Panel(cfg PanelConfig)` | done | Container con strip header + body area. Switching CSS-only via `[data-kiban-tabs-active-key]` en el panel. Bodies se pasan como templ children (uno por tab via `Body(key)`). Empty `Tabs` renderiza sólo el body container (sin strip). La JS que flippea `data-kiban-tabs-active-key` en click vive en `view/layout/base.templ`. |
| `tabs.Body(key string)` | done | Wraps el contenido de una tab. Lleva `data-kiban-tabs-body data-kiban-tabs-key={key}`. CSS en `base.templ` muestra sólo el body cuyo key matchea el `data-kiban-tabs-active-key` del panel padre. |

### Detail row (`view/detail_row/`)

Read-only label/value pairs renderizados como una lista de dos columnas. Ubicuo en cualquier "Detalles" tab a través de los backends kiban (workfloo histórico, rekon payment detail, reportalos invoice detail, …). Dos entry points: `Row(label, value)` para un solo row (cuando el caller quiere controlar el wrapping container — interleaving condicional, mixing in flash banners) y `List(items)` que envuelve múltiples rows en un `<dl>` con vertical spacing.

| Componente | Estado | Notas |
|---|---|---|
| `detail_row.Item` (struct) | done | Un row en una llamada a `List`: `{Label, Value string}`. Callers que iteran ellos mismos pueden saltar este type y llamar `Row(label, value)` directo. |
| `detail_row.Row(label, value string)` | done | Renderiza una entrada label/value. Layout: flex con label column de ancho fijo + value column que flexea y wrappea contenido largo. Empty value collapsa al placeholder "-" para que el row nunca se vea visualmente roto al lado de rows poblados; la regla "hide row entirely when empty" vive en el caller. |
| `detail_row.List(items []Item)` | done | Wraps multiple rows en un `<dl class="space-y-3">`. Conveniencia para la lista plana — callers que necesitan interleaving deben componer `<dl>` ellos mismos y llamar `Row` directo. Empty input renderiza un `<dl>` vacío (no nil). |
| `detail_row.Columns(groups []Group)` | done | Datos de una ficha flamboyant en columnas a todo el ancho (5 en xl, 2 en sm, 1 en móvil) separadas por línea vertical. `Group{Title, Fields, Empty}`; `Field{Label, Text}` o `Field{Label, Value templ.Component}` (un `copyable.ID`, un enlace). Campo sin valor: raya. Grupo sin campos: el texto `Empty`. |
| `detail_row.Grid(items []GridItem)` / `GridWith(o GridOptions)` | done | Datos de un panel flamboyant dentro de una tarjeta (`card.PanelSection`): tres columnas (una en móvil), etiqueta chica en mayúsculas grises arriba y valor abajo; `GridItem{Label, Value, Mono}`; los datos sin valor no se muestran. Justo debajo del título de la tarjeta lleva la línea que los separa. `GridWith`: `Cols: 2`, `FieldLabels` (etiqueta como la de un campo de formulario, valor a 12 px: datos de sólo lectura entre formularios) y `Empty` (raya en lugar de esconder el dato vacío). |

### Stepper (`view/stepper/`)

Multi-stage progress indicator horizontal: dots numerados conectados por líneas, cada dot toma color según su status. Genérico across los backends que muestran un flujo secuencial multi-step (phases de autenticación NIP, onboarding wizards, KYC progress, payment settlement steps…).

**Visual contract**:
- Dot variant por status: `"complete"` → emerald background con checkmark icon; `"active"` → kiban-primary-soft background con border kiban-primary + position number; `"incomplete"` → surface background con border kiban-border + position number.
- Connector color matches el preceding stage's status: "complete → anything" dibuja la línea en emerald, "anything else → anything" dibuja en border gris.
- Status strings fuera de las 3 caen al appearance "incomplete" — un valor inesperado nunca explota el layout.

| Componente | Estado | Notas |
|---|---|---|
| `stepper.Stage` (struct) | done | Un slot en el stepper. `Label string` (texto debajo del dot — empty hides la label row pero mantiene el dot), `Status string` ("complete" / "active" / "incomplete"). |
| `stepper.StatusComplete` / `StatusActive` / `StatusIncomplete` (consts) | done | Exported para evitar stringly-typed values en el call site. |
| `stepper.Stepper(stages []Stage)` | done | Renderiza una row horizontal de stages con connectors entre dots. Empty input renderiza nada (no wrapper, sin whitespace artifact). Single stage renderiza sólo el dot (connector se draws sólo entre stages). |

### Timeline (`view/timeline/`)

Lista vertical de eventos dateados con un dot status-colored por row. Genérico across kiban: status logs (NIP send/validation events), audit trails (workfloo execution events), payment lifecycle ticks (rekon), delivery tracking (klin).

Cada row es `[dot] [label]                              [date]`, flexed para que la date sticka a la derecha y la label tome el middle. Date es opcional — cuando es empty, sólo el dot + label renderizan.

| Componente | Estado | Notas |
|---|---|---|
| `timeline.Event` (struct) | done | Un row en el timeline. `Label string` (status copy ya localizado por el caller), `Kind string` ("success" / "warning" / "info" / "danger" / "default" — drives el dot color), `Date string` (timestamp pre-formateado; empty hides la date column). |
| `timeline.KindSuccess` / `KindWarning` / `KindInfo` / `KindDanger` / `KindDefault` (consts) | done | Exported para evitar stringly-typed values. |
| `timeline.Timeline(events []Event)` | done | Renderiza un `<ul>` vertical de events. Empty input renderiza nada (sin wrapper) para que un parent block no termine con un `<ul>` vacío. Unknown Kind colapsa al "default" gris para que un valor inesperado nunca rompa la row. |

### Datetime (`view/datetime/`)

Renderiza instantes UTC como `<time>` que el script del `base` layout reescribe a la **timezone del navegador** del viewer (y su locale) en `DOMContentLoaded` y tras cada `htmx:afterSwap`. Patrón cross-kiban para "la DB guarda UTC pero cada usuario debe ver su hora local, sin ambigüedad": el servidor se mantiene timezone-agnostic (solo emite el instante en UTC RFC3339 en el atributo `datetime`), el cliente decide cómo mostrarlo. **No formatees fechas created/modified server-side con `.In(LocationMexico)` / `.Local()` / `.Format(...)` para HTML: pasá el `time.Time` crudo a `datetime.Local`.** (Sí seguí formateando server-side para outputs no-HTML como CSVs, donde no hay navegador que convierta.)

El JS que hace la conversión vive en `view/layout/base.templ` (una IIFE junto a las demás): busca `[data-ds-localtime]` y reescribe su texto con `toLocaleString`, y rellena `[data-ds-tzlabel]` con `Intl.DateTimeFormat().resolvedOptions().timeZone` + offset GMT.

| Componente | Estado | Notas |
|---|---|---|
| `datetime.Local(t time.Time)` | done | Renderiza `<time datetime="<RFC3339 UTC>" data-ds-localtime>` con un fallback server-side (UTC, sufijado " UTC") que el script pisa al cargar. `t.IsZero()` renderiza nada (celda vacía) — preserva el comportamiento "never-modified → empty" que los callers tenían al formatear server-side. |
| `datetime.TimezoneBanner()` | done | Línea `<p data-ds-tzlabel>` que el script rellena con la zona detectada ("Horarios mostrados en tu zona horaria: America/Mexico_City (GMT-6)"). Ponela una vez arriba de cualquier página/tabla con fechas para levantar la ambigüedad de fuseo. Vacía antes de que corra el script (sin flash engañoso). |

### Graphic bars (`view/graphic_bars/`)

Titled card de barras horizontales labeladas donde el label vive *adentro* del fill coloreado y el total (+ porcentaje opcional) va en una columna a la derecha. Reemplaza una librería de charts para las visuales de "share of ejecuciones" (estadísticas de A/B Testing, breakdowns de dashboard…): cuando la data son pocas categorías con un percent cada una, una barra CSS se lee mejor que un canvas y mantiene el label legible adentro de la barra en lugar de pelear con un eje externo. Replica el look del `AlphaGraphicCard` de React.

6-variant palette (fill / border / label): `error #ffe3e3/#ffc5c5/#b70000`, `success #ecfdf5/#aefcdd/#047857`, `warning #fff4d9/#ffce5f/#a76100`, `workfloo #f6efff/#d0b4ff/#2d02bb`, `primary #f1f7ff/#c7dfff/#0000cc`, `neutral #f5f6f7/#dee1e5/#2f3946`. Variante desconocida colapsa a `neutral` para que un valor inesperado nunca renderice una barra sin color.

| Componente | Estado | Notas |
|---|---|---|
| `graphic_bars.Bar` (struct) | done | Una barra. `Label string` (se dibuja adentro del fill), `Total string` (display ya formateado por el caller — un count "5", un money "$12.50", una duración "1h 30m"; el componente nunca formatea), `Percent float64` (0..100, maneja el ancho del fill y, salvo `HidePercent`, el label "%" de la derecha). |
| `graphic_bars.Options` (struct) | done | `Title string` (opcional), `Variant string` (uno de los `Variant*`), `HidePercent bool` (dropea el "%" de la columna derecha para métricas donde un porcentaje no aplica — duraciones, costos), `Bars []Bar`. |
| `graphic_bars.VariantError` / `VariantSuccess` / `VariantWarning` / `VariantWorkfloo` / `VariantPrimary` / `VariantNeutral` (consts) | done | Exported para evitar stringly-typed values. |
| `graphic_bars.GraphicBars(opts)` | done | Renderiza el card: título opcional + una barra por datum. Input vacío (`len(Bars)==0`) renderiza nada (ni título ni frame) para que un parent block no termine con un heading suelto sobre un card vacío. El ancho del fill se clampea a `[0,100]`. |

### Chart (`view/chart/`)

| Componente | Estado | Notas |
|---|---|---|
| `chart.Spark(o SparkOptions)` | done | Tendencia chica de una tarjeta: línea con área tenue y un punto en el último valor, en `Color`. SVG del servidor, sin Chart.js ni JS (sin ejes, leyenda ni tooltip). `SparkOptions{Values, Color, Width, Height, Class}`: `Width`/`Height` son el lienzo; se estira al ancho del contenedor y `Class` da la altura. Serie vacía no se dibuja. La usa `card.Bento`. |
| `chart.Stack` / `chart.Rank` / `chart.Compare` | done | Portados de kiban-proto (workfloo flamboyant). `Stack`: barra apilada con leyenda (`StackPart{Label, Value, Display, Color}`), los tramos en cero no se pintan. `Rank`: ranking de barras horizontales proporcional al mayor, con tramos opcionales por renglón. `Compare`: dos series por categoría con la diferencia en píldora (`Delta`). SVG/CSS del servidor, sin JS. Sólo los usan pantallas flamboyant. |

### Hero (`view/hero/`)

| Componente | Estado | Notas |
|---|---|---|
| `hero.Cycle(o CycleOptions)` | done | Encabezado azul con degradado de la página de inicio de un módulo flamboyant (rekon; Base y Monitoreo usan el mismo): chip del espacio (`Space` + `SpaceTile`), saludo (`Title`) y `Text`, botón blanco «N por revisar» (`PendingCount` > 0, `PendingLabel`, `PendingHref`, o `PendingAttrs` para un `<button>`, p. ej. `layout.InboxToggleAttrs`) y el ciclo del módulo: `Steps []CycleStep{Icon, Verb, Name, Sub, Badge, Href}` unidos por una línea (pensado para 3 a 6; en móvil se desplazan de lado), `StepsLabel` de aria-label. `Animated` pone destellos aqua que recorren la línea; los pasos entran escalonados; sin movimiento con `prefers-reduced-motion` (CSS en `base.templ`, `.kiban-cy-*`). |
| `hero.Detail(o DetailOptions)` + `CycleOptions.Action/TitleTrend/PendingIcon` | done | Portados de kiban-proto (workfloo flamboyant). `Detail`: encabezado de ficha (regreso, antetítulo, título renombrable en línea vía `Rename` con htmx `change`, `Meta` con `DetailChip`/`DetailText`, `Actions`, children debajo). En `Cycle`: `Action` (botón blanco con ▶ antes del de pendientes), `TitleTrend`/`TitleTrendDown` (píldora de variación junto al título), `PendingIcon` (ícono del botón, default campana). Con `flamboyant.On(ctx)` el chip del espacio sin placa lleva `pl-2.5`; apagado, como siempre. |

### Comment input (`view/comment_input/`)

Composición de alto nivel: textarea + `[file_chip_input.Field]` + botón submit, todo bajo un único `<form>`. Encapsula el look-and-feel para que cualquier proyecto que necesite un "post a comment" UI lo consuma con un solo callsite. Hoy lo usa klin para los comentarios de entrega; fue diseñado para que rekon (notas en órdenes de pago) / crm (actividad por cliente) / futuros tools tengan la misma UX sin re-implementar.

**Reglas que respeta**:
- HTMX-agnóstico: el form es POST plano al `Options.Action`. Los consumers que quieran HTMX inyectan los atributos vía `Options.FormAttrs` (mismo patrón que `button.Options.Attrs`, `input.Toggle.attrs`, etc.).
- File handling delega 100% en `view/file_chip_input` — comment_input ya no carga JS propio, sólo lo compone. Esto significa que cualquier mejora en el chip-uploader (drag&drop, previews, etc.) se hace en `file_chip_input` y comment_input la hereda gratis. El submit del comment_input lleva `data-kiban-file-chip-submit="<filesID>"` para que la JS de file_chip_input lo deshabilite mientras haya un archivo inválido.
- Reusa `card.Card`, `flash.Success`/`Error`, `input.Textarea`, `file_chip_input.Field`, `button.Button` — cero primitivas nuevas a este nivel.

| Componente | Estado | Notas |
|---|---|---|
| `comment_input.Options` (struct) | done | Configura el `Field`. Sólo `Action` es required. Defaults razonables para todo lo demás (Title="Nuevo comentario", SubmitLabel="Enviar", Placeholder="Escribe un comentario…", textName="text", filesName="files", id="comment-input"). Toggles importantes: `Multiple bool` para multi-archivo, `MaxSizeBytes int64` para el cap por archivo client-side, `Accept string` para `<input accept>`, `DisableFiles bool` para text-only, `WithoutCard bool` para skipear el `card.Card` chrome (consumer renderiza su propio container), `FormAttrs templ.Attributes` para escape hatch HTMX. Round-trip de error: `TextValue` + `TextError` para draft + per-field error; `GlobalError` para flash banner; `Success` para flash post-submit. `MaxChars int` es informativo (renderiza "Máximo N caracteres" como hint del textarea); el server sigue siendo el de la verdad. |
| `comment_input.Field(opts Options)` | done | El templ. Emite (en orden): título + subtítulo opcionales, banners de Success/GlobalError si aplica, el `<form>` con `enctype="multipart/form-data"` apuntando a `Action`, textarea, `[file_chip_input.Field]` con id `<opts.ID>-files`, botón submit con `data-kiban-file-chip-submit="<id>-files"` para que la JS de `file_chip_input` lo deshabilite mientras hay archivos inválidos. Múltiples instancias en la misma página funcionan: cada `Options.ID` produce un par único `<id>-form` / `<id>-files`. |

### JSON viewer (`view/jsonviewer/`)

Nested-accordion viewer for arbitrary JSON-shaped Go values (typical input: the result of `json.Unmarshal(...)` into `interface{}`). Each object/array level renders as a collapsible accordion; primitive values inside a level render as `key: value` rows. Mirrors the React `JsonViewer` from KDS so workfloo-htmx's Histórico-detail "Consulta"/"Respuesta" tabs match the React MF's UX.

**Why native `<details>`**: per-node expand state lives in the DOM element itself, so individual toggles need zero JS and are keyboard / screen-reader accessible for free. The only inline script is the "Expandir todo / Ocultar todo" master toggle, scoped to the wrapper via `data-jsonviewer-target` so multiple viewers on the same page stay independent.

**Input shapes**: walks `map[string]any` / `[]any` / primitives (`string`, `bool`, `float64`, `nil`); anything else falls through to `fmt.Sprint(v)` so unusual types degrade gracefully instead of panicking. Keys that all parse as integers sort numerically (array-index keys), otherwise alphabetically — matches the React component's `getObjectTemplate` rule. Empty containers and `nil` collapse to the `EmptyMessage` placeholder so the viewer never shows a blank frame.

| Componente | Estado | Notas |
|---|---|---|
| `jsonviewer.Options` (struct) | done | `Data any` (required — pass the raw decoded JSON), `ID string` (DOM id of the wrapper; defaults to `kiban-jsonviewer`, override when multiple viewers share a page so each master toggle stays scoped), `EmptyMessage string` (Spanish placeholder when `Data` is nil/empty; defaults to "Sin información."). |
| `jsonviewer.View(opts)` | done | Renders the wrapper + master toggle button + recursive accordion tree. Top-level primitives don't get a redundant outer accordion (the level itself is the frame); nested objects/arrays each become a `<details>` with the key as the summary. Per-node toggle is native; the inline JS only watches `[data-jsonviewer-toggle-all]` clicks and flips every `<details data-jsonviewer-node>` inside the target wrapper. |

### Code editor (`view/code_editor/`)

CodeMirror 5 wrapper for code-editing surfaces (JS / Python / etc.). Page must opt in via `layout.Config.LoadCodeMirror = true` so the CDN bundle ships; the wrapper falls back to a styled `<textarea>` when CodeMirror isn't loaded.

**Architecture:**
- The templ renders a labelled `<textarea>` inside `<div data-kiban-code-editor data-language="…">`.
- Init JS in `view/layout/base.templ` scans for `[data-kiban-code-editor]` on `DOMContentLoaded` + `htmx:afterSwap`, picks a mode from `data-language` (`nodejs20` / `javascript` → JS mode, `python312` / `python` → Python mode, default → JS), and replaces the textarea with a CodeMirror instance via `CodeMirror.fromTextArea`.
- `editor.on('change', editor.save)` keeps the underlying textarea in sync so `new FormData(form)` reads the latest code on submit. Wrappers are stamped with `data-kiban-code-editor-ready="1"` so a second init pass (from a re-fire of `htmx:afterSwap`) doesn't double-wrap.
- Theme: `neo`. `viewportMargin: Infinity` so the editor grows with content.

**Languages:** add a new keyword to the JS `modeFor` switch in `base.templ` AND load the corresponding CodeMirror mode script in the `LoadCodeMirror` block.

| Componente | Estado | Notas |
|---|---|---|
| `code_editor.Options` (struct) | done | `Name` (form field, required), `Label`, `Value`, `Hint`, `ErrMsg` (mutually exclusive with Hint, same contract as `view/input/*`), `Language` (`nodejs20`/`python312`/`javascript`/`python`), `Required` (red asterisk), `Rows` (pre-init textarea height; defaults to 12). |
| `code_editor.CodeEditor(opts)` | done | Renders the wrapper + textarea. Init JS upgrades it to a CodeMirror surface when the page loads CodeMirror. |

### Canvas (`view/canvas/`)

Vertical tree of HTML node cards connected by SVG edges. Used by the workfloo editor for the locked, no-drag, sequential-build canvas (per the workfloo CLAUDE / spec: nodes never overlap, the user can't reposition them, building is sequential). Layout is plain flex/grid — overlap is impossible by construction; the JS only paints the lines that connect the cards.

**Architecture:**
- The cards (`Node`) and "+" edge buttons (`EdgeButton`) are plain HTML rendered server-side; `Canvas` is the outer wrapper that hosts them.
- The wrapper carries `data-edges` as a JSON-encoded list of `{from, to, label?, variant?}`. The runtime JS (in `view/layout/base.templ`, scoped to `[data-kiban-canvas]`) measures each referenced node's DOM rect and paints SVG paths into the `<svg data-kiban-canvas-edges>` overlay.
- Edge shape: same-column siblings → straight vertical line. Cross-column (branches) → three-segment orthogonal path (down → across → down). `variant="error"` paints the line in red-600 to mark the workfloo's `NextErrorNodeId` path.
- Re-runs on `DOMContentLoaded`, `htmx:afterSwap` (scoped to the swap target), and debounced `window.resize`. `window.kibanCanvasRender(root?)` is exposed for callers that mutate canvas DOM outside HTMX.

**Branching:** the `Canvas` body is a single flex column today. When branching is needed (decision-tree children), the caller renders multiple child columns side-by-side inside `Canvas` children; the edge JS handles cross-column lines automatically. Branch primitives (e.g. a `Branch` templ) are planned but not yet implemented — for the linear MVP the single-column layout suffices.

| Componente | Estado | Notas |
|---|---|---|
| `canvas.NodeOptions` (struct) | done | `ID` (required, must be unique within the enclosing Canvas), `Title`, `Subtitle`, `Icon templ.Component`, `Status` (`canvas.StatusOK`/`StatusError`/`StatusNotConfigured`; empty = ok), `Href` (renders an `<a>` instead of `<div>`), `Attrs templ.Attributes` (HTMX/data-*), `ActionMenu templ.Component` (slot in the card's top-right, typically a `view/menu` kebab). |
| `NodeOptions.Tile/Outcome/OutcomeLabel` + tarjeta flamboyant | done | Portado de kiban-proto (editor de workfloo flamboyant). Con `flamboyant.On(ctx)`: `Canvas` lleva `data-kiban-canvas-compact` (pasos más juntos) y `Node` pinta la tarjeta flamboyant (cuadro de 36 px con `Tile` o `Icon`, estado como píldora abajo, acciones en una barrita al pasar el mouse); `Outcome` (`OutcomeSuccess`/`Danger`/`Neutral`) la vuelve la píldora de resultado de una rama. Apagado, la tarjeta de siempre. |
| `canvas.EdgeOptions` (struct) | done | `From string` + `To string` reference NodeOptions.ID values; optional `Label string` rendered at the edge midpoint (decision-tree branch labels like "Sí"/"No"); optional `Variant string` — `"error"` paints the line red. Serialized to JSON on the wrapper as `data-edges`; the runtime JS picks it up. |
| `canvas.CanvasOptions` (struct) | done | `ID` (defaults to `kiban-canvas`), `Edges []EdgeOptions`, `EmptyMessage` (centered placeholder when caller passes no children), `EmptyAction templ.Component` (optional secondary slot under the empty message — typically a button). |
| `canvas.EdgeButtonOptions` (struct) | done | `AriaLabel string` (required, e.g. "Agregar nodo después de X"), `Attrs templ.Attributes` (HTMX wiring or onclick to open the connector picker). |
| `canvas.Canvas(cfg)` | done | Outer wrapper + SVG edge overlay + flex column for children. Children are typically a mix of `Node` and `EdgeButton`. Empty-state slot renders when the caller passes no node children but did supply `EmptyMessage`. |
| `canvas.Node(opts)` | done | One card: icon + title + optional subtitle + optional action menu + status pill (rendered only for non-ok statuses). Becomes an `<a>` when `Href` is set. |
| `canvas.EdgeButton(opts)` | done | The "+" affordance rendered between two nodes (or before the first node). Caller wires HTMX in `Attrs`. |

### Feature (`view/feature/`)

Marca en un templ lo que depende de una funcionalidad que todavía no está (o no siempre está) prendida. La vista no decide: lee las banderas del contexto del request, que llena quien renderiza. En producción, un middleware del módulo desde su configuración (feature flag: se despliega apagado, se prende sin tocar el templ). En kiban-proto, el selector de fase de la topbar, con el modo «Comparar» que muestra todo y resalta cada bloque con su etiqueta («Fase 2»). Las banderas se nombran por funcionalidad (`cuotas`), nunca por fase.

| Componente | Estado | Notas |
|---|---|---|
| `feature.With(ctx, Flags{Enabled, Compare, Labels})` | done | Deja las banderas en el contexto. Va en el contexto del **request** (`c.Request = c.Request.WithContext(…)`), porque `view.Render` renderiza con `c.Request.Context()`. Sin banderas todo está apagado. |
| `flamboyant.On(ctx)` / `flamboyant.Flag` | done | Paquete `view/flamboyant`: dice si el request se pinta flamboyant (bandera `shell-flamboyant` o modo Comparar). Lo consultan el shell y los componentes con variante; vive aparte de `layout` para no hacer ciclo (layout importa componentes). Por lo mismo `feature` no importa componentes: la etiqueta del modo Comparar lleva las clases de `badge.Variant` escritas a mano. |
| `flamboyant.Ruta(ctx, path)` / `Renombres` / `ConNombreNuevo` / `ConNombreViejo` | done | Nombres nuevos de los módulos en la URL, sólo con flamboyant: `/workfloo` → `/solicitudes`, `/rekon` → `/pagos`, `/link` → `/fuentes`, `/klin` → `/cumplimiento`, `/klin-internal` → `/cumplimiento-interno` (crm y kiban-cloud no cambian). `Ruta` devuelve el path con el nombre nuevo si `On(ctx)`, si no tal cual: las vistas flamboyant arman con ella sus enlaces y redirecciones, y el shell la aplica a todos sus `Href` (módulos, sub-menú, `SubAction`, menú del usuario, salir y cambio de espacio). Sólo cambia un segmento completo (`/klin` no toca `/klin-internal` ni `/workfloo-templates`). `ConRutas`/`AceptaNombresNuevos`/`PorNombreNuevo` son la marca que deja `middleware/rutas` en el contexto. |
| `feature.Enable(ctx, names...)` | done | Prende banderas sin apagar las que el contexto ya traía. Para cuando más de un middleware aporta banderas (`authcookie` las del shell, el módulo las suyas); `With` pisaría lo anterior. |
| `feature.Enabled(ctx, name)` / `Comparing(ctx)` / `Label(ctx, name)` | done | Lectura. `Enabled` sirve para un `if` en el templ cuando Block/Replace no alcanzan. `Label` cae al nombre de la bandera. |
| `feature.Block(name) { children }` | done | Hijos sólo si la bandera está prendida; en Comparar siempre, dentro de un marco punteado con `badge.Variant(label, "info")` y `data-feature="<name>"`. Apagada y sin Comparar no emite nada. Prendida no deja rastro en el HTML. |
| `feature.Replace(name, before, after)` | done | Para lo que cambia en vez de agregarse. Prendida `after`, apagada `before`; en Comparar los dos, `before` primero, atenuado (`opacity-60`) y etiquetado «antes · label». |

### Form binding (`binding/`)

**Convención cross-project**: este paquete es la única fuente de traducciones de errores de validator across todos los proyectos kiban. Cuando un proyecto registra un validator tag custom (`regexRFC`, `regexCURP`, `regexCLABE`, etc.), también debe registrar acá el mensaje en español via `RegisterMessage` — así el wording se mantiene consistente entre rekon, crm, y futuros proyectos. **No copy-pastear el switch de mensajes en cada proyecto**: el dispatcher vive acá y se extiende via la función pública `RegisterMessage`.

| Componente | Estado | Notas |
|---|---|---|
| `binding.FieldErrors(err) map[string]string` | done | Mapea `validator.ValidationErrors` → claves = nombre del tag `form:"…"`, valores = mensaje en español. Internamente delega a `MessageFor` (incluyendo el fallback a "Valor inválido" para tags desconocidos). |
| `init()` en el package | done | Registra `TagNameFunc` en el validator de Gin para que use `form:"…"` como key. Corre automáticamente al importar el package. |
| `binding.MessageFor(tag, param string) string` | done | Lookup público. Orden: (1) registrados via `RegisterMessage`, (2) tags built-in (`required`, `email`, `min`, `max`, `len`, `url`, `oneof`, `gt`, `gte`, `eqfield`), (3) "Valor inválido" como fallback. Útil cuando el handler necesita el mensaje de un tag fuera del flujo de `FieldErrors` (ej. building API JSON responses). |
| `binding.RegisterMessage(tag string, formatter func(param string) string)` | done | Registra el mensaje en español para un tag custom. El formatter recibe el `param` del tag (lo que va después del `=` en `binding:"tagName=param"`); ignorar cuando el tag no toma parámetro. **Override**: las registraciones custom ganan sobre los built-ins, así un proyecto puede tweakear el wording de un tag estándar (`required`, etc.) si producto lo pide. **Panics** si `tag == ""` o `formatter == nil` — ambos son bugs de programación que serían silently broken sin el panic. Patrón típico: llamar desde un `init()` o setup en el `cmd/api/main.go` del consumidor, antes de servir requests. |

### HTMX helpers (`htmx/`)

Helpers de controller para trabajar con headers HTMX. Centralizan los nombres de header y la rama HTMX-vs-browser para que ningún handler open-codee `c.GetHeader("HX-Request") == "true"` ni se olvide del branching cuando hace un redirect.

Import:
```go
ds_htmx "github.com/kiban-cloud/go-kiban-design-system/htmx"
```

| Componente | Estado | Notas |
|---|---|---|
| `htmx.IsRequest(c *gin.Context) bool` | done | `c.GetHeader("HX-Request") == "true"`. Usado en handlers para decidir entre `Page(layout, view)` (full page, browser nav) y `Content(view)` (partial, HTMX swap). |
| `htmx.Redirect(c *gin.Context, url string)` | done | Redirect que funciona para ambos casos. HTMX request → `HX-Redirect: url` header + HTTP 200 (HTMX hace la navegación client-side). Browser request → `c.Redirect(302, url)`. **Importante**: llamar `c.Redirect(302, url)` directo en una request HTMX falla silenciosamente — HTMX swap-ea el body del redirect dentro del target div en lugar de navegar. Este helper hace que the right thing sea el default. Se usa 302 (`StatusFound`) en el path de browser, matcheando el patrón dominante en rekon + crm; 303 (StatusSeeOther) sería más correcto semánticamente para POST-then-GET pero la diferencia práctica es nula. |
| `htmx.TriggerName(c *gin.Context) string` | done | Atajo a `c.GetHeader("HX-Trigger-Name")` — el `name` attribute del element que disparó la request HTMX. Útil cuando un form tiene multiple submit buttons y el handler necesita saber cuál se clickeó. Empty string cuando el header no está. |

### Errores HTMX (`htmxerror/` + `view/errormsg/`)

Patrón compartido para que los errores dejen de quedar encapsulados en respuestas HTTP 200 — el problema es que GCP Cloud Monitoring alerta sobre status codes no-2xx, así que un error renderizado dentro de un 200 es invisible para los monitores. `htmxerror.Respond(c, err)` deriva el status real (4xx/5xx) desde el error, renderiza el fragmento HTMX correspondiente, y stashea el error en el gin context (`ERROR_MESSAGE`) para que el logger middleware de go-kiban-fullstack lo registre. El usuario ve el error en contexto; los monitores ven el non-200.

Motor debajo: `github.com/kiban-cloud/go-kiban-fullstack/pkg/infrastructure/http/htmx` (mapeo genérico + `Config`/`Default`) y `pkg/domain/errors` (sentinels canónicos). `htmxerror` los re-exporta para que los controllers del consumidor **no** importen go-kiban-fullstack directo (mismo criterio que `authcookie` re-exportando `GetAuthorization`).

**Infra cliente (en `view/layout/base.templ`, ya cableada):** extensión `htmx-ext-response-targets` cargada + `hx-ext="response-targets"` en el `<body>` + `<div id="global-error-banner">` + limpieza de `data-error-type`/`data-success-type` en `htmx:beforeRequest`. Contrato de routing de los forms del consumidor: `hx-target-4xx="this"` (el error se rinde en el form) y `hx-target-5xx="#global-error-banner"` (banner global).

Import:
```go
htmxerror "github.com/kiban-cloud/go-kiban-design-system/htmxerror"
```

| Componente | Estado | Notas |
|---|---|---|
| `htmxerror.Setup(projectMapper)` | done | Cablea el `Config` package-level de go-kiban-fullstack con los fragmentos del DS + `DefaultRender` + el mapper del proyecto (nil si no hay errores propios). Llamar **una vez al boot**, antes de servir. Idempotente (re-llamable en tests). |
| `htmxerror.Respond(c, err, opts...)` | done | Escribe la respuesta de error: status derivado de `err` + fragmento mapeado. Sólo en paths de error. Requiere `Setup` previo. |
| `htmxerror.WithFormFallback(form)` | done | Re-rinde `form` con el status 4xx (para conservar values/field-errors) en lugar del fragmento canónico. Sólo se honra en 4xx (5xx va al banner global, donde un form se vería roto). |
| `htmxerror.TagError(c, err)` | done | Stashea el error para el logger middleware sin escribir respuesta. Para degradación parcial que devuelve 200 (una sección del dashboard que rinde estado degradado en vez de tumbar la página). No-op si `err` es nil. |
| `htmxerror.StatusForError(err)` | done | Devuelve el status que usaría `Respond`, sin renderizar. |
| `htmxerror.ErrInvalidInput`/`ErrValidation` (→422), `ErrNotFound` (→404), `ErrUnauthorized` (→401), `ErrForbidden` (→403), `ErrAlreadyExists`/`ErrConflict` (→409), `ErrExternalServiceUnavailable` (→502) | done | Sentinels canónicos re-exportados. Los sentinels de usecase los envuelven con `fmt.Errorf("%w: …", htmxerror.ErrX)` para que `errors.Is` traverse y `Respond` los mapee. Errores fuera del set canónico → `ProjectMapper` → fallback 500 banner. |
| `htmxerror.ProjectMapper` / `Renderable` / `Option` (type aliases) | done | Aliases a los tipos de go-kiban-fullstack para declarar el mapper del proyecto contra tipos del DS. |
| `errormsg.Banner(msg)` | done | Fragmento 5xx/429 + fallback 500. `data-error-type="system"`, dismiss × que limpia `#global-error-banner`. Estilo rojo (matchea `flash.Error`). |
| `errormsg.Validation(msg)` | done | Fragmento 422/409. `data-error-type="validation"`, sin dismiss (in-place en el form, lo limpia el próximo submit). |
| `errormsg.NotFound(msg)` | done | Fragmento 404. `data-error-type="not-found"`, estilo muted. |
| `errormsg.Unauthorized()` | done | Fragmento 401. `data-error-type="unauthorized"`; recarga la página tras 1.5s para que el authcookie middleware capture la sesión inválida y redirija al login del proyecto (no hardcodea `/login`, queda project-agnostic). |
| `errormsg.Forbidden()` | done | Fragmento 403. `data-error-type="forbidden"`. |

**Cómo lo consume un proyecto (rekon/crm/klin/workfloo/microservices)** — 3 pasos, pendientes de hacer por repo en la siguiente iteración:
1. **Boot**: `htmxerror.Setup(projectMap)` en `main.go`/DI, donde `projectMap` mapea los errores propios del tool (rate limit, dependencias externas específicas) o `nil`.
2. **Dominio**: los sentinels de usecase envuelven un canónico (`var ErrX = fmt.Errorf("%w: …", htmxerror.ErrValidation)`).
3. **Call sites**: reemplazar `view.Render(c, http.StatusOK, comp)` en paths de error por `htmxerror.Respond(c, err, htmxerror.WithFormFallback(form))`; y en los forms, agregar `hx-target-4xx="this"` + `hx-target-5xx="#global-error-banner"`.

**kiban-cloud-backend** es JSON API (sin HTMX): ahí el equivalente es que los errores devuelvan status ≠200 en `c.JSON` — no aplica response-targets ni fragmentos.

### Middleware (`middleware/authcookie/`)

| Componente | Estado | Notas |
|---|---|---|
| `authcookie.New(uc, loginURL) *Middleware` | done | Constructor con dependencias explícitas. Cada proyecto lo wirea según su DI: rekon llama directo en el container; crm lo envuelve en una struct con tag `inject:""` que delega tras `SetupAfterInjection`. |
| `(*Middleware).Middleware() gin.HandlerFunc` | done | El gin handler. Lee cookies `kiban_session` + `kiban_space_id`, valida vía `IAuthorizationAuthorizeWithSessionUseCase` de go-kiban, setea `controller_core_model.CONTEXT_KEY_AUTHORIZATION_OBJECT`. En falla emite `HX-Redirect` (HTMX) o `c.Redirect` (browser). |
| `authcookie.GetAuthorization(c)` | done | Re-exporta `controller_core_middleware.GetAuthorization` para que los htmx controllers no tengan que importar go-kiban directamente. |
| `authcookie.CookieSession`, `CookieSpaceID` | done | Constantes con los nombres de las cookies. |
| Nombre del módulo según el diseño (`authcookie`) | done | En un módulo que pasa por `middleware/rutas`, tras resolver las banderas: flamboyant con el nombre viejo (`/workfloo/…`: una notificación, un marcador, un enlace de una pantalla de siempre) responde 308 al nuevo (`/solicitudes/…`), y sin flamboyant con el nombre nuevo (un enlace compartido) 308 al viejo. Conserva el query, el método y el cuerpo; htmx sigue el 308 solo. Va con `Cache-Control: no-store`: el destino depende del diseño prendido, y un 308 guardado en los dos sentidos deja la página dando vueltas. Sin el envoltorio no redirige: no manda al nombre nuevo a un módulo que todavía no lo sirve. Además, en una respuesta flamboyant lleva al nombre nuevo lo que el módulo manda al navegador (`middleware/rutas/writer.go`): los headers de redirección (`Location`, `HX-Redirect`, `HX-Location` si es un path, `HX-Push-Url`, `HX-Replace-Url`) y, si es `text/html`, los atributos con URL relativa (`href`, `action`, `formaction`, `src`, `hx-get/post/put/patch/delete/push-url/replace-url` y `data-*-url/-href/-action/-path/-src`). El HTML se junta en memoria y se reescribe al final. No toca URLs dentro de JS (llegan por el 308), absolutas ni lo que no es HTML. Así las vistas y los controllers del módulo no cambian. |
| `rutas.AceptarNombresNuevos(h http.Handler)` | done | Paquete `middleware/rutas`. Envuelve el handler del servidor (`http.ListenAndServe(addr, rutas.AceptarNombresNuevos(engine.Handler()))` en lugar de `engine.Run`): un request con el nombre nuevo llega a las rutas de siempre con el path traducido al viejo, sin registrar cada ruta dos veces, y todo request queda marcado en el contexto. El balanceador tiene que mandar los dos prefijos al módulo (`lb_path_prefixes` en kiban-infra). `rutas.Aplicar(c)` va en lugar de `c.Next()` al final de un middleware de sesión, ya con las banderas en el contexto: hace el 308 y la reescritura de abajo. Lo llama `authcookie`; un middleware de sesión propio (el de staff de klin) lo llama igual. |
| Banderas del shell en `authcookie` | done | Tras autorizar, si la compañía tiene el feature flag `authcookie.FeatureShellFlamboyant` (`SHELL_FLAMBOYANT` en `feature_flags` de kiban-cloud) prende `layout.FlagShellFlamboyantSwitch`, y además `layout.FlagShellFlamboyant` si la cookie `kiban_ui` dice `flamboyant`. Sin cookie se ve el diseño actual; si además viene la cookie `kiban_aviso_diseno=1`, prende `layout.FlagAvisoNuevoDiseno`. Ningún módulo registra nada. En local (fuera de Cloud Run) `KIBAN_FEATURES=SHELL_FLAMBOYANT` (`authcookie.EnvLocalFeatures`, lista separada por coma) cuenta como si la compañía tuviera el flag. Para una bandera propia del módulo, `authcookie.HasFeature(auth, "MI_FLAG")` hace lo mismo: flag de la compañía o, en local, `KIBAN_FEATURES`. |

## Migrar un módulo a flamboyant

Flamboyant es el rediseño de kiban cloud que viene de kiban-proto. Convive con el diseño de siempre detrás de una bandera hasta que se apague el viejo. Esta sección es el «cómo» para quien migre un módulo (workfloo, rekon, link, klin…); el «qué» de cada componente está en el catálogo de arriba. El CRM (`crm-backend`, rama local `mike-claude/flamboyant`) fue el primero y es la referencia de código.

### Ramas y versiones

- **El DS flamboyant vive en la rama `flamboyant`, nunca en `main`**: `main` sigue saliendo a producción mientras dura el rediseño. Se trabaja en una rama propia (`<prefijo>/flamboyant`) con PR hacia `flamboyant`.
- **Versiones prerelease `v0.0.78-flamboyant.N`**, un tag anotado sobre el commit del merge. Lo publica más de una persona: antes de numerar, `git fetch --tags` y revisar el último (`git tag -l 'v0.0.78-flamboyant.*' --sort=-v:refname | head -1`).
- **El módulo consume el tag, no un `replace`.** El `replace` a `../go-kiban-design-system` es sólo para desarrollar; antes de commitear en el módulo se quita y se instala el tag (`GOPRIVATE=github.com/kiban-cloud go get github.com/kiban-cloud/go-kiban-design-system@<tag>` + `go mod tidy`).
- **Lo que sirve a más de un módulo se hace aquí**, con su variante flamboyant y su fila en el catálogo, antes de usarlo en el módulo. El módulo no copia markup ni JS del DS.

### Fuente de verdad: el proto

- El diseño es el de kiban-proto (`vendor/kiban.mx/kiban-cloud/<módulo>/`; el del CRM, con el comportamiento de cada pantalla, está en `crm/view/flamboyant/flamboyant/app.js`). Textos, orden de columnas, avisos, confirmaciones y estados vacíos se copian de ahí, no se reinventan.
- Lo que el proto muestra con datos de ejemplo de **otro** módulo (p. ej. las pestañas de la ficha del cliente que leen de workfloo o rekon) no se inventa en el módulo: se deja en estado vacío («Próximamente», `card.Empty`) hasta que el módulo dueño exponga esos datos.

### La bandera

- **Cómo se prende**: `authcookie` la resuelve sola (feature flag `SHELL_FLAMBOYANT` de la compañía + cookie `kiban_ui=flamboyant` del switch del menú de usuario). El módulo no registra nada. En local, `KIBAN_FEATURES=SHELL_FLAMBOYANT` en su env.
- **Dónde se pregunta**: `flamboyant.On(c.Request.Context())` en el controller, para decidir qué vista renderizar y qué consultas hacer. En los `.templ`, `flamboyant.On(ctx)` sólo para ajustes chicos dentro de una vista compartida; si la pantalla cambia de verdad, va en su propio archivo.
- **La URL lleva el nombre nuevo del módulo** (`/solicitudes`, `/pagos`, `/fuentes`, `/cumplimiento`) sólo con la bandera. El módulo envuelve su servidor con `rutas.AceptarNombresNuevos`, y nada más: `authcookie` reescribe enlaces, redirects y headers de htmx de las respuestas flamboyant. `flamboyant.Ruta(ctx, path)` queda para lo que no es un atributo HTML (una URL armada en JS, un correo). Lo que lea la URL del navegador (`HX-Current-URL`) la pasa por `flamboyant.ConNombreViejo` antes de compararla con sus rutas, y las cookies con path del módulo van con `Ruta` (o con `/`). Las pantallas de siempre no cambian.
- **Pantalla por pantalla, archivo aparte**: `list_flamboyant.templ` junto a `list.templ`, `detail_flamboyant.templ`, `new_panel.templ`, etc. Con la bandera apagada el módulo se ve **exactamente** como antes: las rutas, los handlers y las vistas de siempre no cambian de comportamiento.

### Cómo se arma cada pantalla

- **Lista**: `filterbar.Bar` (búsqueda y filtros en línea), `table.Table` con `Sort`/`SortAttrs` (el orden lo hace el servidor sobre todos los datos), `table.RowWith` con `hx-get` al panel, `table.BulkActionBar` y `table.Pagination` con `Lead`/`Pages`. Una petición htmx responde sólo el contenido de la tabla; la barra de filtros no se repinta (su estado viaja con `filterbar.State` y los conteos con `filterbar.Counts`, oob).
- **Alta, ficha y edición van en paneles, no en páginas**: `drawer.FormPanel` (alta, edición) y `drawer.ViewPanel` (ficha). La misma URL sirve el panel solo a htmx y la página con el panel abierto (`Standalone`) a una carga directa, así un enlace compartido abre lo mismo.
- **Los disparadores llevan `data-kiban-panel-open`** (`"half"` para el de 50 %): el panel aparece al instante con una hoja de carga mientras llega la respuesta.
- **Las consultas independientes de un panel corren en paralelo** (kiban cloud, otro módulo, Mongo): en fila suman sus tiempos y el panel se siente lento. Cada goroutine escribe su propio campo, marca sus errores con `htmxerror.TagError` (seguro entre goroutines) y se protege con `recover` (un panic fuera de la goroutine del request tumba el servidor). Referencia: `paralelo` en `crm-backend/internal/controller/http/htmx/customers/customers_detail.go`.
- **Borrar** usa la confirmación `data-kiban-confirm-*` (con `-item` desde un panel, con la lista de casillas desde la franja de selección), no `hx-confirm`.

### Avisos después de una acción

Cada acción que termina bien deja su aviso, con el texto del proto («Se eliminó el cliente «X».»). Cómo llega depende de a dónde va el usuario:

- **La acción redirige a otra página** (crear y abrir lo creado, un form sin htmx): el aviso cruza el redirect en una cookie de un solo uso (corta, `httpOnly`, con el path del módulo) que la página siguiente lee y borra. Referencia: `crm-backend/internal/controller/http/htmx/flash.go`.
- **La acción cierra el panel y el usuario vuelve a la lista** (eliminar): no se redirige, porque se pierde el filtro, la página y el aviso. La respuesta repinta la lista **con el estado que el usuario estaba viendo**, leído del header `HX-Current-URL` (no del form), con el aviso arriba; cambia el destino con `HX-Retarget`/`HX-Reswap` y cierra el panel con `HX-Trigger: drawer.ClosePanelEvent` (sale con su animación).
- **La acción se hizo en un panel que debe quedar abierto** (guardar la edición: vuelve a la ficha): se responde la ficha con el aviso y la lista va como `hx-swap-oob`.

### Consultas que la lista necesita

- **Conteos por opción de filtro** (el número junto a cada opción): un solo `aggregate` con `$facet`, donde cada filtro se cuenta con los demás aplicados pero sin el suyo (como el menú del proto). El `$match` vacío va como `bson.D{}`, nunca `nil` (Mongo lo rechaza).
- **El total para el pie** («1–10 de N») sale de esos mismos conteos; no hace falta otra consulta.
- **«Seleccionar los N que coinciden»** manda `all_matching=1`: el servidor vuelve a resolver los registros con los filtros del form, nunca confía en una lista de ids del cliente.
- Lista, conteos y catálogos (etiquetas) se piden en paralelo.

### Antes de dar una pantalla por terminada

- Comparada con el proto lado a lado, incluidos avisos, confirmaciones, estados vacíos y errores.
- Probada con la bandera apagada: el diseño de siempre sigue igual.
- Textos por `i18n.T` con clave en `es.toml` y `en.toml`.
- Tests de vista para cada rama nueva del `.templ` y de controller para lo que decide la bandera; la suite con `-race` si hay consultas en paralelo.
- Lo que el proto pide y depende de otro módulo queda anotado como pendiente de ese módulo, no a medias en este.

## Convenciones

### Templ

- Funcs templ exportadas (`PascalCase`) cuando los consumidores las usan. Lowercase para helpers internos.
- Cada componente vive en su subpackage. Un subpackage puede tener múltiples templ funcs relacionadas (ej. `input/text.templ`, `input/phone.templ`, todas en package `input`).
- Helpers Go (mapeo de datos, structs, funciones puras) van en `.go` adyacentes al `.templ`, mismo package.
- `_templ.go` se commitea (regenera con `go tool templ generate`).

### Tailwind & tokens

- Tokens del design system kiban (colores `kiban.primary`, `kiban.ink/ink2/ink3/ink4`, `kiban.surface`, `kiban.border`, font Be Vietnam Pro) configurados inline en `view/layout/base.templ` vía `tailwind.config = {…}`.
- **La fuente de verdad de marca es el brand book** (skill `kiban-brand`: paleta, tipografía, nomenclatura, logos). No editar los tokens salvo que cambien ahí. `kiban.primary` = azul kiban `#0047FF`; los grises `ink*`/`border`/`surface` son neutros de UI, no colores de marca.
- Mobile-first, breakpoints estándar de Tailwind (`md:`, `lg:`).

### HTMX patterns

- **Form binding**: handlers reciben request structs con tags `form:"…"`, llaman `c.ShouldBind(&req)`, mapean errores con `binding.FieldErrors`.
- **Partial swap**: vistas de página exponen `Page(layout, view)` (con shell completa) y `Content(view)` (sólo el bloque interno). Handlers eligen cuál renderizar según `htmx.IsRequest(c)`.
- **HX-Redirect**: tras mutaciones exitosas, `htmx.Redirect(c, url)` decide entre header HTMX vs `c.Redirect`.
- **Bloqueo de UI por consecuencia (regla cross-module)**: el principio es que **no se bloquea por el click en sí**, sino por su *consecuencia* (algo va a recargar/navegar). Los botones client-side (abrir menú/modal, cambiar de tab, toggle de password…) son `type="button"`, no recargan nada y **no se bloquean**. Hay dos mecanismos, ambos en `view/layout/base.templ`, sin wiring por botón:
  - **Swap parcial HTMX → bloquea la región**: cuando un trigger HTMX dispara un swap, su target (`evt.detail.target`) queda marcado `.kiban-busy` (gris, `pointer-events: none`, spinner overlay encima) mientras la request está en vuelo. Lo manejan los listeners `htmx:beforeRequest`/`htmx:afterRequest` + la clase CSS `.kiban-busy`. Además `hx-disabled-elt="this"` heredado en `<body>` deshabilita el propio trigger durante su request (anti doble-click). Se saltan `body`/`html` para no tapar toda la pantalla en un swap full-page. Basta con que el `hx-target` apunte al contenedor a bloquear.
  - **Navegación NO-HTMX → bloquea toda la UI**: cualquier `<form>` no-HTMX que submitea (el flujo clásico "acción en el server, luego redirect/reload": login, crear/editar…) muestra un overlay full-screen con spinner (`#kiban-action-overlay` / clase `.kiban-action-overlay`), disparado por el listener `submit`. El overlay vive en `Base` (no sólo en `Layout`), así que cubre también páginas sin shell como login, y captura los clics → previene doble-submit. Se esconde en `pageshow` (bfcache). Forms HTMX (con `hx-*` o bajo `hx-boost`) se saltan: de ellos se ocupa el bloqueo de región. Opt-outs/ins: `data-no-block-ui` en un form para no bloquear; `data-block-ui` en un botón que navega vía JS propio (sin form) para sí bloquear.
- **Loading overlays (opt-in)**: además de lo anterior, cualquier elemento con `class="htmx-indicator"` se torna visible cuando un `[hx-indicator="#…"]` apunta a él. Reglas CSS en `view/layout/base.templ`. Úsalo sólo cuando quieras un indicador en un punto específico distinto del target.
- **Tooltips**: `data-tooltip="…"` en cualquier elemento. CSS en `base.templ`.
- **Sidebar level switching**: persistencia en `localStorage["<project>-sidebar-level"]` (la clave debe ser específica por proyecto para no colisionar entre rekon y crm en el mismo origen).

### Naming

- Subpaquetes singulares para tipos de elementos (`input`, `button`, `card`).
- Subpaquetes plurales para colecciones (`icons`, `tabs`).
- Nombres de funciones templ describen el componente sin redundancia con el package: `input.Text` (no `input.TextInput`).

### Externals

- Toda librería JS/CSS externa se carga vía CDN, **pinned a versión exacta** (no `@latest`). Lista actual:
  - HTMX: `https://unpkg.com/htmx.org@2.0.4`
  - HTMX response-targets ext: `https://unpkg.com/htmx-ext-response-targets@2.0.4` (routing de errores por status class — patrón htmxerror)
  - Tailwind: `https://cdn.tailwindcss.com` (CDN sin pinning — accept upstream)
  - intl-tel-input: `https://cdn.jsdelivr.net/npm/intl-tel-input@25.3.1/build/...`
  - Be Vietnam Pro font: Google Fonts `https://fonts.googleapis.com/css2?family=Be+Vietnam+Pro:wght@400;500;700` (con el shell flamboyant, `400;500;600;700`) — **la única tipografía del sistema** (brand book). Reemplazó a Inter + Manrope, que no eran de marca.
- Al añadir una nueva externa, agregarla al `<head>` de `view/layout/base.templ` y documentarla aquí.

## Cómo agregar un componente

1. Decide el subpackage correcto (`input`, `card`, `button`, etc.). Si ninguno encaja, crea uno (nombre singular si representa un tipo de elemento).
2. Crea el `.templ` en el subpackage. Templ exportada (PascalCase).
3. Si el componente necesita helpers Go (mapeo de datos, configuración), añádelos en un `.go` adyacente (mismo package).
4. **Actualiza el catálogo de componentes** en este CLAUDE.md (cambia `[planned]` → `[done]` o añade una fila nueva).
5. Si requiere una librería externa nueva, añade su `<link>`/`<script>` al `<head>` de `view/layout/base.templ` y documéntala en la sección "Externals".
6. Corre `go tool templ generate` desde el root del paquete.
7. Verifica: `go build ./...` y `go vet ./...` limpios.
8. Commit (preferentemente con un mensaje del estilo `feat(input): add Phone component`).

## Comandos

```bash
go tool templ generate                # regenera *_templ.go en todos los paquetes view/
go build ./...                        # compila todo
go vet ./...                          # vet estático
go mod tidy                           # limpia go.mod / go.sum
```

## Versionado y consumo

Los proyectos consumidores agregan el paquete a su `go.mod`:

```go
require github.com/kiban-cloud/go-kiban-design-system v0.x.y
```

**Durante desarrollo local**, usar un `replace` directive para evitar tagged releases por cada cambio:

```go
// go.mod del proyecto consumidor (rekon, crm)
replace github.com/kiban-cloud/go-kiban-design-system => ../go-kiban-design-system
```

Cuando se publica una versión nueva en GitHub:

```bash
# en el repo del consumidor
go get -u github.com/kiban-cloud/go-kiban-design-system@latest
go mod tidy
```

Versionado: semver. Cambios breaking incrementan major. Antes de v1.0.0 puede haber cambios breaking en minor.
