package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Bloomburrow — Plane — Bloomburrow (Black Lotus Unknown
// Planechase, S82 seam S8-09, #6479):
//
//	"Creatures you control with power 4 or greater can't be blocked by
//	 creatures with lesser power.
//	 As an additional cost to cast creature spells, you may pay {3}. If you
//	 do, when that creature enters, it bites target creature an opponent
//	 controls. (It deals damage equal to its power to that creature.)
//	 Whenever chaos ensues, each creature your opponents control has base
//	 power and toughness 1/1 until end of turn."
//
// A plane (ADR 0216 §6); "you" is the planar controller (CR 901.6). The
// evasion is Aura Gnarlid's comparison as a planar block rule, read as the
// block is declared over the attacking creatures the planar controller
// controls with power 4 or greater. The optional cost is a granted optional
// cost read from the command zone (CR 901.7) and offered on the planar
// controller's creature spells; its linked "when that creature enters"
// rides the creature's cast record (game.RegisterGrantedOptionalEntryTrigger,
// Proud Parent's shape), so the creature bites as it enters even if the
// plane has gone. The bite reads the creature's power as it resolves; a
// creature that has left by then deals nothing. The chaos ability sets the
// base power and toughness of the creatures the opponents control as it
// resolves (layer 7b, CR 613.4b) until end of turn.
//
// No simplification.
func init() {
	game.RegisterGrantedOptionalEntryTrigger(effects.JacesBloomburrowBiteKey, game.TriggeredAbility{
		Watches: []game.EventKind{game.EventETB},
		AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID
		},
		Targets: effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()),
		Build: func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
			return game.NewKeyedTriggeredItem(source, source.Name+" — it bites target creature an opponent controls (Jace's Bloomburrow)",
				effects.JacesBloomburrowBiteBody, game.EffectParams{})
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "081b60c7-030e-4f44-a9fb-4f19dab008c1",
		Name:         "Jace's Bloomburrow",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedByComparing(effects.YourCreaturesWithPowerAtLeast(4), effects.Cmdr2B19LesserPowerThanAttacker(),
				"Creatures you control with power 4 or greater can't be blocked by creatures with lesser power."),
		},
		GrantedOptionalCosts: []game.GrantedOptionalCost{
			effects.SpellsYouCastHave("As an additional cost to cast creature spells, you may pay {3}. If you do, when that creature enters, it bites target creature an opponent controls.",
				effects.Creature(), game.AdditionalCost{
					Optional: true,
					Key:      effects.JacesBloomburrowBiteKey,
					ManaCost: "{3}",
					Label:    "Pay {3} (Jace's Bloomburrow: it bites as it enters)",
				}),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Jace's Bloomburrow — each creature your opponents control has base power and toughness 1/1 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.UntilEndOfTurn(ctx, uuid.Nil, effects.And(effects.Creature(), effects.OpponentControls()),
						"Jace's Bloomburrow — base power and toughness 1/1", game.SetBasePTMods(1, 1)...)
				}),
		},
	})
}
