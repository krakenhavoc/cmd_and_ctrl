package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_count_keyword_test.go — #9163 bot374: a delirium or threshold
// static that grants its own source a keyword declares it on its
// graveyard_count (Deathcap Cultivator's deathtouch, in dsc-death-toll),
// and PriceGraveyardCount credits a bin that closes the count with the
// keyword's table price.

// cultivatorSurveil is a surveil 1 showing top, with a land, an instant and
// a sorcery in the graveyard (three card types) and gc's reader on the
// battlefield.
func cultivatorSurveil(t *testing.T, top protocol.CardView, gc *protocol.GraveyardCountView) aiseat.Input {
	t.Helper()
	const choiceID = "choice-cultivator-surveil"
	gy := []protocol.CardView{
		{InstanceID: cardID(200), Name: "Swamp", TypeLine: "Basic Land — Swamp"},
		{InstanceID: cardID(201), Name: "Murder", TypeLine: "Instant"},
		{InstanceID: cardID(202), Name: "Duress", TypeLine: "Sorcery"},
	}
	for i := range gy {
		gy[i].Owner, gy[i].Controller = seatID(0).String(), seatID(0).String()
	}
	cultivator := creature(cardID(110), 0, "Deathcap Cultivator", 2, 1, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost = "Creature — Human Druid", "{1}{G}"
		c.Purpose = &protocol.PurposeView{GraveyardCount: gc}
	})
	seat := newSeat(0)
	seat.Graveyard.Cards, seat.Graveyard.Count = gy, len(gy)
	v := newView([]protocol.PlayerView{seat, newSeat(1)},
		withBattlefield(land(cardID(100), 0), land(cardID(101), 0), land(cardID(102), 0), cultivator),
		withTurn(3, 0, "combat_damage"),
		withChoice(protocol.PendingChoiceView{
			ID: choiceID, Kind: "surveil", Chooser: seatID(0).String(), Count: 1,
			Reason: "Surveil 1", Options: []protocol.CardView{top},
		}))
	in := input(0, v)
	in.Moves = append(in.Moves,
		choiceMove(t, 0, choiceID, "keep", map[string]any{"top_order": []string{top.InstanceID}, "graveyard": []string{}}),
		choiceMove(t, 0, choiceID, "bin", map[string]any{"top_order": []string{}, "graveyard": []string{top.InstanceID}}))
	return in
}

// TestASurveilBinsWhatGrantsDeathcapDeathtouch: a vanilla 1/1 for {3} on top
// closes delirium; with the keyword declared it goes, and with the count
// declared with no keyword, or the switch off, it stays.
func TestASurveilBinsWhatGrantsDeathcapDeathtouch(t *testing.T) {
	wisp := creature(cardID(10), 0, "Vanilla Wisp", 1, 1, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost = "Creature — Spirit", "{3}"
	})
	in := cultivatorSurveil(t, wisp, &protocol.GraveyardCountView{CardTypes: 4, Keywords: "deathtouch"})
	if d := decide(t, heuristic.New(), in); chose(t, in, d) != "bin" {
		got := chose(t, in, d) + " " + d.Reason
		t.Errorf("beside Deathcap Cultivator chose %q, want the creature binned for deathtouch", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceGraveyardCount = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "keep" {
		t.Errorf("PriceGraveyardCount off chose %q, want it kept", got)
	}
	bare := cultivatorSurveil(t, wisp, &protocol.GraveyardCountView{CardTypes: 4})
	if got := chose(t, bare, decide(t, heuristic.New(), bare)); got != "keep" {
		t.Errorf("with no keyword declared chose %q, want it kept", got)
	}
}

// TestDragonsRageChannelersPumpIsCredited: Dragon's Rage Channeler now
// declares its +2/+2 and flying the way Grim Flayer does, so its surveil
// bins the three cards that close delirium.
func TestDragonsRageChannelersPumpIsCredited(t *testing.T) {
	drc := creature(cardID(112), 0, "Dragon's Rage Channeler", 1, 1, func(c *protocol.CardView) {
		c.TypeLine, c.ManaCost = "Creature — Human Shaman", "{R}"
		c.Purpose = &protocol.PurposeView{GraveyardCount: &protocol.GraveyardCountView{CardTypes: 4, Power: 2, Toughness: 2, Keywords: "flying"}}
	})
	in := flayerSurveil(t, append(flayerBoard(false), drc))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "all to graveyard" {
		t.Errorf("beside Dragon's Rage Channeler chose %q, want the three binned", got)
	}
}
