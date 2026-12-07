package lobby

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// word_options.go — the search behind a "choose an artist" prompt (S82
// seam S8-35, #6479). The prompt rides the WebSocket and is answered there
// with resolve_choice { word }; only the search is HTTP, for the reason
// the creature-name search is (creature_names.go): a read of the card
// database, one request per debounced keystroke.
//
// It answers only the seat that owes the open artist prompt it names, so
// it is not a general search.

// WordOptionsRoute is the search route.
const WordOptionsRoute = "GET /games/{id}/word-options"

// wordOptionSearch serves GET /games/{id}/word-options?choice=&q=.
func wordOptionSearch(c Config, w http.ResponseWriter, r *http.Request) error {
	id, err := gameIDFromPath(r)
	if err != nil {
		return err
	}
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		return httpError(http.StatusInternalServerError, "missing principal")
	}
	// The prompt is a seat's own: no spectator, no admin bypass.
	if p.Role == auth.RoleSpectator || p.PlayerID == uuid.Nil || p.GameID != id {
		return httpError(http.StatusForbidden, "not a seat in this game")
	}
	choiceID, err := uuid.Parse(strings.TrimSpace(r.URL.Query().Get("choice")))
	if err != nil {
		return httpError(http.StatusBadRequest, "choice must be a uuid")
	}
	g, err := c.Lobby.LookupGame(id)
	if err != nil || g == nil {
		return httpError(http.StatusNotFound, "game not found")
	}
	options, err := g.SearchWordOptions(choiceID, p.PlayerID, r.URL.Query().Get("q"), 0)
	if errors.Is(err, game.ErrNotAWordPick) {
		return httpError(http.StatusNotFound, "no open artist prompt for this seat")
	}
	if err != nil {
		return err
	}
	if options == nil {
		options = []string{}
	}
	return writeJSON(w, http.StatusOK, map[string][]string{"options": options})
}
