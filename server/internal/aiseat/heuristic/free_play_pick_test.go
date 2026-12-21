package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// free_play_pick_test.go covers Config.PricePlayFreePicks (#6764):
// Evercoat Ursine's "you may play one of the exiled cards without paying
// its mana cost" chose nothing 7 of 7 times in round 12.

func ursinePick(t *testing.T, cfg heuristic.Config, landsPlayed int, hidden ...protocol.CardView) string {
	t.Helper()
	ursine := creature(cardID(1), 0, "Evercoat Ursine", 6, 5, keywords("trample"))
	seat := newSeat(0)
	seat.LandDropsPerTurn, seat.LandsPlayedThisTurn = 1, landsPlayed
	v := newView([]protocol.PlayerView{seat, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(lands(5), ursine)...),
		withTurn(7, 0, "combat_damage"),
		withChoice(protocol.PendingChoiceView{
			ID: "ursine", Kind: "choose_cards", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(),
			Source: ursine.InstanceID, Reason: "Evercoat Ursine — you may play one of the exiled cards without paying its mana cost",
			Options: hidden, ChooseMax: 1, ChooseDestination: "play_free_exile",
		}))
	in := input(0, v, choiceMove(t, 0, "ursine", "choose nothing", map[string]any{}))
	for _, c := range hidden {
		in.Moves = append(in.Moves, choiceMove(t, 0, "ursine", "choose "+c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
	}
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func noPlayFree() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PricePlayFreePicks = false
	return c
}

func TestPlayFreeSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PricePlayFreePicks || !heuristic.DefaultConfig().PricePlayFreePicks {
		t.Error("want PricePlayFreePicks on in DefaultConfig and off in BaselineConfig")
	}
}

// A free creature is played, and the better of two is the one picked.
// With the switch off the empty answer, offered first, is kept.
func TestEvercoatUrsinePlaysTheBetterCard(t *testing.T) {
	bear := creature(cardID(20), 0, "Grizzly Bears", 2, 2)
	bear.ManaCost = "{1}{G}"
	wurm := creature(cardID(21), 0, "Craw Wurm", 6, 4)
	wurm.ManaCost = "{4}{G}{G}"
	if got := ursinePick(t, heuristic.DefaultConfig(), 0, bear, wurm); got != "choose Craw Wurm" {
		t.Errorf("chose %q, want the Craw Wurm played for free", got)
	}
	if got := ursinePick(t, noPlayFree(), 0, bear, wurm); got != "choose nothing" {
		t.Errorf("with PricePlayFreePicks off it chose %q; the test no longer shows the difference", got)
	}
}

// A land is played only with a land drop left: without one the engine
// skips the play, so the pick is worth nothing and the spell is taken.
func TestEvercoatUrsinePlaysALandOnlyWithADropLeft(t *testing.T) {
	forest := land(cardID(20), 0)
	forest.Name, forest.TypeLine = "Forest", "Basic Land — Forest"
	if got := ursinePick(t, heuristic.DefaultConfig(), 0, forest); got != "choose Forest" {
		t.Errorf("with a land drop left it chose %q, want the Forest", got)
	}
	if got := ursinePick(t, heuristic.DefaultConfig(), 1, forest); got != "choose nothing" {
		t.Errorf("with no land drop left it chose %q, want nothing", got)
	}
}
