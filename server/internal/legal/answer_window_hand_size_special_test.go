package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	oracleHandSizeForetell = "test-legal-7547-foretell"
	oracleHandSizeSuspend  = "test-legal-7547-suspend"
	oracleHandSizePlot     = "test-legal-7547-plot"
	oracleHandSizeVulture  = "test-legal-7547-vulture"
)

func init() {
	effects.Register(effects.Spec{
		OracleID:       oracleHandSizeForetell,
		Name:           "Hand Size Foretell",
		SpecialActions: []game.SpecialAction{effects.Foretell("{1}{U}")},
	})
	effects.Register(effects.Spec{
		OracleID:       oracleHandSizeSuspend,
		Name:           "Hand Size Suspend",
		SpecialActions: []game.SpecialAction{effects.Suspend(2, "{U}")},
	})
	effects.Register(effects.Spec{
		OracleID:       oracleHandSizePlot,
		Name:           "Hand Size Plot",
		SpecialActions: []game.SpecialAction{effects.Plot("{U}")},
	})
	// Circling Vultures' CR 116.2e discard.
	effects.Register(effects.Spec{
		OracleID:       oracleHandSizeVulture,
		Name:           "Hand Size Vulture",
		SpecialActions: []game.SpecialAction{{Kind: game.SpecialActionDiscard, Label: "Discard this card"}},
	})
}

// handSizeSpecialCard is a card none of these tests can pay to cast.
func handSizeSpecialCard(name, typeLine, oracle string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: "{4}{U}{U}", OracleID: oracle}
}

// TestAnswersNowForetellAtYourOwnEndStepOverYourHandSize is #7547, the
// special-action half of #7048: at the seat's own end step with an empty
// stack, while its hand holds more cards than its maximum hand size, a
// special action that exiles a card from that hand to be cast later
// matches. Foretell is legal any time the seat has priority during its
// turn (CR 702.143a), and suspend whenever it could begin to cast the
// card (CR 702.62a), so for an instant. The cleanup step would otherwise
// make it discard down to the maximum (CR 514.1). The windows #7048
// leaves alone stay alone.
func TestAnswersNowForetellAtYourOwnEndStepOverYourHandSize(t *testing.T) {
	opt := game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO}
	for _, card := range []struct {
		name, oracle string
		// offTurn is whether the action is legal on an opponent's turn.
		offTurn bool
	}{
		{"Hand Size Foretell", oracleHandSizeForetell, false},
		{"Hand Size Suspend", oracleHandSizeSuspend, true},
	} {
		for _, tc := range []struct {
			name      string
			offset    int
			hand      int
			lands     int
			ownSpell  bool
			noMaximum bool
			want      *bool
		}{
			{"own end step, eight cards in hand", 0, 8, 2, false, false, verdict(true)},
			{"own end step, seven cards in hand", 0, 7, 2, false, false, nil},
			{"an opponent's end step, eight cards in hand", 2, 8, 2, false, false, nil},
			{"own end step, eight cards in hand, own Opt on the stack", 0, 8, 2, true, false, nil},
			{"own end step, eight cards in hand, no maximum hand size", 0, 8, 2, false, true, nil},
			{"own end step, eight cards in hand, no mana", 0, 8, 0, false, false, nil},
		} {
			t.Run(card.name+": "+tc.name, func(t *testing.T) {
				b := newKindBoard(t, tc.offset, false)
				if tc.lands > 0 {
					lands(b.g, b.seat, "Island", "Island", tc.lands)
				}
				advanceTo(t, b.g, game.StepEnd)
				id := handCard(b.seat, handSizeSpecialCard(card.name, "Instant", card.oracle))
				padHand(b.seat, tc.hand)
				if tc.noMaximum {
					b.g.WithWriteLock(func() {
						if err := b.g.SetMaxHandSizeForEffect(b.seat.ID, game.NoMaxHandSize); err != nil {
							t.Fatal(err)
						}
					})
				}
				if tc.ownSpell {
					pushSpellAW(b.g, b.seat, opt)
				}
				givePriority(b.g, b.seat)
				moves := legal.EnumerateFor(b.g, b.seat.ID)
				if tc.lands == 0 || (tc.offset != 0 && !card.offTurn) {
					if got := specialActionsOf(moves, id); len(got) != 0 {
						t.Fatalf("offered a special action it cannot take: %v", labels(got))
					}
					return
				}
				wantVerdict(t, moves, card.name, id, legal.KindSpecialAction, tc.want)
			})
		}
	}
}

// TestAnswersNowOverHandSizeLeavesOtherSpecialActionsAlone pins what
// #7547 does not reach at the same window (own end step, eight cards in
// hand). Circling Vultures' own discard loses the card as the cleanup step
// would, so it keeps no verdict. Plot (CR 702.170a, main phase only) and
// suspend on a sorcery are not legal there at all.
func TestAnswersNowOverHandSizeLeavesOtherSpecialActionsAlone(t *testing.T) {
	b := newKindBoard(t, 0, false)
	lands(b.g, b.seat, "Island", "Island", 3)
	advanceTo(t, b.g, game.StepEnd)
	vulture := handCard(b.seat, handSizeSpecialCard("Hand Size Vulture", "Creature — Bird", oracleHandSizeVulture))
	plot := handCard(b.seat, handSizeSpecialCard("Hand Size Plot", "Instant", oracleHandSizePlot))
	sorcery := handCard(b.seat, handSizeSpecialCard("Hand Size Suspend", "Sorcery", oracleHandSizeSuspend))
	padHand(b.seat, 8)
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "Hand Size Vulture", vulture, legal.KindSpecialAction, nil)
	if got := append(specialActionsOf(moves, plot), specialActionsOf(moves, sorcery)...); len(got) != 0 {
		t.Errorf("a sorcery-speed special action was offered at the end step: %v", labels(got))
	}
}
