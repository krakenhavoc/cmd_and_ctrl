package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Just a Li'l Guy — Instant {G} (Unknown Event, S82 gap8 g054, S8-32):
//
//	"Target creature gains hexproof and indestructible until end of turn.
//	 That creature is 1/1 until end of turn and can't be anything other
//	 than 1/1 until end of turn. (No matter what happens to it, it'll
//	 still be a 1/1.)"
//
// One record until end of turn: the keywords in layer 6 and a
// game.LockPTMod(1, 1), which sets base 1/1 in layer 7b and then holds
// the creature at 1/1 over every later set, pump, switch and counter (CR
// 101.2's "can't" beats them, game/pt_lock.go). The counters stay on it
// and count again next turn. An illegal target gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "685f8e69-4086-4dcc-8e20-bdde069732ea",
		Name:         "Just a Li'l Guy",
		Completeness: effects.CompletenessFull,
		Purpose:      justALilGuyPurpose(),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, t := range ctx.LegalTargets() {
				if t.Kind != game.TargetCard {
					continue
				}
				return effects.ScopedEffectFor{
					Target:   t.ID,
					Mods:     []game.Mod{game.AddKeywordsMod("hexproof", "indestructible"), game.LockPTMod(1, 1)},
					Duration: effects.DurationUntilEndOfTurn(ctx),
					Label:    "Just a Li'l Guy — hexproof, indestructible, and 1/1 that can't be anything else until end of turn",
				}.Apply(ctx)
			}
			return nil
		},
	})
}

// justALilGuyPurpose is the protection it is, with its target entry saying
// the change is a benefit until end of turn (#4312).
func justALilGuyPurpose() game.Purpose {
	p := effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit,
		Pump: &game.Pump{Keywords: []string{"hexproof", "indestructible"}}})
	p.Answers = game.AnswerProtect
	return p
}
