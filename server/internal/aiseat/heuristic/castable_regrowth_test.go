package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7579, bot40 seed 7750006 turn 8 (aud-sidisi): Greenwarden of Murasa's
// enters trigger returned Woe Strider, whose escape the bot could already
// cast from the graveyard, over Cemetery Reaper and Exhume, which it could
// not.
func TestRegrowthTakesTheCardItCannotCastFromTheGraveyard(t *testing.T) {
	warden := creature(cardID(1), 0, "Greenwarden of Murasa", 5, 4)
	warden.ManaCost = "{4}{G}{G}"
	strider := creature(cardID(2), 0, "Woe Strider", 3, 2)
	strider.ManaCost = "{2}{B}"
	strider.CastableHere = true
	reaper := creature(cardID(3), 0, "Cemetery Reaper", 2, 2)
	reaper.TypeLine, reaper.ManaCost = "Creature — Zombie", "{1}{B}{B}"
	const choiceID = "00000000-0000-4000-8000-000000007579"
	const key = "2facb1b3-4522-4610-a0ab-29ac53ca7fcd|triggered|0|Greenwarden of Murasa — return a card from your graveyard to your hand|step0"
	ids := []string{strider.InstanceID, reaper.InstanceID}
	ask := withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
		Source: warden.InstanceID, Reason: "target card from your graveyard", SharedTargetKey: key,
		PickTarget: &protocol.LegalTargetsView{Cards: ids, Min: 1, Max: 1}})
	v := newView([]protocol.PlayerView{
		newSeat(0, withGraveyardCards(strider, reaper)),
		newSeat(1),
	}, withBattlefield(append([]protocol.CardView{warden}, manaLands(8, 0, 100)...)...), withTurn(8, 0, "precombat_main"), ask)
	names := map[string]string{strider.InstanceID: "Woe Strider", reaper.InstanceID: "Cemetery Reaper"}
	var picks []legal.Move
	for _, id := range ids {
		picks = append(picks, choiceMove(t, 0, choiceID, names[id], map[string]any{"targets": []map[string]string{cardTarget(id)}}))
	}
	in := input(0, v, picks...)
	off := withConfig(func(c *heuristic.Config) { c.RegrowthSkipsCastable = false })
	if got := chose(t, in, decide(t, off, in)); got != "Woe Strider" {
		t.Fatalf("with RegrowthSkipsCastable off the trigger took %s; the test no longer shows the miss", got)
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cemetery Reaper" {
		t.Errorf("the regrowth took %s, which the bot can already cast from its graveyard, want Cemetery Reaper", got)
	}
	// Without its escape Woe Strider is the better card again.
	strider.CastableHere = false
	v = newView([]protocol.PlayerView{newSeat(0, withGraveyardCards(strider, reaper)), newSeat(1)},
		withBattlefield(append([]protocol.CardView{warden}, manaLands(8, 0, 100)...)...), withTurn(8, 0, "precombat_main"), ask)
	in = input(0, v, picks...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Woe Strider" {
		t.Errorf("with no cast from the graveyard the regrowth took %s, want Woe Strider", got)
	}
}
