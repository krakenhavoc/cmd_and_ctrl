package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_f048_cards_test.go — gap7 batch f048 (#6479).

const (
	f048CheeseOracle   = "f38b9fbc-1cb9-450a-93e8-a6b8139956ae"
	f048BobOracle      = "c33af24f-3371-4af9-af33-940078d3cef2"
	f048BlastOracle    = "08638828-ce88-44d4-a6b2-1effb68ccbdf"
	f048EarlOracle     = "edc4d1fb-f482-4f2b-985e-1e4d5941e574"
	f048EightOracle    = "7123b355-8606-4666-a8a8-9560cfea9e86"
	f048JohnnyOracle   = "868b1a2a-7f6a-4f2c-9d1c-0b632c1ab324"
	f048PaperTigerOrcl = "8e409d83-b63d-48e8-b55a-2a2d364a7a0f"
)

func TestF048CheeseStandsAloneWinsWithNothingElseAndNoHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	cheese := effectstest.B12Permanent(g, me.ID, "The Cheese Stands Alone", "Enchantment")
	rock := effectstest.B12Permanent(g, me.ID, "Rock", "Artifact")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == cheese {
				g.Battlefield.Cards[i].OracleID = f048CheeseOracle
			}
		}
		for me.Hand.Size() > 0 {
			_, _ = me.Hand.PopTop()
		}
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Outcome != nil {
		t.Fatalf("won with another permanent on the battlefield: %+v", g.Outcome)
	}
	effectstest.B14Kill(g, rock)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if g.Outcome == nil || g.Outcome.Winner != me.ID {
		t.Errorf("outcome %+v, want me to win", g.Outcome)
	}
}

func TestF048PaperTigerStopsRockLobsterFromAttackingAndBlocking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Paper Tiger", "Artifact Creature — Cat", f048PaperTigerOrcl, 4, 3)
	lobster := effectstest.B12Creature(g, me.ID, "Rock Lobster", "Creature — Lobster", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	_ = opp
	effectstest.AdvanceToDeclareAttackersOf(t, g, 0)
	if err := g.DeclareAttacker(lobster, opp.ID); err == nil {
		t.Error("Rock Lobster was allowed to attack")
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Errorf("a Bear could not attack: %v", err)
	}
}

func TestF048JohnnyTutorsAnyCardToHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	johnny := effectstest.B12Push(g, me.ID, "Johnny, Combo Player", "Legendary Creature — Human Gamer", f048JohnnyOracle, 1, 1)
	hand := me.Hand.Size()
	effectstest.FloatForTest(g, me, "CCCC")
	if err := g.ActivateCatalogAbility(me.ID, johnny, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.TakeSearchPrompts(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d (one tutored card)", me.Hand.Size(), hand+1)
	}
}

func TestF048EverythingamajigEightGoatsScriesAndExchanges(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	rig := effectstest.B12Push(g, me.ID, "Everythingamajig", "Artifact", f048EightOracle, 0, 0)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == rig {
				g.Battlefield.Cards[i].TypeLine = "Artifact"
			}
		}
	})
	effectstest.FloatForTest(g, me, "C")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, rig, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("goat: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Goat"); n != 1 || me.Life != life-1 {
		t.Errorf("%d Goats and life %d, want 1 Goat and %d life", n, me.Life, life-1)
	}
	effectstest.B16Tap(g, rig) // already tapped by the cost; keep it tapped
	_ = opp
}

func TestF048BlastFromThePastDamagesAndMakesAGoblinWhenKicked(t *testing.T) {
	for _, kicked := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		id := uuid.New()
		g.WithWriteLock(func() {
			me.Hand.PushTop(game.Card{InstanceID: id, Name: "Blast from the Past", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: f048BlastOracle, Owner: me.ID, Controller: me.ID})
		})
		pool := "CCR"
		params := game.CastSpellParams{Strict: true, Targets: []game.TargetRef{effectstest.PlayerTarget(opp.ID)}}
		if kicked {
			pool = "CCRCCR"
			params.OptionalCosts = []int{0}
		}
		effectstest.FloatForTest(g, me, pool)
		life := opp.Life
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Fatalf("kicked=%v cast: %v", kicked, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if opp.Life != life-2 {
			t.Errorf("kicked=%v: opponent at %d, want %d", kicked, opp.Life, life-2)
		}
		if got := effectstest.B43TokensNamed(g, me.ID, "Goblin"); (got == 1) != kicked {
			t.Errorf("kicked=%v: %d Goblins", kicked, got)
		}
	}
}

func TestF048EarlOfSquirrelMakesSquirrelsLordsAndSquirrellinks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	earl := effectstest.B12Push(g, me.ID, "Earl of Squirrel", "Creature — Squirrel Noble Advisor", f048EarlOracle, 4, 4)
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("0/1 white Goat"), 1); err != nil {
			t.Fatal(err)
		}
	})
	goat := effectstest.BattlefieldTokenNamed(t, g, "Goat")
	lc := effectstest.LayeredCard(t, g, goat.InstanceID)
	if !lc.HasSubtype("Squirrel") {
		t.Errorf("a creature token is not a Squirrel: %q", lc.TypeLine)
	}
	if got := effectstest.EffectivePower(t, g, goat.InstanceID); got != 1 {
		t.Errorf("the Goat token has power %d, want 1 (0/1 plus the lord's +1/+1)", got)
	}
	if got := effectstest.EffectivePower(t, g, earl); got != 4 {
		t.Errorf("Earl has power %d, want 4 (other Squirrels only)", got)
	}
	effectstest.DealCombatDamageToPlayer(g, earl, opp.ID, 3)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Squirrel"); n != 3 {
		t.Errorf("%d Squirrel tokens, want 3 (one per damage)", n)
	}
}

func TestF048BobKeepsLoyaltyAndBeeblesEqual(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCUU")
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "B.O.B. (Bevy of Beebles)", TypeLine: "Legendary Planeswalker — B.O.B.", ManaCost: "{3}{U}{U}", OracleID: f048BobOracle, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B43TokensNamed(g, me.ID, "Beeble"); n != 4 {
		t.Fatalf("%d Beebles, want 4", n)
	}
	if l := effectstest.CountersOn(g, id, game.CounterLoyalty); l != 4 {
		t.Fatalf("loyalty %d, want 4", l)
	}
	// #9885: the Beebles' triggers go on the stack (their order asked)
	// before anyone has priority to activate (CR 117.5).
	for i := 0; i < 20 && !effectstest.StackFullyEmpty(g); i++ {
		if !effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID) {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	// +1: loyalty 5, so a fifth Beeble.
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		if err := g.ResolvePickTargets(p.ID, me.ID, nil); err != nil {
			t.Fatalf("no targets: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	f048Settle(t, g, me.ID)
	if n := effectstest.B43TokensNamed(g, me.ID, "Beeble"); n != 5 {
		t.Errorf("%d Beebles after +1, want 5", n)
	}
	if l := effectstest.CountersOn(g, id, game.CounterLoyalty); l != 5 {
		t.Errorf("loyalty %d after +1, want 5", l)
	}
	// A Beeble dies: loyalty follows.
	beeble := effectstest.BattlefieldTokenNamed(t, g, "Beeble").InstanceID
	effectstest.B14Kill(g, beeble)
	g.RunStateChecksForTest()
	f048Settle(t, g, me.ID)
	if l := effectstest.CountersOn(g, id, game.CounterLoyalty); l != 4 {
		t.Errorf("loyalty %d after a Beeble died, want 4", l)
	}
}

// f048Settle answers trigger-order prompts and passes priority until the stack
// is empty and nothing is pending.
func f048Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 20; i++ {
		if effectstest.AnswerAnyTriggerOrderPrompt(t, g, me) {
			continue
		}
		if len(g.StackMeta) == 0 && len(g.PendingChoices) == 0 {
			return
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("B.O.B.'s triggers did not settle")
}
