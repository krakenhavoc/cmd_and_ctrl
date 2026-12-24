package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// edict_pick_test.go pins Config.PriceEdictPicks (#7551) on data53's
// seed 7573501 board (table 5, turn 9): Rootcast Apprenticeship's three
// "target opponent sacrifices a nontoken artifact of their choice" took
// Mind Stone, Aetherworks Marvel and Midnight Crusader Shuttle in the
// order they were listed, and kept Thought Vessel.

// rootcastPick answers one "sacrifice a nontoken artifact" pick over
// cards, as effects.SacrificeChoice now asks it: a choose_cards tagged
// as a sacrifice.
func rootcastPick(t *testing.T, on bool, cards ...protocol.CardView) string {
	t.Helper()
	const id = "c-7551"
	ch := protocol.PendingChoiceView{ID: id, Kind: "choose_cards", Chooser: seatID(0).String(),
		Reason: "Rootcast Apprenticeship — sacrifice a nontoken artifact", ChooseDestination: "sacrifice"}
	in := input(0, newView([]protocol.PlayerView{newSeat(0, withLife(18)), newSeat(1)},
		withTurn(9, 1, "precombat_main"), withBattlefield(cards...), withChoice(ch)))
	for _, c := range cards {
		in.Moves = append(in.Moves, choiceMove(t, 0, id, c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceEdictPicks = on
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func rootcastBoard() []protocol.CardView {
	marvel := rock(cardID(1), 0, "Aetherworks Marvel", "{4}")
	marvel.TypeLine = "Legendary Artifact"
	shuttle := rock(cardID(2), 0, "Midnight Crusader Shuttle", "{4}")
	shuttle.TypeLine, shuttle.Power, shuttle.Toughness = "Artifact — Vehicle", 3, 4
	colorless := protocol.ManaAbilityView{TapCost: true, Produced: "{C}"}
	return []protocol.CardView{
		marvel,
		shuttle,
		rock(cardID(3), 0, "Mind Stone", "{2}", colorless),
		rock(cardID(4), 0, "Thought Vessel", "{2}", colorless),
	}
}

func TestRootcastSacrificeGivesUpAOneManaRock(t *testing.T) {
	got := rootcastPick(t, true, rootcastBoard()...)
	if got != "Mind Stone" && got != "Thought Vessel" {
		t.Errorf("gave up %q, want a one-mana rock", got)
	}
	if got := rootcastPick(t, false, rootcastBoard()...); got != "Aetherworks Marvel" {
		t.Errorf("switch off: gave up %q; the test no longer shows the difference", got)
	}
}

func TestPriceEdictPicksIsOnByDefault(t *testing.T) {
	if !heuristic.DefaultConfig().PriceEdictPicks || !heuristic.BaselineConfig().PriceEdictPicks {
		t.Error("PriceEdictPicks is off; #3664's edict price has been on since before the switch")
	}
}
