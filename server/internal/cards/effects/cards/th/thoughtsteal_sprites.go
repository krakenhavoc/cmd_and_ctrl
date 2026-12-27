package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thoughtsteal Sprites — Creature — Faerie Rogue {1}{U}, 2/1 (Alchemy:
// Eldraine, Arena; S82 gap7 batch f208, #6479):
//
//	"Flying
//	 Double team
//	 Whenever you cast a spell during an opponent's turn, draft a card from
//	 Thoughtsteal Sprites's spellbook, then discard a card. This ability
//	 triggers only once each turn."
//
// Double team is the engine's keyword trigger (S7-15, game/double_team.go): the
// card declares only the token. The cast trigger is "you cast a spell while it
// is not your turn", limited to one trigger each turn (CR 603.2). The draft is
// the S7-18 seam (spellbooks.go); the discard follows it on the draft's tail.
//
// No simplification.
func init() {
	t := effects.On(game.EventCast, func(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
		if !effects.YouCast(nil)(ev, source, ch, g) {
			return false
		}
		return g.IsOpponent(source.Controller, g.Seats[g.Turn.ActiveSeat].ID)
	}, "Thoughtsteal Sprites — draft a card from Thoughtsteal Sprites's spellbook, then discard a card",
		effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Thoughtsteal Sprites"), ThenTail: thoughtstealSpritesDiscard}))
	effects.Register(effects.Spec{
		OracleID:        "62d11a21-849c-46f4-9cdb-d92be00082a9",
		Name:            "Thoughtsteal Sprites",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", game.KeywordDoubleTeam},
		Triggered:       []game.TriggeredAbility{effects.TriggersOnlyOnceEachTurn(t)},
	})
}

// thoughtstealSpritesDiscard is "then discard a card", after the draft. An
// on-disk key: never renamed, never reused.
var thoughtstealSpritesDiscard = effects.CardTail("spellbook/thoughtsteal-sprites-discard", func(ctx *effects.Context, _ game.TailOutcome) error {
	ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: ctx.Controller(), Source: ctx.Source(), N: 1})
	return nil
})
