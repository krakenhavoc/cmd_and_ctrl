package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// oathbreaker_cost_return_test.go: rule 906.10 for a COST (#8655, ADR
// 0249 §9). "If an Oathbreaker would be exiled from anywhere or put into
// its owner's hand, graveyard, or library from anywhere, its owner may put
// it into the command zone instead." A cost that sacrifices, discards or
// exiles the Oathbreaker asks before anything is paid (the #1397 path), so
// on a yes it never reaches the graveyard, and a no is not asked again by
// CR 903.9a afterwards.

// walkerCostSpec admits a planeswalker you control: the Oathbreaker.
func walkerCostSpec() *TargetSpec {
	return &TargetSpec{
		Mode:  "permanent",
		Label: "a planeswalker you control",
		Zones: []ZoneKind{ZoneBattlefield},
		CardOK: func(_ *Game, _ uuid.UUID, c Card, _ ZoneKind) bool {
			return c.IsPlaneswalker()
		},
		Min: 1, Max: 1,
	}
}

// assertNoCommanderReturnAsked fails if CR 903.9a's after-the-move
// question is open, or opens on the next state-based check.
func assertNoCommanderReturnAsked(t *testing.T, g *Game) {
	t.Helper()
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	if g.commanderReturnOpenLocked() {
		t.Error("CR 903.9a asked after rule 906.10 was answered before the payment")
	}
}

// A sacrifice cost (Viscera Seer's "Sacrifice a creature", here any
// planeswalker) asks the Oathbreaker's owner first. Nothing is paid until
// they answer, and the answer lands it where it says.
func TestOathbreakerSacrificedForACostIsAskedFirst(t *testing.T) {
	for _, apply := range []bool{true, false} {
		name := "decline"
		if apply {
			name = "accept"
		}
		t.Run(name, func(t *testing.T) {
			g, me, id := oathbreakerOnBattlefield(t)
			outlet := abilitySource(g, me, AbilityCost{SacrificeOther: walkerCostSpec()})
			if err := g.ActivateCatalogAbility(me.ID, outlet, 0, ActivateAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err != nil {
				t.Fatalf("announce: %v", err)
			}
			if !g.Battlefield.Contains(id) || len(g.StackMeta) != 0 {
				t.Fatal("the sacrifice was paid before the Oathbreaker's owner was asked (906.10 is a replacement)")
			}
			c := parkedCostPrompt(t, g, me.ID, id)
			if got := c.CommanderHeadedFor(); got != ZoneGraveyard {
				t.Errorf("CommanderHeadedFor() = %q, want the graveyard", got)
			}
			if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
				t.Fatalf("answer: %v", err)
			}
			if len(g.StackMeta) != 1 {
				t.Fatalf("StackMeta = %d after the answer, want the one ability", len(g.StackMeta))
			}
			if apply {
				assertOnlyIn(t, id, me.Command, me.Graveyard, g.Battlefield)
			} else {
				assertOnlyIn(t, id, me.Graveyard, me.Command, g.Battlefield)
			}
			assertNoCommanderReturnAsked(t, g)
		})
	}
}

// A discard cost (Thrill of Possibility) asks first too, with the
// Oathbreaker in its owner's hand.
func TestOathbreakerDiscardedForACostIsAskedFirst(t *testing.T) {
	const oracle = "test-thrill-8655"
	withCatalogAdditionalCost(t, func(id string) *AdditionalCost {
		if id == oracle {
			return &AdditionalCost{DiscardCards: 1, Label: "Discard a card"}
		}
		return nil
	})
	for _, apply := range []bool{true, false} {
		name := "decline"
		if apply {
			name = "accept"
		}
		t.Run(name, func(t *testing.T) {
			g := newOathbreakerTable(t)
			me := g.Seats[0]
			spell, _ := thrillInHand(t, g, me, oracle, 0)
			ob, _ := commandCards(t, me)
			id := ob.InstanceID
			g.WithWriteLock(func() {
				if _, err := MoveCard(me.Command, me.Hand, id); err != nil {
					t.Fatal(err)
				}
			})
			if err := g.CastSpell(me.ID, spell, CastSpellParams{DiscardIDs: []uuid.UUID{id}}); err != nil {
				t.Fatalf("CastSpell: %v", err)
			}
			if g.Stack.Contains(spell) || !me.Hand.Contains(id) {
				t.Fatal("the discard was paid before the Oathbreaker's owner was asked")
			}
			c := parkedCostPrompt(t, g, me.ID, id)
			if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
				t.Fatalf("answer: %v", err)
			}
			if !g.Stack.Contains(spell) {
				t.Fatal("the spell was not cast after the answer")
			}
			if apply {
				assertOnlyIn(t, id, me.Command, me.Graveyard, me.Hand)
			} else {
				assertOnlyIn(t, id, me.Graveyard, me.Command, me.Hand)
			}
			assertNoCommanderReturnAsked(t, g)
		})
	}
}

// A card that is not the Oathbreaker is paid as before, unasked; so is the
// signature spell, whose own return is mandatory (906.12).
func TestOathbreakerCostAsksOnlyForTheOathbreaker(t *testing.T) {
	g, me, _ := oathbreakerOnBattlefield(t)
	other := seedCostCard(g.Battlefield, me.ID, me.ID, false, func(c *Card) {
		c.TypeLine = "Legendary Planeswalker — Test"
		c.Power, c.Toughness = 0, 0
		c.Counters = map[string]int{"loyalty": 3}
	})
	outlet := abilitySource(g, me, AbilityCost{SacrificeOther: walkerCostSpec()})
	if err := g.ActivateCatalogAbility(me.ID, outlet, 0, ActivateAbilityParams{SacrificeIDs: []uuid.UUID{other}}); err != nil {
		t.Fatalf("announce: %v", err)
	}
	if pendingChoiceOfKind(g, PendingChoiceOptionalReplacement) != nil {
		t.Fatal("a cost asked rule 906.10 about a card that is not an Oathbreaker")
	}
	assertOnlyIn(t, other, me.Graveyard, g.Battlefield)
}

// altarOutlet is an Ashnod's Altar-shaped mana ability that sacrifices a
// planeswalker you control for {C}{C}.
func altarOutlet(g *Game, me *Player) uuid.UUID {
	return manaSource(g, me, ManaAbilityShape{
		SacrificeOther: walkerCostSpec(),
		Produced:       "{C}{C}",
		Label:          "Sacrifice a planeswalker: Add {C}{C}",
	})
}

// A mana ability activated directly (#8675, Ashnod's Altar) asks first too:
// nothing is paid and no mana is added until the owner answers, and the
// answer activates it again, with the Oathbreaker landing where it says.
func TestOathbreakerSacrificedToAManaAbilityIsAskedFirst(t *testing.T) {
	for _, apply := range []bool{true, false} {
		name := "decline"
		if apply {
			name = "accept"
		}
		t.Run(name, func(t *testing.T) {
			g, me, id := oathbreakerOnBattlefield(t)
			altar := altarOutlet(g, me)
			before := me.ManaPool.Total()
			if err := g.ActivateManaAbility(me.ID, altar, 0, ManaAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err != nil {
				t.Fatalf("activate: %v", err)
			}
			if !g.Battlefield.Contains(id) || me.ManaPool.Total() != before {
				t.Fatal("the mana ability was paid before the Oathbreaker's owner was asked (906.10 is a replacement)")
			}
			c := parkedCostPrompt(t, g, me.ID, id)
			if got := c.CommanderHeadedFor(); got != ZoneGraveyard {
				t.Errorf("CommanderHeadedFor() = %q, want the graveyard", got)
			}
			if err := g.ResolveOptionalReplacement(c.ID, me.ID, apply); err != nil {
				t.Fatalf("answer: %v", err)
			}
			if got := me.ManaPool.Total() - before; got != 2 {
				t.Fatalf("mana added after the answer = %d, want {C}{C}", got)
			}
			if apply {
				assertOnlyIn(t, id, me.Command, me.Graveyard, g.Battlefield)
			} else {
				assertOnlyIn(t, id, me.Graveyard, me.Command, g.Battlefield)
			}
			assertNoCommanderReturnAsked(t, g)
		})
	}
}

// A mana ability that exiles the Oathbreaker as its cost (Food Chain's
// "Exile a creature you control", here any planeswalker) asks first too,
// headed for exile.
func TestOathbreakerExiledToAManaAbilityIsAskedFirst(t *testing.T) {
	g, me, id := oathbreakerOnBattlefield(t)
	chain := manaSource(g, me, ManaAbilityShape{
		ExilePermanents: &ExilePermanentsCost{Count: 1, CardType: "planeswalker"},
		Produced:        "{C}",
		Label:           "Exile a planeswalker you control: Add {C}",
	})
	if err := g.ActivateManaAbility(me.ID, chain, 0, ManaAbilityParams{ExilePermanentIDs: []uuid.UUID{id}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	c := parkedCostPrompt(t, g, me.ID, id)
	if got := c.CommanderHeadedFor(); got != ZoneExile {
		t.Errorf("CommanderHeadedFor() = %q, want exile", got)
	}
	if err := g.ResolveOptionalReplacement(c.ID, me.ID, true); err != nil {
		t.Fatalf("answer: %v", err)
	}
	assertOnlyIn(t, id, me.Command, g.Exile, g.Battlefield)
	assertNoCommanderReturnAsked(t, g)
}

// A mana ability activated while a prompt is open (mana tapped to answer a
// "pay {1}", or an effect's "add mana from each land") can't park: its mana
// is wanted now (CR 605.3a) and there is no announcement of its own to make
// again. The Oathbreaker lands first and CR 903.9a asks afterwards. This
// pins the one fallback ADR 0249 §9 names.
func TestOathbreakerPaidToAManaAbilityInsideAResolutionIsOfferedAfterwards(t *testing.T) {
	g, me, id := oathbreakerOnBattlefield(t)
	altar := altarOutlet(g, me)
	g.WithWriteLock(func() { g.resolutionDepth++ })
	err := g.ActivateManaAbility(me.ID, altar, 0, ManaAbilityParams{SacrificeIDs: []uuid.UUID{id}})
	g.WithWriteLock(func() { g.resolutionDepth-- })
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	if pendingChoiceOfKind(g, PendingChoiceOptionalReplacement) != nil {
		t.Fatal("a mana ability inside a resolution parked on rule 906.10")
	}
	assertOnlyIn(t, id, me.Graveyard, me.Command, g.Battlefield)
	g.WithWriteLock(func() { g.runStateChecksLocked() })
	answerCommanderReturn(t, g, me, id, true)
	assertOnlyIn(t, id, me.Command, me.Graveyard, g.Battlefield)
}

// At a Commander table a mana ability's sacrifice is unchanged (ADR 0115):
// the commander is paid at once and CR 903.9a asks afterwards.
func TestCommanderSacrificedToAManaAbilityIsStillOfferedAfterwards(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	id := seatCommander(t, g.Battlefield, me)
	altar := manaSource(g, me, ManaAbilityShape{
		SacrificeOther: creatureCostSpec(),
		Produced:       "{C}{C}",
		Label:          "Sacrifice a creature: Add {C}{C}",
	})
	before := me.ManaPool.Total()
	if err := g.ActivateManaAbility(me.ID, altar, 0, ManaAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if pendingChoiceOfKind(g, PendingChoiceOptionalReplacement) != nil {
		t.Fatal("a Commander table asked before a mana ability's sacrifice")
	}
	if got := me.ManaPool.Total() - before; got != 2 {
		t.Fatalf("mana added = %d, want {C}{C} at once", got)
	}
	assertOnlyIn(t, id, me.Graveyard, me.Command, g.Battlefield)
	answerCommanderReturn(t, g, me, id, true)
	assertOnlyIn(t, id, me.Command, me.Graveyard, g.Battlefield)
}

// A parked mana activation survives a snapshot (#8675): the frame is written
// as parked.mana, restored, and the answer on the restored table activates
// the ability, with the Oathbreaker going home.
func TestOathbreakerParkedManaActivationSurvivesARestore(t *testing.T) {
	g, me, id := oathbreakerOnBattlefield(t)
	altar := altarOutlet(g, me)
	if err := g.ActivateManaAbility(me.ID, altar, 0, ManaAbilityParams{SacrificeIDs: []uuid.UUID{id}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	parkedCostPrompt(t, g, me.ID, id)
	snap, restored := roundTrip(t, g)
	if len(snap.PendingChoices) != 1 || snap.PendingChoices[0].Parked == nil || snap.PendingChoices[0].Parked.Mana == nil {
		t.Fatalf("the parked mana activation was not written as parked.mana: %+v", snap.PendingChoices)
	}
	if p := snap.PendingChoices[0].Parked; p.Activation || p.Activate != nil || p.Cast != nil {
		t.Errorf("parked.mana carries another announcement's params: %+v", p)
	}
	rme := restored.playerByIDLocked(me.ID)
	c := parkedCostPrompt(t, restored, me.ID, id)
	f := c.costCommanderResume.announcement
	if !f.mana || f.cardID != altar || f.index != 0 || len(f.manaParams.SacrificeIDs) != 1 || f.manaParams.SacrificeIDs[0] != id {
		t.Fatalf("restored frame = %+v, want the Altar's activation", f)
	}
	// The test Altar's mana row is a test-built shape, not a catalog row,
	// so give the restored copy the same row the live one had.
	restored.WithWriteLock(func() {
		if a := restored.findCardByIDLocked(altar); a != nil && len(a.ManaAbilities) == 0 {
			a.ManaAbilities = []ManaAbilityShape{{SacrificeOther: walkerCostSpec(), Produced: "{C}{C}", Label: "Sacrifice a planeswalker: Add {C}{C}"}}
		}
	})
	before := rme.ManaPool.Total()
	if err := restored.ResolveOptionalReplacement(c.ID, me.ID, true); err != nil {
		t.Fatalf("answer on the restored table: %v", err)
	}
	if got := rme.ManaPool.Total() - before; got != 2 {
		t.Fatalf("mana added on the restored table = %d, want {C}{C}", got)
	}
	assertOnlyIn(t, id, rme.Command, rme.Graveyard, restored.Battlefield)
}

// ManaAnnounce carries every field a re-run reads.
func TestManaAnnounceRoundTrip(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	branch := 1
	in := ManaAbilityParams{
		Ref: "own:0", SacrificeIDs: []uuid.UUID{a}, ExilePermanentIDs: []uuid.UUID{b},
		Colors: []string{"R"}, XValue: 2, CostBranch: &branch, ChosenPlayer: b,
		commanderAnswers: map[uuid.UUID]bool{a: true},
	}
	if out := newManaAnnounce(in).params(); !reflect.DeepEqual(in, out) {
		t.Fatalf("round trip:\n got %+v\nwant %+v", out, in)
	}
}
