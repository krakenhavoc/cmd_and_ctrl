package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	oldC004Radiate   = "2e5163bd-9b8a-4d1e-9ba9-8666c7348dfd"
	oldC004Rite      = "4b8d7d30-a97f-4169-a860-02783ca622ea"
	oldC004Scion     = "b4031540-584b-4c8a-9e4e-d68ae5cdec5b"
	oldC004Sedge     = "027b0223-173f-4f8b-a38c-59bab391f472"
	oldC004Legion    = "47657df2-0e58-46c8-87e2-cc752708a612"
	oldC004Toxin     = "96ccad44-7912-4fdb-bb2d-9d16cc3cd68a"
	oldC004Trickbind = "0c2abd2a-ca98-45d2-8dd1-984d2c0c266a"
	oldC004Virulent  = "767c896d-4ff6-4cd4-b3a4-80179e84e1cd"
)

func TestOldC004CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		oldC004Radiate: "Radiate", oldC004Rite: "Rite of Passage", oldC004Scion: "Scion of the Ur-Dragon",
		oldC004Sedge: "Sedge Sliver", oldC004Legion: "Sliver Legion", oldC004Toxin: "Toxin Sliver",
		oldC004Trickbind: "Trickbind", oldC004Virulent: "Virulent Sliver",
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

func TestOldC004RadiateCopiesASingleTargetSpellForEveryOtherTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%4].ID, "Bear A", "Creature — Bear", 2, 9)
	b := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+2)%4].ID, "Bear B", "Creature — Bear", 2, 9)
	land := effectstest.B12Permanent(g, me.ID, "Forest", "Basic Land — Forest")
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(a))
	effectstest.CastCatalogSpell(t, g, "Radiate", "Instant", oldC004Radiate, effectstest.CardRefs(bolt))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.DamageMarkedOn(g, a); got != 3 {
		t.Errorf("the original target has %d damage, want 3", got)
	}
	if got := effectstest.DamageMarkedOn(g, b); got != 3 {
		t.Errorf("the other creature has %d damage, want 3 (one copy)", got)
	}
	if got := effectstest.DamageMarkedOn(g, land); got != 0 {
		t.Errorf("a land took %d damage, but Lightning Bolt can't target it", got)
	}
	for _, p := range g.Seats {
		if p.Life != 37 {
			t.Errorf("%s has %d life, want 37: each player is another target for a copy", p.Name, p.Life)
		}
	}
}

func TestOldC004RiteOfPassageGrowsSurvivingCreaturesYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Rite of Passage", "Enchantment", oldC004Rite, 0, 0)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 5)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 5)
	doomed := effectstest.B12Creature(g, me.ID, "Doomed Bear", "Creature — Bear", 2, 2)
	src := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Wizard", 1, 1)
	effectstest.DealDamageTo(t, g, src, mine, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, mine, game.CounterPlusOne); n != 1 {
		t.Errorf("a creature you control that survived damage has %d counters, want 1", n)
	}
	effectstest.DealDamageTo(t, g, src, theirs, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountersOn(g, theirs, game.CounterPlusOne); n != 0 {
		t.Errorf("an opponent's creature got %d counters", n)
	}
	effectstest.DealDamageTo(t, g, src, doomed, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(doomed) {
		t.Error("the 2/2 survived two damage")
	}
}

func TestOldC004ScionBecomesACopyOfTheDragonItFetches(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	scion := effectstest.B12Push(g, me.ID, "Scion of the Ur-Dragon", "Legendary Creature — Dragon Avatar", oldC004Scion, 4, 4)
	dragon := effectstest.PushLibraryTyped(me, "Test Dragon", "Creature — Dragon")
	effectstest.PushLibraryTyped(me, "Test Bear", "Creature — Bear")
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, scion, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.SearchChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("the controller was not asked to search")
	}
	if len(pick.SearchCards) != 1 {
		t.Errorf("%d cards offered, want only the Dragon", len(pick.SearchCards))
	}
	effectstest.AnswerSearchByID(t, g, me.ID, dragon)
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(dragon); z == nil || z.Kind != game.ZoneGraveyard {
		t.Fatalf("the Dragon is in %v, want the graveyard", z)
	}
	if c := effectstest.B12Card(t, g, scion); c.Name != "Test Dragon" {
		t.Errorf("Scion is named %q, want a copy of Test Dragon", c.Name)
	}
}

func TestOldC004SedgeSliverPumpsSliversWhoseControllerHasASwamp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	sedge := effectstest.B12Push(g, me.ID, "Sedge Sliver", "Creature — Sliver", oldC004Sedge, 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	if got := effectstest.EffectivePower(t, g, sedge); got != 2 {
		t.Fatalf("without a Swamp Sedge has power %d, want 2", got)
	}
	effectstest.B12Permanent(g, me.ID, "Swamp", "Basic Land — Swamp")
	if got := effectstest.EffectivePower(t, g, sedge); got != 3 {
		t.Errorf("with a Swamp Sedge has power %d, want 3", got)
	}
	if got := effectstest.EffectivePower(t, g, theirs); got != 1 {
		t.Errorf("an opponent's Sliver has power %d, want 1: its controller has no Swamp", got)
	}
	effectstest.B12Permanent(g, opp.ID, "Swamp", "Basic Land — Swamp")
	if got := effectstest.EffectivePower(t, g, theirs); got != 2 {
		t.Errorf("an opponent's Sliver has power %d with its own Swamp, want 2", got)
	}
	card := effectstest.B12Card(t, g, theirs)
	rows, _ := game.ActivatedAbilitiesWithOrigins(card)
	if len(rows) == 0 {
		t.Error("an opponent's Sliver got no regeneration ability")
	}
}

func TestOldC004SliverLegionPumpsEverySliverPerOtherSliver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	legion := effectstest.B12Push(g, me.ID, "Sliver Legion", "Legendary Creature — Sliver", oldC004Legion, 7, 7)
	other := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if p := effectstest.EffectivePower(t, g, legion); p != 8 {
		t.Errorf("Legion has power %d with one other Sliver, want 8", p)
	}
	if p := effectstest.EffectivePower(t, g, other); p != 2 {
		t.Errorf("the other Sliver has power %d, want 2", p)
	}
	third := effectstest.B12Creature(g, me.ID, "Third Sliver", "Creature — Sliver", 1, 1)
	if p := effectstest.EffectivePower(t, g, other); p != 3 {
		t.Errorf("with two other Slivers its power is %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, third); p != 3 {
		t.Errorf("the third Sliver has power %d, want 3", p)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 2 {
		t.Errorf("a non-Sliver has power %d, want 2", p)
	}
}

func TestOldC004ToxinSliverDestroysWhatAnySliverDamagesInCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Toxin Sliver", "Creature — Sliver", oldC004Toxin, 3, 3)
	attacker := effectstest.B12Creature(g, me.ID, "Plain Sliver", "Creature — Sliver", 1, 1)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	effectstest.Mrd3BlockedBy(t, g, opp.ID, attacker, wall)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(wall) {
		t.Error("the creature a Sliver dealt combat damage to survived")
	}
}

func TestOldC004VirulentSliverGivesPoisonOnCombatDamageToAPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.B12Push(g, me.ID, "Virulent Sliver", "Creature — Sliver", oldC004Virulent, 1, 1)
	attacker := effectstest.B12Creature(g, me.ID, "Plain Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 1, 1)
	effectstest.AttackWith(t, g, opp.ID, attacker, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.PoisonOn(opp); n != 1 {
		t.Errorf("the defending player has %d poison counters, want 1 (one Sliver connected)", n)
	}
}

func TestOldC004TrickbindCountersAnAbilityAndLocksItsSource(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	pinger := effectstest.PushCatalogPermanent(g, opp.ID, "Prodigal Sorcerer", "Creature — Human Wizard", "5e961d15-5972-4e4b-9385-1cd7cd7c6bbe", false)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, pinger, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err != nil {
		t.Fatalf("activate the Sorcerer: %v", err)
	}
	var ability uuid.UUID
	for id, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemActivated && item.SourceCardID == pinger {
			ability = id
		}
	}
	if ability == uuid.Nil {
		t.Fatal("the ability is not on the stack")
	}
	life := me.Life
	effectstest.FloatForTest(g, me, "CU")
	effectstest.CastFromHandForTest(t, g, me, "Trickbind", "Instant", "{1}{U}", oldC004Trickbind, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(ability)})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Error("the countered ability still dealt damage")
	}
	effectstest.UntapForTest(g, pinger)
	if err := g.ActivateCatalogAbility(opp.ID, pinger, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(me.ID)}); err == nil {
		t.Error("the countered ability's source activated again this turn")
	}
}
