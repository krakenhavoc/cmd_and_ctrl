package lobby

import (
	"net/http"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/shoplinks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/supportlinks"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/util/appenv"
)

// clientConfigResponse is the body of GET /config: what deployment
// the client is talking to, and which dev-only surfaces it may
// render. Mirrored in client/src/lib/env.ts.
//
// This is the discovery seam, not the security boundary. The client
// uses it to decide what to *draw*; the server independently refuses
// every dev route and dev action when Env is not dev (requireDev,
// and the action registry's own gate). A client that lies to itself
// about the flags gets a 404, not a cheat.
//
// Shops is the operator's shop link templates (ADR 0179), on every
// deployment: [] when none is configured, and then the client renders
// no shop link anywhere.
type clientConfigResponse struct {
	Env      string           `json:"env"`
	Features clientFeatures   `json:"features"`
	Shops    []shoplinks.Shop `json:"shops"`
	// Support is the optional supporter links (#3558): {} when none is
	// set, and a link left out of it is not shown.
	Support supportlinks.Links `json:"support"`
}

// clientFeatures is the features object of GET /config: the dev
// features, plus "planechase", which is always true. Planechase was a
// dev feature until ADR 0216's owner answer 3 was amended (2026-12-24,
// #8042); it is offered on every deployment now, and the key stays so
// a client built before that still draws the option. The wire stays
// additive: a key is never dropped from /config.
//
// "two_headed_giant" is whether this server offers the Two-Headed
// Giant option (#8521, ADR 0248); the client draws the option only when
// it is true. It follows twoHeadedGiantOffered.
//
// "emperor" is whether this server offers the Emperor option (#8523,
// ADR 0250 §7). It follows emperorOffered.
//
// "emperor_layout" is whether a Casual Emperor table may pick larger
// or more teams (CR 809.6, ADR 0250 §12, #9491). It follows
// game.EmperorLayoutOffered.
//
// "star" is whether this server offers the Star option (#8524, ADR
// 0252). It follows starOffered.
type clientFeatures struct {
	appenv.Features
	Planechase     bool `json:"planechase"`
	TwoHeadedGiant bool `json:"two_headed_giant"`
	Emperor        bool `json:"emperor"`
	EmperorLayout  bool `json:"emperor_layout"`
	Star           bool `json:"star"`
}

// clientConfig serves GET /config. Unauthenticated, mirroring
// /auth/discord/config and /bugreport/config: the login screen needs
// the environment name to render its banner before any session
// exists. Nothing here is a secret — in production the response is a
// constant {"env":"prod","features":{...}} with every dev feature
// false and "planechase" true.
func clientConfig(c Config, w http.ResponseWriter, _ *http.Request) error {
	return writeJSON(w, http.StatusOK, clientConfigResponse{
		Env:      c.Env.String(),
		Features: clientFeatures{Features: c.Features, Planechase: true, TwoHeadedGiant: twoHeadedGiantOffered, Emperor: emperorOffered, EmperorLayout: emperorLayoutOffered, Star: starOffered},
		Shops:    shopsOrEmpty(c.Shops),
		Support:  c.Support,
	})
}

// shopsOrEmpty keeps the wire shape a list: a Config built without
// shops (every test, and a server with none configured) serves [].
func shopsOrEmpty(s []shoplinks.Shop) []shoplinks.Shop {
	if s == nil {
		return []shoplinks.Shop{}
	}
	return s
}

// requireDev wraps a handler so it exists only in a dev deployment.
//
// Non-dev responds 404, not 403: production should not confirm that a
// dev route exists at all. Callers still get a JSON body so the
// client's error path doesn't have to special-case an empty response.
//
// Every dev-only HTTP route MUST be wrapped in this. Hiding a control
// in the client is a UI decision; this is the part that stops someone
// from curl-ing the endpoint against the live table.
func requireDev(c Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !c.Env.IsDev() {
			_ = writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// requireDevFeature is requireDev plus a check on one specific
// feature flag, for routes that a dev deployment can individually
// switch off (to rehearse how the UI behaves without them).
func requireDevFeature(c Config, enabled func(appenv.Features) bool, next http.Handler) http.Handler {
	return requireDev(c, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !enabled(c.Features) {
			_ = writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		next.ServeHTTP(w, r)
	}))
}
