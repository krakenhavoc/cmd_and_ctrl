package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shellfish Scholar — Creature — Rat Wizard {1}{U}, 2/2 (Year of the Bloomburrow,
// Arena Alchemy; #6479):
//
//	"Whenever Shellfish Scholar or another Rat you control enters, conjure a
//	 card named Think Twice into your graveyard.
//	 Threshold — {T}: Spells you cast from your graveyard this turn cost {2}
//	 less to cast. Activate only if seven or more cards are in your graveyard."
//
// The trigger reads the entering permanent's Rat subtype (CR 205.3, a word of
// the Scholar's text). The ability is a timed cost reduction held as a scoped
// rule record (game.ModGraveyardSpellsCostLessForPlayer), read by the one
// pricer every cast goes through, for spells the controller casts from their
// graveyard until end of turn (CR 601.2f: it takes generic mana only). The
// threshold is the activation's own condition.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "97d573c9-e91d-438e-98e0-e0918f8d430c",
		Name:         "Shellfish Scholar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			// #9829: the filter as data, for the trigger-order check.
			effects.WithEntrySubtypes(effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && (c.InstanceID == source.InstanceID || c.HasSubtype(source.TextSubtype("Rat")))
			}, "Shellfish Scholar — conjure a card named Think Twice into your graveyard",
				effects.Do(effects.CheckConjure("Shellfish Scholar", effects.Conjure{Names: []string{"Think Twice"}, Zone: game.ZoneGraveyard}))), true, "Rat"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Threshold — {T}: Spells you cast from your graveyard this turn cost {2} less to cast. Activate only if seven or more cards are in your graveyard.",
			Cost:    effects.TapCost(),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				p := g.PlayerByIDForEffect(controller)
				return p != nil && p.Graveyard != nil && p.Graveyard.Size() >= 7
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.RegisterScopedRuleEffectForEffect(ctx.Source(), game.ScopeGame, ctx.Controller(),
					[]game.Mod{game.GraveyardSpellsCostLessForPlayerMod(ctx.Controller(), 2)}, effects.DurationUntilEndOfTurn(ctx),
					"Shellfish Scholar — spells you cast from your graveyard cost {2} less to cast this turn")
				return nil
			},
		}},
	})
}
