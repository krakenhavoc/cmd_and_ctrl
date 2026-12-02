package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bloodthirsty Ogre — Creature — Ogre Warrior Shaman {2}{B}, 3/1 (Champions
// of Kamigawa, S82 #5603):
//
//	"{T}: Put a devotion counter on this creature.
//	 {T}: Target creature gets -X/-X until end of turn, where X is the number
//	 of devotion counters on this creature. Activate only if you control a
//	 Demon."
//
// "Devotion" is a free-form counter name (Card.Counters is string-keyed), put
// by the ordinary counter pipeline. The second ability's X is read as it
// resolves, off the Ogre's counters or, if it has left, as it last was
// (CR 608.2h), and "Demon" is a word of the source's text (CR 612.2), read
// through it for the activation condition.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9778dd66-6770-4230-9ee1-9b9419e322e6",
		Name:         "Bloodthirsty Ogre",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}: Put a devotion counter on this creature.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.TapCost(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.AddCounter{Target: item.SourceCardID, Kind: "devotion", N: 1}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:   "{T}: Target creature gets -X/-X until end of turn, where X is the number of devotion counters on this creature. Activate only if you control a Demon.",
				Purpose: effects.ForTargets(effects.HarmUntilEOT(0, 0, 0)),
				Cost:    effects.TapCost(),
				Targets: effects.TargetCreature("target creature"),
				Condition: func(g *game.Game, controller, source uuid.UUID) bool {
					src, ok := g.LookupCardForEffect(source)
					if !ok {
						return false
					}
					demon := src.TextSubtype("Demon")
					return effects.CountControlled(g, controller, func(c game.Card) bool { return c.HasSubtypeWord(demon) }) > 0
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					id, ok := effects.B16FirstLegalTargetCard(ctx)
					if !ok {
						return nil
					}
					x := g.LastKnownCountersForEffect(item.SourceCardID)["devotion"]
					if c, ok := g.LookupCardForEffect(item.SourceCardID); ok && effects.OnBattlefield(g, item.SourceCardID) {
						x = c.Counters["devotion"]
					}
					if x <= 0 {
						return nil
					}
					return effects.BoostUntilEOT{Target: id, Power: -x, Toughness: -x, Label: "Bloodthirsty Ogre — -X/-X"}.Apply(ctx)
				},
			},
		},
	})
}
