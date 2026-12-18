package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_rows_test.go is #6715's untap rows: Kiora, Behemoth Beckoner's
// −1, Tyvar's +1, both Tezzerets and Arbor Elf untapped an opponent's
// permanent (61 of 62 Kiora picks in #3615's round-12 data), priced as if
// the pick were removal: the bigger the opponent's permanent, the better.
// An untapped creature is a blocker for its controller. The catalog now
// declares those clauses Beneficial, so PriceBeneficialRows prices an
// opponent's pick below nothing.

const kioraRow = "Kiora, Behemoth Beckoner: −1: Untap target permanent."

func kioraUntapTable(beneficial bool) (protocol.GameView, protocol.CardView, protocol.CardView, protocol.CardView) {
	kiora := walkerView(cardID(1), 0, 7)
	kiora.Name = "Kiora, Behemoth Beckoner"
	angel := creature(cardID(2), 1, "Baneslayer Angel", 5, 5, keywords("flying", "first strike", "lifelink"), tapped())
	angel.ManaCost = "{3}{W}{W}"
	elf := creature(cardID(3), 0, "Llanowar Elves", 1, 1, tapped())
	kiora.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: kioraRow[len("Kiora, Behemoth Beckoner: "):], TargetMode: "permanent",
		LegalTargets: &protocol.LegalTargetsView{Cards: []string{angel.InstanceID, elf.InstanceID, kiora.InstanceID}, Min: 1, Max: 1, Beneficial: beneficial},
	}}
	view := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(kiora, angel, elf), withTurn(9, 0, "postcombat_main"))
	return view, kiora, angel, elf
}

// Kiora's −1 does not untap an opponent's Baneslayer Angel. Without the
// catalog's Beneficial declaration it did: the angel priced as a target.
func TestKioraDoesNotUntapAnOpponentsCreature(t *testing.T) {
	decideFor := func(beneficial bool) string {
		view, kiora, angel, elf := kioraUntapTable(beneficial)
		in := input(0, view,
			passMove(0),
			activateMove(t, 0, kiora.InstanceID, kioraRow+" targeting Baneslayer Angel", counterCost(kiora.InstanceID, "loyalty", 1), cardTarget(angel.InstanceID)),
			activateMove(t, 0, kiora.InstanceID, kioraRow+" targeting Llanowar Elves", counterCost(kiora.InstanceID, "loyalty", 1), cardTarget(elf.InstanceID)),
		)
		return chose(t, in, decide(t, heuristic.New(), in))
	}
	if got := decideFor(true); got == kioraRow+" targeting Baneslayer Angel" {
		t.Errorf("the heuristic chose %q: it untaps an opponent's blocker", got)
	}
	if got := decideFor(false); got != kioraRow+" targeting Baneslayer Angel" {
		t.Errorf("with the clause undeclared the heuristic chose %q; the test no longer shows the difference", got)
	}
}
