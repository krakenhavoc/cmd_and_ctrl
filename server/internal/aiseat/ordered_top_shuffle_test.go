package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ordered_top_shuffle_test.go — #7410: every card that orders a library's
// top and then says "may shuffle" declares AcceptShufflesOrderedTop, the
// hint survives a snapshot and reaches the wire, and the heuristic reads
// it on the real cards.

type orderedTopCard struct {
	name, typeLine, oracle string
	opponent               bool // the bot points it at an opponent
}

var orderedTopCards = []orderedTopCard{
	{"Ponder", "Sorcery", effectstest.PonderOracle, false},
	{"Omen", "Sorcery", "9b8c44a0-82ef-4beb-a762-c2a2a21380f3", false},
	{"Pondering Mage", "Creature — Human Wizard", "3f278970-201d-4a93-b038-cc7218f2ac57", false},
	{"Portent", "Sorcery", effectstest.PortentOracle, true},
	{"Natural Selection", "Instant", "57f90b30-bcb0-447e-8788-5c5ded187207", true},
}

// answerWith puts the seat's open choice to pol and plays its answer.
func answerWith(t *testing.T, g *game.Game, pol aiseat.Policy, seat uuid.UUID) string {
	t.Helper()
	moves := legal.EnumerateFor(g, seat)
	d, err := pol.Decide(context.Background(), aiseat.Input{View: protocol.ViewOfGameFor(g, seat.String()), Seat: seat, Moves: moves})
	if err != nil {
		t.Fatal(err)
	}
	mv := moves[d.Index]
	if err := actions.Dispatch(g, actions.Action{Type: actions.Type(mv.Type), Player: mv.Player, Caller: seat, Params: mv.Params}); err != nil {
		t.Fatalf("%q refused: %v", mv.Label, err)
	}
	return mv.Label
}

// orderedTopConfirm plays the card over a library whose top card is the
// best answer for the bot, has pol order it, and returns the table with
// the shuffle question open.
func orderedTopConfirm(t *testing.T, card orderedTopCard, pol aiseat.Policy) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	owner := me
	var targets []game.TargetRef
	if card.opponent {
		owner = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: owner.ID}}
	}
	// Eight lands, so another is worth little to its owner.
	for i := 0; i < 8; i++ {
		effectstest.KnownToTable(g, effectstest.PushCatalogPermanent(g, owner.ID, "Island", "Basic Land — Island", "", false))
	}
	dragon := game.Card{Name: "Dragon", TypeLine: "Creature — Dragon", ManaCost: "{4}{U}{U}", Power: 6, Toughness: 6}
	land := game.Card{Name: "Island", TypeLine: "Basic Land — Island"}
	pile := []game.Card{land, land, dragon} // the last is on top
	if card.opponent {
		pile = []game.Card{dragon, dragon, land}
	}
	var top uuid.UUID
	for _, c := range pile {
		top = effectstest.PushLibraryCard(owner, c)
	}
	if card.typeLine == "Sorcery" || card.typeLine == "Instant" {
		effectstest.CastCatalogSpell(t, g, card.name, card.typeLine, card.oracle, targets)
	} else {
		effectstest.EnterCard(t, g, me.ID, game.Card{Name: card.name, TypeLine: card.typeLine, OracleID: card.oracle, Power: 3, Toughness: 4})
	}
	effectstest.PassPriorityAroundTable(t, g)
	answerWith(t, g, pol, me.ID)
	if effectstest.LatestConfirmFor(g, me.ID) == nil {
		t.Fatal("no shuffle question")
	}
	return g, me, top
}

func TestMayShuffleAfterAnOrderCarriesTheHint(t *testing.T) {
	for _, card := range orderedTopCards {
		t.Run(card.name, func(t *testing.T) {
			g, me, _ := orderedTopConfirm(t, card, heuristic.New())
			g = effectstest.RestoreRoundTrip(t, g, true)
			if ask := effectstest.LatestConfirmFor(g, me.ID); ask == nil || !ask.AcceptShufflesOrderedTop {
				t.Fatalf("after the restore: %+v, want the hint", ask)
			}
			found := false
			for _, c := range protocol.ViewOfGameFor(g, me.ID.String()).PendingChoices {
				found = found || c.Kind == "confirm" && c.AcceptShufflesOrderedTop
			}
			if !found {
				t.Error("the hint did not reach the wire")
			}
		})
	}
}

func TestHeuristicKeepsAGoodOrderOnTheRealCards(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.KeepOrderedTop = false
	for _, card := range orderedTopCards {
		t.Run(card.name, func(t *testing.T) {
			pol := heuristic.New()
			g, me, top := orderedTopConfirm(t, card, pol)
			ask := effectstest.LatestConfirmFor(g, me.ID)
			if got := answerWith(t, g, pol, me.ID); got != ask.Reason+": "+ask.DeclineLabel {
				t.Errorf("answered %q, want the order kept", got)
			}
			if !effectstest.KnownTo(g, top, me.ID) {
				t.Error("the library was shuffled")
			}

			pol = heuristic.NewWithConfig(off)
			g, me, _ = orderedTopConfirm(t, card, pol)
			ask = effectstest.LatestConfirmFor(g, me.ID)
			if got := answerWith(t, g, pol, me.ID); got != ask.Reason+": "+ask.AcceptLabel {
				t.Errorf("switch off answered %q; the test no longer shows the difference", got)
			}
		})
	}
}
