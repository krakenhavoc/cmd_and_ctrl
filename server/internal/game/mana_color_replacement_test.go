package game

import (
	"testing"
)

// mana_color_replacement_test.go — S82 (#5458): False Dawn's replacement
// on every mana production by a spell or ability its player controls
// (CR 614.1a, CR 106.12b) and its spend grant (CR 609.4b).

// CR 106.12b / 614.1a: a production by a permanent I control becomes
// white, colourless stays; a permanent an opponent controls is untouched;
// the record survives a strict restore.
func TestCR6141aManaYouAddIsWhite(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := pushColouredCreature(g, me, "Elf", []string{"G"})
	theirs := pushColouredCreature(g, opp, "Elf", []string{"G"})
	g.WithWriteLock(func() {
		if !g.ManaYouAddIsColorThisTurnForEffect(mine, me.ID, "W", "False Dawn") {
			t.Fatal("no record")
		}
	})
	g = strictRestore(t, g)
	me, opp = g.Seats[0], g.Seats[1]
	var got, other []string
	g.WithWriteLock(func() {
		got = g.replaceProducedManaLocked(me.ID, mine, []string{"G", "R", "C"}, true)
		other = g.replaceProducedManaLocked(opp.ID, theirs, []string{"G"}, true)
	})
	if len(got) != 3 || got[0] != "W" || got[1] != "W" || got[2] != "C" {
		t.Fatalf("my production %v, want W W C", got)
	}
	if len(other) != 1 || other[0] != "G" {
		t.Fatalf("an opponent's production %v, want G", other)
	}
}

// CR 609.4b: the grant lets white stand for any colour, for its player
// only; it refuses a malformed record.
func TestCR6094bSpendWhiteAsAnyColorThisTurn(t *testing.T) {
	g := newActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		if g.SpendColorAsAnyColorThisTurnForEffect(me.ID, me.ID, "X", "bad") {
			t.Fatal("registered a grant of no colour")
		}
		if !g.SpendColorAsAnyColorThisTurnForEffect(me.ID, me.ID, "W", "False Dawn") {
			t.Fatal("no record")
		}
	})
	var mine, theirs spendGrant
	g.WithWriteLock(func() {
		mine = g.spendGrantLocked(me.ID, ManaSpendContext{})
		theirs = g.spendGrantLocked(opp.ID, ManaSpendContext{})
	})
	if len(mine.from) != 1 || mine.from[0].from != "W" || mine.from[0].to != "" || mine.any {
		t.Fatalf("my grant %+v, want white as any colour", mine)
	}
	if len(theirs.from) != 0 {
		t.Fatalf("an opponent got the grant: %+v", theirs)
	}
	if playerColorModProblem(Mod{Kind: ModSpendColorAsAnyColor, Colors: []string{"W"}}) == "" {
		t.Fatal("a grant with no player is accepted")
	}
}
