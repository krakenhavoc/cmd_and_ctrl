package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opponent_amps_test.go pins #7073's Config.PriceOpponentAmps: removal
// at an opponent's damage amplifier counts the damage it adds.

func noOpponentAmps() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceOpponentAmps = false
	return heuristic.NewWithConfig(c)
}

func red() cardOpt { return func(c *protocol.CardView) { c.Colors = []string{"R"} } }

// torbranTable is 56701 A round 8 in small: seat 1 has Torbran beside
// Purphoros (2 to each opponent as a creature enters) and three red
// attackers; seat 2 has a 4/4. The bot holds a sorcery that destroys a
// creature, at either.
func torbranTable(t *testing.T, purphoros bool) (aiseat.Input, string, string) {
	t.Helper()
	torbran := creature(cardID(1), 1, "Torbran, Thane of Red Fell", 2, 4, red())
	torbran.ManaCost = "{1}{R}{R}{R}"
	torbran.Purpose = &protocol.PurposeView{DamageBonus: &protocol.DamageBonusView{Plus: 2, Colors: "R"}}
	cards := []protocol.CardView{torbran,
		creature(cardID(2), 1, "Goblin", 1, 1, red()),
		creature(cardID(3), 1, "Goblin", 1, 1, red()),
		creature(cardID(4), 1, "Goblin", 1, 1, red()),
	}
	if purphoros {
		god := enchantment(cardID(5), 1, "Purphoros, God of the Forge", "{3}{R}", red())
		god.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever another creature you control enters, Purphoros deals 2 damage to each opponent.",
			Purpose: &protocol.PurposeView{CreatureEnterPayoff: &protocol.CreatureEnterPayoffView{DamageEachOpponent: 2}}}}
		cards = append(cards, god)
	}
	deekah := creature(cardID(6), 2, "Deekah, Fractal Theorist", 4, 4)
	deekah.ManaCost = "{4}{U}"
	cards = append(cards, deekah)
	murder := sorcery(cardID(20), 0, "Feed the Swarm", "{1}{B}", &protocol.PurposeView{Answers: &[]string{"remove"}})
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(murder)), newSeat(1), newSeat(2)},
		withBattlefield(append(cards, manaLands(2, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	atTorbran := "Cast Feed the Swarm targeting Torbran"
	atDeekah := "Cast Feed the Swarm targeting Deekah"
	return input(0, v, passMove(0),
		castMove(t, 0, murder.InstanceID, atTorbran, cardTarget(torbran.InstanceID)),
		castMove(t, 0, murder.InstanceID, atDeekah, cardTarget(deekah.InstanceID))), atTorbran, atDeekah
}

// Beside Purphoros and three red creatures, removal takes Torbran over a
// bigger body; with the switch off it took the body.
func TestRemovalTakesTorbranBesidePurphoros(t *testing.T) {
	in, atTorbran, atDeekah := torbranTable(t, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != atTorbran {
		t.Errorf("the heuristic chose %q, want %q", got, atTorbran)
	}
	if got := chose(t, in, decide(t, noOpponentAmps(), in)); got != atDeekah {
		t.Errorf("with PriceOpponentAmps off the heuristic chose %q; the test no longer shows the difference", got)
	}
	// Without Purphoros the bonus still adds to the attacks, but less.
	without, _, _ := torbranTable(t, false)
	with := rankValue(t, heuristic.New(), in, atTorbran) - rankValue(t, noOpponentAmps(), in, atTorbran)
	less := rankValue(t, heuristic.New(), without, atTorbran) - rankValue(t, noOpponentAmps(), without, atTorbran)
	if !(less > 0 && less < with) {
		t.Errorf("Torbran's added price %.3f without Purphoros, %.3f with; want above 0 and less", less, with)
	}
}
