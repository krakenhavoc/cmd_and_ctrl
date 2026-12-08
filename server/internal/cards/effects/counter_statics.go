package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// counter_statics.go — the card side of a counter that drives layered
// effects (S82 GAP10 seam S10-13, ADR 0236, #6479; game/counter_statics.go).
// A counter kind's effects are filed under game.CounterKey(kind), the way a
// token's abilities are filed under its token key, and the layer pass applies
// them to each permanent with such a counter, at the counter's timestamp.

// RegisterCounterStatics files a counter kind's effects and the ability
// bundles they grant. Each static's AppliesTo is read with the permanent
// bearing the counter as its source; ThisPermanentOnly is the usual one.
// Call it once per kind, from an init.
func RegisterCounterStatics(kind string, statics []game.StaticAbility, grants []AbilityGrant) {
	key := game.CounterKey(kind)
	if _, taken := Defs[key]; taken {
		panic(fmt.Sprintf("effects: two registrations of counter kind %q", kind))
	}
	CheckGrants(key, grants)
	for _, gr := range grants {
		FileDef(game.GrantKey(gr.Key), BuildGrantDef(gr))
	}
	FileDef(key, &game.CardDef{Static: statics})
}

// ThisPermanentOnly is a counter effect's AppliesTo: the permanent bearing
// the counter, and nothing else.
func ThisPermanentOnly(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target != nil && source != nil && target.InstanceID == source.InstanceID
}
