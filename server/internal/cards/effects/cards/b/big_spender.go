package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Big Spender — Creature — Devil Citizen {1}{R}, 2/1 (Alchemy: Streets of New
// Capenna, Arena; S82 gap7 batch f212, #6479):
//
//	"Haste
//	 Whenever one or more creatures you control become blocked, create a
//	 Treasure token.
//	 Sacrifice two artifacts: Draft a card from Big Spender's spellbook."
//
// The trigger is one per block declaration (a double block is one event per
// blocked attacker, batched). The sacrifice is a cost of two artifacts of the
// controller's choice, Big Spender itself included if it is one; the draft is
// the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "86a9954a-ff82-4194-a192-e13cb88b93d0",
		Name:            "Big Spender",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventBecomesBlocked, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				attacker, ok := g.LookupCardForEffect(ev.Target)
				return ev.Kind == game.EventBecomesBlocked && ok && attacker.Controller == source.Controller
			}, "Big Spender — create a Treasure token", effects.Do(effects.CreateToken{Template: effects.TreasureToken(), N: 1}))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice two artifacts: Draft a card from Big Spender's spellbook.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.SacrificeN(2, "two artifacts", effects.Artifact()),
			Effect:  effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Big Spender")}),
		}},
	})
}
