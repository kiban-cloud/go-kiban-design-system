package layout

import (
	"context"

	"github.com/kiban-cloud/go-kiban-design-system/view/feature"
	"github.com/kiban-cloud/go-kiban-design-system/view/flamboyant"
)

// Lanzamiento del diseño nuevo. Con la compañía en SHELL_FLAMBOYANT
// (FlagShellFlamboyantSwitch):
//
//   - La topbar de los dos shells y la de AdminLayout muestran siempre el
//     cambio de diseño (switchDiseno): «Nuevo diseño disponible · Probarlo» en
//     el de siempre, «Volver al diseño actual» en el nuevo. Sale del menú del
//     avatar.
//   - Después de cada login, el shell de siempre abre un aviso que invita a
//     probarlo (avisoNuevoDiseno). Lo prende FlagAvisoNuevoDiseno: kiban cloud
//     deja la cookie AvisoCookie al iniciar sesión y middleware/authcookie la
//     traduce a la bandera. Cerrar el aviso (×, «Seguir con el actual», Escape)
//     o cambiar de diseño borra la cookie en el navegador, así que no vuelve
//     hasta el siguiente login.
//
// Mientras el aviso está en pantalla no se pide el modal de novedades: sale
// en la siguiente pantalla, no encimado.
const FlagAvisoNuevoDiseno = "aviso-nuevo-diseno"

// AvisoCookie marca el aviso del diseño nuevo como pendiente desde el login.
// Es de sesión y sin HttpOnly: la borra el JS del aviso (base.templ).
const AvisoCookie = "kiban_aviso_diseno"

// UIPreferencePath es donde el switch guarda la elección del usuario (kiban
// cloud, mismo dominio), además de la cookie UICookie, para que valga en
// cualquier navegador: en el login kiban cloud vuelve a escribir UICookie
// con lo guardado. Si la llamada falla, la cookie ya cambió el diseño en este
// navegador.
const UIPreferencePath = "/kiban-cloud/diseno"

// switchDisenoOn dice si la topbar ofrece cambiar de diseño.
func switchDisenoOn(ctx context.Context) bool {
	return feature.Enabled(ctx, FlagShellFlamboyantSwitch)
}

// avisoNuevoDisenoOn dice si toca el aviso: la compañía tiene el diseño
// nuevo, el usuario sigue en el de siempre y el aviso está pendiente.
func avisoNuevoDisenoOn(ctx context.Context) bool {
	return switchDisenoOn(ctx) && !flamboyant.On(ctx) && feature.Enabled(ctx, FlagAvisoNuevoDiseno)
}
