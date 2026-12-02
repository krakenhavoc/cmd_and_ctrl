package cardsso

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spectral Force — Creature — Elemental Spirit {3}{G}{G}, 8/8 (Time Spiral,
// #5596):
//
//	"Trample
//	 Whenever this creature attacks, if defending player controls no black
//	 permanents, it doesn't untap during your next untap step."
//
// Aerial Surveyor's attack trigger: an intervening "if" (CR 603.4) about the
// defending player the attack names (the player attacked, or the controller of
// the planeswalker or battle attacked), checked as the creature attacks and again
// as the trigger resolves. The freeze is Arbalest Elite's: this creature sits out
// its controller's next untap step (DoesntUntapNextUntapStep), and does nothing
// to an object that has left and come back (CR 400.7).
//
// No simplification.
func init() {
	noBlack := func(g *game.Game, defender uuid.UUID) bool {
		return defender != uuid.Nil && effects.CountControlled(g, defender, func(c game.Card) bool { return c.HasColorWord("B") }) == 0
	}
	effects.Register(effects.Spec{
		OracleID:        "271bfde0-6a6f-4bc8-ac0e-d2eff6784463",
		Name:            "Spectral Force",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.AttackDeclared(ev, source) && noBlack(g, effects.B17DefendingPlayer(g, ev))
			}, "Spectral Force — it doesn't untap during your next untap step", func(g *game.Game, item *game.StackItem) error {
				if item.Trigger == nil || !noBlack(g, effects.B17DefendingPlayer(g, item.Trigger.Event)) || effects.SourceIsNewObject(g, item) {
					return nil
				}
				return effects.DoesntUntapNextUntapStep{
					Targets: []uuid.UUID{item.SourceCardID},
					Player:  item.Controller,
					Label:   "Spectral Force — doesn't untap during your next untap step",
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
