package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldC007OtherRoguesEnterWithACounter is Oona's Blackguard's CR 614 entry
// replacement: "each other Rogue creature you control enters with an additional
// +1/+1 counter on it" (Sage of Fables' shape with Rogue as the type).
func OldC007OtherRoguesEnterWithACounter(label string) game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield || src == nil || ev.CardID == src.InstanceID {
				return false
			}
			entering, ok := g.LookupCardForEffect(ev.CardID)
			return ok && entering.IsCreature() && entering.Controller == src.Controller && entering.HasSubtype(src.TextSubtype("Rogue"))
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.AddCounterAtETB(game.CounterPlusOne, 1)
			return nil
		},
		Modification: game.ModifyEntersWithCounters(game.CounterPlusOne, 1),
		// It applies only to a creature entering under its controller
		// (#9896).
		CreatureEntriesOnly: game.CreatureEntriesYours,
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Label: label,
	}
}
