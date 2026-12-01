package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b896_cards_test.go — Limited Edition Alpha's Auras, batch 896, played from the real
// catalog entries (S82 OLD batch 896, #5642).

const (
	b896CreatureBondOracle = "70492e32-ba4d-4314-b016-892fb15f7a23"
	b896GreenWardOracle    = "727ab7f2-741e-4442-b5cb-e3032549fa87"
	b896WanderlustOracle   = "73bddfdb-d1fb-4038-b676-201f6b82beb0"
	b896RedWardOracle      = "73f84440-425f-4cf5-b01a-3ae89f1f6e37"
	b896AspectOracle       = "77b7277d-90a1-4774-a998-8c35c3f94e4a"
	b896BlackWardOracle    = "7861ac9b-3024-4935-804c-2ca4c5a46bf4"
	b896WhiteWardOracle    = "860468b3-625a-4663-a5ae-336ae10fc7d0"
	b896InstillOracle      = "8695c3c1-fb4b-4429-ae33-ec186f68796b"
	b896HolyArmorOracle    = "912164c2-b4d4-42e3-a10e-903b8c7b2e6d"
)

func TestS82OldB896CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		b896CreatureBondOracle: "Creature Bond",
		b896GreenWardOracle:    "Green Ward",
		b896WanderlustOracle:   "Wanderlust",
		b896RedWardOracle:      "Red Ward",
		b896AspectOracle:       "Aspect of Wolf",
		b896BlackWardOracle:    "Black Ward",
		b896WhiteWardOracle:    "White Ward",
		b896InstillOracle:      "Instill Energy",
		b896HolyArmorOracle:    "Holy Armor",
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

func b896HasProtectionFrom(t *testing.T, g *game.Game, id uuid.UUID, color string) bool {
	t.Helper()
	for _, a := range effectstest.EffectiveAbilities(t, g, id) {
		if strings.HasPrefix(a, "protection from "+color) {
			return true
		}
	}
	return false
}

func TestTheWardsGiveProtectionFromTheirColorAndStayOnTheCreature(t *testing.T) {
	for _, tc := range []struct{ name, oracle, color string }{
		{"Green Ward", b896GreenWardOracle, "green"},
		{"Red Ward", b896RedWardOracle, "red"},
		{"Black Ward", b896BlackWardOracle, "black"},
		{"White Ward", b896WhiteWardOracle, "white"},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		bear := effectstest.AuraBear(g, me.ID)
		g.WithWriteLock(func() {})
		if b896HasProtectionFrom(t, g, bear, tc.color) {
			t.Fatalf("%s: the Bear had protection from %s before the Aura", tc.name, tc.color)
		}
		aura := effectstest.AuraCast(t, g, tc.name, tc.oracle, bear)
		effectstest.SettleStateBasedActions(t, g)
		if !g.Battlefield.Contains(aura) || !effectstest.AttachedToNow(t, g, aura, bear) {
			t.Errorf("%s: the Aura did not stay attached to the creature it gave protection", tc.name)
			continue
		}
		if !b896HasProtectionFrom(t, g, bear, tc.color) {
			t.Errorf("%s: the Bear has no protection from %s (%v)", tc.name, tc.color, effectstest.EffectiveAbilities(t, g, bear))
		}
	}
}

func TestWanderlustHurtsTheControllerOfTheEnchantedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.AuraBear(g, opp.ID)
	effectstest.PushAuraOnLand(t, g, me.ID, "Wanderlust", b896WanderlustOracle, bear)
	myLife, oppLife := me.Life, opp.Life
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-1 || me.Life != myLife {
		t.Errorf("the creature's controller took %d and the Aura's took %d, want 1 and 0", oppLife-opp.Life, myLife-me.Life)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-1 || me.Life != myLife {
		t.Errorf("my own upkeep hurt someone (me %d, opp %d)", myLife-me.Life, oppLife-opp.Life)
	}
}

func TestCreatureBondDealsTheDeadCreaturesToughnessToItsController(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 4)
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Creature Bond", b896CreatureBondOracle, wall)
	life, myLife := opp.Life, me.Life
	effectstest.KillCreature(t, g, opp.ID, wall)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-4 {
		t.Errorf("the creature's controller took %d, want its toughness 4", life-opp.Life)
	}
	if me.Life != myLife {
		t.Errorf("the Aura's controller took %d", myLife-me.Life)
	}
	if g.Battlefield.Contains(aura) {
		t.Error("Creature Bond stayed on the battlefield with nothing to enchant")
	}
}

func TestAspectOfWolfCountsTheForestsItsControllerControls(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	bear := effectstest.AuraBear(g, opp.ID)
	effectstest.PushAuraOnLand(t, g, me.ID, "Aspect of Wolf", b896AspectOracle, bear)
	forest := func(owner uuid.UUID) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: owner, Controller: owner,
		})
	}
	check := func(want0, want1 int) {
		t.Helper()
		g.BumpLayerVersionForTest()
		if p, tough := effectstest.PtOf(t, g, bear); p != 2+want0 || tough != 2+want1 {
			t.Errorf("the Bear is %d/%d, want %d/%d", p, tough, 2+want0, 2+want1)
		}
	}
	check(0, 0)
	forest(me.ID)
	check(0, 1)
	forest(me.ID)
	check(1, 1)
	forest(me.ID)
	forest(opp.ID) // the creature's controller's Forests do not count
	check(1, 2)
	forest(me.ID)
	forest(me.ID)
	check(2, 3)
}

func TestHolyArmorAddsToughnessAndCanAddMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.AuraBear(g, me.ID)
	armor := effectstest.PushAuraOnLand(t, g, me.ID, "Holy Armor", b896HolyArmorOracle, bear)
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 4 {
		t.Fatalf("the Bear is %d/%d, want 2/4", p, tough)
	}
	effectstest.FloatForTest(g, me, "WW")
	effectstest.B16Activate(t, g, me.ID, armor, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B16Activate(t, g, me.ID, armor, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 6 {
		t.Errorf("after two activations the Bear is %d/%d, want 2/6", p, tough)
	}
	effectstest.AdvancePastCleanupForTest(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 2 || tough != 4 {
		t.Errorf("after the turn the Bear is %d/%d, want 2/4", p, tough)
	}
}

func TestInstillEnergyLetsASickCreatureAttackAndUntapsItOncePerTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, bear).SummonedThisTurn = true })
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Instill Energy", b896InstillOracle, bear)
	g.BumpLayerVersionForTest()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("a summoning-sick enchanted creature could not attack: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.B16Tapped(t, g, bear) {
		t.Fatal("the attacker did not tap")
	}
	effectstest.B16Activate(t, g, me.ID, aura, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, bear) {
		t.Error("the creature stayed tapped after {0}")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, bear).Tapped = true })
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the untap was activated a second time this turn")
	}
}

func TestInstillEnergyDoesNotUntapOnAnOpponentsTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.AuraBear(g, me.ID)
	aura := effectstest.PushAuraOnLand(t, g, me.ID, "Instill Energy", b896InstillOracle, bear)
	effectstest.AdvanceToMainOf(t, g, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, bear).Tapped = true })
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the untap was activated on an opponent's turn")
	}
}
