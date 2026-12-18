package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_pick_gain_test.go is #6895's Config.PriceOwnPickGain: a trigger's
// help among the bot's own creatures goes where it adds the most.

func flatOwnPicks() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceOwnPickGain = false
	return heuristic.NewWithConfig(c)
}

// ownPickView is a pick_target among the bot's own creatures, worded as
// reason, from source.
func ownPickView(source, reason string, bf ...protocol.CardView) protocol.GameView {
	var ids []string
	for _, c := range bf {
		if c.Controller == seatID(0).String() && c.InstanceID != source {
			ids = append(ids, c.InstanceID)
		}
	}
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...),
		withTurn(6, 0, "precombat_main"),
		withChoice(protocol.PendingChoiceView{
			ID: "own", Kind: "pick_target", Chooser: seatID(0).String(), Reason: reason,
			Source: source, PickTarget: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: ids},
		}))
}

// A Saga creature on its last chapter is sacrificed as the chapter
// resolves: the counter goes on the creature that stays.
func TestAnOwnPickSkipsASagaOnItsLastChapter(t *testing.T) {
	src := creature(cardID(9), 0, "Source", 1, 1)
	saga := creature(cardID(1), 0, "Summon: Test", 4, 4, func(c *protocol.CardView) {
		c.TypeLine = "Enchantment Creature — Saga Unicorn"
		c.Counters = map[string]int{"lore": 3}
		c.AbilityRows = []protocol.AbilityRowView{
			{Kind: "triggered", Label: "I: exile target creature an opponent controls"},
			{Kind: "triggered", Label: "II, III: a +1/+1 counter on each of up to two creatures you control"},
		}
	})
	crook := creature(cardID(2), 0, "Common Crook", 2, 2)
	in := input(0, ownPickView(src.InstanceID, "target creature you control", saga, crook, src),
		choiceMove(t, 0, "own", "on the Saga", map[string]any{"target": cardTarget(saga.InstanceID)}),
		choiceMove(t, 0, "own", "on the Crook", map[string]any{"target": cardTarget(crook.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on the Crook" {
		t.Errorf("the heuristic chose %q, want the creature that stays", got)
	}
	if got := chose(t, in, decide(t, flatOwnPicks(), in)); got != "on the Saga" {
		t.Errorf("with PriceOwnPickGain off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// Growth on a creature whose power already meets every opponent's life
// adds nothing: the counter goes on the small one.
func TestAnOwnPickSkipsACreatureAlreadyLethal(t *testing.T) {
	src := creature(cardID(9), 0, "Source", 1, 1)
	huge := creature(cardID(1), 0, "Mountain", 60, 60, func(c *protocol.CardView) { c.Abilities = []string{"trample"} })
	ape := creature(cardID(2), 0, "Ape", 3, 3)
	in := input(0, ownPickView(src.InstanceID, "target creature you control", huge, ape, src),
		choiceMove(t, 0, "own", "on the Mountain", map[string]any{"target": cardTarget(huge.InstanceID)}),
		choiceMove(t, 0, "own", "on the Ape", map[string]any{"target": cardTarget(ape.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on the Ape" {
		t.Errorf("the heuristic chose %q, want the Ape", got)
	}
	if got := chose(t, in, decide(t, flatOwnPicks(), in)); got != "on the Mountain" {
		t.Errorf("with PriceOwnPickGain off the heuristic chose %q; the test no longer shows the difference", got)
	}
}

// A keyword grant goes to a creature that lacks the keyword.
func TestAnOwnPickSkipsAKeywordItHas(t *testing.T) {
	src := creature(cardID(9), 0, "Source", 1, 1)
	flier := creature(cardID(1), 0, "Drake", 5, 5, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	bear := creature(cardID(2), 0, "Bear", 2, 2)
	in := input(0, ownPickView(src.InstanceID, "target creature you control gains flying until end of turn", flier, bear, src),
		choiceMove(t, 0, "own", "on the Drake", map[string]any{"target": cardTarget(flier.InstanceID)}),
		choiceMove(t, 0, "own", "on the Bear", map[string]any{"target": cardTarget(bear.InstanceID)}),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on the Bear" {
		t.Errorf("the heuristic chose %q, want the Bear", got)
	}
}

// A shield counter goes on what losing would cost most: the commander.
func TestAnOwnShieldGoesOnTheCommander(t *testing.T) {
	src := creature(cardID(9), 0, "Singer", 1, 1)
	land := creature(cardID(1), 0, "Forest", 3, 3, func(c *protocol.CardView) { c.TypeLine = "Land Creature — Forest Elemental" })
	cmdr := creature(cardID(2), 0, "Hakbal", 3, 3, func(c *protocol.CardView) { c.IsCommander = true; c.Owner = c.Controller; c.Tapped = true })
	in := input(0, ownPickView(src.InstanceID, "another target creature you control", land, cmdr, src),
		choiceMove(t, 0, "own", "on the Forest", map[string]any{"target": cardTarget(land.InstanceID)}),
		choiceMove(t, 0, "own", "on Hakbal", map[string]any{"target": cardTarget(cmdr.InstanceID)}),
	)
	v := in.View
	v.PendingChoices[0].SharedTargetKey = "x|triggered|0|Singer — put a shield counter on another target creature you control|step0"
	in.View = v
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "on Hakbal" {
		t.Errorf("the heuristic chose %q, want the commander", got)
	}
}
