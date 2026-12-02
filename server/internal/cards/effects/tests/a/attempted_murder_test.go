package testsa

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap batch d130 (#5459): Attempted Murder.

const attemptedMurderOracle = "89e90361-822f-42b6-9ed9-d94e6d24fb95"

func TestAttemptedMurderIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(attemptedMurderOracle)
	if !ok || spec.Name != "Attempted Murder" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("registration: %+v", spec)
	}
}

// X = 4: four d6 are rolled; every even result puts two -1/-1 counters on the
// creature and every odd one makes a Storm Crow, whatever the dice show.
func TestAttemptedMurderRollsXDiceAndReadsEachOne(t *testing.T) {
	for n := 0; n < 4; n++ {
		g := effectstest.NewCatalogGame(t)
		g.SetRNGKeyForTest(effectstest.RandomModesKey(byte(n * 37)))
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		victim := effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 40})
		id := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Attempted Murder", TypeLine: "Sorcery", ManaCost: "{X}{B}{B}",
			OracleID: attemptedMurderOracle, Owner: me.ID, Controller: me.ID})
		effectstest.FloatMana(t, g, me, "{B}{B}{C}{C}{C}{C}")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 4, Targets: effectstest.CardTarget(victim)}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		rolls := effectstest.RollEventsOf(g)
		if len(rolls) != 4 {
			t.Fatalf("rolled %d dice, want X = 4", len(rolls))
		}
		even, odd := 0, 0
		for _, r := range rolls {
			if r.Sides != 6 {
				t.Fatalf("a d%d was rolled, want six-sided", r.Sides)
			}
			if r.Amount%2 == 0 {
				even++
			} else {
				odd++
			}
		}
		c, _ := effectstest.BattlefieldCard(g, victim)
		if got := c.Counters[game.CounterMinusOne]; got != 2*even {
			t.Fatalf("%d even results gave %d -1/-1 counters, want %d", even, got, 2*even)
		}
		if got := effectstest.TokensNamedControlledBy(g, "Storm Crow", me.ID); got != odd {
			t.Fatalf("%d odd results made %d Storm Crows for the caster, want %d", odd, got, odd)
		}
	}
}

// X = 0 rolls nothing; a non-creature is not a legal target.
func TestAttemptedMurderXZeroRollsNothingAndNeedsACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	rock := effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	victim := effectstest.PushPermanent(g, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Attempted Murder", TypeLine: "Sorcery", ManaCost: "{X}{B}{B}",
		OracleID: attemptedMurderOracle, Owner: me.ID, Controller: me.ID})
	effectstest.FloatMana(t, g, me, "{B}{B}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(rock)}); err == nil {
		t.Fatal("an artifact was a legal target")
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardTarget(victim)}); err != nil {
		t.Fatalf("cast X=0: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.RollEventsOf(g)); n != 0 {
		t.Fatalf("X = 0 rolled %d dice", n)
	}
	if c, _ := effectstest.BattlefieldCard(g, victim); c.Counters[game.CounterMinusOne] != 0 {
		t.Fatal("X = 0 put counters on the creature")
	}
}
