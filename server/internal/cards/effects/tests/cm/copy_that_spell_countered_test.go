package testscm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Copy that spell" and "copy it" name the spell without targeting it, so a
// spell countered in response to the trigger is copied as it last existed on
// the stack (CR 608.2h, CR 707.10).

const (
	copyCounteredReflections = "c3fdfb94-2d10-4743-864c-a59fdd57d8b7"
	copyCounteredEchoes      = "23a79523-4be0-4d17-80aa-5ea024cb3463"
	copyCounteredJin         = "f5daadc1-98ff-480a-82bb-fe7bfaa7b60e"
	copyCounteredSixthDoctor = "49cb8d81-d8a0-4ae7-9750-6788a3e9c81b"
	copyCounteredStarfleet   = "d5560aaa-7459-498f-b3c5-e096d8c75b51"
	copyCounteredVesuvan     = "6058fab1-9878-42b7-93be-b0a5aa99bd6d"
	copyCounteredPrecursor   = "668fc293-1b8f-4870-9784-4ac660925e30"
	copyCounteredDack        = "9d4b1e44-3c66-4b1b-8a1d-308aa4f841f8"
)

func TestCopyThatSpellCopiesACounteredPermanentSpell(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Reflections of Littjara", "Enchantment", copyCounteredReflections},
		{"Echoes of Eternity", "Kindred Enchantment — Eldrazi", copyCounteredEchoes},
		{"Jin-Gitaxias, Progress Tyrant", "Legendary Creature — Phyrexian Praetor", copyCounteredJin},
		{"The Sixth Doctor", "Legendary Creature — Time Lord Doctor", copyCounteredSixthDoctor},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, countered := range []bool{false, true} {
				g := effectstest.NewCatalogGame(t)
				me := g.Seats[g.Turn.ActiveSeat]
				id := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 5, 5)
				g.WithWriteLock(func() { g.SetNamedTribeForEffect(id, "Golem") })
				spell := effectstest.CastCatalogSpell(t, g, "Test Golem", "Artifact Creature — Golem", "", nil)
				want := 2
				if countered {
					effectstest.CounterNow(t, g, spell)
					want = 1
				}
				effectstest.PassPriorityAroundTable(t, g)
				if n := effectstest.CountBattlefieldNamed(g, me.ID, "Test Golem"); n != want {
					t.Errorf("countered %v: %d Test Golems, want %d (the copy is still made)", countered, n, want)
				}
			}
		})
	}
}

// "When you cast this spell, copy it" is an ability of the spell itself.
func TestCopyThisSpellCopiesItWhenCountered(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	spell := effectstest.CastCatalogSpell(t, g, "Starfleet Communicator", "Artifact — Communicator Equipment", copyCounteredStarfleet, nil)
	effectstest.CounterNow(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Starfleet Communicator"); n != 1 {
		t.Errorf("%d Starfleet Communicators, want 1 (the copy)", n)
	}
}

// Vesuvan Duplimancy copies the creature the spell targeted, not the spell.
func TestVesuvanDuplimancyCopiesTheTargetOfACounteredSpell(t *testing.T) {
	for _, countered := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.B12Push(g, me.ID, "Vesuvan Duplimancy", "Enchantment", copyCounteredVesuvan, 0, 0)
		bear := effectstest.B12Push(g, me.ID, "Test Bear", "Creature — Bear", "", 5, 5)
		spell := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
			[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		if countered {
			effectstest.CounterNow(t, g, spell)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountBattlefieldNamed(g, me.ID, "Test Bear"); n != 2 {
			t.Errorf("countered %v: %d Test Bears, want 2", countered, n)
		}
	}
}

// Precursor Golem reads the one Golem the spell targeted the same way.
func TestPrecursorGolemCopiesACounteredSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	precursor := effectstest.B12Push(g, me.ID, "Precursor Golem", "Artifact Creature — Golem", copyCounteredPrecursor, 3, 3)
	golem := effectstest.B12Push(g, me.ID, "Test Golem", "Artifact Creature — Golem", "", 5, 5)
	spell := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardTarget(precursor))
	effectstest.CounterNow(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, golem); c.DamageMarked != 3 {
		t.Errorf("the other Golem has %d damage, want 3 from the copy", c.DamageMarked)
	}
}

// Dack Fayden's emblem takes the permanents the spell targeted.
func TestDackFaydenEmblemTakesTheTargetOfACounteredSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[1]
	dack := effectstest.PushWalkerForTest(g, me.ID, "Dack Fayden", copyCounteredDack, 6)
	bear := effectstest.B12Push(g, opp.ID, "Test Bear", "Creature — Bear", "", 5, 5)
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, dack, 2, game.ActivateAbilityParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	spell := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardTarget(bear))
	effectstest.CounterNow(t, g, spell)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Controller != me.ID {
		t.Error("the targeted creature was not taken")
	}
}
