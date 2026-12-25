package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_defender_damage_test.go pins #8234's
// Config.SelfAttackDefenderDamage (attack_defender_damage.go): Generous
// Plunderer's attack trigger deals the defending player one for each
// artifact it controls, and the kill checks count it.

func defenderDamagePolicy(on bool) *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.SelfAttackDefenderDamage = on
	return heuristic.NewWithConfig(cfg)
}

func withTypeLine(line string) cardOpt { return func(c *protocol.CardView) { c.TypeLine = line } }

// plunderer is Generous Plunderer as the catalog declares its attack
// trigger.
func plunderer(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Generous Plunderer", 2, 2, keywords("menace"), withTypeLine("Creature — Human Rogue"))
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Damage to defending player equal to their artifacts",
		Purpose: &protocol.PurposeView{Fires: "self_attacks", DamageDefenderPerType: "artifact"}}}
	return c
}

// plundererTable is audit bot123's seed 12300605, round 8: nine Goblins
// and Purphoros already attack seat 1, on 7, whose blockers are
// Dragonlord Dromoka (5/7, flying, lifelink) and The Ur-Dragon (10/10).
// Goblin Rabblemaster and Generous Plunderer are still at home. Seat 1
// controls `artifacts` Treasures.
func plundererTable(t *testing.T, artifacts int) aiseat.Input {
	cards := []protocol.CardView{
		creature(cardID(10), 0, "Goblin Rabblemaster", 2, 2, withTypeLine("Creature — Goblin Warrior")),
		plunderer(cardID(11), 0),
		creature(cardID(12), 0, "Purphoros, God of the Forge", 6, 5, keywords("indestructible"), attacking(1), tapped()),
		creature(cardID(30), 1, "Dragonlord Dromoka", 5, 7, keywords("flying", "lifelink")),
		creature(cardID(31), 1, "The Ur-Dragon", 10, 10, keywords("flying"), sick()),
	}
	for i := 13; i < 22; i++ {
		cards = append(cards, creature(cardID(i), 0, "Goblin", 1, 1, withTypeLine("Token Creature — Goblin"), attacking(1), tapped()))
	}
	for i := range artifacts {
		cards = append(cards, protocol.CardView{InstanceID: cardID(40 + i), Name: "Treasure", TypeLine: "Token Artifact — Treasure",
			Owner: seatID(1).String(), Controller: seatID(1).String(), Tapped: true})
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(37)), newSeat(1, withLife(7)), newSeat(2, withLife(30)), newSeat(3, withLife(30))},
		withBattlefield(cards...),
		withTurn(20, 0, "declare_attackers"),
	)
	return input(0, v, passMove(0), attackMove(t, 0, cardID(10), 1), attackMove(t, 0, cardID(11), 1))
}

// TestPlundererTriggerMakesTheKill: the best blocks let 11 through and
// Dromoka gains 5, so the swing is one short until the Plunderer's 1 for
// the Treasure counts. With it the next attacker goes all-in at seat 1.
func TestPlundererTriggerMakesTheKill(t *testing.T) {
	in := plundererTable(t, 1)
	if off := decide(t, defenderDamagePolicy(false), in); strings.Contains(off.Reason, "all-in for the kill") {
		t.Fatalf("knob off: chose %q (%s); want the old reading, one short and no kill", chose(t, in, off), off.Reason)
	}
	on := decide(t, defenderDamagePolicy(true), in)
	if got := chose(t, in, on); !strings.HasPrefix(got, "Attack Seat1 ") || !strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on: chose %q (%s); want an all-in attack at seat 1, the Plunderer's 1 making it exactly 7", got, on.Reason)
	}
}

// TestPlundererTriggerCountsTheDefendersArtifacts: with no artifact at
// seat 1 the trigger deals nothing, so there is no kill.
func TestPlundererTriggerCountsTheDefendersArtifacts(t *testing.T) {
	in := plundererTable(t, 0)
	if on := decide(t, defenderDamagePolicy(true), in); strings.Contains(on.Reason, "all-in for the kill") {
		t.Fatalf("knob on, no artifacts: chose %q (%s); want no kill", chose(t, in, on), on.Reason)
	}
}
