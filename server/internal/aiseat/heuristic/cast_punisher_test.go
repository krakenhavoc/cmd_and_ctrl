package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_punisher_test.go — #8273: a cast under an opponent's Kaervek the
// Merciless costs the bot the spell's mana value.

func freeCastPunishers() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.PriceCastPunishers = false })
}

// kaervek is seat 1's Kaervek the Merciless, its row declared as the
// catalog declares it.
func kaervek(id string) protocol.CardView {
	k := creature(id, 1, "Kaervek the Merciless", 5, 4)
	k.AbilityRows = []protocol.AbilityRowView{{
		Kind:  "triggered",
		Label: "Deal damage equal to that spell's mana value to any target",
		Purpose: &protocol.PurposeView{
			Fires:   "opponent_cast",
			Targets: &[]protocol.TargetPurposeView{{Slot: 0, DamageIsCastMV: true}},
		},
	}}
	return k
}

// battlesphereTable is the bot's main phase with Myr Battlesphere in hand,
// the mana to cast it, and `theirs` on seat 1's board.
func battlesphereTable(t *testing.T, life int, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	sphere := creature(cardID(20), 0, "Myr Battlesphere", 4, 7)
	sphere.TypeLine = "Artifact Creature — Myr Construct"
	sphere.ManaCost = "{7}"
	in := handTable(sphere, theirs, withMana(castMove(t, 0, sphere.InstanceID, "Cast Myr Battlesphere"), "{7}"), onStep("precombat_main"))
	in.View.Seats[0].Life = life
	return in
}

// Seed 12800203, round 9: Myr Battlesphere at 3 life under Kaervek took 7
// and killed its caster.
func TestNoCastIntoKaervekForTheLastLife(t *testing.T) {
	const cast = "Cast Myr Battlesphere"
	in := battlesphereTable(t, 3, kaervek(cardID(30)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passIt {
		t.Errorf("at 3 life under Kaervek chose %q; its 7 damage kills the caster", got)
	}
	if got := chose(t, in, decide(t, freeCastPunishers(), in)); got != cast {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	// With the life to spare the Battlesphere is still cast.
	in = battlesphereTable(t, 40, kaervek(cardID(30)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("at 40 life chose %q; seven life is a fair price", got)
	}
	// And without the punisher at 3 life, as before.
	in = battlesphereTable(t, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("at 3 life with no Kaervek chose %q", got)
	}
}

// The charge climbs as the life falls: the same cast is worth less at 12
// than at 40 under Kaervek, and the same at both without it.
func TestKaervekChargesTheCastsManaValue(t *testing.T) {
	at := func(p *heuristic.Policy, life int, theirs ...protocol.CardView) float64 {
		return valueOfMove(t, p, battlesphereTable(t, life, theirs...), 1)
	}
	k := kaervek(cardID(30))
	if hi, lo := at(heuristic.New(), 40, k), at(heuristic.New(), 12, k); lo >= hi {
		t.Errorf("under Kaervek the cast scored %.2f at 12 life and %.2f at 40", lo, hi)
	}
	if on, off := at(heuristic.New(), 12, k), at(freeCastPunishers(), 12, k); on >= off {
		t.Errorf("at 12 life the charge took nothing: %.2f on, %.2f off", on, off)
	}
	// Its controller's own casts do not fire it: the bot's own Kaervek
	// charges nothing.
	mine := kaervek(cardID(30))
	mine.Controller, mine.Owner = seatID(0).String(), seatID(0).String()
	if on, off := at(heuristic.New(), 12, mine), at(freeCastPunishers(), 12, mine); on != off {
		t.Errorf("the bot's own Kaervek charged its cast: %.2f on, %.2f off", on, off)
	}
}
