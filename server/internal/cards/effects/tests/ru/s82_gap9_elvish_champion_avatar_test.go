package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap9_elvish_champion_avatar_test.go — S82 seam S9-01 (#6479):
// Elvish Champion Avatar's owner begins the game with a self-defined 1/1
// green Elf token that taps for {G}; nobody else gets one, and nothing
// waits on the stack for it.

const s901ElvishChampionAvatar = "1560bee0-7e44-47c2-85f3-4b5457cfc668"

func TestS901ElvishChampionAvatarIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(s901ElvishChampionAvatar)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	if effects.SelfDefinedTokens["Elf"] != s901ElvishChampionAvatar {
		t.Error("the Elf is not recorded as defined by Elvish Champion Avatar")
	}
}

func TestS901ElvishChampionAvatarBeginsTheGameWithAnElfThatTapsForGreen(t *testing.T) {
	g := f228PregameTable(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, s901ElvishChampionAvatar, 0, -5)
	if n := len(g.Battlefield.Cards); n != 0 {
		t.Fatalf("%d permanents before the hands are kept", n)
	}
	f228KeepAll(t, g)
	if g.Stack.Size() != 0 {
		t.Errorf("%d items on the stack: the Elf is not a trigger", g.Stack.Size())
	}
	var elves []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Elf" && c.IsToken() {
			elves = append(elves, c)
		}
	}
	if len(elves) != 1 {
		t.Fatalf("%d Elf tokens as the game begins, want 1", len(elves))
	}
	e := elves[0]
	if e.Controller != me.ID || e.Power != 1 || e.Toughness != 1 || !e.HasColor("G") || len(e.Colors) != 1 || !e.HasSubtype("Elf") {
		t.Fatalf("the Elf is %+v", e)
	}
	// It taps for {G} once it can (no summoning sickness on its owner's
	// first turn only if it was there since the turn began: it was).
	for g.Seats[g.Turn.ActiveSeat].ID != me.ID {
		effectstest.EndTurn(t, g)
	}
	effectstest.ActivateManaFor(t, g, me.ID, e.InstanceID, 0, game.ManaAbilityParams{})
	if got := me.ManaPool.Total(); got != 1 {
		t.Errorf("pool %d after tapping the Elf, want 1", got)
	}
	_ = uuid.Nil
}
