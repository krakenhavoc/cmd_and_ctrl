package testsu

import (
	"errors"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const dayPlannerOracle = "22f5e27d-dc22-4acc-9189-c00d912c49e8"
const dayPlannerAncientTomb = "23467047-6dba-4498-b783-1ebc4f74b8c2"
const dayPlannerEmperion = "bcd2f70c-36c2-44b2-9d4b-1000e9bb62b6"

func TestYawgmothsDayPlannerRegistered(t *testing.T) {
	effectstest.StdRegisteredFull(t, dayPlannerOracle, "Yawgmoth's Day Planner")
}

// Ordinary floating mana does not pay for a spell cast from the graveyard
// this way; the Day Planner's own mana (its ability cost 2 life) does, and
// the cast spell's card is exiled rather than put into the graveyard.
func TestYawgmothsDayPlannerOnlyLifeLossManaPaysGraveyardCasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	planner := effectstest.PushCatalogPermanent(g, me.ID, "Yawgmoth's Day Planner", "Artifact", dayPlannerOracle, false)
	shock := effectstest.GraveyardCardOf(g, me, "Grave Sorcery", "Sorcery", "{2}", "")
	effectstest.AdvanceToMain(t, g)

	effectstest.FloatMana(t, g, me, "{B}{B}")
	err := g.CastSpell(me.ID, shock, game.CastSpellParams{Strict: true, FromZone: "graveyard"})
	var short *game.InsufficientManaError
	if !errors.As(err, &short) {
		t.Fatalf("casting from the graveyard with ordinary mana: err = %v, want insufficient mana", err)
	}
	g.WithWriteLock(func() { g.Seats[0].ManaPool = nil })

	life := me.Life
	effectstest.ActivateManaFor(t, g, me.ID, planner, 0, game.ManaAbilityParams{})
	if me.Life != life-2 {
		t.Fatalf("life %d, want %d after paying 2", me.Life, life-2)
	}
	var tagged bool
	g.ReadSnapshot(func() {
		tagged = len(me.ManaPool) > 0 && me.ManaPool[0].LifeLoss
	})
	if !tagged {
		t.Fatal("the Day Planner's mana should be tagged as mana from an ability that caused its controller to lose life")
	}
	if err := g.CastSpell(me.ID, shock, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err != nil {
		t.Fatalf("casting from the graveyard with the Day Planner's mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.ReadSnapshot(func() {
		for _, c := range me.Graveyard.Cards {
			if c.InstanceID == shock {
				t.Error("the resolved sorcery should be exiled instead of going to the graveyard")
			}
		}
		found := false
		for _, c := range g.Exile.Cards {
			found = found || c.InstanceID == shock
		}
		if !found {
			t.Error("the resolved sorcery should be in exile")
		}
	})
}

// Ancient Tomb's {C}{C} costs its controller 2 life by damage, so it pays;
// a Forest's {G} does not. A hand cast is paid by any mana.
func TestYawgmothsDayPlannerDamageCountsAndHandCastsAreUnrestricted(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Yawgmoth's Day Planner", "Artifact", dayPlannerOracle, false)
	tomb := effectstest.PushCatalogPermanent(g, me.ID, "Ancient Tomb", "Land", dayPlannerAncientTomb, false)
	spell := effectstest.GraveyardCardOf(g, me, "Grave Sorcery", "Sorcery", "{2}", "")
	handSpell := effectstest.HandCardFull(me, "Hand Sorcery", "Sorcery", "{1}", "", nil)
	effectstest.AdvanceToMain(t, g)

	effectstest.FloatMana(t, g, me, "{G}")
	if err := g.CastSpell(me.ID, handSpell, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a hand cast is paid by any mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	effectstest.ActivateManaFor(t, g, me.ID, tomb, 0, game.ManaAbilityParams{})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "graveyard"}); err != nil {
		t.Fatalf("casting from the graveyard with Ancient Tomb's mana: %v", err)
	}
}

// The tag is measured per activation. Ancient Tomb's damage after earlier
// life loss this turn still tags its own mana; under Platinum Emperion
// ("Your life total can't change") the same damage loses no life, so its
// mana is not mana from an ability that caused you to lose life.
func TestYawgmothsDayPlannerTagIsTheActivationsOwnLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	tomb := effectstest.PushCatalogPermanent(g, me.ID, "Ancient Tomb", "Land", dayPlannerAncientTomb, false)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		_ = g.ChangePlayerLifeForEffect(tomb, me.ID, -1)
	})
	effectstest.ActivateManaFor(t, g, me.ID, tomb, 0, game.ManaAbilityParams{})
	g.ReadSnapshot(func() {
		if len(me.ManaPool) == 0 || !me.ManaPool[0].LifeLoss {
			t.Error("Ancient Tomb's mana should be tagged after its damage")
		}
	})

	g2 := effectstest.NewCatalogGame(t)
	me2 := g2.Seats[0]
	tomb2 := effectstest.PushCatalogPermanent(g2, me2.ID, "Ancient Tomb", "Land", dayPlannerAncientTomb, false)
	effectstest.PushCatalogPermanent(g2, me2.ID, "Platinum Emperion", "Artifact Creature — Golem", dayPlannerEmperion, false)
	effectstest.AdvanceToMain(t, g2)
	life := me2.Life
	effectstest.ActivateManaFor(t, g2, me2.ID, tomb2, 0, game.ManaAbilityParams{})
	g2.ReadSnapshot(func() {
		if me2.Life != life {
			t.Fatalf("life %d, want %d under Platinum Emperion", me2.Life, life)
		}
		if len(me2.ManaPool) == 0 {
			t.Fatal("Ancient Tomb should still add its mana")
		}
		for _, tok := range me2.ManaPool {
			if tok.LifeLoss {
				t.Error("no life was lost, so the mana must not be tagged")
			}
		}
	})
}

// The auto-tapper pays a graveyard cast this way from the sources whose
// ability loses life (the Day Planner itself), never from a Forest.
func TestYawgmothsDayPlannerAutoTapPlansOnlyLifeLosingSources(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	planner := effectstest.PushCatalogPermanent(g, me.ID, "Yawgmoth's Day Planner", "Artifact", dayPlannerOracle, false)
	forest := effectstest.FreeSpellPermanent(g, me.ID, "Forest", "Basic Land — Forest")
	spell := effectstest.GraveyardCardOf(g, me, "Grave Sorcery", "Sorcery", "{1}", "")
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "graveyard"}); err != nil {
		t.Fatalf("auto-tapped graveyard cast: %v", err)
	}
	g.ReadSnapshot(func() {
		p, _ := effectstest.BattlefieldCard(g, planner)
		f, _ := effectstest.BattlefieldCard(g, forest)
		if !p.Tapped {
			t.Error("the Day Planner should have been tapped to pay")
		}
		if f.Tapped {
			t.Error("the Forest's mana cannot pay a cast this way and should not be tapped")
		}
	})
}

// With only a Forest the auto-tapper finds no plan for the graveyard cast.
func TestYawgmothsDayPlannerAutoTapRefusesOrdinarySources(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Yawgmoth's Day Planner", "Artifact", dayPlannerOracle, true)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			g.Battlefield.Cards[i].Tapped = true
		}
	})
	effectstest.FreeSpellPermanent(g, me.ID, "Forest", "Basic Land — Forest")
	spell := effectstest.GraveyardCardOf(g, me, "Grave Sorcery", "Sorcery", "{1}", "")
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, FromZone: "graveyard"}); err == nil {
		t.Fatal("a Forest's mana cannot pay a cast this way")
	}
}
