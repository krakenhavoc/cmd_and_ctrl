package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_opposing_deaths_test.go pins #7692's half of
// Config.BlockDeathTriggers: a row that fires as a creature an opponent of
// its controller controls dies (Sangromancer).

// gainOnDeath is a creature of seat's whose row gains its controller 3 life
// for a death, as pp says whose.
func gainOnDeath(id string, seat int, pp protocol.PurposeView) protocol.CardView {
	c := creature(id, seat, "Sangromancer", 3, 3, tapped())
	pp.LifeGain = 3
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Gain 3 life (a creature died)", Purpose: &pp}}
	return c
}

// gainDrainer is Marauding Blight-Priest with a drain of 2.
func gainDrainer(id string, seat int) protocol.CardView {
	c := creature(id, seat, "Blight-Priest", 1, 1, tapped())
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 2 life",
		Purpose: &protocol.PurposeView{Fires: "life_gain", LoseLifeEachOpponent: 2}}}
	return c
}

// A chump saves 2, and its death gains Sangromancer's controller life that
// drains 2: not made. Each negative leaves the chump worth making.
func TestAChumpThatFeedsAnOpposingDeathTriggerIsNotMade(t *testing.T) {
	theirs := protocol.PurposeView{Fires: "opponent_creature_dies"}
	for _, c := range []struct {
		name   string
		others []protocol.CardView
		want   string
	}{
		{"the attacker's Sangromancer", []protocol.CardView{gainOnDeath(cardID(950), 1, theirs), gainDrainer(cardID(951), 1)}, "No blocks"},
		{"a third seat's", []protocol.CardView{gainOnDeath(cardID(950), 2, theirs), gainDrainer(cardID(951), 2)}, "No blocks"},
		{"undeclared", []protocol.CardView{creature(cardID(950), 1, "Sangromancer", 3, 3, tapped()), gainDrainer(cardID(951), 1)}, "Block Ogre with Warrior"},
		{"nothing to drain with", []protocol.CardView{gainOnDeath(cardID(950), 1, theirs)}, "Block Ogre with Warrior"},
		{"another seat's drain", []protocol.CardView{gainOnDeath(cardID(950), 1, theirs), gainDrainer(cardID(951), 2)}, "Block Ogre with Warrior"},
		{"a row its controller's own creatures fire", []protocol.CardView{gainOnDeath(cardID(950), 1, protocol.PurposeView{DeathPayoff: true}), gainDrainer(cardID(951), 1)}, "Block Ogre with Warrior"},
		{"the bot's own", []protocol.CardView{gainOnDeath(cardID(950), 0, theirs), gainDrainer(cardID(951), 0)}, "Block Ogre with Warrior"},
	} {
		b := blockTable{
			life:      9,
			attackers: []protocol.CardView{creature(cardID(900), 1, "Ogre", 2, 5)},
			blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
			others:    c.others,
		}
		if got := b.decide(t, nil); got != c.want {
			t.Errorf("%s: chose %q; want %q", c.name, got, c.want)
		}
	}
	b := blockTable{
		life:      9,
		attackers: []protocol.CardView{creature(cardID(900), 1, "Ogre", 2, 5)},
		blockers:  []protocol.CardView{asToken(creature(cardID(1), 0, "Warrior", 1, 1))},
		others:    []protocol.CardView{gainOnDeath(cardID(950), 1, theirs), gainDrainer(cardID(951), 1)},
	}
	if got := b.decide(t, deathTriggersBlind); got != "Block Ogre with Warrior" {
		t.Errorf("switch off: chose %q; want the old chump", got)
	}
}
