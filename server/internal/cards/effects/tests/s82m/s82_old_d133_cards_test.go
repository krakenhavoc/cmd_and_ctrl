package testss82m

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d133_cards_test.go — Mystery Booster 2 playtest cards, gap batch d133
// (#5465). Every test plays the real catalog entry through the engine.

const (
	oldD133FetchingGarden     = "ac155543-2535-4885-a0cb-0febac869e55"
	oldD133ForsakenCrossroads = "c70598e1-30c6-4f92-a265-34a7a73bc2b8"
)

func TestOldD133CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldD133FetchingGarden:     "Fetching Garden",
		oldD133ForsakenCrossroads: "Forsaken Crossroads",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldD133FetchingGardenEntersTappedWhenPlayedFromHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.B31PlayLand(t, g, "Fetching Garden", "Land — Forest Plains", oldD133FetchingGarden)
	if !effectstest.B31Tapped(t, g, id) {
		t.Error("Fetching Garden played from hand entered untapped")
	}
}

func TestOldD133FetchingGardenEntersUntappedWhenPutOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	// A land moved from the hand by an effect was not played (CR 305.1).
	id := effectstest.EnterFromHand(t, g, me.ID, "Fetching Garden", "Land — Forest Plains", oldD133FetchingGarden)
	if effectstest.B31Tapped(t, g, id) {
		t.Error("a Fetching Garden an effect put onto the battlefield entered tapped")
	}
}

func TestOldD133FetchingGardenTapsForGreenOrWhite(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.SeedPermanentWithOracle(g, me.ID, "Fetching Garden", "Land — Forest Plains", oldD133FetchingGarden)
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("{T}: Add {G} or {W}: %v", err)
	}
	pick := effectstest.PendingOfKind(g, game.PendingChoiceMana)
	if pick == nil {
		t.Fatal("no mana_pick; a two-colour pipe must ask which colour")
	}
	got := map[string]bool{}
	for _, c := range pick.ColorOptions {
		got[c] = true
	}
	if len(pick.ColorOptions) != 2 || !got["G"] || !got["W"] {
		t.Errorf("colour options %v, want G and W", pick.ColorOptions)
	}
}

func oldD133PlayCrossroads(t *testing.T, g *game.Game) (me *game.Player, id game.Card) {
	t.Helper()
	me = g.Seats[g.Turn.ActiveSeat]
	cid := effectstest.B31PlayLand(t, g, "Forsaken Crossroads", "Land", oldD133ForsakenCrossroads)
	effectstest.AnswerColor(t, g, me.ID, "R")
	c, _ := effectstest.BattlefieldCard(g, cid)
	return me, c
}

func TestOldD133ForsakenCrossroadsStartingPlayerScries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.WithWriteLock(func() { g.StartingSeat = g.Turn.ActiveSeat })
	me, c := oldD133PlayCrossroads(t, g)
	if !c.Tapped {
		t.Error("Forsaken Crossroads entered untapped")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceScry, me.ID) == nil {
		t.Errorf("the starting player was not asked to scry: %+v", g.PendingChoices)
	}
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceConfirm) != nil {
		t.Error("the starting player was offered the untap")
	}
}

func TestOldD133ForsakenCrossroadsOtherPlayerMayUntapInsteadOfScrying(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.WithWriteLock(func() { g.StartingSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats) })
	me, c := oldD133PlayCrossroads(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, me, true)
	got, _ := effectstest.BattlefieldCard(g, c.InstanceID)
	if got.Tapped {
		t.Error("Forsaken Crossroads stayed tapped after untapping it instead")
	}
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceScry, me.ID) != nil {
		t.Error("the player who untapped it instead also scried")
	}
}

func TestOldD133ForsakenCrossroadsOtherPlayerDecliningScries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	g.WithWriteLock(func() { g.StartingSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats) })
	me, c := oldD133PlayCrossroads(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerConfirmFor(t, g, me, false)
	got, _ := effectstest.BattlefieldCard(g, c.InstanceID)
	if !got.Tapped {
		t.Error("Forsaken Crossroads untapped though the player declined")
	}
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceScry, me.ID) == nil {
		t.Error("declining the untap did not scry 1")
	}
}

func TestOldD133ForsakenCrossroadsMakesTheChosenColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	id := effectstest.PushChosenColorPermanent(t, g, me.ID, "Forsaken Crossroads", "Land", oldD133ForsakenCrossroads, "R")
	if err := g.ActivateManaAbility(me.ID, id, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("{T}: Add one mana of the chosen color: %v", err)
	}
	if got := effectstest.PoolColors(me); len(got) != 1 || got[0] != "R" {
		t.Errorf("pool = %v, want {R}", got)
	}
}
