package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b897_cards_test.go — Limited Edition Alpha, batch 897 (S82 OLD,
// #5642): Auras. Every test plays the real catalog entry through the engine.

const (
	oldB897Venom   = "a60422e8-f2f4-4c37-a0f4-eedad27eb08c"
	oldB897Wall    = "c7a6a165-b709-46e0-ae42-6f69a17c0621"
	oldB897Burrow  = "d6b9b88b-e31b-4b88-9d53-3df5687804ba"
	oldB897Leak    = "dc2f0000-870b-487f-9623-618fc8eb9765"
	oldB897Earth   = "e8e35b49-8cfb-4fb5-89aa-8050f15b11bf"
	oldB897Para    = "e9b4e857-39e5-4a06-89ad-3dd94b3f252a"
	oldB897Warp    = "f4b18451-1f40-48bd-8ca9-eec784ad5dd7"
	oldB897Ward    = "fc0bf1d0-46a2-4305-ab2e-466d79d60ab2"
	oldB897BearTL  = "Creature — Bear"
	oldB897Flying  = "flying"
	oldB897ArtType = "Artifact"
)

func TestOldB897EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB897Venom: "Psychic Venom", oldB897Wall: "Animate Wall", oldB897Burrow: "Burrowing",
		oldB897Leak: "Power Leak", oldB897Earth: "Earthbind", oldB897Para: "Paralyze",
		oldB897Warp: "Warp Artifact", oldB897Ward: "Blue Ward",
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

func oldB897ToUpkeepOf(t *testing.T, g *game.Game, seat int) {
	t.Helper()
	for i := 0; i < 300; i++ {
		if g.Turn.Step == game.StepUpkeep && g.Turn.ActiveSeat == seat && i > 0 {
			break
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
}

func TestOldB897AurasRefuseAnIllegalHost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", oldB897BearTL, 2, 2)
	forest := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	for _, tc := range []struct {
		name, oracle string
		host         uuid.UUID
	}{
		{"Animate Wall", oldB897Wall, bear}, {"Psychic Venom", oldB897Venom, bear},
		{"Power Leak", oldB897Leak, bear}, {"Warp Artifact", oldB897Warp, bear},
		{"Burrowing", oldB897Burrow, forest}, {"Paralyze", oldB897Para, forest},
		{"Earthbind", oldB897Earth, forest}, {"Blue Ward", oldB897Ward, forest},
	} {
		if err := effectstest.CastCatalogSpellErrStrict(t, g, tc.name, effectstest.AuraTypeLine, tc.oracle, effectstest.B16TargetCard(tc.host)); err == nil {
			t.Errorf("%s was cast on an illegal host", tc.name)
		}
	}
}

func TestOldB897BurrowingAndBlueWardGrantTheirKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", oldB897BearTL, 2, 2)
	effectstest.Enchant(t, g, "Burrowing", oldB897Burrow, bear)
	effectstest.Enchant(t, g, "Blue Ward", oldB897Ward, bear)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "mountainwalk") {
		t.Error("the enchanted creature lacks mountainwalk")
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "protection from blue") {
		t.Error("the enchanted creature lacks protection from blue")
	}
}

func TestOldB897AnimateWallLetsAWallAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall", Keywords: []string{"defender"},
		Power: 0, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	effectstest.Enchant(t, g, "Animate Wall", oldB897Wall, wall)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wall, opp.ID); err != nil {
		t.Fatalf("the enchanted Wall could not attack: %v", err)
	}
}

func TestOldB897AWallWithoutTheAuraCantAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	wall := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Wall", TypeLine: "Creature — Wall", Keywords: []string{"defender"},
		Power: 0, Toughness: 4, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(wall, opp.ID); err == nil {
		t.Fatal("a Wall with defender attacked")
	}
}

func TestOldB897EarthbindHitsAndGroundsAFlier(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	flier := effectstest.B30Flyer(g, me.ID, "Bird", oldB897BearTL, 2, 3)
	effectstest.Enchant(t, g, "Earthbind", oldB897Earth, flier)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageOn(t, g, flier); got != 2 {
		t.Errorf("the flier has %d damage, want 2", got)
	}
	if effectstest.HasEffectiveKeyword(t, g, flier, oldB897Flying) {
		t.Error("the enchanted creature still has flying")
	}
}

func TestOldB897EarthbindOnAGroundCreatureDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", oldB897BearTL, 2, 3)
	effectstest.Enchant(t, g, "Earthbind", oldB897Earth, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageOn(t, g, bear); got != 0 {
		t.Errorf("the ground creature has %d damage, want 0", got)
	}
}

func TestOldB897EarthbindLosesFlyingForGoodNotJustOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	flier := effectstest.B30Flyer(g, me.ID, "Bird", oldB897BearTL, 2, 3)
	effectstest.Enchant(t, g, "Earthbind", oldB897Earth, flier)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	if effectstest.HasEffectiveKeyword(t, g, flier, oldB897Flying) {
		t.Error("the enchanted creature regained flying on a later turn")
	}
}

func TestOldB897ParalyzeTapsLocksAndLetsItsControllerPayToUntap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", oldB897BearTL, 2, 2)
	effectstest.Enchant(t, g, "Paralyze", oldB897Para, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("the enchanted creature was not tapped as Paralyze entered")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	if !effectstest.IsTapped(g, bear) {
		t.Fatal("the creature untapped in its controller's untap step")
	}
	effectstest.FillPool(me, 4)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, bear) {
		t.Error("paying {4} did not untap the creature")
	}
}

func TestOldB897ParalyzeDeclinedStaysTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.B12Creature(g, me.ID, "Bear", oldB897BearTL, 2, 2)
	effectstest.Enchant(t, g, "Paralyze", oldB897Para, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.FillPool(me, 4)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, bear) {
		t.Error("the creature untapped without payment")
	}
}

func TestOldB897PowerLeakLetsThePlayerPayToPreventItsDamage(t *testing.T) {
	for _, tc := range []struct{ pay, lost int }{{2, 0}, {1, 1}, {0, 2}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		ench := effectstest.B12Permanent(g, me.ID, "Pacifism-ish", "Enchantment")
		effectstest.Enchant(t, g, "Power Leak", oldB897Leak, ench)
		life := effectstest.LifeOf(g, me.ID)
		oldB897ToUpkeepOf(t, g, 0)
		effectstest.FillPool(me, 2)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerNumber(t, g, me.ID, tc.pay)
		if tc.pay > 0 {
			effectstest.AnswerPayUnless(t, g, me.ID, true)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.LifeOf(g, me.ID); got != life-tc.lost {
			t.Errorf("paid %d: life %d, want %d", tc.pay, got, life-tc.lost)
		}
	}
}

func TestOldB897PowerLeakIgnoresOtherPlayersUpkeeps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ench := effectstest.B12Permanent(g, me.ID, "My Enchantment", "Enchantment")
	effectstest.Enchant(t, g, "Power Leak", oldB897Leak, ench)
	life, oppLife := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LifeOf(g, opp.ID) != oppLife || effectstest.LifeOf(g, me.ID) != life {
		t.Error("Power Leak hurt a player in an upkeep that is not its enchanted enchantment's controller's")
	}
}

func TestOldB897WarpArtifactDamagesTheArtifactsControllerAtTheirUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	rock := effectstest.B12Permanent(g, me.ID, "Rock", oldB897ArtType)
	effectstest.Enchant(t, g, "Warp Artifact", oldB897Warp, rock)
	life, oppLife := effectstest.LifeOf(g, me.ID), effectstest.LifeOf(g, opp.ID)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LifeOf(g, opp.ID) != oppLife || effectstest.LifeOf(g, me.ID) != life {
		t.Fatal("Warp Artifact damaged a player in the wrong upkeep")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life-1 {
		t.Errorf("the artifact's controller has %d life, want %d", got, life-1)
	}
}

func TestOldB897PsychicVenomDamagesTheLandsControllerWhenItTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	land := effectstest.PushLandFor(g, opp.ID, "Forest", "Basic Land — Forest")
	effectstest.Enchant(t, g, "Psychic Venom", oldB897Venom, land)
	life, myLife := effectstest.LifeOf(g, opp.ID), effectstest.LifeOf(g, me.ID)
	if err := g.ActivateManaAbility(opp.ID, land, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("the land's controller has %d life, want %d", got, life-2)
	}
	if got := effectstest.LifeOf(g, me.ID); got != myLife {
		t.Errorf("the Aura's controller lost life: %d, want %d", got, myLife)
	}
}
