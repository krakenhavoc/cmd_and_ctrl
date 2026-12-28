package effects

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Footprint declares an AddPhases (#8721): game.FootprintAddPhases, with
// the anchor, the phases and the body of the delayed trigger bound to the
// first added combat as its Phases. A rule bound to that combat
// (DuringThatCombat, ThoseCreaturesThatCombat), or a delayed trigger that
// carries anything but its label and body, has no footprint.
func (a AddPhases) Footprint() (game.FootprintStep, bool) {
	if len(a.Kinds) == 0 || a.DuringThatCombat != nil || a.ThoseCreaturesThatCombat != nil {
		return game.FootprintStep{}, false
	}
	kinds := make([]string, len(a.Kinds))
	for i, k := range a.Kinds {
		kinds[i] = string(k)
	}
	rider := ""
	if dt := a.AtThatCombat; dt != nil {
		rest := *dt
		rest.Label, rest.Body = "", game.BodyRef{}
		if dt.Body.Key() == "" || !reflect.ValueOf(rest).IsZero() {
			return game.FootprintStep{}, false
		}
		rider = dt.Body.Key()
	}
	phases := fmt.Sprintf("%d/%d:%s:%s", a.Anchor.Kind, a.Anchor.N, strings.Join(kinds, ","), rider)
	return game.FootprintStep{Kind: game.FootprintAddPhases, N: len(a.Kinds), Phases: phases}, true
}
