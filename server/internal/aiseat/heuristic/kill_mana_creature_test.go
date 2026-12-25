package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_mana_creature_test.go is #6763's Config.KillPricesManaCreatures.

// judged-221bc386-586-s1: Voracious Hydra (2/3) fights. A tapped 1/1
// flying Thopter token and a tapped Palladium Myr both die to it and
// neither kills it back; the Myr makes two mana every turn.
func TestAFightKillsTheManaCreatureOverAThopter(t *testing.T) {
	hydra := creature(cardID(1), 0, "Voracious Hydra", 2, 3)
	thopter := creature(cardID(2), 1, "Thopter", 1, 1, func(c *protocol.CardView) {
		c.IsToken = true
		c.TypeLine = "Token Artifact Creature — Thopter"
		c.Abilities = []string{"flying"}
		c.Tapped = true
	})
	myr := creature(cardID(3), 1, "Palladium Myr", 2, 2, func(c *protocol.CardView) {
		c.TypeLine = "Artifact Creature — Myr"
		c.ManaCost = "{3}"
		c.Tapped = true
		c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, Ref: "own:0", Label: "Add {C}{C}", TapCost: true, Produced: "{C}{C}"}}
	})
	in := input(0, outcomeView(hydra.InstanceID, "Voracious Hydra — double its +1/+1 counters, or fight a creature you don't control",
		[]protocol.PlayerView{newSeat(0), newSeat(1)}, hydra, thopter, myr),
		choiceMove(t, 0, "pick", "fight Thopter", map[string]any{"target": cardTarget(thopter.InstanceID)}),
		choiceMove(t, 0, "pick", "fight Palladium Myr", map[string]any{"target": cardTarget(myr.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "fight Palladium Myr" {
		t.Errorf("the heuristic chose %q, want Palladium Myr, whose two mana a turn go with it", got)
	}
	c := heuristic.DefaultConfig()
	c.KillPricesManaCreatures = false
	// #8055 (duel_dork_kill.go): at this two-seat table the Myr is the
	// opponent's opening mana, priced there as well.
	c.DuelOpeningDorkKill = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(c), in)); got != "fight Thopter" {
		t.Errorf("with KillPricesManaCreatures off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
