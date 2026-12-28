package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

func overgrownTomb(id string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = "Overgrown Tomb", "Land — Swamp Forest"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{B|G}"}}
	c.Purpose = &protocol.PurposeView{LandEntry: "pay_life"}
	return c
}

// #6765, judged-f2bf9f24-564-s2 cut down: a Forest and Overgrown Tomb each
// make the turn's three-drop. The Forest does it without paying 2 life.
// When only the Tomb's black casts it, the Tomb goes first, and so it does
// when the turn's only spell is a one-drop: tapped now, it costs one mana
// and never 2 life (judged-085b122c-46-s2).
func TestPainlessLandBeforeAShocklandThatBuysNoMore(t *testing.T) {
	woods, tomb := forest(cardID(10)), overgrownTomb(cardID(11))
	moves := []legal.Move{passMove(0), landMove(t, 0, woods.InstanceID), landMove(t, 0, tomb.InstanceID)}
	view := func(cost string) protocol.GameView {
		three := creature(cardID(12), 0, "Three-Drop", 3, 3, withCost(cost))
		return newView([]protocol.PlayerView{newSeat(0, withHand(woods, tomb, three)), newSeat(1)},
			withTurn(5, 0, "precombat_main"), withBattlefield(forest(cardID(20)), forest(cardID(21))))
	}
	off := heuristic.DefaultConfig()
	off.PainlessLandBeforeShock = false
	chooses(t, heuristic.New(), moves, view("{2}{G}"), woods.InstanceID)
	chooses(t, heuristic.NewWithConfig(off), moves, view("{2}{G}"), tomb.InstanceID)
	chooses(t, heuristic.New(), moves, view("{1}{G}{B}"), tomb.InstanceID)

	// The turn-1 one-drop: the Tomb's exception assumed it entered
	// tapped, and the pay-life prompt paid 2 life for the frog's mana
	// (#9462), so the Forest goes first (Config.ShockTappedOnlyIfPromptTaps).
	frog := creature(cardID(13), 0, "Spore Frog", 1, 1, withCost("{G}"))
	first := newView([]protocol.PlayerView{newSeat(0, withHand(woods, tomb, frog)), newSeat(1)}, withTurn(1, 0, "precombat_main"))
	chooses(t, heuristic.New(), moves, first, woods.InstanceID)
	paying := heuristic.DefaultConfig()
	paying.ShockTappedOnlyIfPromptTaps = false
	chooses(t, heuristic.NewWithConfig(paying), moves, first, tomb.InstanceID)
}
