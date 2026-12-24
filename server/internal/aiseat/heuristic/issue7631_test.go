package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7631_test.go is #7631's three switches: KillKeepsSpareInstants
// (lethal_spare.go), OwnRemovalKeepsNoProxy (own_removal.go) and
// OpensAttackBarExact (hold_removal.go).

// spareKillTable is the bot's untapped 8/7 flier into a seat at life, with
// a double-strike team pump and a 5-damage spell of the given type in hand
// and mana for both.
func spareKillTable(t *testing.T, life int, burnType string) (protocol.GameView, []legal.Move) {
	t.Helper()
	will := akromasWill(cardID(1))
	strike := lightningStrike(cardID(3))
	strike.TypeLine = burnType
	strike.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Damage: 5}}}
	board := mountains(3, 40)
	for i := 0; i < 5; i++ {
		board = append(board, manaLand(cardID(50+i), 0, "Plains", "Basic Land — Plains", "{W}"))
	}
	board = append(board, creature(cardID(20), 0, "Aurelia, the Law Above", 8, 7, keywords("flying")))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(will, strike)), newSeat(1, withLife(life)), newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	return v, []legal.Move{passMove(0),
		castMove(t, 0, cardID(3), "Cast Lightning Strike targeting Seat1", playerTarget(1)),
		willCast(t, cardID(1), "Cast Akroma's Will (double strike)", 0),
	}
}

// judged-e96a7ee1-1370-s0: double strike alone is 16 into a seat at 14, so
// the burn stays in hand.
func TestAKillLineKeepsTheInstantItDoesNotNeed(t *testing.T) {
	v, moves := spareKillTable(t, 14, "Instant")
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "lethal line") || strings.Contains(why, "Lightning Strike") {
		t.Errorf("chose %q (%s), want Akroma's Will alone for the kill", moves[i].Label, why)
	}
	off := withConfig(func(c *heuristic.Config) { c.KillKeepsSpareInstants = false })
	if i, why := decideOn(t, off, v, moves...); i != 1 {
		t.Errorf("with KillKeepsSpareInstants off it chose %q (%s); the test no longer shows the difference", moves[i].Label, why)
	}
}

// A sorcery has no later window in combat, so a kill line keeps it as before.
func TestAKillLineKeepsASorceryPastTheKill(t *testing.T) {
	v, moves := spareKillTable(t, 14, "Sorcery")
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 1 || !strings.Contains(why, "Akroma's Will") {
		t.Errorf("chose %q (%s), want the burn then Akroma's Will", moves[i].Label, why)
	}
}

// Two instants a seat at 6 needs both of are both cast.
func TestAKillLineKeepsTheInstantsItNeeds(t *testing.T) {
	v := newView([]protocol.PlayerView{newSeat(0, withHand(lightningStrike(cardID(1)), lightningStrike(cardID(2)))), newSeat(1, withLife(6)), newSeat(2)},
		withBattlefield(mountains(4, 40)...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast the first Strike", playerTarget(1)),
		castMove(t, 0, cardID(2), "Cast the second Strike", playerTarget(1)),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 0 || !strings.Contains(why, "Lightning Strike, then Lightning Strike") {
		t.Errorf("chose %q (%s), want both Strikes for the kill", moves[i].Label, why)
	}
}

// ownRemovalTable has the bot holding a seven-mana removal instant, its own
// mana rock and an opposing Ogre on the table.
func ownRemovalTable(t *testing.T, answers ...string) aiseat.Input {
	t.Helper()
	rock := manaLand(cardID(5), 0, "Arcane Signet", "Artifact", "{U}")
	ogre := creature(cardID(2), 1, "Ogre", 3, 3)
	mine := cardID(20)
	commit := spell(mine, 0, "Commit", "{6}{U}")
	commit.Purpose = &protocol.PurposeView{Answers: &answers}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(commit)), newSeat(1), newSeat(2)},
		withBattlefield(append([]protocol.CardView{rock, ogre}, manaLands(7, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, mine, "Commit the Signet", cardTarget(rock.InstanceID)),
		castMove(t, 0, mine, "Commit the Ogre", cardTarget(ogre.InstanceID)))
}

// judged-854d4654-624-s1: removal at the bot's own rock priced above
// passing, so the held card was cast after all, at its best pick.
func TestRemovalAtItsOwnRockDoesNotReleaseTheHold(t *testing.T) {
	in := ownRemovalTable(t, "remove")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want a pass that keeps the removal", got)
	}
	if v := rankValue(t, heuristic.New(), in, "Commit the Signet"); v >= 0 {
		t.Errorf("removal at its own Signet priced %+.2f, want below passing", v)
	}
	off := withConfig(func(c *heuristic.Config) { c.OwnRemovalKeepsNoProxy = false })
	if got := chose(t, in, decide(t, off, in)); got == "Pass priority" {
		t.Error("with OwnRemovalKeepsNoProxy off it passed; the test no longer shows the difference")
	}
}

// The opposing pick keeps its price, and so does a spell that may save the
// permanent it picks.
func TestOtherPicksKeepTheProxy(t *testing.T) {
	off := withConfig(func(c *heuristic.Config) { c.OwnRemovalKeepsNoProxy = false })
	for _, tc := range []struct {
		label   string
		answers []string
	}{
		{"Commit the Ogre", []string{"remove"}},
		{"Commit the Signet", []string{"protect", "remove"}},
	} {
		in := ownRemovalTable(t, tc.answers...)
		if on, was := rankValue(t, heuristic.New(), in, tc.label), rankValue(t, off, in, tc.label); on != was {
			t.Errorf("%s with answers %v priced %.3f, want %.3f as before", tc.label, tc.answers, on, was)
		}
	}
}

// barTable adds the bot's flier, which attacks either way, and a ground
// creature of the given power that only the Ogre holds back.
func barTable(t *testing.T, power int) (aiseat.Input, string) {
	t.Helper()
	return holdTable(t, 0, "precombat_main", func(v *protocol.GameView) {
		for i := range v.Battlefield.Cards {
			if v.Battlefield.Cards[i].Name == "Ogre" {
				v.Battlefield.Cards[i].Power, v.Battlefield.Cards[i].Toughness = 7, 7
			}
		}
		v.Battlefield.Cards = append(v.Battlefield.Cards,
			creature(cardID(5), 0, "Reveillark", 4, 3, keywords("flying")),
			creature(cardID(6), 0, "Jegantha", power, 5))
	})
}

// judged-94db6771-1170-s0: five damage is the bar, not past it, whatever
// the sums round to.
func TestAnAttackWorthExactlyTheBarKeepsTheRemoval(t *testing.T) {
	in, label := barTable(t, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("chose %q, want a pass that keeps the removal", got)
	}
	off := withConfig(func(c *heuristic.Config) { c.OpensAttackBarExact = false })
	if got := chose(t, in, decide(t, off, in)); got != label {
		t.Errorf("with OpensAttackBarExact off it chose %q; the test no longer shows the difference", got)
	}
	in, label = barTable(t, 6)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != label {
		t.Errorf("chose %q, want %q: six damage is past the bar", got, label)
	}
}

func TestIssue7631Switches(t *testing.T) {
	b, d := heuristic.BaselineConfig(), heuristic.DefaultConfig()
	if b.KillKeepsSpareInstants || b.OwnRemovalKeepsNoProxy || b.OpensAttackBarExact {
		t.Error("want #7631's switches off in BaselineConfig")
	}
	if !d.KillKeepsSpareInstants || !d.OwnRemovalKeepsNoProxy || !d.OpensAttackBarExact {
		t.Error("want #7631's switches on in DefaultConfig")
	}
}
