package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// restriction_take_test.go pins Config.RestrictionAuraPricesWhatItTakes
// (restriction_aura.go, #9336): a Pacifism is priced by what "can't attack
// or block" takes from its host, not as removal of the whole creature.

func manaElf() protocol.CardView {
	c := creature(cardID(22), 1, "Llanowar Elves", 1, 1)
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{G}"}}
	return c
}

func tapperWall() protocol.CardView {
	c := creature(cardID(24), 1, "Gideon's Lawkeeper", 0, 4)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{W}, {T}: Tap target creature."}}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, TapCost: true}}
	return c
}

func pacifiedDrainer() protocol.CardView {
	c := creature(cardID(26), 1, "Blood Artist", 0, 1)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever Blood Artist or another creature dies, target player loses 1 life and you gain 1 life."}}
	return c
}

var takesOff = func(c *heuristic.Config) { c.RestrictionAuraPricesWhatItTakes = false }

// restrictionWindow is pacifismWindow with aura in place of Pacifism and
// mine on the bot's side of the battlefield.
func restrictionWindow(t *testing.T, aura protocol.CardView, mine []protocol.CardView, hosts ...protocol.CardView) aiseat.Input {
	t.Helper()
	moves := []legal.Move{passMove(0)}
	for _, h := range hosts {
		m := castMove(t, 0, aura.InstanceID, aura.Name+" on "+h.Name)
		m.Params = mustJSON(t, map[string]any{"instance_id": aura.InstanceID, "from_zone": "hand",
			"targets": []map[string]string{cardTarget(h.InstanceID)}})
		moves = append(moves, m)
	}
	bf := append(manaLands(3, 0, 90), mine...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(aura)), newSeat(1)},
		withBattlefield(append(bf, hosts...)...), withTurn(9, 0, "precombat_main"))
	return input(0, v, moves...)
}

func TestPacifismIsHeldFromACreatureWhoseWorthIsntCombat9336(t *testing.T) {
	for _, host := range []protocol.CardView{manaElf(), tapperWall(), pacifiedDrainer()} {
		in := pacifismWindow(t, host)
		if got := decide(t, heuristic.New(), in); got.Index != 0 {
			t.Errorf("Pacifism on %s: chose %d (%s); it takes nothing that creature does", host.Name, got.Index, got.Reason)
		}
		if got := decide(t, withConfig(takesOff), in); got.Index != 1 {
			t.Errorf("switch off: Pacifism on %s held (%s); the test shows nothing", host.Name, got.Reason)
		}
	}
}

func TestPacifismStillTakesAnAttacker9336(t *testing.T) {
	for _, host := range []protocol.CardView{
		creature(cardID(23), 1, "Hill Giant", 5, 5),
		creature(cardID(25), 1, "Grizzly Bears", 2, 2),
		creature(cardID(28), 1, "Serra Angel", 4, 4, keywords("flying", "vigilance")),
	} {
		if got := decide(t, heuristic.New(), pacifismWindow(t, host)); got.Index != 1 {
			t.Errorf("Pacifism on %s held (%s); it stops that creature's attacks", host.Name, got.Reason)
		}
	}
	// Over a dork, the attacker takes it.
	in := pacifismWindow(t, manaElf(), creature(cardID(25), 1, "Grizzly Bears", 2, 2))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pacifism on Grizzly Bears" {
		t.Errorf("chose %q; the Bears' attacks are what Pacifism takes", got)
	}
}

func TestPacifismTakesABlockerTheBotsAttackNeedsGone9336(t *testing.T) {
	mine := []protocol.CardView{creature(cardID(40), 0, "Craw Wurm", 6, 4)}
	in := restrictionWindow(t, pacifismCard(), mine, tapperWall())
	if got := decide(t, heuristic.New(), in); got.Index != 1 {
		t.Errorf("held the Pacifism from the wall that blocks the Wurm: %s", got.Reason)
	}
	// A wall that can't block a flier stops nothing it does.
	flier := []protocol.CardView{creature(cardID(41), 0, "Wind Drake", 2, 2, keywords("flying"))}
	if got := decide(t, heuristic.New(), restrictionWindow(t, pacifismCard(), flier, tapperWall())); got.Index != 0 {
		t.Errorf("cast the Pacifism on a wall that can't block the Drake: %s", got.Reason)
	}
}

func TestArrestTakesATappersAbility9336(t *testing.T) {
	arrest := pacifismCard()
	arrest.Name = "Arrest"
	restricts := []string{"cant_attack", "cant_block", "cant_activate", "cant_activate_mana"}
	arrest.Purpose.AuraRestricts = &restricts
	arrest.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Ability-changing effect"}}
	if got := decide(t, heuristic.New(), restrictionWindow(t, arrest, nil, tapperWall())); got.Index != 1 {
		t.Errorf("held the Arrest from a tapper it stops tapping: %s", got.Reason)
	}
	if got := decide(t, heuristic.New(), restrictionWindow(t, arrest, nil, pacifiedDrainer())); got.Index != 0 {
		t.Errorf("cast the Arrest on a Blood Artist it takes nothing from: %s", got.Reason)
	}
}

// An Aura the server sends no aura_restricts for (one with another static,
// a -X/-X or a control change) keeps the removal price.
func TestAnAuraThatDoesMoreKeepsTheRemovalPrice9336(t *testing.T) {
	aura := pacifismCard()
	aura.Name = "Other Aura"
	aura.Purpose.AuraRestricts = nil
	if got := decide(t, heuristic.New(), restrictionWindow(t, aura, nil, manaElf())); got.Index != 1 {
		t.Errorf("held an undeclared harm Aura from a mana dork: %s", got.Reason)
	}
}
