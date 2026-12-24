package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bramblewood Paragon — Creature — Elf Warrior {1}{G}, 2/2 (Morningtide,
// #5592):
//
//	"Each other Warrior creature you control enters with an additional +1/+1
//	 counter on it.
//	 Each creature you control with a +1/+1 counter on it has trample."
//
// Mysterious Pathlighter's entry counter, over the other Warrior creatures
// that enter under your control ("Warrior" is a word of the card's text and a
// changeling counts), and a layer-6 trample grant (Aerial Engineer's
// KeywordGrant) read live off each creature's +1/+1 counters, the Paragon's
// own included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "be455184-c57d-4504-8c34-3be42bc3f04b",
		Name:         "Bramblewood Paragon",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventZoneMove},
			AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
				if ev.Kind != game.RepEventMove || ev.NewZone != game.ZoneBattlefield || src == nil || ev.CardID == src.InstanceID {
					return false
				}
				entering, ok := g.LookupCardForEffect(ev.CardID)
				return ok && entering.IsCreature() && entering.Controller == src.Controller && entering.HasSubtype(src.TextSubtype("Warrior"))
			},
			Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
				ev.AddCounterAtETB(game.CounterPlusOne, 1)
				return nil
			},
			Modification: game.ModifyEntersWithCounters(game.CounterPlusOne, 1),
			Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
				return src.Controller
			},
			Label: "Bramblewood Paragon: each other Warrior creature you control enters with an additional +1/+1 counter on it",
		}},
		Static: []game.StaticAbility{
			effects.KeywordGrant(effects.OldD056HasPlusOneCounter, "trample"),
		},
	})
}
