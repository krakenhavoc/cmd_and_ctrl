package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Denied! — Instant {U} (Unhinged, S82 GAP7 f201, #6479):
//
//	"Choose a card name, then target spell's controller reveals their hand.
//	 If a card with the chosen name is revealed this way, counter that spell."
//
// The caster names a card (Predict's keyed card-name prompt, free text, CR 201.2:
// any face of a split or double-faced card matches). Then the spell's
// controller reveals their hand (every seat learns it) and, if a card in it has
// the name, the spell is countered. A spell that has left the stack by the time
// the name is given is not countered (CR 608.2b); the hand is revealed only
// while it is still there.
//
// No simplification.
func init() {
	deniedNamed = game.RegisterTail("denied/named", deniedNamedBody)
	effects.Register(effects.Spec{
		OracleID:     "4c39b74c-db93-4dba-8ce3-3683b8cfaac5",
		Name:         "Denied!",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetSpell("target spell"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 {
				return nil
			}
			t := item.Targets[0]
			if !ctx.IsTargetLegal(t) {
				return nil
			}
			ctx.Game.QueueCardNameChoiceKeyedForEffect(item.Controller, item.SourceCardID, "Denied! — choose a card name",
				game.KeyedTail{Ref: deniedNamed, Player: item.Controller, Source: item.SourceCardID, Carry: []uuid.UUID{t.ID}})
			return nil
		},
	})
}

var deniedNamed game.TailRef

func deniedNamedBody(g *game.Game, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	spell := g.StackItemForEffect(o.Tail.Carry[0])
	if spell == nil {
		return nil
	}
	owner := spell.Controller
	p := g.PlayerByIDForEffect(owner)
	if p == nil {
		return nil
	}
	g.RevealHandForEffect(owner)
	hit := false
	for _, c := range p.Hand.Cards {
		if game.CardNameMatches(c, o.Tail.Word) {
			hit = true
			break
		}
	}
	if !hit {
		return nil
	}
	return effects.CounterTarget{StackID: spell.ID}.Apply(effects.KeyedContext(g, o.Tail.Player, o.Tail.Source))
}
