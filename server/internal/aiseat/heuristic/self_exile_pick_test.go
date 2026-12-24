package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #7577, bot40 seed 7750011 turn 10 (aud-sidisi): Greenwarden of Murasa
// died, and its "you may exile it. If you do, return target card from your
// graveyard to your hand" was aimed at the Greenwarden itself, over
// Mulldrifter and Necrotic Ooze. The exile takes the target out of the
// graveyard, so nothing came back.
func TestGreenwardenDiesTriggerIsNotAimedAtItself(t *testing.T) {
	warden := creature(cardID(1), 0, "Greenwarden of Murasa", 5, 4)
	warden.ManaCost = "{4}{G}{G}"
	drifter := creature(cardID(2), 0, "Mulldrifter", 2, 2, keywords("flying"))
	drifter.ManaCost = "{4}{U}"
	ooze := creature(cardID(3), 0, "Necrotic Ooze", 4, 3)
	ooze.ManaCost = "{2}{B}{B}"
	const choiceID = "00000000-0000-4000-8000-000000007577"
	const key = "2facb1b3-4522-4610-a0ab-29ac53ca7fcd|triggered|1|Greenwarden of Murasa — exile it and return a card from your graveyard to your hand|step0"
	ids := []string{drifter.InstanceID, ooze.InstanceID, warden.InstanceID}
	ask := withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
		Source: warden.InstanceID, Reason: "target card from your graveyard", SharedTargetKey: key,
		PickTarget: &protocol.LegalTargetsView{Cards: ids, Min: 1, Max: 1}})
	v := newView([]protocol.PlayerView{
		newSeat(0, withGraveyardCards(drifter, ooze, warden)),
		newSeat(1),
	}, withBattlefield(manaLands(6, 0, 100)...), withTurn(10, 1, "combat_damage"), ask)
	names := map[string]string{drifter.InstanceID: "Mulldrifter", ooze.InstanceID: "Necrotic Ooze", warden.InstanceID: "Greenwarden of Murasa"}
	var picks []legal.Move
	for _, id := range ids {
		picks = append(picks, choiceMove(t, 0, choiceID, names[id], map[string]any{"targets": []map[string]string{cardTarget(id)}}))
	}
	in := input(0, v, picks...)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == "Greenwarden of Murasa" {
		t.Errorf("the dies trigger was aimed at the Greenwarden it exiles, want Mulldrifter or Necrotic Ooze")
	}
	off := withConfig(func(c *heuristic.Config) { c.SelfExilePickSkipsSource = false })
	if got := chose(t, in, decide(t, off, in)); got != "Greenwarden of Murasa" {
		t.Errorf("with SelfExilePickSkipsSource off the trigger took %s; the test no longer shows the miss", got)
	}
}
