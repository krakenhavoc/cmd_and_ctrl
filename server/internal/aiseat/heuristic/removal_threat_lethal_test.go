package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// removal_threat_lethal_test.go is Config.RemovalByThreat (#6719, #6660):
// a removal pick priced by the threat its controller poses to the bot.

func noRemovalThreat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.RemovalByThreat = false
	// #8923's OneDrawFromTrackLethal prices a commander one hit from
	// lethal commander damage on its own path: off too, so these tests
	// still pin RemovalByThreat.
	c.OneDrawFromTrackLethal = false
	// #10143's CrackBackRelief removes it for the lethal hit it stops:
	// off too.
	c.CrackBackRelief = false
	return heuristic.NewWithConfig(c)
}

// mySorceryRemoval is a Murder-like sorcery that declares it removes, so
// no hold rule (instants only) stands between it and the window.
func mySorceryRemoval(id string) protocol.CardView {
	c := spell(id, 0, "Murder", "{1}{B}{B}")
	c.TypeLine = "Sorcery"
	answers := []string{"remove"}
	c.Purpose = &protocol.PurposeView{Answers: &answers}
	return c
}

// #6660's shape: an opposing 5/5 commander has dealt the bot 19
// commander damage, so its next hit kills the bot (CR 903.10a, 704.6c).
// #2679's cap priced removing it at its tax and one turn of its body,
// below developing a 5/5; it is now the pick.
func TestRemovalGoesAtACommanderOneHitFromLethal(t *testing.T) {
	cmdr := creature(cardID(1), 1, "Aurelia", 5, 5, commander(), keywords("flying"))
	me := newSeat(0, withHand(mySorceryRemoval(cardID(20)), func() protocol.CardView {
		c := creature(cardID(21), 0, "Gearhulk", 5, 5)
		c.ManaCost = "{3}{G}{G}"
		return c
	}()))
	me.CommanderDamage = map[string]int{cmdr.InstanceID: 19}
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{cmdr}, manaLands(5, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder the commander", cardTarget(cmdr.InstanceID)),
		castMove(t, 0, cardID(21), "Cast Gearhulk"))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder the commander" {
		t.Errorf("the heuristic chose %q at 19 commander damage, want the commander removed", got)
	}
	if got := chose(t, in, decide(t, noRemovalThreat(), in)); got == "Murder the commander" {
		t.Errorf("with RemovalByThreat off the heuristic removed the commander too; the test no longer shows the difference")
	}

	// At 5 commander damage it is four hits away, past the clock
	// commander_clock.go prices (#6719): the cap stands.
	me.CommanderDamage = map[string]int{cmdr.InstanceID: 5}
	v.Seats[0] = me
	in = input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder the commander", cardTarget(cmdr.InstanceID)),
		castMove(t, 0, cardID(21), "Cast Gearhulk"))
	// Seat 1 runs away from seat 2 here, and GradeLeaderBoost (#7213)
	// weighs it above LeaderBoost: the cap is compared at the flat boost.
	flat := heuristic.DefaultConfig()
	flat.GradeLeaderBoost = false
	on := rankValue(t, heuristic.NewWithConfig(flat), in, "Murder the commander")
	off := rankValue(t, noRemovalThreat(), in, "Murder the commander")
	if on > off+1e-9 {
		t.Errorf("at 5 commander damage removing the commander priced %.3f, want no more than %.3f", on, off)
	}
}

// #6719's shape: the seat at 12 life with a ground body ranks first for
// damage (Weights.Threat counts the life it has lost), but the seat that
// wins is the one at 40 with the fliers. Removal goes at the winner's
// flier, not at the hurt seat's creature.
func TestRemovalGoesAtTheTableLeader(t *testing.T) {
	hurt := creature(cardID(1), 1, "Ogre", 4, 4)
	flier := creature(cardID(2), 2, "Serra Angel", 4, 4, keywords("flying"))
	flier2 := creature(cardID(3), 2, "Wind Drake", 2, 2, keywords("flying"))
	bf := []protocol.CardView{hurt, flier, flier2}
	bf = append(bf, manaLands(5, 0, 100)...)
	bf = append(bf, manaLands(9, 1, 200)...)
	bf = append(bf, manaLands(4, 2, 300)...)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(mySorceryRemoval(cardID(20)))), newSeat(1, withLife(12), withHandCount(2)), newSeat(2, withHandCount(2))},
		withBattlefield(bf...),
		withTurn(9, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder the Ogre", cardTarget(hurt.InstanceID)),
		castMove(t, 0, cardID(20), "Murder the Angel", cardTarget(flier.InstanceID)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder the Angel" {
		t.Errorf("the heuristic chose %q, want the table leader's Angel", got)
	}
	if got := chose(t, in, decide(t, noRemovalThreat(), in)); got != "Murder the Ogre" {
		t.Errorf("with RemovalByThreat off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// #6660's Adeline shape (Config.CommanderSwingLethal): an opposing 8/4
// commander beside six 2/2s, the bot on 12 with one 3/3 blocker. Her
// seat's swing puts 12 through with her (the 3/3 blocks her) and 10
// without (it blocks a 2/2), so removing her is not capped at her tax.
// With the bot on 20 neither swing kills, and the cap stands.
func TestRemovalGoesAtTheCommanderThatMakesTheSwingLethal(t *testing.T) {
	cmdr := creature(cardID(1), 1, "Adeline", 8, 4, commander())
	bf := []protocol.CardView{cmdr, creature(cardID(2), 0, "Bear", 3, 3)}
	for i := range 6 {
		bf = append(bf, creature(cardID(30+i), 1, "Human", 2, 2))
	}
	bf = append(bf, manaLands(5, 0, 100)...)
	build := func(life int) aiseat.Input {
		me := newSeat(0, withHand(mySorceryRemoval(cardID(20)), func() protocol.CardView {
			c := creature(cardID(21), 0, "Gearhulk", 5, 5)
			c.ManaCost = "{3}{G}{G}"
			return c
		}()))
		me.Life = life
		v := newView(
			[]protocol.PlayerView{me, newSeat(1, withHandCount(3))},
			withBattlefield(bf...),
			withTurn(9, 0, "precombat_main"),
		)
		return input(0, v, passMove(0),
			castMove(t, 0, cardID(20), "Murder the commander", cardTarget(cmdr.InstanceID)),
			castMove(t, 0, cardID(21), "Cast Gearhulk"))
	}
	noSwing := func() *heuristic.Policy {
		c := heuristic.DefaultConfig()
		c.CommanderSwingLethal = false
		return heuristic.NewWithConfig(c)
	}
	in := build(12)
	on := rankValue(t, heuristic.New(), in, "Murder the commander")
	off := rankValue(t, noSwing(), in, "Murder the commander")
	if on <= off+1e-9 {
		t.Errorf("at 12 life removing the commander that makes the swing lethal priced %.3f, want above %.3f", on, off)
	}
	in = build(20)
	on = rankValue(t, heuristic.New(), in, "Murder the commander")
	off = rankValue(t, noSwing(), in, "Murder the commander")
	if on > off+1e-9 {
		t.Errorf("at 20 life (no lethal swing) removing the commander priced %.3f, want no more than %.3f", on, off)
	}
}
