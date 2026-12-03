package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const gap7F073Crafter = "d3c5b218-a00b-4530-a88c-60a2aa83137b"

func TestGap7F073EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F073Crafter: "The Crafter",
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

func gap7F073Count(g *game.Game, who uuid.UUID, name string) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == who && c.Name == name {
			n++
		}
	}
	return n
}

func TestGap7F073CrafterMakesTwoScrapWhenItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.CastCatalogSpell(t, g, "The Crafter", "Legendary Artifact Creature — Human", gap7F073Crafter, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := gap7F073Count(g, me.ID, "Scrap"); got != 2 {
		t.Fatalf("%d Scrap tokens after The Crafter entered, want 2", got)
	}
}

func TestGap7F073CrafterSacrificesAnArtifactForBling(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	crafter := effectstest.PushCatalogPermanent(g, me.ID, "The Crafter", "Legendary Artifact Creature — Human", gap7F073Crafter, false)
	trinket := effectstest.PushCatalogPermanent(g, me.ID, "Trinket", "Artifact", "", false)
	if err := g.ActivateCatalogAbility(me.ID, crafter, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{trinket}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := gap7F073Count(g, me.ID, "Trinket"); got != 0 {
		t.Errorf("the sacrificed artifact is still on the battlefield")
	}
	if got := gap7F073Count(g, me.ID, "Bling"); got != 1 {
		t.Fatalf("%d Bling tokens, want 1", got)
	}
	// A second activation is refused: The Crafter is tapped.
	if err := g.ActivateCatalogAbility(me.ID, crafter, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("activated while tapped")
	}
}

func TestGap7F073CrafterRefusesAnIllegalSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	crafter := effectstest.PushCatalogPermanent(g, me.ID, "The Crafter", "Legendary Artifact Creature — Human", gap7F073Crafter, false)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	if err := g.ActivateCatalogAbility(me.ID, crafter, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("a nonartifact paid the sacrifice")
	}
}

const (
	gap7F073Duke  = "98d7a603-e9df-47fc-921c-974e29c5af8b"
	gap7F073Curve = "6ca5b1e3-4fb3-4438-839b-e1b680aee108"
)

func TestGap7F073DukeAndCurveKeeperAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F073Duke:  "The Duke of Midrange",
		gap7F073Curve: "The Curve Keeper",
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

func gap7F073Mv(g *game.Game, who uuid.UUID, name, typeLine, cost string, p, tt int) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost,
		Power: p, Toughness: tt, Owner: who, Controller: who})
	return id
}

func TestGap7F073CurveKeeperCountsTheLongestRunOfManaValues(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	keeper := effectstest.PushCatalogPermanent(g, me.ID, "The Curve Keeper", "Legendary Creature — Human Soldier", gap7F073Curve, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == keeper {
				g.Battlefield.Cards[i].ManaCost, g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = "{4}{W}{W}", 3, 3
			}
		}
	})
	power := func() int { g.BumpLayerVersionForTest(); p, _ := effectstest.EffectivePTOf(t, g, keeper); return p }
	// Alone: a run of one (mana value 6).
	if got := power(); got != 4 {
		t.Fatalf("power %d with a run of 1, want 3 + 1", got)
	}
	// 3, 4, 5 and a 6 from the Keeper: a run of four (3-6).
	g.WithWriteLock(func() {
		gap7F073Mv(g, me.ID, "Three", "Artifact", "{3}", 0, 0)
		gap7F073Mv(g, me.ID, "Four", "Enchantment", "{4}", 0, 0)
		gap7F073Mv(g, me.ID, "Five", "Artifact", "{5}", 0, 0)
		gap7F073Mv(g, me.ID, "Land", "Land", "", 0, 0)
		gap7F073Mv(g, opp.ID, "Theirs", "Artifact", "{2}", 0, 0) // not yours
	})
	if got := power(); got != 7 {
		t.Fatalf("power %d with 3, 4, 5 and 6, want 3 + 4", got)
	}
	// A token never counts, and a gap splits the curve: without the 4, the
	// longest run is 5-6.
	g.WithWriteLock(func() {
		gap7F073Mv(g, me.ID, "Token Four", "Token Artifact", "{4}", 0, 0)
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Four" {
				g.Battlefield.Cards[i].ManaCost = "{8}"
			}
		}
	})
	if got := power(); got != 5 {
		t.Fatalf("power %d with 3, 5, 6 and 8, want 3 + 2", got)
	}
}

func TestGap7F073DukeOfMidrangeSizeFollowsGraveyardCardTypes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	duke := effectstest.PushCatalogPermanent(g, me.ID, "The Duke of Midrange", "Legendary Creature — Lhurgoyf Wizard", gap7F073Duke, false)
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.EffectivePTOf(t, g, duke); p != 0 || tt != 1 {
		t.Fatalf("%d/%d with empty graveyards, want 0/1", p, tt)
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bolt", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	g.Seats[1].Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Ring", TypeLine: "Artifact", Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.EffectivePTOf(t, g, duke); p != 3 || tt != 4 {
		t.Fatalf("%d/%d with three card types, want 3/4", p, tt)
	}
}

func TestGap7F073DukeOfMidrangeCastsAFreeCopyOfLightningBolt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.CastCatalogSpell(t, g, "The Duke of Midrange", "Legendary Creature — Lhurgoyf Wizard", gap7F073Duke, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestOptionPickFor(g, me.ID)
	if pick == nil || len(pick.PickOptions) != 3 {
		t.Fatalf("the Duke's prompt offers %+v, want Thoughtseize, Lightning Bolt and Abrupt Decay", pick)
	}
	effectstest.BlbSTPickOption(t, g, me.ID, "Lightning Bolt")
	c := effectstest.ResolutionCastOfferFor(g, me.ID)
	if c == nil || len(c.DiscardOptions) != 1 {
		t.Fatalf("no single-copy offer: %+v", c)
	}
	before := opp.Life
	err := effectstest.CastThroughResolutionCast(t, g, me.ID, c.DiscardOptions[0], game.CastSpellParams{
		FromZone: string(game.ZoneOutside),
		Targets:  []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	})
	if err != nil {
		t.Fatalf("cast the copy for free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != before-3 {
		t.Errorf("opponent at %d, want %d after the free Lightning Bolt copy", opp.Life, before-3)
	}
}
