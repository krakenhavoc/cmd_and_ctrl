package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d053_test.go — Onslaught, gap batch d053 (#5610, S82): ten cards,
// each played through the engine from its real catalog entry.

const (
	d053Threaten        = "3dc8d15a-3ca7-4d1f-a819-c1b7f947a59e"
	d053ThunderOfHooves = "4b505a4c-ccc3-4461-bbc4-ad5d39f9b879"
	d053ToweringBaloth  = "3607d700-5a05-4e68-8863-3514c68566ef"
	d053TreespringLor   = "6f3ed8a1-ff5f-411b-9d87-0cce52f42344"
	d053TribalGolem     = "9027d519-2e89-404f-b357-22799aee1874"
	d053TrickeryCharm   = "bb97f7c6-6a75-4f4e-b74e-c57ce98a08fc"
	d053TrueBeliever    = "5a0cd4dd-2212-4408-819e-0cb7c150418b"
	d053UnifiedStrike   = "4649991c-4f2c-49c8-9e18-d0ae36328553"
	d053Venomspout      = "e12f00f4-89f2-4d1d-94cf-460945d80a4e"
	d053VitalityCharm   = "74f5b4a9-8358-40b1-b38a-e034e2b916ac"
)

func TestD053EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d053Threaten: "Threaten", d053ThunderOfHooves: "Thunder of Hooves", d053ToweringBaloth: "Towering Baloth",
		d053TreespringLor: "Treespring Lorian", d053TribalGolem: "Tribal Golem", d053TrickeryCharm: "Trickery Charm",
		d053TrueBeliever: "True Believer", d053UnifiedStrike: "Unified Strike", d053Venomspout: "Venomspout Brackus",
		d053VitalityCharm: "Vitality Charm",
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

func TestD053MorphCostsAreThePrintedOnes(t *testing.T) {
	for _, tc := range []struct{ name, oracle, faceUp string }{
		{"Towering Baloth", d053ToweringBaloth, "{6}{G}"},
		{"Treespring Lorian", d053TreespringLor, "{5}{G}"},
		{"Venomspout Brackus", d053Venomspout, "{3}{G}{G}"},
	} {
		ac := game.AlternativeCostByKey(tc.oracle, "morph")
		if ac == nil || ac.FaceDown == nil {
			t.Errorf("%s offers no morph cast", tc.name)
			continue
		}
		if ac.ManaCost != effects.MorphCastCost || ac.FaceDown.Kind != game.FaceDownMorphed {
			t.Errorf("%s morph = %q %q", tc.name, ac.ManaCost, ac.FaceDown.Kind)
		}
		if ac.FaceDown.FaceUpCost != tc.faceUp {
			t.Errorf("%s turns face up for %q, want %q", tc.name, ac.FaceDown.FaceUpCost, tc.faceUp)
		}
	}
}

func TestD053ThreatenUntapsStealsAndGivesHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() { effectstest.B16Tap(g, bear) })
	effectstest.CastCatalogSpell(t, g, "Threaten", "Sorcery", d053Threaten, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ControllerOf(t, g, bear) != me.ID {
		t.Error("control of the creature was not gained")
	}
	if effectstest.B16Tapped(t, g, bear) {
		t.Error("the creature was not untapped")
	}
	if !effectstest.HasKeywordOf(g, bear, "haste") {
		t.Error("the creature did not gain haste")
	}
}

func TestD053ThreatenRefusesANonCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	rock := effectstest.B12Permanent(g, opp.ID, "Their Rock", "Artifact")
	if err := effectstest.CastCatalogSpellErr(t, g, "Threaten", "Sorcery", d053Threaten, effectstest.CardTarget(rock)); err == nil {
		t.Error("Threaten targeted a noncreature permanent")
	}
}

func TestD053TrueBelieverGivesItsControllerShroud(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.PushCatalogPermanent(g, opp.ID, "True Believer", "Creature — Human Cleric", d053TrueBeliever, false)
	bolt := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	if err := effectstest.CastCatalogSpellErr(t, g, "Lightning Bolt", "Instant", "4457ed35-7c10-48c8-9776-456485fdf070", bolt); err == nil {
		t.Error("a player with shroud was targeted")
	}
	own := []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}
	if err := effectstest.CastCatalogSpellErr(t, g, "Lightning Bolt", "Instant", "4457ed35-7c10-48c8-9776-456485fdf070", own); err != nil {
		t.Errorf("a player without shroud could not be targeted: %v", err)
	}
}

func d053Attacking(g *game.Game, id, defender uuid.UUID) {
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].AttackingTarget = defender
			}
		}
	})
}

func TestD053VenomspoutBrackusShootsAnAttackingFlier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, brackus := effectstest.OdyB3Source(t, g, "Venomspout Brackus", "Creature — Beast", d053Venomspout, "G", "G")
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	flier := effectstest.B12Creature(g, opp.ID, "Their Bird", "Creature — Bird", 2, 5)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == flier {
				g.Battlefield.Cards[i].Keywords = []string{"flying"}
			}
		}
	})
	walker := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	d053Attacking(g, walker, me.ID)
	for _, bad := range []uuid.UUID{flier, walker} { // a flier out of combat, an attacker without flying
		if err := g.ActivateCatalogAbility(me.ID, brackus, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(bad)}); err == nil {
			t.Fatal("the activation accepted an illegal target")
		}
	}
	d053Attacking(g, flier, me.ID)
	effectstest.B16Activate(t, g, me.ID, brackus, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(flier)})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(flier) {
		t.Error("the attacking 2/5 flier survived 5 damage")
	}
	if !effectstest.B16Tapped(t, g, brackus) {
		t.Error("Venomspout Brackus did not tap")
	}
}

func TestD053ThunderOfHoovesHitsEveryGroundCreatureAndPlayerForTheBeasts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "My Beast", "Creature — Beast", 5, 5)
	effectstest.B12Creature(g, opp.ID, "Their Beast", "Creature — Beast", 5, 5)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	bird := effectstest.B12Creature(g, opp.ID, "Their Bird", "Creature — Bird", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == bird {
				g.Battlefield.Cards[i].Keywords = []string{"flying"}
			}
		}
	})
	myLife, oppLife := me.Life, opp.Life
	effectstest.CastCatalogSpell(t, g, "Thunder of Hooves", "Sorcery", d053ThunderOfHooves, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the ground Bear survived 2 damage")
	}
	if !g.Battlefield.Contains(bird) {
		t.Error("the flier was hit")
	}
	if me.Life != myLife-2 || opp.Life != oppLife-2 {
		t.Errorf("life %d→%d and %d→%d, want 2 off each", myLife, me.Life, oppLife, opp.Life)
	}
}

func TestD053ThunderOfHoovesWithNoBeastsDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Thunder of Hooves", "Sorcery", d053ThunderOfHooves, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) || me.Life != life {
		t.Error("damage was dealt with no Beast on the battlefield")
	}
}

func TestD053UnifiedStrikeExilesAnAttackerWithPowerAtMostTheSoldiers(t *testing.T) {
	for _, tc := range []struct {
		name     string
		soldiers int
		power    int
		exiled   bool
	}{
		{"equal", 2, 2, true}, {"fewer soldiers", 1, 2, false}, {"none", 0, 1, false}, {"zero power, none", 0, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			for i := 0; i < tc.soldiers; i++ {
				effectstest.B12Creature(g, me.ID, "Soldier", "Creature — Human Soldier", 1, 1)
			}
			att := effectstest.B12Creature(g, opp.ID, "Attacker", "Creature — Bear", tc.power, 3)
			d053Attacking(g, att, me.ID)
			effectstest.CastCatalogSpell(t, g, "Unified Strike", "Instant", d053UnifiedStrike, effectstest.CardTarget(att))
			effectstest.PassPriorityAroundTable(t, g)
			if got := !g.Battlefield.Contains(att); got != tc.exiled {
				t.Errorf("attacker left = %v, want %v", got, tc.exiled)
			}
			if tc.exiled && opp.Graveyard.Contains(att) {
				t.Error("exiled creature reached the graveyard")
			}
		})
	}
}

func TestD053UnifiedStrikeNeedsAnAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	idle := effectstest.B12Creature(g, g.Seats[1].ID, "Idle", "Creature — Bear", 1, 1)
	if err := effectstest.CastCatalogSpellErr(t, g, "Unified Strike", "Instant", d053UnifiedStrike, effectstest.CardTarget(idle)); err == nil {
		t.Error("Unified Strike targeted a creature that is not attacking")
	}
}

func d053Subtype(t *testing.T, g *game.Game, id uuid.UUID, sub string) bool {
	t.Helper()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	c := effectstest.FindBattlefieldCardByID(g, id)
	return c != nil && c.HasSubtype(sub)
}

func TestD053TribalGolemGainsAbilitiesFromWhatYouControl(t *testing.T) {
	for _, tc := range []struct{ subtype, typeLine, keyword string }{
		{"Beast", "Creature — Beast", "trample"},
		{"Goblin", "Creature — Goblin", "haste"},
		{"Soldier", "Creature — Human Soldier", "first strike"},
		{"Wizard", "Creature — Human Wizard", "flying"},
	} {
		t.Run(tc.subtype, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			golem := effectstest.PushCatalogPermanent(g, me.ID, "Tribal Golem", "Artifact Creature — Golem", d053TribalGolem, false)
			if effectstest.HasKeywordOnBattlefield(t, g, golem, tc.keyword) {
				t.Errorf("the Golem has %s alone", tc.keyword)
			}
			effectstest.B12Creature(g, opp.ID, "Theirs", tc.typeLine, 1, 1) // an opponent's does not count
			if effectstest.HasKeywordOnBattlefield(t, g, golem, tc.keyword) {
				t.Errorf("the Golem has %s from an opponent's %s", tc.keyword, tc.subtype)
			}
			mine := effectstest.B12Creature(g, me.ID, "Mine", tc.typeLine, 1, 1)
			if !effectstest.HasKeywordOnBattlefield(t, g, golem, tc.keyword) {
				t.Errorf("the Golem has no %s with a %s", tc.keyword, tc.subtype)
			}
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(mine); err != nil {
					t.Fatalf("destroy: %v", err)
				}
			})
			if effectstest.HasKeywordOnBattlefield(t, g, golem, tc.keyword) {
				t.Errorf("the Golem kept %s after the %s left", tc.keyword, tc.subtype)
			}
		})
	}
}

func TestD053TribalGolemRegeneratesOnlyWithAZombie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	golem := effectstest.PushCatalogPermanent(g, me.ID, "Tribal Golem", "Artifact Creature — Golem", d053TribalGolem, false)
	effectstest.B06AddMana(me, "B", "B")
	if err := g.ActivateCatalogAbility(me.ID, golem, 0, game.ActivateAbilityParams{}); err == nil {
		t.Fatal("the Golem regenerated with no Zombie")
	}
	effectstest.B12Creature(g, me.ID, "Zombie", "Creature — Zombie", 2, 2)
	effectstest.B16Activate(t, g, me.ID, golem, 0, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(golem) {
		t.Fatal("the Golem left")
	}
}

func TestD053TrickeryCharmFlyingMode(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastModal(t, g, "Trickery Charm", "Instant", d053TrickeryCharm, []int{0}, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOnBattlefield(t, g, bear, "flying") {
		t.Error("the target did not gain flying")
	}
}

func TestD053TrickeryCharmTypeMode(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastModal(t, g, "Trickery Charm", "Instant", d053TrickeryCharm, []int{1}, effectstest.CardTarget(bear))
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerCreatureType(t, g, me.ID, "Goblin")
	effectstest.PassPriorityAroundTable(t, g)
	if !d053Subtype(t, g, bear, "Goblin") || d053Subtype(t, g, bear, "Bear") {
		t.Error("the target is not just a Goblin")
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.DiscardIfOwed(t, g)
	if !d053Subtype(t, g, bear, "Bear") {
		t.Error("the type change outlasted the turn")
	}
}

func TestD053TrickeryCharmLookMode(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastModal(t, g, "Trickery Charm", "Instant", d053TrickeryCharm, []int{2}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.PendingOfKind(g, game.PendingChoiceLookAtTop); c == nil || c.Chooser != me.ID {
		t.Error("no look-at-top prompt for the caster")
	}
}

func TestD053VitalityCharmModes(t *testing.T) {
	t.Run("insect", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.CastModal(t, g, "Vitality Charm", "Instant", d053VitalityCharm, []int{0}, nil)
		effectstest.PassPriorityAroundTable(t, g)
		n := 0
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Insect" && c.IsToken() && c.Power == 1 && c.Toughness == 1 {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d Insect tokens, want 1", n)
		}
	})
	t.Run("pump", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		bear := effectstest.B12Creature(g, g.Seats[0].ID, "Bear", "Creature — Bear", 2, 2)
		effectstest.CastModal(t, g, "Vitality Charm", "Instant", d053VitalityCharm, []int{1}, effectstest.CardTarget(bear))
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.HasKeywordOnBattlefield(t, g, bear, "trample") {
			t.Error("no trample")
		}
		c := effectstest.FindBattlefieldCardByID(g, bear)
		if c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
			t.Errorf("got %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
		}
	})
	t.Run("regenerate a Beast", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		beast := effectstest.B12Creature(g, g.Seats[0].ID, "Beast", "Creature — Beast", 2, 2)
		bear := effectstest.B12Creature(g, g.Seats[0].ID, "Bear", "Creature — Bear", 2, 2)
		_ = bear
		effectstest.CastModal(t, g, "Vitality Charm", "Instant", d053VitalityCharm, []int{2}, effectstest.CardTarget(beast))
		effectstest.PassPriorityAroundTable(t, g)
		g.WithWriteLock(func() {
			if err := g.DestroyPermanentForEffect(beast); err != nil {
				t.Fatalf("destroy: %v", err)
			}
		})
		if !g.Battlefield.Contains(beast) {
			t.Error("the regeneration shield did not save the Beast")
		}
	})
}
