package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// unattached_equipment_illegal_host_test.go — CR 301.5b, CR 701.3b: an
// effect that tries to attach an Equipment to something it can't equip
// doesn't move it, whether or not the Equipment was attached. It is never
// attached for a moment and then dropped by the state-based action.

const (
	illegalHostMarch   = "51092634-308e-4779-aa51-182715dbc734"
	illegalHostClamp   = "65986c1b-8e51-4604-b685-d82fa7d1263a"
	illegalHostWargear = "c48cf069-eb20-4a61-b58c-b031ec22a5f0"
	illegalHostSledge  = "00573e77-8ff6-4acb-8683-8827d965288f"
	illegalHostSword   = "d0901053-6de0-46d0-9ee3-8d40510236c1"
	illegalHostTheft   = "9b22cc97-003f-4227-acdc-7a0857674b67"
)

// CR 301.5c: an Equipment that is also a creature can't equip a creature
// unless it has reconfigure. Skullclamp's -1 toughness never applies, and
// Grafted Wargear never becomes unattached.
func TestAnAnimatedEquipmentIsNeverAttachedByItsEquipAbility(t *testing.T) {
	for _, tc := range []struct{ name, oracle, cost string }{
		{"Skullclamp", illegalHostClamp, "{1}"},
		{"Grafted Wargear", illegalHostWargear, "{0}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.PushCatalogPermanent(g, me.ID, "March of the Machines", "Enchantment", illegalHostMarch, false)
			elf := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
			eq := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: tc.name, OracleID: tc.oracle, TypeLine: "Artifact — Equipment", ManaCost: "{3}",
				Owner: me.ID, Controller: me.ID,
			})
			effectstest.AdvanceToMain(t, g)
			effectstest.FloatMana(t, g, me, "{C}")
			if err := g.ActivateCatalogAbility(me.ID, eq, 0, game.ActivateAbilityParams{Targets: effectstest.CardTarget(elf)}); err != nil {
				t.Fatalf("equip: %v", err)
			}
			for i := 0; i < 4; i++ {
				effectstest.PassPriorityAroundTable(t, g)
				if effectstest.StackFullyEmpty(g) {
					break
				}
			}
			if !effectstest.BattlefieldHas(g, elf) {
				t.Errorf("the 1/1 died to an animated %s that can't equip it", tc.name)
			}
			for _, ev := range g.Events {
				if ev.CardID == eq && (ev.Kind == game.EventAttach || ev.Kind == game.EventUnattach) {
					t.Errorf("the animated %s had a %s event", tc.name, ev.Kind)
				}
			}
		})
	}
}

// CR 702.16d: a green Equipment can't equip a creature with protection from
// green, so Magnetic Theft leaves an unattached one unattached.
func TestAnUnattachedEquipmentIsNeverAttachedToAProtectedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bear := effectstest.SeedBear(g, me.ID)
	sword := effectstest.SeedEquipment(g, me.ID, "Sword of Feast and Famine", illegalHostSword)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(sword, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
			t.Fatalf("attach the Sword: %v", err)
		}
	})
	sledge := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Behemoth Sledge", OracleID: illegalHostSledge, TypeLine: "Artifact — Equipment",
		ManaCost: "{1}{G}{W}", Colors: []string{"G", "W"}, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	theft := game.Card{InstanceID: uuid.New(), Name: "Magnetic Theft", OracleID: illegalHostTheft, TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(theft)
	if err := g.CastSpell(me.ID, theft.InstanceID, game.CastSpellParams{Targets: []game.TargetRef{
		{Kind: game.TargetCard, ID: sledge}, {Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("cast Magnetic Theft: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, ev := range g.Events {
		if ev.CardID == sledge && (ev.Kind == game.EventAttach || ev.Kind == game.EventUnattach) {
			t.Errorf("the Sledge had a %s event", ev.Kind)
		}
	}
	if !effectstest.AttachedTo(t, g, sword, bear) {
		t.Error("the Sword fell off")
	}
}
