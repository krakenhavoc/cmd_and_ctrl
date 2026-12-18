package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// damage_bonus_test.go — #6638: a damage amplifier (Torbran, Thane of
// Red Fell) declares what it adds, and the bot counts it in the swing,
// the kill search and the cast price.

func torbran(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Torbran, Thane of Red Fell", 2, 4)
	c.ManaCost = "{1}{R}{R}{R}"
	c.Colors = []string{"R"}
	c.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "R"}}
	return c
}

func redGoblin(id string, controller int, opts ...cardOpt) protocol.CardView {
	c := creature(id, controller, "Goblin", 1, 1, opts...)
	c.Colors = []string{"R"}
	return c
}

func noAmplifiers() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.DamageAmplifiers = false
	return heuristic.NewWithConfig(cfg)
}

// Three red Goblins into an empty board at 9: 3 damage alone, 9 with
// Torbran cast first. The line is Torbran, then the swing.
func TestTorbranBeforeTheSwingIsTheKill(t *testing.T) {
	tor := torbran(cardID(1), 0)
	bear := creature(cardID(2), 0, "Grizzly Bears", 2, 2)
	board := append(mountains(5, 40), redGoblin(cardID(20), 0), redGoblin(cardID(21), 0), redGoblin(cardID(22), 0))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(tor, bear)), newSeat(1, withLife(9)), newSeat(2, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Grizzly Bears"),
		castMove(t, 0, cardID(1), "Cast Torbran, Thane of Red Fell"),
	}
	i, why := decideOn(t, heuristic.New(), v, moves...)
	if i != 2 || !strings.Contains(why, "lethal line") {
		t.Fatalf("cast %q (%s), want Torbran for the kill", moves[i].Label, why)
	}
	if _, why := decideOn(t, noAmplifiers(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("DamageAmplifiers off still saw the kill: %s", why)
	}

	// Colourless attackers get nothing from Torbran: 3 into 9.
	for i := range v.Battlefield.Cards {
		v.Battlefield.Cards[i].Colors = nil
	}
	if _, why := decideOn(t, heuristic.New(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("Torbran adds nothing to colourless Goblins: %s", why)
	}
}

// Purphoros's enter trigger is red damage: with Torbran on the
// battlefield each creature cast deals 4 to each opponent, so two cheap
// creatures kill a seat at 8 (2 + 2 without him).
func TestTorbranOnBoardAmplifiesEnterDamage(t *testing.T) {
	purph := creature(cardID(30), 0, "Purphoros, God of the Forge", 6, 5)
	purph.TypeLine = "Legendary Enchantment Creature — God"
	purph.Colors = []string{"R"}
	purph.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}}}
	purph.Restrictions = []string{"cant_attack"}
	tor := torbran(cardID(31), 0)
	tor.SummoningSick = true
	a := creature(cardID(1), 0, "Raging Goblin", 1, 1)
	a.ManaCost = "{R}"
	b := creature(cardID(2), 0, "Goblin Piker", 2, 1)
	b.ManaCost = "{1}{R}"
	board := append(mountains(3, 40), purph, tor)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(a, b)), newSeat(1, withLife(8)),
		newSeat(2, withLife(40))},
		withBattlefield(board...), withTurn(9, 0, "postcombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(1), "Cast Raging Goblin"),
		castMove(t, 0, cardID(2), "Cast Goblin Piker"),
	}
	if _, why := decideOn(t, heuristic.New(), v, moves...); !strings.Contains(why, "lethal line") {
		t.Fatalf("two Purphoros triggers of 4 into a seat at 8 is a kill: %s", why)
	}
	if _, why := decideOn(t, noAmplifiers(), v, moves...); strings.Contains(why, "lethal line") {
		t.Errorf("DamageAmplifiers off: 2 + 2 into 8 is no kill: %s", why)
	}
}

// The judged window (judged-57d52b68-1157-s2) in small: Purphoros, two
// red Goblins and a red pinger on the battlefield, Torbran beside a
// bigger body in hand. Torbran's price counts what he adds to them, and
// is cast first; off, he is a 2/4 and loses to the bigger body.
func TestTorbranPricedByTheSourcesHeAddsTo(t *testing.T) {
	purph := creature(cardID(30), 0, "Purphoros, God of the Forge", 6, 5)
	purph.TypeLine = "Legendary Enchantment Creature — God"
	purph.Colors = []string{"R"}
	purph.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "2 damage to each opponent",
		Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}}}
	purph.Restrictions = []string{"cant_attack"}
	tor := torbran(cardID(1), 0)
	big := creature(cardID(2), 0, "Hill Giant", 4, 4)
	big.ManaCost = "{2}{R}{R}"
	elf := creature(cardID(3), 0, "Goblin Piker", 2, 1)
	board := append(mountains(4, 40), purph, redGoblin(cardID(20), 0), redGoblin(cardID(21), 0))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(tor, big, elf)), newSeat(1, withLife(30)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"))
	moves := []legal.Move{passMove(0),
		castMove(t, 0, cardID(2), "Cast Hill Giant"),
		castMove(t, 0, cardID(1), "Cast Torbran, Thane of Red Fell"),
	}
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 2 {
		t.Errorf("cast %q (%s), want Torbran first", moves[i].Label, why)
	}
	if i, why := decideOn(t, noAmplifiers(), v, moves...); i == 2 {
		t.Errorf("DamageAmplifiers off: cast Torbran (%s), want the window as logged", why)
	}
	// With nothing red to add to, he is a 2/4 for four.
	v.Battlefield.Cards = mountains(4, 40)
	v.Battlefield.Count = len(v.Battlefield.Cards)
	v.Seats[0].Hand.Cards = []protocol.CardView{tor, big}
	v.Seats[0].Hand.Count = 2
	if i, why := decideOn(t, heuristic.New(), v, moves...); i == 2 {
		t.Errorf("Torbran with nothing to amplify beat a 4/4 (%s)", why)
	}
}
