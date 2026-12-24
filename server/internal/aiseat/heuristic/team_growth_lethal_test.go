package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_growth_lethal_test.go is Config.CommanderReadsTeamGrowth (#7546):
// an opposing commander's next hit counts the team counters its
// seat's own activated rows pay for on that seat's next turn.

const oliviaLabel = "{3}, Sacrifice two Treasures: Put two +1/+1 counters on each creature you control. Activate only as a sorcery."

// growthOlivia is Olivia, Opulent Outlaw as 7605006 had her: a 7/7 flying
// commander whose row puts two +1/+1 counters on each creature her seat
// controls for {3} (and two Treasures, which the wire does not carry).
func growthOlivia(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Olivia, Opulent Outlaw", 7, 7, commander(), keywords("flying", "lifelink"))
	c.TypeLine = "Legendary Creature — Vampire Assassin"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: oliviaLabel, ManaCost: "{3}", SorcerySpeed: true,
		Purpose: &protocol.PurposeView{TeamCounters: 2},
	}}
	return c
}

// growthBoard is 7605006's turn-10 shape: Olivia has dealt the bot `dealt`
// commander damage and her seat holds `treasures` Treasures beside six
// lands, and the bot on 22 holds a Murder. Her seat's other creature is a
// 12/12 trampling Hydra token, big enough that it outprices Olivia under
// the commander clock (commander_clock.go) when her growth is not read.
func growthBoard(t *testing.T, dealt, treasures int) aiseat.Input {
	cmdr := growthOlivia(cardID(1), 1)
	shifter := creature(cardID(2), 1, "Hydra", 12, 12, keywords("trample"))
	shifter.IsToken = true
	bf := []protocol.CardView{cmdr, shifter, creature(cardID(3), 0, "Beast Whisperer", 2, 3)}
	for i := range treasures {
		bf = append(bf, treasure(cardID(40+i), 1))
	}
	bf = append(bf, manaLands(6, 1, 200)...)
	bf = append(bf, manaLands(6, 0, 100)...)
	me := newSeat(0, withHand(mySorceryRemoval(cardID(20))))
	me.Life = 22
	me.CommanderDamage = map[string]int{cmdr.InstanceID: dealt}
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withLife(32), withHandCount(2)), newSeat(2, withLife(28), withHandCount(4))},
		withBattlefield(bf...),
		withTurn(10, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder Olivia", cardTarget(cmdr.InstanceID)),
		castMove(t, 0, cardID(20), "Murder the Hydra", cardTarget(shifter.InstanceID)))
}

// noTeamGrowth reads no team growth, and commanderGrowthOnly only a
// commander's: both leave out the crack-back's read of it
// (CrackBackTeamGrowth, crack_back_growth.go), which moves the same prices.
func noTeamGrowth() *heuristic.Policy { return teamGrowth(false) }

func commanderGrowthOnly() *heuristic.Policy { return teamGrowth(true) }

func teamGrowth(commander bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CommanderReadsTeamGrowth, c.CrackBackTeamGrowth = commander, false
	return heuristic.NewWithConfig(c)
}

// At 10 commander damage a 7/7 is two hits from 21, so the commander
// clock prices removing her (14.0) below the Hydra (15.3), and the Hydra
// goes. Her seat's eleven
// mana sources pay her {3} row three times: +6 makes her next hit 23, and
// she is the pick, priced at least LethalClockFloor.
func TestRemovalGoesAtACommanderHerTreasuresMakeLethal(t *testing.T) {
	in := growthBoard(t, 10, 5)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Murder Olivia" {
		t.Errorf("the heuristic chose %q with Olivia's Treasure counters one hit from lethal, want Olivia", got)
	}
	if got := chose(t, in, decide(t, noTeamGrowth(), in)); got != "Murder the Hydra" {
		t.Errorf("with CommanderReadsTeamGrowth off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// With no growth that reaches 21 the read is unchanged: at 4 commander
// damage, 7 + 6 falls short, and the switch prices her as before.
func TestTeamGrowthShortOfLethalChangesNothing(t *testing.T) {
	in := growthBoard(t, 4, 5)
	on := rankValue(t, commanderGrowthOnly(), in, "Murder Olivia")
	off := rankValue(t, noTeamGrowth(), in, "Murder Olivia")
	if on != off {
		t.Errorf("at 4 commander damage removing Olivia priced %.3f with the switch, %.3f without; want the same", on, off)
	}
}

// A seat with no mana sources pays for no activation.
func TestTeamGrowthNeedsTheManaToPay(t *testing.T) {
	cmdr := growthOlivia(cardID(1), 1)
	shifter := creature(cardID(2), 1, "Hydra", 12, 12, keywords("trample"))
	me := newSeat(0, withHand(mySorceryRemoval(cardID(20))))
	me.Life = 22
	me.CommanderDamage = map[string]int{cmdr.InstanceID: 10}
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withHandCount(2))},
		withBattlefield(append([]protocol.CardView{cmdr, shifter}, manaLands(6, 0, 100)...)...),
		withTurn(10, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder Olivia", cardTarget(cmdr.InstanceID)),
		castMove(t, 0, cardID(20), "Murder the Hydra", cardTarget(shifter.InstanceID)))
	on := rankValue(t, commanderGrowthOnly(), in, "Murder Olivia")
	off := rankValue(t, noTeamGrowth(), in, "Murder Olivia")
	if on != off {
		t.Errorf("with no mana sources removing Olivia priced %.3f with the switch, %.3f without; want the same", on, off)
	}
}
