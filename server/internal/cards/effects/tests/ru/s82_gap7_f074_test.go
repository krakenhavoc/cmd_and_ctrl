package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap7F074Place      = "95f1d111-3798-488a-9589-134cf76783cf"
	gap7F074Juggernaut = "539c5bb8-d5d0-4901-a45b-594514948be6"
	gap7F074IceDancer  = "f713356f-2b5e-47e7-8488-a79cd7c9e505"
	gap7F074Juzam      = "06d0cb93-82ea-4868-bfd4-3e2835dcd94e"
)

func TestGap7F074EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F074Place:      "The Forgotten Place",
		gap7F074Juggernaut: "The Great Juggernaut",
		gap7F074IceDancer:  "The Ice Dancer",
		gap7F074Juzam:      "The Juzam Master",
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

func TestGap7F074ForgottenPlaceEntersTappedAndDrawsPerLocusOrSphere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	land := effectstest.PlayLandFromHand(t, g, "The Forgotten Place", gap7F074Place)
	if tapped, found := effectstest.BattlefieldCardTapped(g, land); !found || !tapped {
		t.Fatalf("tapped=%v found=%v, want it to enter tapped", tapped, found)
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == land {
				g.Battlefield.Cards[i].Tapped = false
				g.Battlefield.Cards[i].TypeLine = "Land — Locus Sphere"
			}
		}
	})
	effectstest.SeedCheapLibrary(g, me, 8)
	for _, tl := range []string{"Land — Locus", "Artifact — Sphere", "Land — Locus Sphere", "Creature — Bear"} {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: tl, TypeLine: tl, Owner: me.ID, Controller: me.ID})
	}
	effectstest.B06AddMana(me, "G")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated with one mana")
	}
	effectstest.B06AddMana(me, "G")
	hand := len(me.Hand.Cards)
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	// Three in the graveyard (Locus, Sphere, Locus Sphere) plus The Forgotten Place itself.
	if got := len(me.Hand.Cards) - hand; got != 4 {
		t.Errorf("drew %d cards, want 4", got)
	}
}

func TestGap7F074GreatJuggernautSacrificedUnlessYouDiscard(t *testing.T) {
	for _, tc := range []struct {
		name    string
		discard bool
		kept    bool
	}{{"discard", true, true}, {"decline", false, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		jug := effectstest.PushCatalogPermanent(g, me.ID, "The Great Juggernaut", "Legendary Artifact Creature — Juggernaut", gap7F074Juggernaut, false)
		spare := effectstest.B13HandCard(me, "Spare", "Sorcery", "")
		effectstest.SeedCheapLibrary(g, me, 5)
		effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePayUnless, me.ID)
		if c == nil {
			t.Fatalf("%s: no discard-or-sacrifice prompt", tc.name)
		}
		if tc.discard {
			if err := g.ResolvePayUnlessWithCards(c.ID, me.ID, true, []uuid.UUID{spare}); err != nil {
				t.Fatalf("%s: discard: %v", tc.name, err)
			}
		} else if err := g.ResolvePayUnless(c.ID, me.ID, false); err != nil {
			t.Fatalf("%s: decline: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(jug); got != tc.kept {
			t.Errorf("%s: on the battlefield = %v, want %v", tc.name, got, tc.kept)
		}
		if tc.discard && !me.Graveyard.Contains(spare) {
			t.Errorf("%s: the card was not discarded", tc.name)
		}
	}
}

func TestGap7F074GreatJuggernautAttackExilesTheTopCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	jug := effectstest.PushCatalogPermanent(g, me.ID, "The Great Juggernaut", "Legendary Artifact Creature — Juggernaut", gap7F074Juggernaut, false)
	effectstest.SeedCheapLibrary(g, me, 6)
	effectstest.Pr7bAttack(t, g, opp.ID, jug)
	if got := g.Exile.Size(); got != 1 {
		t.Fatalf("%d cards exiled by the attack trigger, want 1", got)
	}
	if got := me.Library.Size(); got != 5 {
		t.Errorf("library %d, want 5", got)
	}
}

func TestGap7F074JuzamMasterPumpsAndHurtsEveryCreatureOfYours(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	master := effectstest.PushCatalogPermanent(g, me.ID, "The Juzam Master", "Legendary Creature — Human Wizard", gap7F074Juzam, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	g.BumpLayerVersionForTest()
	if p, _ := effectstest.EffectivePTOf(t, g, bear); p != 3 {
		t.Errorf("my Bear has power %d, want 3", p)
	}
	if p, _ := effectstest.EffectivePTOf(t, g, theirs); p != 2 {
		t.Errorf("their Bear has power %d, want 2", p)
	}
	_ = master
	before := me.Life
	effectstest.AdvanceToStepOf(t, g, 0, game.StepUpkeep)
	for i := 0; i < 4; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if got := before - me.Life; got != 2 {
		t.Errorf("lost %d life at my upkeep, want 2 (one per creature)", got)
	}
}

func TestGap7F074IceDancerPaysAnUntapForFlyingAndLootsGold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	dancer := effectstest.PushCatalogPermanent(g, me.ID, "The Ice Dancer", "Legendary Creature — Human Athlete", gap7F074IceDancer, false)
	effectstest.B06AddMana(me, "R", "R")
	// {Q} needs a tapped Ice Dancer.
	if err := g.ActivateCatalogAbility(me.ID, dancer, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("paid {Q} with an untapped Ice Dancer")
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == dancer {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	if err := g.ActivateCatalogAbility(me.ID, dancer, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.EffectiveAbilitiesContain(t, g, dancer, "flying") {
		t.Error("no flying after the ability")
	}

	// Combat damage: a Gold token, then X = 2 artifact tokens (the Gold and one more).
	g2 := effectstest.NewCatalogGame(t)
	me2, opp2 := g2.Seats[0], g2.Seats[1]
	d2 := effectstest.PushCatalogPermanent(g2, me2.ID, "The Ice Dancer", "Legendary Creature — Human Athlete", gap7F074IceDancer, false)
	effectstest.PushCatalogPermanent(g2, me2.ID, "Scrap", "Token Artifact", "", false)
	effectstest.SeedCheapLibrary(g2, me2, 6)
	hand, life, oppLife := len(me2.Hand.Cards), me2.Life, opp2.Life
	effectstest.Pr7bAttack(t, g2, opp2.ID, d2)
	effectstest.AdvanceTo(t, g2, game.StepEndCombat)
	for i := 0; i < 6; i++ {
		effectstest.PassPriorityAroundTable(t, g2)
	}
	if got := effectstest.B27CountNamed(g2, me2.ID, "Gold"); got != 1 {
		t.Fatalf("%d Gold tokens, want 1", got)
	}
	if got := len(me2.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
	if got := me2.Life - life; got != 2 {
		t.Errorf("gained %d life, want 2", got)
	}
	// 1 combat damage (the pushed Ice Dancer is a 1/1) + 2 from the trigger (to each opponent).
	if got := oppLife - opp2.Life; got != 3 {
		t.Errorf("opponent lost %d, want 3 (1 combat + 2)", got)
	}
	_ = opp
}
