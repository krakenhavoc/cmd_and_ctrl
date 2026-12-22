package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_worth_test.go pins #7140's three prices: Config.BlockPricesDeathTokens,
// Config.BlockReadsClampDeaths and Config.BlockBeforeOwnSweep.

// judged-94c1385b-2824-s1 cut down: a 4/4 token already blocks Wurmcoil
// Engine, and the 2/8 commander could finish the kill, dying to
// deathtouch for two 3/3 Wurms.
func TestNoSecondBlockerToTurnWurmcoilIntoWurms(t *testing.T) {
	wurm := creature(cardID(900), 1, "Wurmcoil Engine", 6, 6, keywords("deathtouch", "lifelink"), tapped(), attacking(0))
	wurm.ManaCost = "{6}"
	wurm.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Create two 3/3 Wurms", Dies: true,
		Purpose: &protocol.PurposeView{Fires: "self_dies", Tokens: 2, CreatureTokens: 2, CreatureTokenPower: 3, CreatureTokenToughness: 3}}}
	ele := creature(cardID(1), 0, "Elemental", 4, 4)
	ele.IsToken = true
	ele.BlockingTarget = wurm.InstanceID
	kynaios := creature(cardID(2), 0, "Kynaios and Tiro of Meletis", 2, 8, commander())
	kynaios.ManaCost = "{R}{G}{W}{U}"
	v := newView([]protocol.PlayerView{newSeat(0, withLife(10)), newSeat(1), newSeat(2)},
		withBattlefield(wurm, ele, kynaios), withTurn(46, 1, "declare_blockers"))
	in := input(0, v, blockMove(t, 0, kynaios.InstanceID, wurm.InstanceID), finishBlocksMove(0))
	if d := decideWith(t, in, nil); d.Index != 1 {
		t.Fatalf("chose %q (%s); want Kynaios kept home", chose(t, in, d), d.Reason)
	}
	if off := decideWith(t, in, func(c *heuristic.Config) { c.BlockPricesDeathTokens = false }); off.Index != 0 {
		t.Fatalf("knob off: chose %q (%s); want the old gang kill", chose(t, in, off), off.Reason)
	}
}

func skullclampOn(id string) protocol.CardView {
	c := equipment(cardID(50), 0, "Skullclamp", attachedToCard(id))
	c.ManaCost = "{1}"
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw two cards"}, {Kind: "static", Label: "Attached creature gets +1/-1."}}
	return c
}

// A clamped token chumps where a bare one stays home: its death draws
// two. Under an opponent's Fate Unraveler each draw costs a life: at 6,
// three of them make the chump's own draws lethal, and the 4 damage is not.
func TestAClampedChumpDrawsItsCards(t *testing.T) {
	board := func(clamped bool, unravelers int, life int) aiseat.Input {
		ogre := creature(cardID(900), 1, "Ogre", 4, 4, tapped(), attacking(0))
		elf := creature(cardID(1), 0, "Elf Warrior", 2, 1)
		elf.IsToken = true
		cards := []protocol.CardView{ogre, elf}
		if clamped {
			cards = append(cards, skullclampOn(elf.InstanceID))
		}
		for i := 0; i < unravelers; i++ {
			u := creature(cardID(910+i), 1, "Fate Unraveler", 3, 4, tapped())
			u.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to the player who drew",
				Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1}}}
			cards = append(cards, u)
		}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2)},
			withBattlefield(cards...), withTurn(20, 1, "declare_blockers"))
		return input(0, v, blockMove(t, 0, elf.InstanceID, ogre.InstanceID), finishBlocksMove(0))
	}
	off := func(c *heuristic.Config) { c.BlockReadsClampDeaths = false }
	for _, tc := range []struct {
		name       string
		in         aiseat.Input
		want, wOff int
	}{
		{"clamped", board(true, 0, 30), 0, 1},
		{"bare", board(false, 0, 30), 1, 1},
		{"the draws would kill", board(true, 3, 6), 1, 0},
	} {
		if d := decideWith(t, tc.in, nil); d.Index != tc.want {
			t.Errorf("%s: chose %q (%s); want move %d", tc.name, chose(t, tc.in, d), d.Reason, tc.want)
		}
		if d := decideWith(t, tc.in, off); d.Index != tc.wOff {
			t.Errorf("%s, knob off: chose %q (%s); want move %d", tc.name, chose(t, tc.in, d), d.Reason, tc.wOff)
		}
	}
}

// judged-42ac4ba2-2171-s3 cut down: the bot's turn is next and Supreme
// Verdict takes the board, so its Rabbit stops a 4/4 and not a 1/1.
func TestABlockBeforeMyWrathStopsTheMostDamage(t *testing.T) {
	board := func(active int, lands int) aiseat.Input {
		ele := creature(cardID(900), active, "Elemental", 4, 4, tapped(), attacking(0))
		rab := creature(cardID(901), active, "Rabbit", 1, 1, tapped(), attacking(0))
		ele.IsToken, rab.IsToken = true, true
		mine := creature(cardID(1), 0, "Rabbit", 1, 1)
		mine.IsToken = true
		cards := []protocol.CardView{ele, rab, mine}
		for i := 0; i < 4; i++ {
			cards = append(cards, creature(cardID(910+i), active, "Bear", 4, 4, tapped()))
		}
		for i := 0; i < lands; i++ {
			l := land(cardID(20+i), 0)
			l.ManaAbilities = []protocol.ManaAbilityView{{Label: "Add {W}", TapCost: true, Produced: "{W}"}}
			cards = append(cards, l)
		}
		v := newView([]protocol.PlayerView{newSeat(0, withLife(27), withHand(wrathOfGod(cardID(40), 0))), newSeat(1), newSeat(2)},
			withBattlefield(cards...), withTurn(39, active, "declare_blockers"))
		return input(0, v,
			blockMove(t, 0, mine.InstanceID, ele.InstanceID),
			blockMove(t, 0, mine.InstanceID, rab.InstanceID),
			finishBlocksMove(0))
	}
	off := func(c *heuristic.Config) { c.BlockBeforeOwnSweep = false }
	// Seat 2 is active, so the bot (seat 0) is next.
	if d := decideWith(t, board(2, 5), nil); d.Index != 0 {
		t.Fatalf("chose move %d (%s); want the Rabbit in front of the Elemental", d.Index, d.Reason)
	}
	if d := decideWith(t, board(2, 5), off); d.Index != 1 {
		t.Fatalf("knob off: chose move %d (%s); want the old Rabbit trade", d.Index, d.Reason)
	}
	// Seat 1 acts before the bot, or the Wrath is not payable: no discount.
	for name, in := range map[string]aiseat.Input{"another turn first": board(1, 5), "two lands": board(2, 2)} {
		if d := decideWith(t, in, nil); d.Index != 1 {
			t.Errorf("%s: chose move %d (%s); want the Rabbit trade", name, d.Index, d.Reason)
		}
	}
}
