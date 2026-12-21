package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// confluence_picks_test.go is #7086: Eldrazi Confluence's three +3/-3s add
// up on one creature (Config.StackShrinkPicks), and its flicker removes
// only a token (Config.PriceFlickers).

func eldraziConfluence(id string) protocol.CardView {
	c := spell(id, 0, "Eldrazi Confluence", "{2}{C}{C}")
	c.Purpose = &protocol.PurposeView{Answers: &[]string{"survive", "remove", "makes_blocker"}}
	shrink := []protocol.TargetPurposeView{{Slot: 0, UntilEndOfTurn: "harm", Pump: &protocol.PumpView{Power: 3, Toughness: -3}}}
	flicker := []protocol.TargetPurposeView{{Slot: 0, Flickers: true}}
	c.Modes = &protocol.ModeSpecView{Min: 3, Max: 3, Repeatable: true, Options: []protocol.ModeOptionView{
		{Label: "Target creature gets +3/-3 until end of turn.", Purpose: &protocol.PurposeView{Targets: &shrink}},
		{Label: "Exile target nonland permanent, then return it to the battlefield tapped under its owner's control.", Purpose: &protocol.PurposeView{Targets: &flicker}},
		{Label: "Create a 1/1 colorless Eldrazi Scion creature token.", Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1}},
	}}
	return c
}

// confluenceCast is a cast of the Confluence naming modes, with one pick
// per targeted mode in order.
func confluenceCast(t *testing.T, id, label string, modes []int, picks ...string) legal.Move {
	t.Helper()
	m := castMove(t, 0, id, label)
	targets := make([]map[string]any, 0, len(picks))
	i := 0
	for slot, mode := range modes {
		if mode == 2 {
			continue
		}
		targets = append(targets, map[string]any{"kind": "card", "id": picks[i], "mode": slot})
		i++
	}
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "modes": modes, "targets": targets})
	return m
}

func noConfluenceFixes() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.StackShrinkPicks = false
	c.PriceFlickers = false
	return heuristic.NewWithConfig(c)
}

// 54505 A T5: baseline0 has Benthic Anomaly (7/8) and an Omo token (3/10).
// Three -3s on the Anomaly kill it; a spread over both kills nothing, and
// flickering the nontoken Anomaly removes nothing.
func TestConfluenceStacksItsShrinksOnOneCreature(t *testing.T) {
	benthic := creature(cardID(1), 1, "Benthic Anomaly", 7, 8)
	omo := creature(cardID(2), 1, "Omo, Queen of Vesuva", 3, 10, func(c *protocol.CardView) { c.IsToken = true })
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(eldraziConfluence(id))), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append([]protocol.CardView{benthic, omo}, manaLands(4, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	b, o := benthic.InstanceID, omo.InstanceID
	const thrice = "-3 the Anomaly three times"
	in := input(0, v, passMove(0),
		confluenceCast(t, id, thrice, []int{0, 0, 0}, b, b, b),
		confluenceCast(t, id, "Spread the -3s", []int{0, 0, 0}, b, o, b),
		confluenceCast(t, id, "Flicker both and a Scion", []int{1, 1, 2}, b, o),
		confluenceCast(t, id, "Flicker the Anomaly, the token and -3 the Anomaly", []int{1, 1, 0}, b, o, b))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != thrice {
		t.Errorf("the heuristic chose %q, want the three -3s that kill the Anomaly", got)
	}
	spread := rankValue(t, noHoldRemoval(), in, "Spread the -3s")
	kill := rankValue(t, noHoldRemoval(), in, thrice)
	if !(kill > spread+1) {
		t.Errorf("three -3s on the Anomaly priced %.3f, the spread %.3f; want the kill well above", kill, spread)
	}
	if got := chose(t, in, decide(t, noConfluenceFixes(), in)); got == thrice {
		t.Errorf("with StackShrinkPicks and PriceFlickers off the heuristic still chose %q; the test no longer shows the difference", got)
	}
}

// The flicker of an opposing token is removal (CR 111.7); of the bot's
// nontoken opponent's permanent, nothing.
func TestConfluenceFlickerRemovesOnlyAToken(t *testing.T) {
	big := creature(cardID(1), 1, "Big", 6, 6)
	tok := creature(cardID(2), 1, "Token", 3, 3, func(c *protocol.CardView) { c.IsToken = true })
	id := cardID(20)
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(eldraziConfluence(id))), newSeat(1)},
		withBattlefield(append([]protocol.CardView{big, tok}, manaLands(4, 0, 100)...)...),
		withTurn(5, 0, "precombat_main"),
	)
	in := input(0, v, passMove(0),
		confluenceCast(t, id, "Flicker Big", []int{1, 2, 2}, big.InstanceID),
		confluenceCast(t, id, "Flicker the token", []int{1, 2, 2}, tok.InstanceID))
	if got := chose(t, in, decide(t, noHoldRemoval(), in)); got != "Flicker the token" {
		t.Errorf("the heuristic chose %q, want the token's flicker", got)
	}
	if got := chose(t, in, decide(t, noConfluenceFixes(), in)); got != "Flicker Big" {
		t.Errorf("with the switches off the heuristic chose %q; the test no longer shows the difference", got)
	}
}
