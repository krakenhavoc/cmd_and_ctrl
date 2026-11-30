package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aladdin's Lamp — Artifact {10} (Arabian Nights, S82 OLD batch 891, #5641):
//
//	"{X}, {T}: The next time you would draw a card this turn, instead look at
//	 the top X cards of your library, put all but one of them on the bottom of
//	 your library in a random order, then draw a card. X can't be 0."
//
// The ability sets up a one-shot draw replacement (ModNextDrawInstead,
// game/next_draw_instead.go) naming the body below and the X announced as the
// ability was activated. When the replaced draw's window settles the body looks
// at the top X cards (all of them when the library is shorter), asks the player
// which one to keep (no question with one card to look at), puts the others on
// the bottom in a random order and then draws a card, an ordinary draw (the
// replacement is spent, so it is not replaced again). The rest of the replaced
// instruction (a "draw two") goes on once that draw has settled. A library with
// nothing in it draws, and so loses, as a draw from an empty library does.
//
// No simplification.
func init() {
	const label = "Aladdin's Lamp — the next time you would draw a card this turn, instead look at the top X cards of your library, put all but one on the bottom in a random order, then draw a card"
	effects.Register(effects.Spec{
		OracleID:     "2aa2f96b-5784-4767-b9ea-b8d9222cb1de",
		Name:         "Aladdin's Lamp",
		XMatters:     true,
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: The next time you would draw a card this turn, instead look at the top X cards of your library, put all but one of them on the bottom of your library in a random order, then draw a card. X can't be 0.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost(), effects.MinX(1)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.NextDrawInsteadForEffect(item.SourceCardID, item.Controller, item.Controller, aladdinsLampBody, ctx.X(), label)
				return nil
			},
		}},
	})
}

// aladdinsLampBody is the replacement's body. An on-disk key.
var aladdinsLampBody = game.RegisterNextDrawBody("old-b891/aladdins-lamp", func(g *game.Game, drawer, source uuid.UUID, x int, done game.DrawDone) error {
	looked := g.LookAtTopOfLibraryForEffect(drawer, x)
	if len(looked) <= 1 {
		return aladdinsLampDraw(g, drawer, done)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  drawer,
		Source:   source,
		Question: "Aladdin's Lamp — choose the card to keep on top; the rest go on the bottom of your library in a random order",
		Cards:    looked,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneLibrary,
		ThenKey:  aladdinsLampPick,
		Carry:    append([]uuid.UUID{done.Park(g)}, looked...),
	})
	return nil
})

// aladdinsLampPick is the kept card: every other card looked at goes on the
// bottom in a random order, then the draw. An on-disk key.
var aladdinsLampPick = game.RegisterChooseCardsThen("choose-cards/old-b891-aladdins-lamp-keep", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 {
		return nil
	}
	done := game.DrawDoneByID(r.Carry[0])
	looked := r.Carry[1:]
	keep := uuid.Nil
	if r.Answered && len(r.Picked) > 0 {
		keep = r.Picked[0]
	} else if len(looked) > 0 {
		keep = looked[0]
	}
	var rest []uuid.UUID
	for _, id := range looked {
		if id != keep {
			rest = append(rest, id)
		}
	}
	if err := g.PutOnBottomInRandomOrderForEffect(r.Chooser, game.ZoneLibrary, rest); err != nil {
		return err
	}
	return aladdinsLampDraw(g, r.Chooser, done)
})

// aladdinsLampDraw is "then draw a card", followed by what the replaced draw
// still owed. The parked draw rides the continuation as its Source.
func aladdinsLampDraw(g *game.Game, drawer uuid.UUID, done game.DrawDone) error {
	return g.DrawNThenForEffect(drawer, 1, game.DrawThen{Ref: aladdinsLampDrew, Player: drawer, Source: done.Park(g)})
}

// aladdinsLampDrew pays the parked draw once the draw has settled; the DrawThen's
// Source is the parked draw's handle. An on-disk key.
var aladdinsLampDrew = game.RegisterDrawThen("old-b891/aladdins-lamp-drew", func(g *game.Game, d game.DrawThen) error {
	return game.DrawDoneByID(d.Source).Run(g)
})
