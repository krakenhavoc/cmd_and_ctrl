package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blightwing Bandit — Creature — Faerie Rogue {3}{B}, 2/2 (Wilds of Eldraine
// Commander):
//
//	"Flying, deathtouch
//	 Whenever you cast your first spell during each opponent's turn, look at
//	 the top card of that player's library, then exile it face down. You may
//	 play that card for as long as it remains exiled, and mana of any type
//	 can be spent to cast it."
//
// The first-spell condition is Wavebreak Hippocamp's (b22FirstSpellOnAnOpponentsTurn).
// "That player" is the opponent whose turn it is. Under shared team turns that is
// both opponents and the spell is one trigger, so the Bandit's controller chooses
// one of them (CR 805.9's reading). The card is exiled with
// Gonti, Night Minister's grant (gontiExileTopForPlay): face down, played
// (lands too) while it stays exiled, any type of mana.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "770894c0-01e7-4c1e-bcfb-989eee221dd2",
		Name:            "Blightwing Bandit",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B22FirstSpellOnAnOpponentsTurn(ev, source, g)
			}, "Blightwing Bandit — look at the top card of that player's library, exile it face down; you may play it",
				func(g *game.Game, item *game.StackItem) error {
					return blightwingBanditExile.Apply(effects.NewContext(g, item),
						"Blightwing Bandit — choose the opponent whose top card you exile", game.ControlForHarm)
				}),
		},
	})
}

// blightwingBanditExile exiles that player's top card. An on-disk key: never
// renamed, never reused.
var blightwingBanditExile = effects.TheActivePlayerThen("option-pick/blightwing-bandit-that-player", func(ctx *effects.Context, that uuid.UUID) error {
	return effects.GontiExileTopForPlay(ctx, that, ctx.Controller(), 1)
})
