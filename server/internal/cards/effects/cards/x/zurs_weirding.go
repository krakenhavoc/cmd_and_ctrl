package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zur's Weirding — Enchantment {3}{U} (Eighth Edition, #5607):
//
//	"Players play with their hands revealed.
//	 If a player would draw a card, they reveal it instead. Then any other
//	 player may pay 2 life. If a player does, put that card into its owner's
//	 graveyard. Otherwise, that player draws a card."
//
// The hands are revealed to every player (HandRevealEachPlayer). The draw
// replacement is Enduring Renewal's shape for every player's draw: the top
// card of the drawer's library is revealed instead of drawn; each other player
// in turn order, starting with the one after the drawer, is then asked whether
// to pay 2 life, and the first who does puts the revealed card into its owner's
// graveyard; a player who cannot pay is passed over. If nobody pays the drawer
// draws the card, a draw no longer replaced by this Weirding (CR 614.5) but
// still by anything else. An empty library reveals nothing and is a plain
// draw from it. Each card of a multiple draw goes through this in turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "c6eaa147-3566-43a9-999a-d58b877496f5",
		Name:          "Zur's Weirding",
		Completeness:  effects.CompletenessFull,
		HandsRevealed: game.HandRevealEachPlayer,
		Replacements: []game.ReplacementEffect{{
			Watches: []game.EventKind{game.EventDrawCard},
			AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
				return ev.Kind == game.RepEventDraw && ev.DrawCount > 0 && src != nil
			},
			DrawInstead: game.RegisterDrawInstead("zurs-weirding", zursWeirdingInstead),
			Controller: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) uuid.UUID {
				return ev.DrawPlayer
			},
			Label: "Zur's Weirding: reveal the card instead of drawing it; another player may pay 2 life to put it into its owner's graveyard",
		}},
	})
}

// zursWeirdingInstead reveals the top card and starts asking the other players.
func zursWeirdingInstead(g *game.Game, drawer, source uuid.UUID, done game.DrawDone) error {
	revealed := g.RevealTopOfLibraryForEffect(drawer, source, 1, "Zur's Weirding — reveal the card instead of drawing it")
	if len(revealed) != 1 {
		return done.DrawModified(g, game.DrawAfterRef{}, source)
	}
	var others []uuid.UUID
	start := -1
	for i, p := range g.Seats {
		if p != nil && p.ID == drawer {
			start = i
		}
	}
	for i := 1; start >= 0 && i < len(g.Seats); i++ {
		if p := g.Seats[(start+i)%len(g.Seats)]; p != nil && !p.Eliminated {
			others = append(others, p.ID)
		}
	}
	carry := append([]uuid.UUID{done.Park(g), revealed[0]}, others...)
	return zursWeirdingAsk(g, source, carry)
}

// zursWeirdingAsk asks the first player left in carry[2:] whether to pay 2 life;
// with nobody left the drawer draws the card. carry is the parked draw, the
// revealed card, then the players still to ask.
func zursWeirdingAsk(g *game.Game, source uuid.UUID, carry []uuid.UUID) error {
	if len(carry) < 3 {
		return game.DrawDoneByID(carry[0]).DrawModified(g, game.DrawAfterRef{}, source)
	}
	pay := effects.LifePayment(2)
	return g.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
		Chooser:  carry[2],
		Source:   source,
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Zur's Weirding — " + pay.Words + " to put the revealed card into its owner's graveyard?",
		Then:     zursWeirdingAnswer,
		Carry:    carry,
	})
}

var (
	zursWeirdingAnswer game.PayUnlessElse
	zursWeirdingBinned game.TailRef
)

// The pay-unless branches and the tail are registered in init: they and
// zursWeirdingAsk refer to one another.
func init() {
	// zursWeirdingAnswer: the payer puts the card into its owner's graveyard and
	// the replaced draw is over; a decline asks the next player. On-disk keys:
	// never renamed, never reused.
	zursWeirdingAnswer = game.RegisterPayUnlessBranches("pay-unless/s82-old-c024-zurs-weirding",
		func(g *game.Game, r game.PayUnlessAnswer) error {
			if len(r.Carry) < 2 {
				return nil
			}
			return g.PutCardsIntoGraveyardKeyedForEffect([]uuid.UUID{r.Carry[1]},
				game.KeyedTail{Ref: zursWeirdingBinned, Player: r.Chooser, Carry: []uuid.UUID{r.Carry[0]}})
		},
		func(g *game.Game, r game.PayUnlessAnswer) error {
			if len(r.Carry) < 2 {
				return nil
			}
			next := append([]uuid.UUID{r.Carry[0], r.Carry[1]}, r.Carry[3:]...)
			return zursWeirdingAsk(g, r.Source, next)
		})
	zursWeirdingBinned = game.RegisterTail("zurs-weirding/binned", func(g *game.Game, o game.TailOutcome) error {
		if len(o.Tail.Carry) == 0 {
			return nil
		}
		return game.DrawDoneByID(o.Tail.Carry[0]).Run(g)
	})
}
