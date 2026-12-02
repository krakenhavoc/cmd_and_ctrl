package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f021 (#6479): Hydradoodle, Urza's Science Fair Project,
// As Luck Would Have It, Sword of Dungeons & Dragons, Chicken à la King.

const (
	f021Hydradoodle = "49b567ed-591e-4a57-9573-7a04b1510623"
	f021Urza        = "d071d5ca-64a4-47bc-aeb1-dd2dbc46a6a3"
	f021AsLuck      = "9ccdb6ca-4d7d-4312-9e4d-5e8644884cbe"
	f021Sword       = "8e0b725c-b27a-4aa2-8e4b-6ab47e73927d"
	f021Chicken     = "e4424b0a-3174-495a-8d0a-da1285d21996"
)

func TestF021CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f021Hydradoodle: "Hydradoodle",
		f021Urza:        "Urza's Science Fair Project",
		f021AsLuck:      "As Luck Would Have It",
		f021Sword:       "Sword of Dungeons & Dragons",
		f021Chicken:     "Chicken à la King",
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

// f021Rolls reads every die rolled after event index `from`.
func f021Rolls(g *game.Game, from int) (out []game.Event) {
	g.WithWriteLock(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

// "As this creature enters, roll X six-sided dice. It enters with a number
// of +1/+1 counters equal to the total." Reach, trample.
func TestHydradoodleRollsXD6AndEntersWithTheirTotal(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	from := len(g.Events)
	h := effectstest.CastXSpell(t, g, "Hydradoodle", "Creature — Hydra Dog", f021Hydradoodle, "{X}{X}{G}{G}", 2, nil)
	if got := f021Rolls(g, from); len(got) != 0 {
		t.Fatalf("rolled %v while the spell was on the stack", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	rolls := f021Rolls(g, from)
	if len(rolls) != 2 {
		t.Fatalf("rolled %d dice, want two d6", len(rolls))
	}
	total := 0
	for _, r := range rolls {
		if r.Sides != 6 {
			t.Errorf("a d%d was rolled", r.Sides)
		}
		total += r.Amount
	}
	if !g.Battlefield.Contains(h) {
		t.Fatal("Hydradoodle is not on the battlefield")
	}
	if n := effectstest.CounterCount(g, h, "+1/+1"); n != total {
		t.Errorf("%d counters, want the total %d", n, total)
	}
	for _, kw := range []string{"reach", "trample"} {
		if !effectstest.HasEffectiveKeyword(t, g, h, kw) {
			t.Errorf("no %s", kw)
		}
	}
}

// "{2}: Roll a six-sided die. This creature gets the indicated result."
func TestUrzasScienceFairProjectGetsTheIndicatedResult(t *testing.T) {
	for i := 0; i < 24; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		p := effectstest.B12Push(g, me.ID, "Urza's Science Fair Project", "Artifact Creature — Construct", f021Urza, 4, 4)
		from := len(g.Events)
		if err := g.ActivateCatalogAbility(me.ID, p, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f021Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		c := effectstest.CardByID(g, p)
		pw, tg := c.CurrentPower(), c.CurrentToughness()
		switch r := rolls[0].Amount; r {
		case 1:
			if pw != 2 || tg != 2 {
				t.Errorf("1: %d/%d, want 2/2", pw, tg)
			}
		case 2, 3, 4, 5:
			if pw != 4 || tg != 4 {
				t.Errorf("%d: %d/%d, want 4/4", r, pw, tg)
			}
			kw := map[int]string{3: "vigilance", 4: "first strike", 5: "flying"}[r]
			if kw != "" && !effectstest.HasEffectiveKeyword(t, g, p, kw) {
				t.Errorf("%d: no %s", r, kw)
			}
			if r == 2 {
				// prevented: it deals no combat damage this turn
				opp := effectstest.OpponentOf(g)
				before := opp.Life
				effectstest.Spm20Combat(t, g, p, opp, nil, 0, 4, false)
				if opp.Life != before {
					t.Errorf("2: combat damage went through (%d -> %d)", before, opp.Life)
				}
			}
		case 6:
			if pw != 6 || tg != 6 {
				t.Errorf("6: %d/%d, want 6/6", pw, tg)
			}
		}
	}
}

// "Whenever you roll a die, put a number of luck counters on this
// enchantment equal to the result. Then if there are 100 or more, you win."
func TestAsLuckWouldHaveItCountsEachDieAndWinsAtAHundred(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	e := effectstest.PushCatalogPermanent(g, me.ID, "As Luck Would Have It", "Enchantment", f021AsLuck, false)
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: me.ID, Source: e, Sides: 6, N: 2}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	total := 0
	for _, r := range f021Rolls(g, from) {
		total += r.Amount
	}
	if n := effectstest.CounterCount(g, e, "luck"); n != total {
		t.Errorf("%d luck counters, want %d (one batch per die)", n, total)
	}
	if g.State == game.StateEnded {
		t.Fatal("won with a handful of counters")
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(e, "luck", 99-total); err != nil {
			t.Fatal(err)
		}
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: me.ID, Source: e, Sides: 6, N: 1}); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if g.State != game.StateEnded || g.Outcome == nil || g.Outcome.Winner != me.ID {
		t.Errorf("state %v outcome %v, want a win for the controller at 100 counters", g.State, g.Outcome)
	}
}

// An opponent's roll is not "you roll".
func TestAsLuckWouldHaveItIgnoresAnOpponentsRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	e := effectstest.PushCatalogPermanent(g, me.ID, "As Luck Would Have It", "Enchantment", f021AsLuck, false)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: opp.ID, Source: e, Sides: 6, N: 1}); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CounterCount(g, e, "luck"); n != 0 {
		t.Errorf("%d luck counters from an opponent's die", n)
	}
}

// Chicken: a natural 6 on any player's d6 puts a +1/+1 counter on each
// Bird, whoever controls it; the Bird-tap cost rolls a d6.
func TestChickenALaKingCountersEachBirdOnASix(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	chicken := effectstest.B12Push(g, me.ID, "Chicken à la King", "Creature — Bird Noble", f021Chicken, 2, 2)
	theirBird := effectstest.B12Push(g, opp.ID, "Their Bird", "Creature — Bird", "", 1, 1)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	// Activate until a 6 comes up (each activation taps a Bird): use the
	// dice door directly with a d6 pair so the loop is short.
	for i := 0; i < 200; i++ {
		var got []int
		from := len(g.Events)
		g.WithWriteLock(func() {
			if err := g.RollDiceThenForEffect(game.DiceRoll{Player: opp.ID, Source: theirBird, Sides: 6, N: 1}); err != nil {
				t.Fatal(err)
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		for _, r := range f021Rolls(g, from) {
			got = append(got, r.Amount)
		}
		if len(got) == 1 && got[0] == 6 {
			if effectstest.CounterCount(g, chicken, "+1/+1") != 1 || effectstest.CounterCount(g, theirBird, "+1/+1") != 1 {
				t.Fatalf("a 6 left counters chicken=%d theirs=%d, want one on each Bird",
					effectstest.CounterCount(g, chicken, "+1/+1"), effectstest.CounterCount(g, theirBird, "+1/+1"))
			}
			if effectstest.CounterCount(g, bear, "+1/+1") != 0 {
				t.Error("a non-Bird got a counter")
			}
			return
		}
		if effectstest.CounterCount(g, chicken, "+1/+1") != 0 {
			t.Fatalf("a roll of %v gave a counter", got)
		}
	}
	t.Fatal("never rolled a 6 in 200 tries")
}

func TestChickenALaKingTapABirdToRollAD6(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	chicken := effectstest.B12Push(g, me.ID, "Chicken à la King", "Creature — Bird Noble", f021Chicken, 2, 2)
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, chicken, 0, game.ActivateAbilityParams{TapIDs: []uuid.UUID{chicken}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if rolls := f021Rolls(g, from); len(rolls) != 1 || rolls[0].Sides != 6 || rolls[0].Actor != me.ID {
		t.Fatalf("rolled %v, want one d6 by the controller", rolls)
	}
	if !effectstest.CardByID(g, chicken).Tapped {
		t.Error("the Bird was not tapped to pay")
	}
}

// Sword of Dungeons & Dragons: +2/+2, protection from Rogues and Clerics,
// and a 4/4 Dragon token with a d20 on combat damage to a player; a 20
// repeats the process.
func TestSwordOfDungeonsAndDragonsGrantsAndMakesDragons(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.OpponentOf(g)
	sword := effectstest.PushCatalogPermanent(g, me.ID, "Sword of Dungeons & Dragons", "Artifact — Equipment", f021Sword, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.NcdAttach(t, g, sword, bear)
	g.RunStateChecksForTest()
	c := effectstest.CardByID(g, bear)
	if c.CurrentPower() != 4 || c.CurrentToughness() != 4 {
		t.Errorf("equipped Bear is %d/%d, want 4/4", c.CurrentPower(), c.CurrentToughness())
	}
	for _, kw := range []string{"protection from Rogues", "protection from Clerics"} {
		if !effectstest.HasEffectiveKeyword(t, g, bear, kw) {
			t.Errorf("no %s", kw)
		}
	}
	before := len(g.Battlefield.Cards)
	from := len(g.Events)
	effectstest.DealCombatDamageToPlayer(g, bear, opp.ID, 4)
	for i := 0; i < 6; i++ {
		effectstest.PassPriorityAroundTable(t, g)
	}
	rolls := f021Rolls(g, from)
	if len(rolls) < 1 {
		t.Fatal("no d20 was rolled")
	}
	dragons := 0
	for _, bc := range g.Battlefield.Cards {
		if bc.IsToken() && bc.HasSubtype("Dragon") && bc.CurrentPower() == 4 {
			dragons++
		}
	}
	if dragons != len(rolls) {
		t.Errorf("%d Dragons for %d rolls (every roll follows a token): before=%d", dragons, len(rolls), before)
	}
	for i, r := range rolls {
		if r.Sides != 20 {
			t.Errorf("roll %d is a d%d", i, r.Sides)
		}
		if i < len(rolls)-1 && r.Amount != 20 {
			t.Errorf("roll %d (%d) repeated without a 20", i, r.Amount)
		}
	}
	if last := rolls[len(rolls)-1]; last.Amount == 20 {
		t.Error("the last roll was a 20 yet the process did not repeat")
	}
}
