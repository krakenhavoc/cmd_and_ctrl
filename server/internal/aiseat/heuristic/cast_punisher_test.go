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

// #10317: Gleeful Arsonist deals each opponent who casts a noncreature
// spell damage equal to its power, its row declared as the catalog
// declares it.
func arsonist(id string, power int) protocol.CardView {
	a := creature(id, 1, "Gleeful Arsonist", power, 3)
	a.AbilityRows = []protocol.AbilityRowView{{
		Kind:  "triggered",
		Label: "Damage equal to its power to that player",
		Purpose: &protocol.PurposeView{
			Fires:                "opponent_cast",
			CastSpells:           "noncreature",
			CasterDamagedByPower: true,
		},
	}}
	return a
}

// mineTable is the bot's main phase with Howling Mine, a noncreature
// spell, in hand, the mana to cast it, and `theirs` on seat 1's board.
func mineTable(t *testing.T, life int, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	mine := artifact(cardID(21), 0, "Howling Mine")
	mine.ManaCost = "{2}"
	in := handTable(mine, theirs, withMana(castMove(t, 0, mine.InstanceID, "Cast Howling Mine"), "{2}"), onStep("precombat_main"))
	in.View.Seats[0].Life = life
	return in
}

// Seed 15600202, round 8: noncreature casts into a 2-power Arsonist took
// 2 life each, none of it priced.
func TestArsonistChargesNoncreatureCasts(t *testing.T) {
	at := func(p *heuristic.Policy, life int, theirs ...protocol.CardView) float64 {
		return valueOfMove(t, p, mineTable(t, life, theirs...), 1)
	}
	a := arsonist(cardID(30), 2)
	if on, off := at(heuristic.New(), 7, a), at(freeCastPunishers(), 7, a); on >= off {
		t.Errorf("at 7 life under a 2-power Arsonist the noncreature cast scored %.2f, %.2f with the switch off", on, off)
	}
	if hi, lo := at(heuristic.New(), 40, a), at(heuristic.New(), 7, a); lo >= hi {
		t.Errorf("under the Arsonist the cast scored %.2f at 7 life and %.2f at 40", lo, hi)
	}
	// A 0-power Arsonist deals nothing.
	if on, off := at(heuristic.New(), 7, arsonist(cardID(30), 0)), at(freeCastPunishers(), 7, arsonist(cardID(30), 0)); on != off {
		t.Errorf("a 0-power Arsonist charged the cast: %.2f on, %.2f off", on, off)
	}
	// Its last life is never paid.
	in := mineTable(t, 2, a)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passIt {
		t.Errorf("at 2 life under a 2-power Arsonist chose %q", got)
	}
}

// A creature spell does not fire it, and the bot's own Arsonist charges
// nothing.
func TestArsonistSparesCreatureCasts(t *testing.T) {
	at := func(p *heuristic.Policy, life int, theirs ...protocol.CardView) float64 {
		return valueOfMove(t, p, battlesphereTable(t, life, theirs...), 1)
	}
	a := arsonist(cardID(30), 2)
	if on, off := at(heuristic.New(), 3, a), at(freeCastPunishers(), 3, a); on != off {
		t.Errorf("the creature cast was charged: %.2f on, %.2f off", on, off)
	}
	mine := arsonist(cardID(30), 2)
	mine.Controller, mine.Owner = seatID(0).String(), seatID(0).String()
	mineAt := func(p *heuristic.Policy) float64 { return valueOfMove(t, p, mineTable(t, 7, mine), 1) }
	if on, off := mineAt(heuristic.New()), mineAt(freeCastPunishers()); on != off {
		t.Errorf("the bot's own Arsonist charged its cast: %.2f on, %.2f off", on, off)
	}
}
