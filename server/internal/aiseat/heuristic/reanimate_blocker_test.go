package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reanimate_blocker_test.go pins #7071: The Eldest Reborn's chapter III
// declares its reanimation, so an opponent's graveyard card is priced as
// the creature it becomes, and Config.ReanimateBlocksLethal adds the
// lethal-clock floor to the only creature that can block an opposing
// commander one hit from lethal.

const eldestIII = "The Eldest Reborn — III: reanimate under your control"

// eldestInput is 56307 A round 10 in small: the bot (seat 0, 16 life)
// picks chapter III's target between its own Arvinox and seat 2's Lyra,
// with seat 1's flying commander Aurelia at cmdr commander damage.
func eldestInput(t *testing.T, cmdr int, declared bool) aiseat.Input {
	t.Helper()
	const choiceID = "choice-eldest"
	saga := enchantment(cardID(1), 0, "The Eldest Reborn", "{4}{B}")
	saga.TypeLine = "Enchantment — Saga"
	row := protocol.AbilityRowView{Kind: "triggered", Label: eldestIII}
	if declared {
		row.Purpose = &protocol.PurposeView{Targets: &[]protocol.TargetPurposeView{{Slot: 0, Reanimates: true}}}
	}
	saga.AbilityRows = []protocol.AbilityRowView{row}
	aurelia := creature(cardID(2), 1, "Aurelia, the Warleader", 5, 5, keywords("flying", "vigilance", "haste"), commander())
	aurelia.ManaCost = "{2}{R}{R}{W}{W}"
	arvinox := creature(cardID(3), 0, "Arvinox, the Mind Flail", 9, 9)
	arvinox.ManaCost = "{4}{B}{B}{B}"
	lyra := creature(cardID(4), 2, "Lyra Dawnbringer", 5, 5, keywords("flying", "first strike", "lifelink"))
	lyra.ManaCost = "{3}{W}{W}"
	me := newSeat(0, withLife(16), withGraveyardCards(arvinox))
	me.CommanderDamage = map[string]int{aurelia.InstanceID: cmdr}
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2, withGraveyardCards(lyra))},
		withTurn(26, 0, "precombat_main"),
		withBattlefield(append([]protocol.CardView{saga, aurelia}, manaLands(4, 0, 100)...)...),
		withChoice(protocol.PendingChoiceView{ID: choiceID, Kind: "pick_target", Chooser: seatID(0).String(),
			Source: saga.InstanceID, Reason: "target creature or planeswalker card in a graveyard",
			SharedTargetKey: "oracle|triggered|2|" + eldestIII + "|step0",
			PickTarget:      &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{arvinox.InstanceID, lyra.InstanceID}}}))
	return input(0, v, []legal.Move{
		choiceMove(t, 0, choiceID, "Arvinox", map[string]any{"target": map[string]any{"kind": "card", "id": arvinox.InstanceID}}),
		choiceMove(t, 0, choiceID, "Lyra", map[string]any{"target": map[string]any{"kind": "card", "id": lyra.InstanceID}}),
	}...)
}

func TestEldestRebornTakesLyraInFrontOfALethalCommander(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.ReanimateBlocksLethal = false
	for _, tc := range []struct {
		name     string
		cmdr     int
		declared bool
		cfg      heuristic.Config
		want     string
	}{
		{"18 commander damage from a flier", 18, true, heuristic.DefaultConfig(), "Lyra"},
		{"no commander damage: the bigger body", 0, true, heuristic.DefaultConfig(), "Arvinox"},
		{"ReanimateBlocksLethal off", 18, true, off, "Arvinox"},
		{"the chapter declaring nothing", 18, false, heuristic.DefaultConfig(), "Arvinox"},
	} {
		in := eldestInput(t, tc.cmdr, tc.declared)
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(tc.cfg), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
	// Declared, an opponent's card is priced as the creature it becomes,
	// not at the flat OwnPermanentTarget.
	in := eldestInput(t, 0, true)
	if v := rankValue(t, heuristic.New(), in, "Lyra"); v < 3 {
		t.Errorf("Lyra from an opponent's graveyard priced %.3f, want the creature's value", v)
	}
}
