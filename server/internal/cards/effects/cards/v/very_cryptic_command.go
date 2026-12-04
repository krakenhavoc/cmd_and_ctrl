package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Very Cryptic Command — Instant {1}{U}{U}{U} (Unstable, S82 GAP7 f150,
// #6479):
//
//	"Choose two —
//	 • Switch target creature's power and toughness until end of turn.
//	 • Target creature can't be blocked this turn.
//	 • Draw a card. If that card's art is by Wayne England, you may reveal it
//	   and draw another card.
//	 • Assemble a Contraption."
//
// Two different modes (ChooseN), chosen as it is cast (CR 700.2). The
// draw's rider reads the printing's artist (S7-10, Card.PrintedArtist) of
// the card just drawn, once the draw is done; the "may" is a confirm, a
// yes reveals the card to the table and draws one more.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d0fd8ee-2cc1-4ed8-9395-1660d15cc9f3",
		Name:         "Very Cryptic Command",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseN("Choose two", 2, 2,
			effects.ModeDoing("Switch target creature's power and toughness until end of turn.",
				effects.TargetCreature("target creature"),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					ts := ctx.ModeTargets(occ)
					if len(ts) == 0 {
						return nil
					}
					return effects.SwitchPTUntilEOT{Target: ts[0].ID, Label: "Very Cryptic Command — switch power and toughness"}.Apply(ctx)
				}),
			effects.ModeWithPurpose(effects.ModeDoing("Target creature can't be blocked this turn.",
				effects.TargetCreature("target creature"),
				func(item *game.StackItem, ctx *effects.Context, occ int) error {
					ts := ctx.ModeTargets(occ)
					if len(ts) == 0 {
						return nil
					}
					return effects.RestrictUntilEOT{Target: ts[0].ID, Restrictions: game.CantBeBlocked, Label: "Very Cryptic Command — can't be blocked this turn"}.Apply(ctx)
				}), effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0))),
			effects.ModeWithPurpose(effects.ModeDoing("Draw a card. If that card's art is by Wayne England, you may reveal it and draw another card.", nil,
				func(item *game.StackItem, ctx *effects.Context, _ int) error {
					return ctx.Game.DrawNThenForEffect(item.Controller, 1, game.DrawThen{Ref: veryCrypticDrew, Player: item.Controller, Source: item.SourceCardID})
				}), game.Purpose{Draws: 1, Answers: game.AnswerValue}),
			effects.ModeWithPurpose(effects.ModeDoing("Assemble a Contraption.", nil,
				func(_ *game.StackItem, ctx *effects.Context, _ int) error {
					return effects.Assemble{N: 1}.Apply(ctx)
				}), game.Purpose{Answers: game.AnswerValue}),
		),
	})
}

// veryCrypticDrew is the rider once the draw is done: the card drawn, if
// its art is by Wayne England, offers the reveal. An on-disk key: never
// renamed, never reused.
var veryCrypticDrew = game.RegisterDrawThen("very-cryptic-command/drew", func(g *game.Game, d game.DrawThen) error {
	drawn := g.CardsDrawnThisTurnFor(d.Player)
	if len(drawn) == 0 {
		return nil
	}
	id := drawn[len(drawn)-1]
	c, ok := g.LookupCardForEffect(id)
	if !ok || !effects.ByArtist("Wayne England")(g, d.Player, c) {
		return nil
	}
	return effects.MayChoice{
		Player:   d.Player,
		Question: "Very Cryptic Command — reveal " + c.Name + " and draw another card?",
		Then:     veryCrypticReveal,
		Carry:    []uuid.UUID{id},
	}.Apply(effects.KeyedContext(g, d.Player, d.Source))
})

// veryCrypticReveal is the "yes": reveal the card, then draw another. An
// on-disk key: never renamed, never reused.
var veryCrypticReveal = effects.MayYes("confirm/very-cryptic-command-reveal", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: r.Chooser, Source: ctx.Source(),
		Reason: "Very Cryptic Command — reveal the drawn card",
		Cards:  r.Carry,
	})
	return effects.DrawCards{Player: r.Chooser, N: 1}.Apply(ctx)
})
