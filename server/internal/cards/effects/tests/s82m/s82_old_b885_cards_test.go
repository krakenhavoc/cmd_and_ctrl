package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b885_cards_test.go — Antiquities, damage cards, batch 885 (#5640, S82 OLD). Every test plays the
// real catalog entry through the engine.

const (
	oldB885Launcher = "11720db4-5b6b-49ba-bf31-4d944921d6f1"
	oldB885Machine  = "18b1f96f-de35-4f0a-8b0e-81576471fd15"
	oldB885Catapult = "23f73983-0337-4464-8817-5f7596d65b38"
	oldB885Demon    = "6c54fc14-2af8-46e8-a4dc-b2a0a88ef2e1"
	oldB885Colossus = "9be9625e-b98b-416b-aac4-9f7b2dfbd39d"
	oldB885Wind     = "cbd2d38b-6402-44b7-ba27-d854268e31d0"
)

func TestOldB885CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB885Launcher: "Rocket Launcher", oldB885Machine: "Mishra's War Machine", oldB885Catapult: "Grapeshot Catapult",
		oldB885Demon: "Yawgmoth Demon", oldB885Colossus: "Colossus of Sardia", oldB885Wind: "Haunting Wind",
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

func oldB885SetControlledSince(g *game.Game, id uuid.UUID, v int) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].ControlledSinceUpkeep = v
			}
		}
	})
}

func oldB885Tapped(g *game.Game, id uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(id)
	return ok && c.Tapped
}

// Rocket Launcher: {2} pings for 1 and destroys itself at the next end step, but only once you have
// controlled it since your most recent turn began.
func TestOldB885RocketLauncherPingsThenDestroysItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	launcher := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rocket Launcher", "Artifact", oldB885Launcher)
	oldB885SetControlledSince(g, launcher, 0)
	if me.UpkeepsBegun < 1 {
		t.Fatalf("the active player has begun %d upkeeps", me.UpkeepsBegun)
	}
	effectstest.FillPool(me, 2)
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, launcher, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-1)
	}
	if !g.Battlefield.Contains(launcher) {
		t.Fatal("the Launcher was destroyed before the end step")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(launcher) {
		t.Error("the Launcher survived the next end step")
	}
}

func TestOldB885RocketLauncherNeedsControlSinceYourTurnBegan(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	launcher := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rocket Launcher", "Artifact", oldB885Launcher)
	// It came under control during this turn's upkeep: after the turn began.
	oldB885SetControlledSince(g, launcher, me.UpkeepsBegun)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, launcher, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err == nil {
		t.Fatal("a Launcher that arrived after your turn began was activated")
	}
	// Under control since before this turn's upkeep: allowed.
	oldB885SetControlledSince(g, launcher, me.UpkeepsBegun-1)
	if err := g.ActivateCatalogAbility(me.ID, launcher, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("a Launcher held since before your turn could not be activated: %v", err)
	}
}

// Mishra's War Machine: discard to skip the damage; otherwise 3 damage and it taps.
func TestOldB885MishrasWarMachineUpkeep(t *testing.T) {
	for _, discard := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		machine := effectstest.B12Push(g, me.ID, "Mishra's War Machine", "Artifact Creature — Juggernaut", oldB885Machine, 5, 5)
		if spec, _ := effects.Lookup(oldB885Machine); len(spec.PrintedKeywords) != 1 || spec.PrintedKeywords[0] != game.KeywordBanding {
			t.Errorf("the War Machine's keywords are %v, want banding", spec.PrintedKeywords)
		}
		life := me.Life
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		prompt := effectstest.PayUnlessFor(g, me.ID)
		if prompt == nil {
			t.Fatal("no upkeep prompt")
		}
		hand := me.Hand.Size()
		if discard {
			card := me.Hand.Cards[0].InstanceID
			if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{card}); err != nil {
				t.Fatalf("discard: %v", err)
			}
			if me.Life != life || oldB885Tapped(g, machine) || me.Hand.Size() != hand-1 {
				t.Errorf("discarded: life %d->%d, tapped %v, hand %d->%d", life, me.Life, oldB885Tapped(g, machine), hand, me.Hand.Size())
			}
			continue
		}
		effectstest.AnswerPayUnless(t, g, me.ID, false)
		if me.Life != life-3 || !oldB885Tapped(g, machine) || me.Hand.Size() != hand {
			t.Errorf("declined: life %d->%d, tapped %v", life, me.Life, oldB885Tapped(g, machine))
		}
	}
}

// Grapeshot Catapult: {T}: 1 damage to target creature with flying, and only a flyer is a legal target.
func TestOldB885GrapeshotCatapultHitsOnlyFlyers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMainForCost(t, g)
	catapult := effectstest.B12Push(g, me.ID, "Grapeshot Catapult", "Artifact Creature — Construct", oldB885Catapult, 2, 3)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 2,
		Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID,
	})
	if err := g.ActivateCatalogAbility(me.ID, catapult, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Fatal("the Catapult targeted a creature without flying")
	}
	if err := g.ActivateCatalogAbility(me.ID, catapult, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bird)}); err != nil {
		t.Fatalf("activate on the flyer: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := g.LookupCardForEffect(bird); !ok || c.DamageMarked != 1 {
		t.Errorf("the flyer has damage %d, want 1", c.DamageMarked)
	}
	if !oldB885Tapped(g, catapult) {
		t.Error("the Catapult did not tap")
	}
}

// Yawgmoth Demon: sacrifice an artifact to keep it; otherwise it taps and deals 2 to you.
func TestOldB885YawgmothDemonUpkeep(t *testing.T) {
	for _, sacrifice := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		demon := effectstest.B12Push(g, me.ID, "Yawgmoth Demon", "Creature — Phyrexian Demon", oldB885Demon, 6, 6)
		rock := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
		life := me.Life
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		effectstest.PassPriorityAroundTable(t, g)
		prompt := effectstest.PayUnlessFor(g, me.ID)
		if prompt == nil {
			t.Fatal("no upkeep prompt")
		}
		if sacrifice {
			if err := g.ResolvePayUnlessWithCards(prompt.ID, me.ID, true, []uuid.UUID{rock}); err != nil {
				t.Fatalf("sacrifice: %v", err)
			}
			if me.Life != life || g.Battlefield.Contains(rock) || oldB885Tapped(g, demon) {
				t.Errorf("sacrificed: life %d->%d, artifact alive %v, tapped %v", life, me.Life, g.Battlefield.Contains(rock), oldB885Tapped(g, demon))
			}
			continue
		}
		effectstest.AnswerPayUnless(t, g, me.ID, false)
		if me.Life != life-2 || !oldB885Tapped(g, demon) || !g.Battlefield.Contains(rock) {
			t.Errorf("declined: life %d->%d, tapped %v, artifact alive %v", life, me.Life, oldB885Tapped(g, demon), g.Battlefield.Contains(rock))
		}
	}
}

// Yawgmoth Demon: with no artifact to give, there is nothing to pay and the else branch runs.
func TestOldB885YawgmothDemonWithNoArtifactTapsAndHurts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	demon := effectstest.B12Push(g, me.ID, "Yawgmoth Demon", "Creature — Phyrexian Demon", oldB885Demon, 6, 6)
	life := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		effectstest.AnswerPayUnless(t, g, me.ID, false)
	}
	if me.Life != life-2 || !oldB885Tapped(g, demon) {
		t.Errorf("no artifact: life %d->%d, tapped %v", life, me.Life, oldB885Tapped(g, demon))
	}
}

// Colossus of Sardia: it stays tapped through your untap step, and {9} untaps it only in your upkeep.
func TestOldB885ColossusOfSardiaUntapsOnlyInYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[1]
	colossus := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Colossus of Sardia", "Artifact Creature — Golem", oldB885Colossus)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == colossus {
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = 9, 9
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	if !oldB885Tapped(g, colossus) {
		t.Fatal("the Colossus untapped during the untap step")
	}
	effectstest.FillPool(me, 9)
	if err := g.ActivateCatalogAbility(me.ID, colossus, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate in the upkeep: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if oldB885Tapped(g, colossus) {
		t.Error("{9} did not untap the Colossus")
	}

	// Tapped again, in main phase: refused.
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == colossus {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.ToMainForCost(t, g)
	effectstest.FillPool(me, 9)
	if err := g.ActivateCatalogAbility(me.ID, colossus, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the Colossus was untapped outside your upkeep")
	}
}

// Haunting Wind: one damage to the artifact's controller when an artifact becomes tapped, or when its
// ability without {T} is activated; an ability with {T} in its cost counts once, by the tap.
func TestOldB885HauntingWind(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, third := g.Seats[0], g.Seats[1], g.Seats[2]
	effectstest.ToMainForCost(t, g)
	effectstest.B12Push(g, third.ID, "Haunting Wind", "Enchantment", oldB885Wind, 0, 0)

	// An artifact tapped by an effect hurts its controller; a creature that is no artifact does not.
	rock := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rock", "Artifact", "")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	life := me.Life
	if err := g.TapTargetForEffect(bear); err != nil {
		t.Fatalf("tap the bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("tapping a non-artifact creature cost %d life", life-me.Life)
	}
	if err := g.TapTargetForEffect(rock); err != nil {
		t.Fatalf("tap the rock: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("tapping an artifact: life %d->%d, want -1", life, me.Life)
	}

	// An ability without {T} (Rocket Launcher's {2}) hurts its controller on activation.
	launcher := effectstest.PushArtifactToBattlefieldForTest(g, me.ID, "Rocket Launcher", "Artifact", oldB885Launcher)
	oldB885SetControlledSince(g, launcher, 0)
	effectstest.FillPool(me, 2)
	life = me.Life
	if err := g.ActivateCatalogAbility(me.ID, launcher, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("activate the Launcher: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("activating an artifact ability without {T}: life %d->%d, want -1", life, me.Life)
	}

	// An ability with {T} in its cost triggers once, from the tap, not twice.
	catapult := effectstest.B12Push(g, me.ID, "Grapeshot Catapult", "Artifact Creature — Construct", oldB885Catapult, 2, 3)
	bird := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bird", TypeLine: "Creature — Bird", Power: 1, Toughness: 4,
		Keywords: []string{"flying"}, Owner: opp.ID, Controller: opp.ID,
	})
	life = me.Life
	if err := g.ActivateCatalogAbility(me.ID, catapult, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bird)}); err != nil {
		t.Fatalf("activate the Catapult: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 {
		t.Errorf("an ability with {T}: life %d->%d, want exactly -1", life, me.Life)
	}
}
