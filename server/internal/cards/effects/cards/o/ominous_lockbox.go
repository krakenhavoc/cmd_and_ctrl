package cardso

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ominous Lockbox — Artifact — Clue {1}{U} (Alchemy: Murders at Karlov Manor,
// S82 GAP7 f097, #6479):
//
//	"As Ominous Lockbox enters, secretly choose a number between 1 and 20.
//	 When an opponent casts a spell with mana value equal to the chosen number,
//	 sacrifice Ominous Lockbox. If you do, copy that spell, and you may choose
//	 new targets for the copy.
//	 {2}, Sacrifice Ominous Lockbox: Draw a card."
//
// The number is a secret choice stamped on the permanent (Card.SecretChoice,
// never projected into a view, A Killer Among Us's seam), made as it enters.
// The trigger reads that word and the cast spell's mana value (X counted as
// announced, CR 202.3b), so an opponent learns it only when it fires. The
// sacrifice's "if you do" is its keyed tail: the spell is copied (you control
// the copy, CR 707.10) only when Lockbox actually left, and from last-known
// information if the spell has since left the stack. The Clue's draw is its
// own activated ability.
//
// No simplification.
func init() {
	words := make([]string, 20)
	for i := range words {
		words[i] = strconv.Itoa(i + 1)
	}
	const label = "Ominous Lockbox — sacrifice it; if you do, copy that spell and you may choose new targets for the copy"
	effects.Register(effects.Spec{
		OracleID:     "f9247a6e-2e2d-4125-986b-e03714601e1c",
		Name:         "Ominous Lockbox",
		Completeness: effects.CompletenessFull,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			ctx.Game.QueueSecretChoiceForEffect(card.Controller, card.InstanceID,
				"Ominous Lockbox — secretly choose a number between 1 and 20", words)
			return nil
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventCast || ev.Actor == uuid.Nil || ev.Actor == source.Controller {
					return false
				}
				word, _ := g.SecretChoiceOf(source.InstanceID)
				n, err := strconv.Atoi(word)
				return err == nil && effects.SpellManaValueForEffect(g, ev.CardID) == n
			}, label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.SacrificePermanent{Target: item.SourceCardID, ThenTail: ctx.ItemTail(ominousLockboxSacrificed)}.Apply(ctx)
			}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, Sacrifice Ominous Lockbox: Draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.SacrificeThis()),
			Effect:  effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}

// ominousLockboxSacrificed is "if you do": it copies the cast spell when the
// Lockbox left the battlefield. An on-disk key: never renamed, never reused.
var ominousLockboxSacrificed = effects.CardTail("ominous-lockbox/sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	if !effects.OneWentThisWay(o) {
		return nil
	}
	spell := ctx.Trigger().Event.CardID
	if spell == uuid.Nil {
		return nil
	}
	return effects.CopySpell{StackID: spell, Controller: ctx.Controller(), ChooseNewTargets: true, FromLastKnown: true}.Apply(ctx)
})
