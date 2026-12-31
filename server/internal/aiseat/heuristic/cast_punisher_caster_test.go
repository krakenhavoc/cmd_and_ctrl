package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_punisher_caster_test.go is Config.CastPunishersHitCaster (#10362):
// a noncreature cast under an opponent's Gleeful Arsonist costs the bot
// the Arsonist's power.

func noCasterHits() *heuristic.Policy {
	return withConfig(func(c *heuristic.Config) { c.CastPunishersHitCaster = false })
}

// arsonist is seat 1's Gleeful Arsonist at power pw, its row declared as
// the catalog declares it.
func arsonist(id string, pw int) protocol.CardView {
	a := creature(id, 1, "Gleeful Arsonist", pw, 3)
	a.AbilityRows = []protocol.AbilityRowView{{
		Kind:    "triggered",
		Label:   "Gleeful Arsonist — damage equal to its power to that player",
		Purpose: &protocol.PurposeView{Fires: "opponent_cast", CasterHitAtPower: true, CastSpells: "noncreature"},
	}}
	return a
}

// kambal is seat 1's Kambal, Consul of Allocation.
func kambal(id string) protocol.CardView {
	k := creature(id, 1, "Kambal, Consul of Allocation", 2, 3)
	k.AbilityRows = []protocol.AbilityRowView{{
		Kind:    "triggered",
		Label:   "Kambal — that player loses 2 life, you gain 2 life",
		Purpose: &protocol.PurposeView{Fires: "opponent_cast", CasterLosesLife: 2, CastSpells: "noncreature"},
	}}
	return k
}

// divinationTable is the bot's main phase with Divination in hand, the
// mana to cast it, and `theirs` on seat 1's board.
func divinationTable(t *testing.T, life int, theirs ...protocol.CardView) aiseat.Input {
	t.Helper()
	div := protocol.CardView{
		InstanceID: cardID(20), Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Purpose: &protocol.PurposeView{Draws: 2},
	}
	in := handTable(div, theirs, withMana(castMove(t, 0, div.InstanceID, "Cast Divination"), "{2}{U}"), onStep("precombat_main"))
	in.View.Seats[0].Life = life
	return in
}

// Seed 15910003 (F1), round 9, seq 1834: Deluge of Doom on 1 life under
// an opponent's untapped 2/3 Arsonist; its trigger killed the caster.
func TestNoNoncreatureCastIntoGleefulArsonistForTheLastLife(t *testing.T) {
	const cast = "Cast Divination"
	in := divinationTable(t, 2, arsonist(cardID(30), 2))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passIt {
		t.Errorf("at 2 life under a 2-power Arsonist chose %q; its trigger kills the caster", got)
	}
	if got := chose(t, in, decide(t, noCasterHits(), in)); got != cast {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
	// At 20 life the 2 is a price, not a death.
	in = divinationTable(t, 20, arsonist(cardID(30), 2))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("at 20 life chose %q; two life is a fair price", got)
	}
	// Kambal's 2 life is the same last life.
	in = divinationTable(t, 2, kambal(cardID(30)))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passIt {
		t.Errorf("at 2 life under Kambal chose %q; its trigger kills the caster", got)
	}
}

// A creature spell doesn't fire the Arsonist, and the bot's own
// Arsonist charges nothing.
func TestGleefulArsonistSparesACreatureCast(t *testing.T) {
	const cast = "Cast Myr Battlesphere"
	in := battlesphereTable(t, 2, arsonist(cardID(30), 2))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != cast {
		t.Errorf("at 2 life under an Arsonist chose %q; a creature spell doesn't fire it", got)
	}
	mine := arsonist(cardID(30), 5)
	mine.Controller, mine.Owner = seatID(0).String(), seatID(0).String()
	in = divinationTable(t, 2, mine)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Divination" {
		t.Errorf("at 2 life beside its own Arsonist chose %q", got)
	}
}
