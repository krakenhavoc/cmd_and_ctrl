package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Breathstealer's Crypt — Enchantment {2}{U}{B} (Visions, #5631):
//
//	"If a player would draw a card, instead they draw a card and reveal
//	 it. If it's a creature card, that player discards it unless they pay
//	 3 life."
//
// A replacement on every player's draws whose body draws (the S82 seam,
// game/draw_modified.go): the draw is replaced, and the body performs
// "they draw a card" as the modified event (DrawDone.DrawModified), in its
// own CR 614 window with this Crypt barred from it (CR 614.5) and every
// other draw replacement still able to apply. Its rider runs on the card
// that draw actually drew, before the rest of a multi-card draw (CR
// 121.6b): the card is revealed (CR 701.20a), and if it is a creature card
// its drawer is asked to pay 3 life; declining, or a life total that can't
// pay it (CR 119.4), discards it. A second Crypt applies to the first's
// modified draw, so the card is revealed and asked about twice. A draw
// from an empty library draws nothing and asks nothing; the player who
// drew from it still loses (CR 704.5b). The drawing player orders the
// draw replacements (CR 616.1).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c9a9550c-e6bb-4fe3-930f-6266024dbead",
		Name:         "Breathstealer's Crypt",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil
			},
			DrawInstead: game.RegisterDrawInstead("breathstealers-crypt", func(g *game.Game, _, source uuid.UUID, done game.DrawDone) error {
				return done.DrawModified(g, breathstealersCryptReveal, source)
			}),
			Controller: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) uuid.UUID {
				return ev.DrawPlayer
			},
			Label: "Breathstealer's Crypt: draw a card and reveal it; a creature card is discarded unless its drawer pays 3 life",
		}},
	})
}

// breathstealersCryptReveal is the rider on the modified draw: reveal the
// card drawn, and ask about a creature card. An on-disk key.
var breathstealersCryptReveal = game.RegisterDrawAfter("breathstealers-crypt/reveal",
	func(g *game.Game, drawer, source, card uuid.UUID, done game.DrawDone) error {
		g.RevealForEffect(game.RevealSpec{
			Player: drawer,
			Source: source,
			Cards:  []uuid.UUID{card},
			Reason: "Breathstealer's Crypt — reveal the card drawn",
		})
		c, ok := g.LookupCardForEffect(card)
		if !ok || !c.IsCreature() {
			return done.Run(g)
		}
		pay := effects.LifePayment(3)
		return g.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
			Chooser:  drawer,
			Source:   source,
			Cost:     pay.Words,
			Action:   pay.Action,
			Question: "Breathstealer's Crypt — " + pay.Words + ", or discard " + c.Name + "?",
			Then:     breathstealersCryptAnswer,
			Carry:    []uuid.UUID{done.Park(g), card},
		})
	})

// breathstealersCryptAnswer resumes the draw once the life is paid, and
// discards the card first when it is not. On-disk keys.
var (
	breathstealersCryptAnswer = game.RegisterPayUnlessBranches("pay-unless/breathstealers-crypt",
		func(g *game.Game, r game.PayUnlessAnswer) error {
			if len(r.Carry) == 0 {
				return nil
			}
			return game.DrawDoneByID(r.Carry[0]).Run(g)
		},
		func(g *game.Game, r game.PayUnlessAnswer) error {
			if len(r.Carry) < 2 {
				return nil
			}
			return g.DiscardCardsKeyedForEffect(r.Chooser, []uuid.UUID{r.Carry[1]}, r.Source,
				game.KeyedTail{Ref: breathstealersCryptDiscarded, Player: r.Chooser, Carry: []uuid.UUID{r.Carry[0]}})
		})
	breathstealersCryptDiscarded = game.RegisterTail("breathstealers-crypt/discarded", func(g *game.Game, o game.TailOutcome) error {
		if len(o.Tail.Carry) == 0 {
			return nil
		}
		return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
	})
)
