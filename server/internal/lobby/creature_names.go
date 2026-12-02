package lobby

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// creature_names.go — the search behind a "choose a creature card name"
// prompt (#6097, Psychic Paper). The prompt rides the WebSocket and is
// answered there with resolve_choice { card_name }; only the search is
// HTTP, for the reason the outside-the-game search is (outside.go): a
// read of the card database, one request per debounced keystroke.
//
// It answers only the seat that owes the open prompt it names, so it is
// not a general card search.

// CreatureNamesRoute is the search route.
const CreatureNamesRoute = "GET /games/{id}/creature-names"

// creatureNameSearch serves GET /games/{id}/creature-names?choice=&q=.
func creatureNameSearch(c Config, w http.ResponseWriter, r *http.Request) error {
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
	names, err := g.SearchCreatureCardNames(choiceID, p.PlayerID, r.URL.Query().Get("q"), 0)
	if errors.Is(err, game.ErrNotACreatureCardNamePick) {
		return httpError(http.StatusNotFound, "no open creature card name prompt for this seat")
	}
	if err != nil {
		return err
	}
	if names == nil {
		names = []string{}
	}
	return writeJSON(w, http.StatusOK, map[string][]string{"names": names})
}
