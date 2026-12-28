package testsl

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The other ways a card finds what it is, or was, attached to (#9113): the
// Aura or Equipment is destroyed with its ability on the stack, and the
// ability still means the permanent it was on (CR 608.2h, 113.7a).

func lastHostPT(p, tough int) func(*testing.T, *game.Game, uuid.UUID) bool {
	return func(t *testing.T, g *game.Game, host uuid.UUID) bool {
		gotP, gotT := effectstest.PtOf(t, g, host)
		return gotP == p && gotT == tough
	}
}

// lastHostPassUntilIn passes priority until the card is on the battlefield,
// which leaves its enters trigger on the stack.
func lastHostPassUntilIn(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	for range 16 {
		if lastHostOn(g, id) {
			if effectstest.StackFullyEmpty(g) {
				t.Fatal("setup: no enters trigger")
			}
			return
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("setup: it did not enter")
}

func TestLastAttachedHostActivatedAbilities(t *testing.T) {
	for _, tc := range []struct {
		name, mana string
		equipment  bool
		x          int
		want       func(*testing.T, *game.Game, uuid.UUID) bool
	}{
		{"Flowstone Blade", "R", false, 0, lastHostPT(4, 2)},
		{"Flowstone Embrace", "", false, 0, lastHostPT(5, 1)},
		{"Demonspine Whip", "CC", true, 2, lastHostPT(5, 3)},
		{"Ring of Evos Isle", "CC", true, 0, func(t *testing.T, g *game.Game, host uuid.UUID) bool {
			return effectstest.Gl6HasKeyword(t, g, host, "hexproof")
		}},
		{"Sword of the Paruns", "CCC", true, 0, func(t *testing.T, g *game.Game, host uuid.UUID) bool {
			if len(g.PendingChoices) == 0 {
				return false
			}
			effectstest.AnswerMayChoice(t, g, g.Seats[0].ID, true)
			return effectstest.FindBattlefieldCardForTest(g, host).Tapped
		}},
	} {
		for _, destroyed := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 3, 3)
			effectstest.AdvanceToMain(t, g)
			var source uuid.UUID
			if tc.equipment {
				source = effectstest.SeedEquipment(g, me.ID, tc.name, lastHostOracle(t, tc.name))
				effectstest.FloatForTest(g, me, "CCCC")
				effectstest.EquipTo(t, g, me.ID, source, host)
			} else {
				source = effectstest.Enchant(t, g, tc.name, lastHostOracle(t, tc.name), host)
			}
			effectstest.FloatForTest(g, me, tc.mana)
			if err := g.ActivateCatalogAbility(me.ID, source, 0, game.ActivateAbilityParams{XValue: tc.x}); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			if destroyed {
				lastHostDestroy(t, g, source)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !tc.want(t, g, host) {
				p, tough := effectstest.PtOf(t, g, host)
				t.Errorf("%s, destroyed in response %v: the creature is %d/%d", tc.name, destroyed, p, tough)
			}
		}
	}
}

// "Regenerate enchanted creature": the shield is there when it is destroyed.
func TestLastAttachedHostRegeneration(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 3, 3)
		aura := effectstest.Enchant(t, g, "Regeneration", lastHostOracle(t, "Regeneration"), host)
		effectstest.FloatForTest(g, me, "G")
		if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if destroyed {
			lastHostDestroy(t, g, aura)
		}
		effectstest.PassPriorityAroundTable(t, g)
		g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(host) })
		if !lastHostOn(g, host) {
			t.Errorf("destroyed in response %v: the creature was not regenerated", destroyed)
		}
	}
}

func TestLastAttachedHostUpkeepTriggers(t *testing.T) {
	gone := func(_ *testing.T, g *game.Game, host uuid.UUID) bool { return !lastHostOn(g, host) }
	for _, tc := range []struct {
		name string
		want func(*testing.T, *game.Game, uuid.UUID) bool
	}{
		{"Fatal Attraction", gone},
		{"Parasitic Implant", func(t *testing.T, g *game.Game, host uuid.UUID) bool {
			return gone(t, g, host) && effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Phyrexian Myr") == 1
		}},
		{"Essence Flare", func(_ *testing.T, g *game.Game, host uuid.UUID) bool {
			return effectstest.CountersOn(g, host, "-0/-1") == 1
		}},
		{"Ghastly Mimicry", func(_ *testing.T, g *game.Game, _ uuid.UUID) bool {
			return effectstest.CountBattlefieldNamed(g, g.Seats[0].ID, "Host") == 2
		}},
		{"Narcolepsy", func(_ *testing.T, g *game.Game, host uuid.UUID) bool {
			return effectstest.FindBattlefieldCardForTest(g, host).Tapped
		}},
	} {
		for _, destroyed := range []bool{false, true} {
			g, host, aura := lastHostAuraWithTrigger(t, tc.name, "Creature — Bear")
			if destroyed {
				lastHostDestroy(t, g, aura)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !tc.want(t, g, host) {
				t.Errorf("%s, destroyed in response %v: nothing happened to the creature", tc.name, destroyed)
			}
		}
	}
}

// "When this Aura enters", with the Aura destroyed before the trigger
// resolves.
func TestLastAttachedHostEntersTriggers(t *testing.T) {
	tapped := func(_ *testing.T, g *game.Game, host uuid.UUID) bool {
		return effectstest.FindBattlefieldCardForTest(g, host).Tapped
	}
	for _, tc := range []struct {
		name string
		host game.Card
		want func(*testing.T, *game.Game, uuid.UUID) bool
	}{
		{"Colossification", game.Card{TypeLine: "Creature — Bear", Power: 3, Toughness: 3}, tapped},
		{"Volition Reins", game.Card{TypeLine: "Artifact", Tapped: true}, func(t *testing.T, g *game.Game, host uuid.UUID) bool { return !tapped(t, g, host) }},
		{"Tilonalli's Crown", game.Card{TypeLine: "Creature — Bear", Power: 3, Toughness: 1}, func(_ *testing.T, g *game.Game, host uuid.UUID) bool {
			return !lastHostOn(g, host)
		}},
		{"Sentinel's Mark", game.Card{TypeLine: "Creature — Bear", Power: 3, Toughness: 3}, func(t *testing.T, g *game.Game, host uuid.UUID) bool {
			return effectstest.Gl6HasKeyword(t, g, host, "lifelink")
		}},
	} {
		for _, destroyed := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			c := tc.host
			c.Name = "Host"
			host := effectstest.PushTestPermanent(g, me.ID, c)
			effectstest.AdvanceToMain(t, g)
			aura := effectstest.CastCatalogSpell(t, g, tc.name, "Enchantment — Aura", lastHostOracle(t, tc.name), effectstest.CardRefs(host))
			lastHostPassUntilIn(t, g, aura)
			if destroyed {
				lastHostDestroy(t, g, aura)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if !tc.want(t, g, host) {
				t.Errorf("%s, destroyed in response %v: the trigger did nothing to what it enchanted", tc.name, destroyed)
			}
		}
	}
}

func TestLastAttachedHostCarryAwayDestroyedInResponse(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 3, 3)
	effectstest.AdvanceToMain(t, g)
	whip := effectstest.SeedEquipment(g, me.ID, "Demonspine Whip", lastHostOracle(t, "Demonspine Whip"))
	effectstest.FloatForTest(g, me, "CC")
	effectstest.EquipTo(t, g, me.ID, whip, host)
	aura := effectstest.CastCatalogSpell(t, g, "Carry Away", "Enchantment — Aura", lastHostOracle(t, "Carry Away"), effectstest.CardRefs(whip))
	lastHostPassUntilIn(t, g, aura)
	lastHostDestroy(t, g, aura)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.FindBattlefieldCardForTest(g, whip); c.AttachedTo.ID == host {
		t.Error("the Equipment is still attached to the creature")
	}
}

// "Whenever you cast a spell, equipped creature gets +2/+2", then "your end
// step, if equipped creature didn't deal combat damage to a creature".
func TestLastAttachedHostEquipmentTriggers(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 3, 3)
		effectstest.AdvanceToMain(t, g)
		emblem := effectstest.SeedEquipment(g, me.ID, "Leering Emblem", lastHostOracle(t, "Leering Emblem"))
		effectstest.FloatForTest(g, me, "CC")
		effectstest.EquipTo(t, g, me.ID, emblem, host)
		effectstest.CastCatalogSpell(t, g, "A Spell", "Sorcery", "", nil)
		if destroyed {
			lastHostDestroy(t, g, emblem)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if p, tough := effectstest.PtOf(t, g, host); p != 5 || tough != 5 {
			t.Errorf("Leering Emblem, destroyed in response %v: the creature is %d/%d, want 5/5", destroyed, p, tough)
		}

		axe := effectstest.SeedEquipment(g, me.ID, "Thirsting Axe", lastHostOracle(t, "Thirsting Axe"))
		effectstest.FloatForTest(g, me, "CC")
		effectstest.EquipTo(t, g, me.ID, axe, host)
		effectstest.AdvanceToEndStep(t, g)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: no trigger from the Axe")
		}
		if destroyed {
			lastHostDestroy(t, g, axe)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if lastHostOn(g, host) {
			t.Errorf("Thirsting Axe, destroyed in response %v: the creature was not sacrificed", destroyed)
		}
	}
}

// "If enchanted Equipment is attached to a creature, destroy that creature."
func TestLastAttachedHostArtificersHexDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 3, 3)
		effectstest.AdvanceToMain(t, g)
		whip := effectstest.SeedEquipment(g, me.ID, "Demonspine Whip", lastHostOracle(t, "Demonspine Whip"))
		effectstest.FloatForTest(g, me, "CC")
		effectstest.EquipTo(t, g, me.ID, whip, host)
		hex := effectstest.Enchant(t, g, "Artificer's Hex", lastHostOracle(t, "Artificer's Hex"), whip)
		effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepUpkeep)
		effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepUpkeep)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: no trigger")
		}
		if destroyed {
			lastHostDestroy(t, g, hex)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if lastHostOn(g, host) {
			t.Errorf("destroyed in response %v: the creature was not destroyed", destroyed)
		}
	}
}

// "Its controller loses 3 life", and "that player loses 1 life" from an Aura
// on a player.
func TestLastAttachedHostCursesDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		curse := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Trespasser's Curse", TypeLine: "Enchantment — Aura Curse", OracleID: lastHostOracle(t, "Trespasser's Curse"),
			Owner: opp.ID, Controller: opp.ID, AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: me.ID},
		})
		bear := effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
		life, oppLife := me.Life, opp.Life
		lastHostPassUntilIn(t, g, bear)
		if destroyed {
			lastHostDestroy(t, g, curse)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if life-me.Life != 1 || opp.Life-oppLife != 1 {
			t.Errorf("Trespasser's Curse, destroyed in response %v: lost %d and gained %d, want 1 and 1", destroyed, life-me.Life, opp.Life-oppLife)
		}

		g = effectstest.NewCatalogGame(t)
		me = g.Seats[0]
		host := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Host", TypeLine: "Creature — Bear", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID, Keywords: []string{"haste"},
		})
		nettling := effectstest.Enchant(t, g, "Nettling Curse", lastHostOracle(t, "Nettling Curse"), host)
		// "{1}{R}: Enchanted creature attacks this turn if able."
		effectstest.FloatForTest(g, me, "CR")
		if err := g.ActivateCatalogAbility(me.ID, nettling, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		if destroyed {
			lastHostDestroy(t, g, nettling)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.PassPriority(); !errors.Is(err, game.ErrAttackRequirement) {
			t.Errorf("Nettling Curse, destroyed in response %v: the enchanted creature may stay home (%v)", destroyed, err)
		}
	}
}

// "Add mana equal to enchanted permanent's mana cost."
func TestLastAttachedHostElementalResonanceDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		rock := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{2}{G}"})
		aura := effectstest.Enchant(t, g, "Elemental Resonance", lastHostOracle(t, "Elemental Resonance"), rock)
		effectstest.Batch01AdvanceToStepOf(t, g, 1, game.StepUpkeep)
		effectstest.Batch01AdvanceToStepOf(t, g, 0, game.StepPrecombatMain)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: no trigger")
		}
		if destroyed {
			lastHostDestroy(t, g, aura)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := len(me.ManaPool.Units()); n != 3 {
			t.Errorf("destroyed in response %v: %d mana, want {2}{G}", destroyed, n)
		}
	}
}

// An Aura on a player, and an Equipment whose reflexive fight is on the stack.
func TestLastAttachedHostOverencumberedDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		opp := g.Seats[1]
		aura := effectstest.CastCatalogSpell(t, g, "Overencumbered", "Enchantment — Aura", lastHostOracle(t, "Overencumbered"),
			[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
		lastHostPassUntilIn(t, g, aura)
		if destroyed {
			lastHostDestroy(t, g, aura)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, name := range []string{"Clue", "Food", "Junk"} {
			if n := effectstest.CountBattlefieldNamed(g, opp.ID, name); n != 1 {
				t.Errorf("destroyed in response %v: the opponent has %d %s tokens, want 1", destroyed, n, name)
			}
		}
	}
}

func TestLastAttachedHostNovelNunchakuDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		bear := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 3, 9)
		theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 3, 3)
		nunchaku := effectstest.CastCatalogSpell(t, g, "Novel Nunchaku", "Artifact — Equipment", lastHostOracle(t, "Novel Nunchaku"), nil)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PickTargetRefs(t, g, me.ID, nil, effectstest.CardRefs(bear)...)
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PickTargetRefs(t, g, me.ID, nil, effectstest.CardRefs(theirs)...)
		if destroyed {
			lastHostDestroy(t, g, nunchaku)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if lastHostOn(g, theirs) {
			t.Errorf("destroyed in response %v: the creatures did not fight", destroyed)
		}
	}
}

// "The creature gets +X/+X": the Dragon drawn has mana value 6.
func TestLastAttachedHostPactWeaponDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		host := effectstest.PushVanillaCreature(g, me.ID, "Host", 2, 2)
		weapon := effectstest.PushCatalogPermanent(g, me.ID, "Pact Weapon", "Artifact — Equipment", lastHostOracle(t, "Pact Weapon"), false)
		g.WithWriteLock(func() { _ = g.AttachForEffect(weapon, game.TargetRef{Kind: game.TargetCard, ID: host}) })
		effectstest.SeedLibraryTop(me, "Dragon", "Creature — Dragon", "{4}{R}{R}")
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		if err := g.DeclareAttacker(host, opp.ID); err != nil {
			t.Fatal(err)
		}
		effectstest.LockInAttacks(t, g)
		if destroyed {
			lastHostDestroy(t, g, weapon)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if p, tough := effectstest.PtOf(t, g, host); p != 8 || tough != 8 {
			t.Errorf("destroyed in response %v: the creature is %d/%d, want 8/8", destroyed, p, tough)
		}
	}
}

// "Destroy enchanted creature if it didn't attack this turn."
func TestLastAttachedHostAggressionDestroyedInResponse(t *testing.T) {
	for _, destroyed := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		host := effectstest.B12Creature(g, g.Seats[0].ID, "Host", "Creature — Bear", 3, 3)
		effectstest.AdvanceToMain(t, g)
		aura := effectstest.Enchant(t, g, "Aggression", lastHostOracle(t, "Aggression"), host)
		effectstest.AdvanceToEndStep(t, g)
		if effectstest.StackFullyEmpty(g) {
			t.Fatal("setup: no trigger")
		}
		if destroyed {
			lastHostDestroy(t, g, aura)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if lastHostOn(g, host) {
			t.Errorf("destroyed in response %v: the creature was not destroyed", destroyed)
		}
	}
}
