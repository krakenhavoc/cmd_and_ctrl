package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f083_test.go — gap7 batch f083 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f083AngelicReward   = "699380f9-a032-4838-baf1-1575f37eb642"
	f083Baloth          = "ee4c29c3-f790-4e5e-a0d1-d47af7b62753"
	f083CompoundFract   = "1722d6d0-b435-4d4a-af33-21aab2199f6c"
	f083Confront        = "beb3f812-da58-4f03-915b-dc473cd01554"
	f083CruelCut        = "39b7f3cc-e229-4cdf-9d85-db0b17203d7e"
	f083FeralRoar       = "f3c413ca-835b-4fb2-b600-387c01f314a7"
	f083HallowedPriest  = "01dc15ee-83de-49d5-aa37-e0bdd419887e"
	f083InspiringCmdr   = "b26b1d22-3882-4aa9-b86b-f3748a6c9a25"
	f083NimblePilferer  = "6de183ad-8cdf-4fa6-b17d-5ba1b480849a"
	f083RiversFavorOrac = "0a576352-ed10-4a54-b886-d664432277c2"
)

func TestF083EveryCardIsRegisteredFull(t *testing.T) {
	for _, id := range []string{f083AngelicReward, f083Baloth, f083CompoundFract, f083Confront, f083CruelCut,
		f083FeralRoar, f083HallowedPriest, f083InspiringCmdr, f083NimblePilferer, f083RiversFavorOrac} {
		s, ok := effects.Lookup(id)
		if !ok {
			t.Errorf("%s is not registered", id)
			continue
		}
		if s.Completeness != effects.CompletenessFull {
			t.Errorf("%s is %v, want Full", s.Name, s.Completeness)
		}
	}
}

func TestF083AurasPumpTheEnchantedCreature(t *testing.T) {
	for _, tc := range []struct {
		name, oracle string
		p, t         int
		flying       bool
	}{
		{"Angelic Reward", f083AngelicReward, 5, 5, true},
		{"River's Favor", f083RiversFavorOrac, 3, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			bear := effectstest.AuraBear(g, me.ID)
			aura := effectstest.AuraCast(t, g, tc.name, tc.oracle, bear)
			if got := effectstest.ZoneOf(g, aura); got != game.ZoneBattlefield {
				t.Fatalf("the Aura is in %v", got)
			}
			if p, th := effectstest.EffectivePTOf(t, g, bear); p != tc.p || th != tc.t {
				t.Errorf("enchanted Bear is %d/%d, want %d/%d", p, th, tc.p, tc.t)
			}
			if got := effectstest.HasEffectiveKeyword(t, g, bear, "flying"); got != tc.flying {
				t.Errorf("flying = %v, want %v", got, tc.flying)
			}
		})
	}
}

func TestF083BalothPackhunterCountersOnOtherPackhunters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Baloth Packhunter", OracleID: f083Baloth,
		TypeLine: "Creature — Beast", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	other := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears",
		TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Baloth Packhunter", OracleID: f083Baloth,
		TypeLine: "Creature — Beast", Power: 3, Toughness: 3, Owner: opp.ID, Controller: opp.ID})
	// A new Packhunter enters from hand.
	fresh := effectstest.CastCatalogSpell(t, g, "Baloth Packhunter", "Creature — Beast", f083Baloth, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, fresh); got != game.ZoneBattlefield {
		t.Fatalf("the new Packhunter is in %v", got)
	}
	if n := effectstest.CounterCount(g, mine, game.CounterPlusOne); n != 2 {
		t.Errorf("my other Packhunter gets two counters: %d", n)
	}
	if n := effectstest.CounterCount(g, fresh, game.CounterPlusOne); n != 0 {
		t.Errorf("the entering Packhunter is not 'other': %d", n)
	}
	if n := effectstest.CounterCount(g, other, game.CounterPlusOne); n != 0 {
		t.Errorf("a creature with another name gets none: %d", n)
	}
	if n := effectstest.CounterCount(g, theirs, game.CounterPlusOne); n != 0 {
		t.Errorf("an opponent's Packhunter gets none: %d", n)
	}
}

func TestF083CompoundFractureCountsCopiesInYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Big", TypeLine: "Creature — Giant",
		Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID})
	for i := 0; i < 2; i++ {
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Compound Fracture", OracleID: f083CompoundFract, TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	}
	me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Other Spell", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	effectstest.CastCatalogSpell(t, g, "Compound Fracture", "Instant", f083CompoundFract,
		[]game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	// -1/-1, and an additional -1/-1 for each of the two copies already in the graveyard.
	if p, th := effectstest.EffectivePTOf(t, g, big); p != 2 || th != 2 {
		t.Errorf("Big is %d/%d, want 2/2", p, th)
	}
}

func TestF083ConfrontTheAssaultNeedsAnAttackerOnYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := effectstest.SeatsForCombat(g)
	// No attacker: the cast is refused.
	id := uuid.New()
	them.Hand.PushTop(game.Card{InstanceID: id, Name: "Confront the Assault", TypeLine: "Instant", OracleID: f083Confront, Owner: them.ID, Controller: them.ID})
	if err := g.CastSpell(them.ID, id, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("cast with no creature attacking: want a refusal")
	}
	atk := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Attacker", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(atk, them.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if err := g.CastSpell(them.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast with an attacker on you: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, them.ID, "Spirit"); n != 3 {
		t.Errorf("three Spirit tokens: %d", n)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Spirit" && (c.Power != 1 || c.Toughness != 1 || !game.HasKeyword(&c, "flying")) {
			t.Errorf("Spirit is a 1/1 flyer: %+v", c)
		}
	}
}

func TestF083CruelCutOnlyTargetsPowerTwoOrLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	small := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Small", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Big", TypeLine: "Creature — Giant",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Cruel Cut", TypeLine: "Instant", OracleID: f083CruelCut, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: big}}}); err == nil {
		t.Fatal("a power 3 creature must not be a legal target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: small}}}); err != nil {
		t.Fatalf("a power 2 creature is legal: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ZoneOf(g, small); got != game.ZoneGraveyard {
		t.Errorf("the small creature is in %v", got)
	}
	if got := effectstest.ZoneOf(g, big); got != game.ZoneBattlefield {
		t.Errorf("the big creature is in %v", got)
	}
}

func TestF083FeralRoarGivesPlusFourPlusFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.AuraBear(g, me.ID)
	effectstest.CastCatalogSpell(t, g, "Feral Roar", "Sorcery", f083FeralRoar, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, th := effectstest.EffectivePTOf(t, g, bear); p != 6 || th != 6 {
		t.Errorf("Bear is %d/%d, want 6/6", p, th)
	}
}

func TestF083HallowedPriestGrowsWhenYouGainLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	priest := effectstest.PushCatalogPermanent(g, me.ID, "Hallowed Priest", "Creature — Human Cleric", f083HallowedPriest, false)
	effectstest.GainLifeNow(t, g, priest, me, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, priest, game.CounterPlusOne); n != 1 {
		t.Errorf("one counter for gaining life: %d", n)
	}
	effectstest.GainLifeNow(t, g, priest, opp, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, priest, game.CounterPlusOne); n != 1 {
		t.Errorf("an opponent's life gain does nothing: %d", n)
	}
}

func TestF083InspiringCommanderRewardsSmallCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, "Inspiring Commander", "Creature — Human Soldier", f083InspiringCmdr, false)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	cast := func(name string, power int) {
		t.Helper()
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", Power: power, Toughness: power, Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("CastSpell %s: %v", name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	life, hand := me.Life, me.Hand.Size()
	cast("Small Bear", 2)
	if me.Life != life+1 || me.Hand.Size() != hand+1 {
		t.Errorf("a power 2 creature entering: life %d→%d, hand %d→%d", life, me.Life, hand, me.Hand.Size())
	}
	life, hand = me.Life, me.Hand.Size()
	cast("Big Bear", 3)
	if me.Life != life || me.Hand.Size() != hand {
		t.Errorf("a power 3 creature does nothing: life %d→%d, hand %d→%d", life, me.Life, hand, me.Hand.Size())
	}
}

func TestF083NimblePilfererHasFlash(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, "Nimble Pilferer", "Creature — Human Rogue", f083NimblePilferer, false)
	if !effectstest.HasEffectiveKeyword(t, g, id, "flash") {
		t.Error("Nimble Pilferer has flash")
	}
}
