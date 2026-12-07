package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mirrored Depths — Plane — Karsus (Planechase; S82 GAP9 seam S9-02, batch
// h008, #6479):
//
//	"Whenever a player casts a spell, that player flips a coin. If the
//	 player loses the flip, counter that spell.
//	 Whenever chaos ensues, target player reveals the top card of their
//	 library. If it's a nonland card, you may cast it without paying its
//	 mana cost."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The cast
// trigger is controlled by the planar controller, but the caster flips
// (their call), as the ability resolves above the spell; on a lost flip
// the spell is countered if it is still on the stack (CounterTarget on the
// cast event's card, which a spell's stack ID is). A copy of a spell is
// not cast, so it triggers nothing.
//
// The chaos ability reveals the top card of the target player's library;
// a nonland card is offered to the planar controller as a free cast from
// that library as the ability resolves (Powerbalance's offer, CR 608.2g),
// and a card not cast stays on top. A land is revealed and never cast.
//
// No simplification.
func init() {
	const name = "Mirrored Depths"
	effects.Register(effects.Spec{
		OracleID:     "b6329c2f-ea7f-4611-986c-f82bacf2a872",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.Actor != uuid.Nil && ev.CardID != uuid.Nil
			}, name+" — that player flips a coin; if they lose, counter that spell",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ev := ctx.Trigger().Event
					g.FlipCoinForEffect(game.CoinFlipSpec{
						Flipper:  ev.Actor,
						Source:   item.SourceCardID,
						Question: name + " — call the coin flip (lose, and your spell is countered)",
						ThenKey:  mirroredDepthsFlipped,
						Carry:    []uuid.UUID{ev.CardID},
						Asked:    game.NewAskedItem(item),
					})
					return nil
				}),
			effects.Targeting(
				effects.WheneverChaosEnsues(name+" — target player reveals the top card of their library; if it's a nonland card, you may cast it without paying its mana cost",
					mirroredDepthsChaos),
				effects.TargetPlayer("target player")),
		},
	})
}

var mirroredDepthsFlipped = effects.CoinFlipThen("coin-flip/s9-02-mirrored-depths", func(ctx *effects.Context, r game.CoinFlipped) error {
	if effects.WonFirstFlip(r) || len(r.Carry) == 0 {
		return nil
	}
	spell := r.Carry[0]
	if !ctx.Game.Stack.Contains(spell) {
		return nil
	}
	return effects.CounterTarget{StackID: spell}.Apply(ctx)
})

func mirroredDepthsChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	player, ok := effects.FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	revealed := g.RevealTopOfLibraryForEffect(player, ctx.Source(), 1, "Mirrored Depths — reveal the top card of your library")
	if len(revealed) == 0 {
		return nil
	}
	top, ok := g.LookupCardForEffect(revealed[0])
	if !ok || top.IsLand() {
		return nil
	}
	you := ctx.Controller()
	perm := g.FreeCastFromLibraryPermission(you, ctx.Source(), "Mirrored Depths")
	perm.LapseOnPass = game.LapseStaysInHand
	if g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       ctx.Source(),
		Reason:       "Mirrored Depths",
		Cards:        revealed[:1],
		Permission:   &perm,
		Keyword:      game.MayCastKeywordFreeCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Leave it on top",
	}) {
		return nil
	}
	g.GrantCastPermissionOverCardForEffect(revealed[0], perm)
	return nil
}
