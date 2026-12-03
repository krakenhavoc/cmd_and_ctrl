package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Phyrexian Esthetician — Artifact Creature — Phyrexian Cleric {3}{R}, 4/3
// (Unknown Event, S82 gap7 f066, #6479):
//
//	"Haste
//	 Oil Scavenge {3}{R} ({3}{R}, Exile this card from your graveyard: Put a
//	 number of oil counters equal to this card's power on target creature. Oil
//	 Scavenge only as a sorcery.)"
//
// Scavenge's shape (CR 702.97a) with oil counters: an activated ability that
// functions from the graveyard, whose cost exiles the card, reading the exiled
// card's power as the ability resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "0b685bf3-bf9e-42aa-acde-8dd90421aaaa",
		Name:            "Phyrexian Esthetician",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Activated: []effects.ActivatedAbility{{
			Label: "Oil Scavenge {3}{R} ({3}{R}, Exile this card from your graveyard: Put a number of oil counters " +
				"equal to this card's power on target creature. Oil Scavenge only as a sorcery.)",
			Cost:         effects.Plus(effects.ManaCost("{3}{R}"), effects.ExileThis()),
			Zones:        []game.ZoneKind{game.ZoneGraveyard},
			SorcerySpeed: true,
			Targets:      effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
					return nil
				}
				src, ok := g.LookupCardForEffect(item.SourceCardID)
				if !ok {
					return nil
				}
				n := g.PowerAnywhereForEffect(src)
				if n <= 0 {
					return nil
				}
				return effects.AddCounter{Target: item.Targets[0].ID, Kind: "oil", N: n}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
