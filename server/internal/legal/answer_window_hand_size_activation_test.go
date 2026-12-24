package legal_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const (
	oracleHandSizeCycler  = "test-legal-7543-cycler"
	oracleHandSizeChannel = "test-legal-7543-channel"
	oracleHandSizeReveal  = "test-legal-7543-reveal"
	oracleHandSizeRelic   = "test-legal-7543-relic"
)

func init() {
	// A counterspell with cycling, as Censor and Miscalculation print it.
	effects.Register(effects.Spec{
		OracleID:  oracleHandSizeCycler,
		Name:      "Hand Size Cycler",
		Activated: []effects.ActivatedAbility{effects.Cycling("{1}")},
	})
	// Channel: "{1}, Discard this card: Draw a card." from the hand.
	effects.Register(effects.Spec{
		OracleID: oracleHandSizeChannel,
		Name:     "Hand Size Channel",
		Activated: []effects.ActivatedAbility{{
			Label:   "Channel — {1}, Discard this card: Draw a card.",
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.DiscardThis()),
			Zones:   []game.ZoneKind{game.ZoneHand},
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DrawCards{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
	// An ability activated from the hand that keeps its card there.
	effects.Register(effects.Spec{
		OracleID: oracleHandSizeReveal,
		Name:     "Hand Size Reveal",
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Reveal this card: Scry 1.",
			Cost:    effects.ManaCost("{1}"),
			Zones:   []game.ZoneKind{game.ZoneHand},
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  func(*game.Game, *game.StackItem) error { return nil },
		}},
	})
	// A permanent's draw row, activated from the battlefield.
	effects.Register(effects.Spec{
		OracleID: oracleHandSizeRelic,
		Name:     "Hand Size Relic",
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: Draw a card.",
			Cost:    effects.ManaCost("{1}"),
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.DrawCards{Player: item.Controller, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// TestAnswersNowCyclingAtYourOwnEndStepOverYourHandSize is #7543, the
// activation half of #7048: at the seat's own end step with an empty
// stack, while its hand holds more cards than its maximum hand size, an
// ability activated from that hand whose cost discards the card itself
// (cycling, channel) matches. The cleanup step makes the seat discard down
// to the maximum (CR 514.1), and cycling the card first turns it into a
// new one. The windows #7048 leaves alone stay alone: the hand at its
// maximum, an opponent's end step (only the active player discards), a
// spell on the stack, and no maximum hand size (CR 402.2).
func TestAnswersNowCyclingAtYourOwnEndStepOverYourHandSize(t *testing.T) {
	opt := game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO}
	for _, card := range []struct {
		name, oracle string
	}{
		{"Hand Size Cycler", oracleHandSizeCycler},
		{"Hand Size Channel", oracleHandSizeChannel},
	} {
		for _, tc := range []struct {
			name      string
			offset    int
			hand      int
			ownSpell  bool
			noMaximum bool
			want      *bool
		}{
			{"own end step, eight cards in hand", 0, 8, false, false, verdict(true)},
			{"own end step, seven cards in hand", 0, 7, false, false, nil},
			{"an opponent's end step, eight cards in hand", 2, 8, false, false, nil},
			{"own end step, eight cards in hand, own Opt on the stack", 0, 8, true, false, nil},
			{"own end step, eight cards in hand, no maximum hand size", 0, 8, false, true, nil},
		} {
			t.Run(card.name+": "+tc.name, func(t *testing.T) {
				b := newKindBoard(t, tc.offset, false)
				lands(b.g, b.seat, "Island", "Island", 2)
				advanceTo(t, b.g, game.StepEnd)
				id := handCard(b.seat, game.Card{Name: card.name, TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: card.oracle})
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
				wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), card.name, id, legal.KindActivate, tc.want)
			})
		}
	}
}

// TestAnswersNowOverHandSizeLeavesOtherActivationsAlone pins what #7543
// does not reach at the same window (own end step, eight cards in hand):
// an ability activated from the hand that keeps its card there, and a
// permanent's ability activated from the battlefield. Neither changes
// what the cleanup step discards, so both keep their verdict (none).
func TestAnswersNowOverHandSizeLeavesOtherActivationsAlone(t *testing.T) {
	b := newKindBoard(t, 0, false)
	lands(b.g, b.seat, "Island", "Island", 2)
	advanceTo(t, b.g, game.StepEnd)
	reveal := handCard(b.seat, game.Card{Name: "Hand Size Reveal", TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: oracleHandSizeReveal})
	relic := battlefieldCard(b.g, b.seat, game.Card{Name: "Hand Size Relic", TypeLine: "Artifact", ManaCost: "{2}", OracleID: oracleHandSizeRelic})
	padHand(b.seat, 8)
	givePriority(b.g, b.seat)
	moves := legal.EnumerateFor(b.g, b.seat.ID)
	wantVerdict(t, moves, "Hand Size Reveal", reveal, legal.KindActivate, nil)
	wantVerdict(t, moves, "Hand Size Relic", relic, legal.KindActivate, nil)
}
