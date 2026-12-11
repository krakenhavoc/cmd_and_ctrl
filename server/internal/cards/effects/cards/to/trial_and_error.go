package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Trial and Error — Elemental Instant — Fire {R}{R} (Mystery Booster 2
// playtest; S8-27, #6479):
//
//	"Whenever Trial and Error is countered or fizzles, you may copy it and
//	 choose new targets for the copy.
//	 Trial and Error deals 3 damage to any target."
//
// An ability of an instant functions on the stack (CR 113.6), so the trigger
// is a FromStack one watching the spell's own EventCounterSpell and
// EventFizzle (S8-27, game.harvestCounteredSpellLocked): "fizzles" is CR
// 608.2b's "doesn't resolve" because every target is illegal, read as it
// happens while the spell is still on the stack; a counter is read from the
// spell as it last existed there. The copy is made from that last-known
// information (CR 608.2h, game.CopyLastKnownSpellForEffect), and its
// controller may choose new targets (CR 707.10c). A copy has the same
// ability, so a copy that is countered or fizzles triggers too.
func init() {
	again := effects.Optional(effects.OnAny([]game.EventKind{game.EventCounterSpell, game.EventFizzle},
		func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.CardID == source.InstanceID
		},
		"Trial and Error — you may copy it and choose new targets for the copy",
		func(g *game.Game, item *game.StackItem) error {
			return g.CopyLastKnownSpellForEffect(item.SourceCardID, item.Controller, true, nil)
		}), "Trial and Error — copy it and choose new targets for the copy?")
	again.FromStack = true
	effects.Register(effects.Spec{
		OracleID:     "2bd30e98-4ce2-4fac-8b3e-6a7f75080025",
		Name:         "Trial and Error",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 3)), game.AnswerRemove),
		OnResolve:    effects.DamageToFirstTargetStep(3),
		Triggered:    []game.TriggeredAbility{again},
	})
}
