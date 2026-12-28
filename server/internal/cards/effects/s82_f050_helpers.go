package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// PreventAllDamageDealtByThisWhile is "prevent all damage it would deal" for
// the permanent that prints it, while `while` holds of it as the damage would
// be dealt (Togglodyte's "as long as this creature is turned off", S82 gap
// batch f050, #6479): a CR 615.1a prevention whose source is this permanent,
// whatever it would hit.
func PreventAllDamageDealtByThisWhile(label string, while func(src *game.Card) bool) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches:         []game.EventKind{game.EventDealDamage},
		Prevention:      true,
		PreventionNames: game.PreventionNamesSource, // CR 801.13b
		PreventsAll:     true,
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return src != nil && ev.Kind == game.RepEventDamage && ev.DamageAmount > 0 &&
				ev.DamageSource == src.InstanceID && while(src)
		},
		Replace:    preventThatDamage,
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
		Label:      label,
		RowLabel:   rowLabelFromHeader(label),
	}
}
