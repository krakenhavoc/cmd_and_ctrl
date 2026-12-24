package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_pick_test.go pins #7322's Config.CastPickNeedsMana on OTC 390018's
// turn 12 at a readable size: Dire Fleet Daredevil in the bot's hand, an
// opponent's spell in its graveyard, and the bot's lands, some already
// spent on Cazur.

const daredevilRow = "Dire Fleet Daredevil — exile target instant or sorcery card from an opponent's graveyard; you may cast it this turn"

// blasphemousAct is the issue's spell, at its printed cost.
func blasphemousAct() protocol.CardView {
	return sorcery(cardID(2), 1, "Blasphemous Act", "{8}{R}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "damage", Amount: 13}})
}

// dayOfJudgment is a wipe the issue's six lands pay for after the Daredevil.
func dayOfJudgment() protocol.CardView {
	return sorcery(cardID(2), 1, "Day of Judgment", "{2}{W}{W}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
}

// daredevilBoard is the bot's main phase with `untapped` of its `lands`
// Mountains untapped and `spells` in the opponent's graveyard.
func daredevilBoard(t *testing.T, lands, untapped int, spells ...protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	dd := creature(cardID(1), 0, "Dire Fleet Daredevil", 2, 1, keywords("first strike"))
	dd.ManaCost = "{1}{R}"
	dd.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: daredevilRow,
		Purpose: &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, CastsThisTurn: true}}}}}
	bf := manaLands(lands, 0, 100)
	for i := untapped; i < len(bf); i++ {
		bf[i].Tapped = true
	}
	bf = append(bf,
		creature(cardID(10), 0, "Cazur", 4, 4),
		creature(cardID(20), 1, "Vampire", 5, 5), creature(cardID(21), 1, "Vampire", 4, 4),
		creature(cardID(22), 1, "Vampire", 3, 3), creature(cardID(23), 1, "Vampire", 3, 3),
	)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(32), withHand(dd)), newSeat(1, withLife(38), withGraveyardCards(spells...))},
		withBattlefield(bf...), withTurn(12, 0, "postcombat_main"))
	return v, []legal.Move{passMove(0), castMove(t, 0, cardID(1), "Cast Dire Fleet Daredevil")}
}

func castPickPolicy(on bool) *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CastPickNeedsMana = on })
}

// Two lands left after Cazur: the Daredevil would strand the wipe, so it
// is held; off, it is cast as before. Blasphemous Act is read at its
// printed nine mana, so it takes eleven lands to be in reach.
func TestDaredevilWaitsForTheMana(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lands int
		spell protocol.CardView
	}{
		{"Day of Judgment, six lands", 6, dayOfJudgment()},
		{"Blasphemous Act, eleven lands", 11, blasphemousAct()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := daredevilBoard(t, tc.lands, 2, tc.spell)
			if i, why := decideOn(t, castPickPolicy(false), v, moves...); i != 1 {
				t.Fatalf("switch off: chose %d (%s); want the old cast, or the test shows nothing", i, why)
			}
			if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 0 {
				t.Fatalf("chose %d (%s); want the Daredevil held while the spell would be stranded", i, why)
			}
		})
	}
}

// The count is exact: the Daredevil's two and the wipe's four are all six
// lands, and the two Plains symbols are paid by Mountains (mana of any
// type). One land fewer untapped strands it.
func TestDaredevilCastWithTheManaForItsSpell(t *testing.T) {
	v, moves := daredevilBoard(t, 6, 6, dayOfJudgment())
	if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 1 {
		t.Fatalf("chose %d (%s); want the Daredevil cast with four lands left for the wipe", i, why)
	}
	v, moves = daredevilBoard(t, 6, 5, dayOfJudgment())
	if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 0 {
		t.Fatalf("chose %d (%s); want the Daredevil held with three lands left for a four-mana wipe", i, why)
	}
}

// Nothing worth casting in reach holds nothing back, and the Daredevil is
// the body it is: a spell the bot could not pay for on any turn this board
// allows, a counterspell the trigger's pick is worth nothing for
// (returned_card.go), and an empty graveyard.
func TestDaredevilIsABodyWhenNoSpellIsInReach(t *testing.T) {
	drain := spellCard(cardID(2), 1, "Mana Drain", "{U}{U}", &protocol.PurposeView{TargetsSpell: true, Answers: &[]string{"remove"}})
	for _, tc := range []struct {
		name   string
		spells []protocol.CardView
	}{
		{"out of reach on any turn", []protocol.CardView{blasphemousAct()}},
		{"a counterspell", []protocol.CardView{drain}},
		{"no spell at all", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v, moves := daredevilBoard(t, 6, 2, tc.spells...)
			if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != 1 {
				t.Fatalf("chose %d (%s); want the Daredevil cast as a body", i, why)
			}
		})
	}
}

// An untapped Treasure is mana too: with five lands and one, the Daredevil
// and the wipe are both paid for. With two lands and one, the wipe is not.
func TestDaredevilCountsTreasures(t *testing.T) {
	for untapped, want := range map[int]int{5: 1, 2: 0} {
		v, moves := daredevilBoard(t, 6, untapped, dayOfJudgment())
		v.Battlefield.Cards = append(v.Battlefield.Cards, treasure(cardID(30), 0))
		if i, why := decideOn(t, castPickPolicy(true), v, moves...); i != want {
			t.Errorf("%d lands and a Treasure: chose %d (%s); want %d", untapped, i, why, want)
		}
	}
}
