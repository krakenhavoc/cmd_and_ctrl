package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Norin the Wary — Legendary Creature — Human Warrior {R}, 2/1 (Time Spiral,
// #5596):
//
//	"When a player casts a spell or a creature attacks, exile Norin. Return
//	 it to the battlefield under its owner's control at the beginning of the
//	 next end step."
//
// One ability with two trigger conditions (OnAny, as Norin and Feldon's
// token): it watches every spell any player casts (CR 601.2i; a copy of a
// spell is not cast, CR 707.10, and emits no cast event) and every creature
// declared as an attacker, whoever controls it, Norin included (CR 508.3a).
// The effect is Fleeting Spirit's blink (ExileThisThenScheduleReturn): the
// exile and the return are not optional, and the delayed trigger brings the
// card back under its OWNER's control (CR 603.7, CR 610.3c).
//
// Several attackers, or a spell cast in response, put several instances on
// the stack. Only the first to resolve exiles Norin: the others find their
// source gone, or back as a new object, and do nothing (CR 400.7), so Norin
// is exiled once and returns once.
//
// No simplification.
func init() {
	const name = "Norin the Wary"
	effects.Register(effects.Spec{
		OracleID:     "b8b51a29-a2be-4b97-a73c-ea512d3d5622",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OnAny([]game.EventKind{game.EventCast, game.EventAttack}, func(ev game.Event, source *game.Card, c game.Characteristic, g *game.Game) bool {
				return (ev.Kind == game.EventCast && ev.CardID != uuid.Nil) || effects.ACreatureAttacked(ev, source, c, g)
			}, name+" — exile Norin", func(g *game.Game, item *game.StackItem) error {
				return effects.ExileThisThenScheduleReturn(effects.NewContext(g, item), item, name+" — return Norin the Wary")
			}),
		},
	})
}
