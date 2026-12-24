package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// clamp_hosts_test.go — #7146: which creature a clamp goes on, and what the
// one it kills costs.

// clampChoice is a window with one clamp move per creature named, in the
// order given.
func clampChoice(t *testing.T, step string, hand []protocol.CardView, hosts ...protocol.CardView) aiseat.Input {
	t.Helper()
	cards := append([]protocol.CardView{skullclamp(cardID(50), 0), land(cardID(60), 0), land(cardID(61), 0)}, hosts...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withBattlefield(cards...))
	v.Turn.Step = step
	in := input(0, v, passMove(0))
	for _, h := range hosts {
		in.Moves = append(in.Moves, clampMove(t, cardID(50), h.InstanceID, h.Name))
	}
	return in
}

func wantClamp(t *testing.T, in aiseat.Input, off func(*heuristic.Config), on, without string) {
	t.Helper()
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != on {
		t.Errorf("the bot chose %q, want %q", got, on)
	}
	if got := chose(t, in, decide(t, withConfig(off), in)); got != without {
		t.Errorf("with the switch off the bot chose %q, want %q", got, without)
	}
}

func hostsOff(c *heuristic.Config)     { c.PriceClampHosts = false }
func bodyOff(c *heuristic.Config)      { c.ClampBodyBySize = false }
func returningOff(c *heuristic.Config) { c.ClampReturningHost = false }

func clampOn(name string) string { return clampEquip + " targeting " + name }

// judged-7a8f723e-1465-s2: the attacker, not the sick commander.
func TestClampGoesOnTheCreatureThatAttacks(t *testing.T) {
	in := clampChoice(t, "precombat_main", nil,
		creature(cardID(1), 0, "Gonti", 5, 5, commander(), sick()),
		creature(cardID(2), 0, "Oni", 4, 3))
	wantClamp(t, in, hostsOff, clampOn("Oni"), clampOn("Gonti"))
}

// judged-387f4bf0-1478-s3: both can attack, but the clamp only makes the
// commander easier to kill, and the 2/2 draws two when it dies.
func TestClampGoesOnTheCreatureLikelyToDie(t *testing.T) {
	in := clampChoice(t, "postcombat_main", nil,
		creature(cardID(1), 0, "Satya", 3, 5, commander()),
		creature(cardID(2), 0, "Sram", 2, 2))
	wantClamp(t, in, hostsOff, clampOn("Sram"), clampOn("Satya"))
}

// judged-bebcd802-2528-s2: a sick commander alone gains nothing.
func TestClampWaitsForASickCommander(t *testing.T) {
	in := clampChoice(t, "precombat_main", nil, creature(cardID(1), 0, "Aminatou", 2, 4, commander(), sick()))
	wantClamp(t, in, hostsOff, passMove(0).Label, clampOn("Aminatou"))
}

// judged-ac3bec77-613-s1: a kill that draws now beats a big body, at a
// price between the activation price and the flat equip's.
func TestClampKillsTheTokenBeforeTheBigBody(t *testing.T) {
	token := creature(cardID(2), 0, "Human", 1, 1, withAbilities("trample"))
	token.IsToken = true
	in := clampChoice(t, "precombat_main", nil, creature(cardID(1), 0, "Trostani", 2, 5), token)
	wantClamp(t, in, hostsOff, clampOn("Human"), clampOn("Trostani"))
}

// judged-7b5279b7-1257-s0: Cloud of Faeries' second mana bought a trigger
// that is spent, so after combat its body goes for two cards.
func TestClampChargesABodyByItsSize(t *testing.T) {
	cloud := creature(cardID(1), 0, "Cloud", 1, 1, withCost("{1}{U}"), withAbilities("flying"), tapped())
	cloud.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Untap up to two lands"}}
	in := clampChoice(t, "postcombat_main", nil, cloud)
	wantClamp(t, in, bodyOff, clampOn("Cloud"), passMove(0).Label)

	// Three power is three mana's worth: an Ogre is not thrown away.
	in = clampChoice(t, "postcombat_main", nil, creature(cardID(1), 0, "Ogre", 3, 1, withCost("{2}{R}"), withAbilities("flying")))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("the bot chose %q for a 3/1 flier", got)
	}
}

// judged-507a68ad-927-s2: Bloodghast comes back with the next land, so it
// is clamped while the hand holds one, and only then.
func TestClampTakesACreatureTheNextLandReturns(t *testing.T) {
	ghast := creature(cardID(1), 0, "Bloodghast", 2, 1, withCost("{B}{B}"), sick())
	ghast.AbilityRows = []protocol.AbilityRowView{
		{Kind: "triggered", Label: "Return it from your graveyard to the battlefield", Purpose: &protocol.PurposeView{ReturnsSource: "battlefield"}},
		{Kind: "static", Label: "Can't block."},
		{Kind: "static", Label: "Gives haste while your life total is high enough."},
	}
	in := clampChoice(t, "precombat_main", []protocol.CardView{land(cardID(70), 0)}, ghast)
	wantClamp(t, in, returningOff, clampOn("Bloodghast"), passMove(0).Label)

	in = clampChoice(t, "precombat_main", nil, ghast)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("with no land in hand the bot chose %q", got)
	}
	ghast.AbilityRows[0].Purpose = nil
	in = clampChoice(t, "precombat_main", []protocol.CardView{land(cardID(70), 0)}, ghast)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("with nothing declared the bot chose %q", got)
	}
}
