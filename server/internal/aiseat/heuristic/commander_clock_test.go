package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_clock_test.go is #6719's Config.PriceCommanderClock and
// Config.PriceLethalTokenEngine.

func clockFlat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceCommanderClock = false
	return heuristic.NewWithConfig(c)
}

// clockTable is a 5/5 flying commander that has dealt the bot `dealt`.
func clockTable(t *testing.T, dealt int) aiseat.Input {
	cmdr := creature(cardID(1), 1, "Aurelia", 5, 5, commander(), keywords("flying"))
	me := newSeat(0, withHand(mySorceryRemoval(cardID(20))))
	if dealt > 0 {
		me.CommanderDamage = map[string]int{cmdr.InstanceID: dealt}
	}
	v := newView(
		[]protocol.PlayerView{me, newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{cmdr}, manaLands(3, 0, 100)...)...),
		withTurn(9, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, cardID(20), "Murder the commander", cardTarget(cmdr.InstanceID)))
}

// Two hits from 21 is worth more than three, three more than four, and
// four or an unstarted clock is #2679's cap (CR 903.10a).
func TestRemovalCountsACommandersClock(t *testing.T) {
	price := func(p *heuristic.Policy, dealt int) float64 {
		return rankValue(t, p, clockTable(t, dealt), "Murder the commander")
	}
	capped := price(clockFlat(), 11)
	two, three := price(heuristic.New(), 11), price(heuristic.New(), 6)
	if !(two > three && three > capped) {
		t.Errorf("priced %.3f two hits out and %.3f three, want them falling to the cap %.3f", two, three, capped)
	}
	for _, dealt := range []int{0, 5} {
		if on, off := price(heuristic.New(), dealt), price(clockFlat(), dealt); on != off {
			t.Errorf("at %d dealt the commander priced %.3f, want the cap %.3f", dealt, on, off)
		}
	}
}

// Krenko's shape: three Goblins and 2 damage for each creature that enters.
func TestRemovalTakesALethalTokenEngine(t *testing.T) {
	flat := heuristic.DefaultConfig()
	flat.PriceLethalTokenEngine = false
	table := func(life int, mana string) aiseat.Input {
		maker := creature(cardID(1), 1, "Krenko", 3, 3)
		maker.TypeLine = "Legendary Creature — Goblin Warrior"
		maker.ActivatedAbilities = []protocol.ActivatedAbilityView{{
			TapCost: true, ManaCost: mana, Purpose: &protocol.PurposeView{TokensPerControlled: "goblin"},
		}}
		g1, g2 := creature(cardID(2), 1, "Goblin", 1, 1), creature(cardID(3), 1, "Goblin", 1, 1)
		g1.TypeLine, g2.TypeLine = "Creature — Goblin", "Creature — Goblin"
		wurm := creature(cardID(4), 1, "Wurm", 6, 6, keywords("trample"))
		god := creature(cardID(5), 1, "Forge God", 2, 2)
		god.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2},
		}}}
		me := newSeat(0, withHand(mySorceryRemoval(cardID(20))))
		me.Life = life
		v := newView(
			[]protocol.PlayerView{me, newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
			withBattlefield(append([]protocol.CardView{maker, g1, g2, wurm, god}, manaLands(3, 0, 100)...)...),
			withTurn(9, 0, "precombat_main"),
		)
		return input(0, v, passMove(0),
			castMove(t, 0, cardID(20), "Murder the maker", cardTarget(maker.InstanceID)),
			castMove(t, 0, cardID(20), "Murder the Wurm", cardTarget(wurm.InstanceID)))
	}
	pick := func(p *heuristic.Policy, in aiseat.Input) string { return chose(t, in, decide(t, p, in)) }
	if got := pick(heuristic.New(), table(6, "")); got != "Murder the maker" {
		t.Errorf("at 6 life the heuristic chose %q, want the maker", got)
	}
	if got := pick(heuristic.NewWithConfig(flat), table(6, "")); got != "Murder the Wurm" {
		t.Errorf("with the switch off the heuristic chose %q, want the Wurm: the test shows nothing", got)
	}
	// Not lethal, or not free: the Wurm.
	for _, in := range []aiseat.Input{table(20, ""), table(6, "{3}")} {
		if got := pick(heuristic.New(), in); got != "Murder the Wurm" {
			t.Errorf("chose %q with no lethal activation, want the Wurm", got)
		}
	}
}
