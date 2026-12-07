package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_24_augment_test.go — GAP8 batch g040 (seam S8-24, #6479):
// Steam-Powered and Zombified, the augment cards whose incomplete ability
// is an activated one, and Zombified's combine from the graveyard. Gnome-
// Made Engine is the host: its enters effect makes a Gnome, so the
// combined activated ability is seen as a token.

const (
	s824Steam  = "7ddc0b0a-75f6-413c-8bcc-c7a1bccb1c2f"
	s824Zombie = "54250eb8-6e77-437e-b8af-94690352c8d9"
)

func TestS824CardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{s824Steam: "Steam-Powered", s824Zombie: "Zombified"} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v (registered %v)", name, spec, ok)
			continue
		}
		if spec.AugmentActivated == nil || spec.AugmentTrigger != nil || spec.AugmentText == "" {
			t.Errorf("%s: an incomplete activated ability, got %+v", name, spec)
		}
	}
}

func s824Card(p *game.Player, name, typeLine, oracle string, colors []string, power, toughness int) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle, Colors: colors,
		Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID}
}

// s824RowIndex is the index of the combined creature's activated ability
// whose label contains `part`.
func s824RowIndex(t *testing.T, g *game.Game, id uuid.UUID, part string) int {
	t.Helper()
	c := effectstest.FindBattlefieldCardForTest(g, id)
	if c == nil {
		t.Fatal("the combined creature is gone")
	}
	var labels []string
	for i, a := range game.ActivatedAbilitiesForCard(*c) {
		if strings.Contains(a.Label, part) {
			return i
		}
		labels = append(labels, a.Label)
	}
	t.Fatalf("no activated ability with %q; have %q", part, labels)
	return -1
}

func TestS824SteamPoweredMakesTheHostsEffectAnActivatedAbility(t *testing.T) {
	g, me, _ := s709Table(t)
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	aug := s824Card(me, "Steam-Powered", "Artifact Creature — Construct", s824Steam, nil, 0, 4)
	me.Hand.PushTop(aug)
	s709Give(g, me, "C", "C", "C", "C")
	s709Augment(t, g, me, aug.InstanceID, engine)

	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c == nil || c.Name != "Steam-PoweredGnome-Made Engine" {
		t.Fatalf("combined creature %+v", c)
	}
	if p, tt := effectstest.EffectivePower(t, g, engine), effectstest.EffectiveToughness(t, g, engine); p != 2 || tt != 6 {
		t.Errorf("combined P/T %d/%d, want 2/6", p, tt)
	}
	if game.IsHostPtr(c) {
		t.Error("the combined creature is still a host")
	}
	idx := s824RowIndex(t, g, engine, "{5}:")
	// Not enough mana: refused, nothing made.
	s709Give(g, me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, engine, idx, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with four mana")
	}
	s709Give(g, me, "C")
	for n := 1; n <= 2; n++ {
		if err := g.ActivateCatalogAbility(me.ID, engine, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activation %d: %v", n, err)
		}
		f154Run(t, g, me, uuid.Nil)
		if got := f154Gnomes(g, me); got != n {
			t.Fatalf("after activation %d: %d Gnomes, want %d", n, got, n)
		}
		s709Give(g, me, "C", "C", "C", "C", "C")
	}
}

func TestS824ZombifiedCombinesFromTheGraveyard(t *testing.T) {
	g, me, _ := s709Table(t)
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	zomb := s824Card(me, "Zombified", "Creature — Zombie", s824Zombie, []string{"B"}, 2, 2)
	me.Graveyard.PushTop(zomb)
	s709Give(g, me, "B", "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, zomb.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(engine)}); err != nil {
		t.Fatalf("combine from the graveyard: %v", err)
	}
	effectstest.ResolveTopOfStack(t, g)
	if me.Graveyard.Contains(zomb.InstanceID) {
		t.Fatal("Zombified is still in the graveyard")
	}
	c := effectstest.FindBattlefieldCardForTest(g, engine)
	if c == nil || c.Name != "ZombifiedGnome-Made Engine" || !c.HasSubtype("Zombie") {
		t.Fatalf("combined creature %+v", c)
	}
	if p, tt := effectstest.EffectivePower(t, g, engine), effectstest.EffectiveToughness(t, g, engine); p != 4 || tt != 4 {
		t.Errorf("combined P/T %d/%d, want 4/4", p, tt)
	}

	idx := s824RowIndex(t, g, engine, "Exile a creature card from your graveyard:")
	// No creature card in the graveyard: the cost can't be paid.
	land := s824Card(me, "Swamp", "Basic Land — Swamp", "", nil, 0, 0)
	me.Graveyard.PushTop(land)
	s709Give(g, me, "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, engine, idx, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{land.InstanceID}}); err == nil {
		t.Fatal("exiled a land card to pay for a creature card")
	}
	corpse := s824Card(me, "Corpse", "Creature — Bear", "", []string{"G"}, 2, 2)
	me.Graveyard.PushTop(corpse)
	if err := g.ActivateCatalogAbility(me.ID, engine, idx, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{corpse.InstanceID}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.Graveyard.Contains(corpse.InstanceID) {
		t.Error("the creature card was not exiled to pay the cost")
	}
	f154Run(t, g, me, uuid.Nil)
	if got := f154Gnomes(g, me); got != 1 {
		t.Fatalf("%d Gnomes, want 1", got)
	}
}

func TestS824ZombifiedGraveyardCombineNeedsTheCardStillThere(t *testing.T) {
	g, me, _ := s709Table(t)
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	zomb := s824Card(me, "Zombified", "Creature — Zombie", s824Zombie, []string{"B"}, 2, 2)
	me.Graveyard.PushTop(zomb)
	s709Give(g, me, "B", "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, zomb.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(engine)}); err != nil {
		t.Fatalf("combine from the graveyard: %v", err)
	}
	// The card leaves the graveyard in response.
	g.WithWriteLock(func() {
		if _, err := game.MoveCard(me.Graveyard, me.Hand, zomb.InstanceID); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.ResolveTopOfStack(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, engine); c == nil || c.Name != "Gnome-Made Engine" {
		t.Fatalf("the host combined with a card that left the graveyard: %+v", c)
	}
	if !me.Hand.Contains(zomb.InstanceID) {
		t.Error("the card was taken from the hand")
	}
}

func TestS824ZombifiedGraveyardCombineIsNotFromTheHand(t *testing.T) {
	g, me, _ := s709Table(t)
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	zomb := s824Card(me, "Zombified", "Creature — Zombie", s824Zombie, []string{"B"}, 2, 2)
	me.Hand.PushTop(zomb)
	s709Give(g, me, "B", "B", "B", "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, zomb.InstanceID, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(engine)}); err == nil {
		t.Fatal("the graveyard ability was activated from the hand")
	}
}

// The combined activated ability waiting on the stack is restored strictly
// through JSON, as a deploy restores it, and resolves in the restored game:
// its row is named by the augment part key, so it needs no new effect key.
func TestS824CombinedActivatedAbilityRestoresFromTheStack(t *testing.T) {
	g, me, _ := s709Table(t)
	engine := s709OnBattlefield(g, me.ID, f154EngineCard())
	aug := s824Card(me, "Steam-Powered", "Artifact Creature — Construct", s824Steam, nil, 0, 4)
	me.Hand.PushTop(aug)
	s709Give(g, me, "C", "C", "C", "C")
	s709Augment(t, g, me, aug.InstanceID, engine)
	idx := s824RowIndex(t, g, engine, "{5}:")
	s709Give(g, me, "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, engine, idx, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatal(err)
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d items on the stack, want the activated ability", len(g.StackMeta))
	}
	restored := effectstest.RestoreThroughJSON(t, g)
	rme := restored.Seats[restored.Turn.ActiveSeat]
	f154Run(t, restored, rme, uuid.Nil)
	if got := f154Gnomes(restored, rme); got != 1 {
		t.Fatalf("restored game: %d Gnomes, want 1", got)
	}
}
