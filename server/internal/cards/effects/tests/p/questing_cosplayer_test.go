package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const questingCosplayerOracle = "1cf823e6-ef87-4aea-9166-70ed5d351f28"

func TestQuestingCosplayerIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(questingCosplayerOracle)
	if !ok {
		t.Fatal("Questing Cosplayer is not registered")
	}
	if spec.Name != "Questing Cosplayer" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

// The enters trigger creates a Questing Role attached to the target
// creature, even an opponent's.
func TestQuestingCosplayerPutsAQuestingRoleOnTargetCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Questing Cosplayer", "Creature — Human Bard", questingCosplayerOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	roles := effectstest.RolesOn(g, theirs)
	if len(roles) != 1 || roles[0].Name != "Questing Role" || roles[0].Controller != me.ID {
		t.Fatalf("roles on the bear = %+v, want my Questing Role", roles)
	}
	for _, kw := range []string{"vigilance", "deathtouch", "haste"} {
		if !effectstest.HasEffectiveKeyword(t, g, theirs, kw) {
			t.Errorf("the enchanted creature lacks %s", kw)
		}
	}
}

// "Has all the abilities of Questing Beast": the keywords, the block
// restriction, the "damage can't be prevented" static of its controller,
// and the trigger, all on the enchanted creature, and gone with the Role.
func TestQuestingRoleGrantsQuestingBeastsAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	other := effectstest.PushVanillaCreature(g, me.ID, "Other", 2, 2)
	small := effectstest.PushVanillaCreature(g, opp.ID, "Small", 2, 2)
	big := effectstest.PushVanillaCreature(g, opp.ID, "Big", 3, 3)
	effectstest.GiveRole(t, g, effects.RoleQuesting, bear, me.ID)

	layered := effectstest.GaLayered(t, g, bear)
	key := game.CatalogAbilityKey(layered)
	if rules := game.CatalogUnpreventableDamage(key); len(rules) != 1 || rules[0].Scope != game.UnpreventableCombatByYourCreatures {
		t.Errorf("the enchanted creature's unpreventable statics: %+v", rules)
	}
	found := false
	for _, tr := range game.CatalogTriggers(key) {
		if tr.TargetsFrom != nil {
			found = true
		}
	}
	if !found {
		t.Error("the enchanted creature lacks Questing Beast's trigger")
	}

	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range []uuid.UUID{bear, other} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	effectstest.LockInAttacks(t, g)
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Tapped {
		t.Error("vigilance: the enchanted creature tapped to attack")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if effectstest.BlockRefusal(t, g, small, bear) == "" {
		t.Error("a power-2 creature could block the enchanted creature")
	}
	if got := effectstest.BlockRefusal(t, g, big, bear); got != "" {
		t.Errorf("a power-3 creature was refused: %q", got)
	}
	if got := effectstest.BlockRefusal(t, g, small, other); got != "" {
		t.Errorf("the unenchanted creature could not be blocked: %q", got)
	}
}

// The trigger is the enchanted creature's: combat damage to an opponent
// is dealt again to a planeswalker that player controls.
func TestQuestingRoleCreatureHitsThePlaneswalkerToo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.GiveRole(t, g, effects.RoleQuesting, bear, me.ID)
	walker := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Walker", TypeLine: "Legendary Planeswalker — Test",
		Counters: map[string]int{"loyalty": 9}, Owner: opp.ID, Controller: opp.ID})
	life := opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	for i := 0; i < 4 && effectstest.LatestPickTarget(g, me.ID) == nil && len(g.StackMeta) == 0; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.PickTriggerTarget(t, g, me.ID, walker)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-2)
	}
	c, _ := effectstest.BattlefieldCard(g, walker)
	if c.Counters["loyalty"] != 7 {
		t.Errorf("planeswalker loyalty %d, want 7", c.Counters["loyalty"])
	}
}
