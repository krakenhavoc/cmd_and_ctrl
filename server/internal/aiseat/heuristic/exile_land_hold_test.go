package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_land_hold_test.go pins #8031 (Config.HoldExileLand): Bojuka Bog
// is kept in hand while no opposing graveyard is worth exiling and
// another land can be played, at a table where an opponent shows a
// reanimation engine. bot81's seed 8181102 played it on turn 1 into four
// empty graveyards over Underground River with Meren of Clan Nel Toth in
// golgari-reanimator's command zone; 8181201 played it on turn 6 into
// three cards over Fabled Passage with Meren on the battlefield. With no
// reanimator at the table the tapped Bog on an idle turn stays the tempo
// play (the strength suite's tapland-first positions).

// bogMeren is golgari-reanimator's commander as the wire shows it: an end
// step return of a creature card within its experience counters.
func bogMeren() protocol.CardView {
	c := creature(cardID(980), 1, "Meren of Clan Nel Toth", 3, 4, withCost("{2}{B}{G}"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Return the chosen creature card to the battlefield if its mana value is at most your experience counters, otherwise to your hand",
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, ReturnsWithinExperience: true}}}}}
	return c
}

// bogTurn is a turn with nothing to cast, so the mana goes unused and the
// idle-tapland rule prefers a tapped land: Bojuka Bog and an untapped
// Island in hand, `yard` in the one opponent's graveyard. It answers the
// land the policy plays.
func bogTurn(t *testing.T, p *heuristic.Policy, yard []protocol.CardView, withIsland bool, reanimator bool, other ...protocol.CardView) string {
	t.Helper()
	bog := namedLand(cardID(2), "Bojuka Bog", "Land", tapsFor("{B}"))
	bog.Purpose = &protocol.PurposeView{LandEntry: "tapped"}
	bog.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Exile target player's graveyard"}}
	island := namedLand(cardID(1), "Underground River", "Land", tapsFor("{U}"))
	island.Purpose = &protocol.PurposeView{LandEntry: "untapped"}
	hand := []protocol.CardView{bog, spell(cardID(3), 0, "Mana Drain", "{U}{U}")}
	moves := []string{"pass", "Bojuka Bog"}
	if withIsland {
		hand = append(hand, island)
		moves = append(moves, "Underground River")
	}
	v := newView([]protocol.PlayerView{
		newSeat(0, withHand(hand...)),
		newSeat(1, func(s *protocol.PlayerView) {
			s.Graveyard.Cards = yard
			if reanimator {
				s.Command = protocol.ZoneView{Kind: "command", Count: 1, Cards: []protocol.CardView{bogMeren()}}
			}
		}),
		newSeat(2, func(s *protocol.PlayerView) { s.Graveyard.Cards = other }),
	}, withTurn(1, 0, "precombat_main"))
	ms := []protocol.LegalMoveView{passMove(0), landMove(t, 0, bog.InstanceID)}
	if withIsland {
		ms = append(ms, landMove(t, 0, island.InstanceID))
	}
	in := input(0, v, ms...)
	return moves[decide(t, p, in).Index]
}

func sorceries(n int) []protocol.CardView {
	var out []protocol.CardView
	for i := 0; i < n; i++ {
		out = append(out, graveyardCardView(cardID(900+i), 1, fmt.Sprintf("Spent %d", i), "Sorcery", "{1}"))
	}
	return out
}

func TestHoldExileLandKeepsBogForAnEmptyGraveyard(t *testing.T) {
	if got := bogTurn(t, heuristic.New(), nil, true, true); got != "Underground River" {
		t.Errorf("with every graveyard empty played %s; want Underground River, keeping the Bog", got)
	}
	off := heuristic.DefaultConfig()
	off.HoldExileLand = false
	if got := bogTurn(t, heuristic.NewWithConfig(off), nil, true, true); got != "Bojuka Bog" {
		t.Errorf("with HoldExileLand off played %s; the Bog was the old answer", got)
	}
}

// Three cards, one a small creature (8181201 turn 6): still kept.
func TestHoldExileLandKeepsBogForThreeCards(t *testing.T) {
	yard := append(sorceries(2), creature(cardID(950), 1, "Doomed Traveler", 1, 1, withCost("{W}")))
	if got := bogTurn(t, heuristic.New(), yard, true, true); got != "Underground River" {
		t.Errorf("with three graveyard cards played %s; want Underground River", got)
	}
}

// A graveyard worth it, or the Bog as the only land: played as before.
func TestHoldExileLandPlaysBogWhenItIsWorthIt(t *testing.T) {
	if got := bogTurn(t, heuristic.New(), sorceries(6), true, true); got != "Bojuka Bog" {
		t.Errorf("with six graveyard cards played %s; want Bojuka Bog", got)
	}
	if got := bogTurn(t, heuristic.New(), nil, false, true); got != "Bojuka Bog" {
		t.Errorf("with the Bog the only land played %s; want Bojuka Bog", got)
	}
}

// No reanimator at the table: the Bog is the idle turn's tapped land.
func TestHoldExileLandPlaysBogWithNoReanimator(t *testing.T) {
	if got := bogTurn(t, heuristic.New(), nil, true, false, bigSlime()); got != "Bojuka Bog" {
		t.Errorf("with no opposing reanimator played %s; want Bojuka Bog, the tapped land on an idle turn", got)
	}
}

// bigSlime is a creature card of mana value 5 in a graveyard.
func bigSlime() protocol.CardView {
	return graveyardCardView(cardID(960), 2, "Acidic Slime", "Creature — Ooze", "{3}{G}{G}")
}

// 8181201 turn 6: Acidic Slime in a seat's graveyard with no engine of
// its own does not end the hold; the same card in the reanimator's does.
func TestHoldExileLandReadsTheReanimatorsGraveyard(t *testing.T) {
	if got := bogTurn(t, heuristic.New(), nil, true, true, bigSlime()); got != "Underground River" {
		t.Errorf("with Acidic Slime in a graveyard Meren can't reach played %s; want Underground River", got)
	}
	slime := bigSlime()
	slime.Owner, slime.Controller = seatID(1).String(), seatID(1).String()
	if got := bogTurn(t, heuristic.New(), []protocol.CardView{slime}, true, true); got != "Bojuka Bog" {
		t.Errorf("with Acidic Slime in Meren's graveyard played %s; want Bojuka Bog", got)
	}
}
