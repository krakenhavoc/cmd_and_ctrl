package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 batch f023 (#6479): Strategy, Schmategy, Time Out, Atomwheel
// Acrobats, Bamboozling Beeble, Boing!, Celebr-8000.

const (
	f023Strategy = "9b02fc38-d155-4bde-b8c3-e3b92975cfc5"
	f023TimeOut  = "d82f6c74-003a-43c5-bee4-cb58677b63f0"
	f023Atomwh   = "0e9551ef-8aee-46ed-b21f-162c64213437"
	f023Beeble   = "b8645fe4-884b-4511-b138-ea4ba2eee943"
	f023Boing    = "8b1fc306-0d8f-4edb-b197-2e99f10c599e"
	f023Celebr   = "058f74f6-eeed-4ee8-8574-f95fea8d8f14"
)

func TestF023CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f023Strategy: "Strategy, Schmategy", f023TimeOut: "Time Out", f023Atomwh: "Atomwheel Acrobats",
		f023Beeble: "Bamboozling Beeble", f023Boing: "Boing!", f023Celebr: "Celebr-8000",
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

func f023Rolls(g *game.Game, from int) (out []game.Event) {
	g.WithWriteLock(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

// Strategy, Schmategy: every roll's row is applied, and a 6 owes two more
// processes.
func TestStrategySchmategyAppliesEachRollsRow(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 120 && !(seen[2] && seen[3] && seen[4] && seen[5] && seen[6]); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		art := effectstest.PushCatalogPermanent(g, opp.ID, "Test Artifact", "Artifact", "", false)
		land := effectstest.PushCatalogPermanent(g, opp.ID, "Test Land", "Basic Land — Plains", "", false)
		bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
		effectstest.PutInHand(me, game.Card{InstanceID: uuid.New(), Name: "Old Card", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
		for k := 0; k < 30; k++ {
			effectstest.TopLibraryCard(me, "Lib Card", "Sorcery")
			effectstest.TopLibraryCard(opp, "Lib Card", "Sorcery")
		}
		myLife, oppLife := me.Life, opp.Life
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Strategy, Schmategy", "Sorcery", f023Strategy, nil)
		for k := 0; k < 8; k++ {
			effectstest.PassPriorityAroundTable(t, g)
		}
		rolls := f023Rolls(g, from)
		count := map[int]int{}
		for _, r := range rolls {
			if r.Sides != 6 {
				t.Fatalf("rolled a d%d", r.Sides)
			}
			count[r.Amount]++
			seen[r.Amount] = true
		}
		if want := 1 + 2*count[6]; len(rolls) != want {
			t.Fatalf("%d rolls for %d sixes, want %d", len(rolls), count[6], want)
		}
		if gone := !g.Battlefield.Contains(art); gone != (count[2] > 0) {
			t.Errorf("rolls %v: artifact gone=%v", count, gone)
		}
		if gone := !g.Battlefield.Contains(land); gone != (count[3] > 0) {
			t.Errorf("rolls %v: land gone=%v", count, gone)
		}
		if gone := !g.Battlefield.Contains(bear); gone != (count[4] > 0) {
			t.Errorf("rolls %v: creature gone=%v", count, gone)
		}
		if dmg := 3 * count[4]; me.Life != myLife-dmg || opp.Life != oppLife-dmg {
			t.Errorf("rolls %v: life %d/%d from %d/%d, want -%d each", count, me.Life, opp.Life, myLife, oppLife, dmg)
		}
		if count[5] > 0 && (len(me.Hand.Cards) != 7 || effectstest.HandHasNamed(me, "Old Card")) {
			t.Errorf("rolls %v: hand of %d, old card kept=%v", count, len(me.Hand.Cards), effectstest.HandHasNamed(me, "Old Card"))
		}
		if count[5] == 0 && !effectstest.HandHasNamed(me, "Old Card") {
			t.Errorf("rolls %v: hand discarded without a 5", count)
		}
	}
	for r := 2; r <= 6; r++ {
		if !seen[r] {
			t.Errorf("never rolled a %d", r)
		}
	}
}

// Time Out: beneath the top X cards of the owner's library.
func TestTimeOutPutsThePermanentBeneathTheTopXCards(t *testing.T) {
	for i := 0; i < 10; i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		opp := effectstest.OpponentOf(g)
		bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
		for k := 0; k < 12; k++ {
			effectstest.TopLibraryCard(opp, "Lib Card", "Sorcery")
		}
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Time Out", "Instant", f023TimeOut, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f023Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		if g.Battlefield.Contains(bear) {
			t.Fatal("the permanent stayed on the battlefield")
		}
		pos := -1
		for idx, c := range opp.Library.Cards {
			if c.Name == "Their Bear" {
				pos = len(opp.Library.Cards) - idx
			}
		}
		if want := rolls[0].Amount + 1; pos != want {
			t.Fatalf("after a %d it is %d from the top, want %d", rolls[0].Amount, pos, want)
		}
	}
}

// Atomwheel Acrobats: a +1/+1 counter per point on each 1 or 2 you roll.
func TestAtomwheelAcrobatsCountsOnesAndTwos(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	a := effectstest.B12Push(g, me.ID, "Atomwheel Acrobats", "Creature — Elf Performer", f023Atomwh, 3, 2)
	total := 0
	for i := 0; i < 8; i++ {
		from := len(g.Events)
		if err := g.ActivateCatalogAbility(me.ID, a, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f023Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		if r := rolls[0].Amount; r <= 2 {
			total += r
		}
		if n := effectstest.CounterCount(g, a, game.CounterPlusOne); n != total {
			t.Fatalf("after %d rolls: %d counters, want %d", i+1, n, total)
		}
	}
}

// Bamboozling Beeble: the next roll becomes one more die, one ignored.
func TestBamboozlingBeebleAddsADieForTheNextRoll(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	b := effectstest.B12Push(g, me.ID, "Bamboozling Beeble", "Creature — Beeble", f023Beeble, 1, 1)
	if !effectstest.HasEffectiveKeyword(t, g, b, "protection from Robots") {
		t.Error("no protection from Robots")
	}
	if err := g.ActivateCatalogAbility(me.ID, b, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: opp.ID, Source: b, Sides: 6, N: 1}); err != nil {
			t.Fatal(err)
		}
	})
	c := effectstest.SfkPrompt(g, "dice/ignore-roll")
	if c == nil || c.Chooser != me.ID {
		t.Fatalf("no roll-to-ignore question for the Beeble's controller: %+v", c)
	}
	if dice := effectstest.SfkRolls(t, c); len(dice) != 2 {
		t.Fatalf("%d dice, want 2", len(dice))
	}
}

// Boing!: bounce, then roll; a 3 or less scries that many.
func TestBoingBouncesThenRollsAndScries(t *testing.T) {
	seenScry, seenNo := false, false
	for i := 0; i < 40 && !(seenScry && seenNo); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
		bear := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
		for k := 0; k < 8; k++ {
			effectstest.TopLibraryCard(me, "Lib Card", "Sorcery")
		}
		from := len(g.Events)
		effectstest.CastCatalogSpell(t, g, "Boing!", "Instant", f023Boing, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		effectstest.PassPriorityAroundTable(t, g)
		if g.Battlefield.Contains(bear) {
			t.Fatal("the creature was not returned")
		}
		rolls := f023Rolls(g, from)
		if len(rolls) != 1 || rolls[0].Sides != 6 {
			t.Fatalf("rolled %v, want one d6", rolls)
		}
		scry := effectstest.ScryChoiceFor(g, me.ID)
		if r := rolls[0].Amount; r <= 3 {
			seenScry = true
			if scry == nil {
				t.Fatalf("rolled %d and did not scry", r)
			}
			effectstest.AnswerScryKeepAll(t, g, me.ID)
		} else {
			seenNo = true
			if scry != nil {
				t.Fatalf("rolled %d and scried", r)
			}
		}
	}
	if !seenScry || !seenNo {
		t.Fatalf("scry=%v no-scry=%v", seenScry, seenNo)
	}
}

// Celebr-8000: each 1 is +1/+1, every other die an ability, doubles double
// strike.
func TestCelebr8000RollsAtBeginningOfCombat(t *testing.T) {
	seenDoubles, seenOne := false, false
	for i := 0; i < 60 && !(seenDoubles && seenOne); i++ {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		c := effectstest.B12Push(g, me.ID, "Celebr-8000", "Artifact Creature — Clown Robot", f023Celebr, 3, 3)
		from := len(g.Events)
		effectstest.AdvanceTo(t, g, game.StepBeginCombat)
		effectstest.PassPriorityAroundTable(t, g)
		rolls := f023Rolls(g, from)
		if len(rolls) != 2 {
			t.Fatalf("rolled %v, want two d6", rolls)
		}
		ones := 0
		want := map[string]bool{}
		for _, r := range rolls {
			switch r.Amount {
			case 1:
				ones++
				seenOne = true
			case 2:
				want["menace"] = true
			case 3:
				want["vigilance"] = true
			case 4:
				want["lifelink"] = true
			case 5:
				want["flying"] = true
			case 6:
				want["indestructible"] = true
			}
		}
		if rolls[0].Amount == rolls[1].Amount {
			want["double strike"] = true
			seenDoubles = true
		}
		card := effectstest.CardByID(g, c)
		if card.CurrentPower() != 3+ones || card.CurrentToughness() != 3+ones {
			t.Errorf("rolls %d,%d: %d/%d, want %d/%d", rolls[0].Amount, rolls[1].Amount, card.CurrentPower(), card.CurrentToughness(), 3+ones, 3+ones)
		}
		for _, kw := range []string{"menace", "vigilance", "lifelink", "flying", "indestructible", "double strike"} {
			if got := effectstest.HasEffectiveKeyword(t, g, c, kw); got != want[kw] {
				t.Errorf("rolls %d,%d: %s=%v, want %v", rolls[0].Amount, rolls[1].Amount, kw, got, want[kw])
			}
		}
	}
	if !seenDoubles || !seenOne {
		t.Fatalf("doubles=%v one=%v", seenDoubles, seenOne)
	}
}
