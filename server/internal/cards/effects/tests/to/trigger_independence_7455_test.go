package teststo

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7455_test.go — #7455: the batches of the trig24
// audit that asked for an order that could not change the game: Ral,
// Crackling Wit's loyalty counter beside prowess, a team of trainees,
// Lorescale Coatl's draws, and two increments. Each goes on with no
// prompt, and still asks when something on the board makes it matter.

const (
	i7455Ral         = "3c970f43-17da-4187-a084-efd53b579067"
	i7455Tethermage  = "80c2784b-f27d-4a51-9380-171eb32b961d"
	i7455Coatl       = "c87440aa-4616-49ff-a211-ebdc37767f62"
	i7455Cadet       = "08a40717-c272-42e6-adb1-0148614b1202"
	i7455Trainee     = "e1733392-1402-458b-bbc7-673d733c731c"
	i7455GryffRider  = "e1ca5c24-bbd8-4eed-bb2b-17163f90e72b"
	i7455Sharp       = "40d6e1ff-995b-42fc-8146-8d5e5f1adcd9"
	i7455Initiate    = "317169b8-9014-48e6-862b-ca21b706846e"
	i7455Colony      = "20f3388f-0931-4a09-bcda-96deb01e1787"
	i7455Graffalon   = "9494c499-6ead-491f-aeb0-6dbfac4d960c"
	i7455SorceryType = "Sorcery"
)

func pushRal7455(g *game.Game, me uuid.UUID) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Ral, Crackling Wit", OracleID: i7455Ral,
		TypeLine: "Legendary Planeswalker — Ral", Owner: me, Controller: me,
		Counters: map[string]int{game.CounterLoyalty: 4},
	})
}

// ralAndMonks seats Ral beside three prowess creatures, the audit's
// seed 880302 batch, in my main phase.
func ralAndMonks(t *testing.T) (g *game.Game, me *game.Player, ral uuid.UUID, monks []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	effectstest.ToMain(t, g)
	ral = pushRal7455(g, me.ID)
	for range 3 {
		monks = append(monks, effectstest.PushProwessCreature(g, me.ID, "Monk", 1, 2))
	}
	return g, me, ral, monks
}

func TestRalBesideProwessDoesNotAsk(t *testing.T) {
	g, _, ral, monks := ralAndMonks(t)
	effectstest.CastNoncreature(t, g)
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.CounterCount(g, ral, game.CounterLoyalty); n != 5 {
		t.Errorf("Ral has %d loyalty, want 5", n)
	}
	for _, m := range monks {
		if p := effectstest.EffectivePower(t, g, m); p != 2 {
			t.Errorf("a Monk has power %d, want 2", p)
		}
	}
}

// A creature that has dealt Ral damage names him in its own record of
// whom it has damaged this game, for the rest of the game. The record
// follows nothing, so it is no reason to ask.
func TestRalBesideProwessDoesNotAskOnceACreatureHasDamagedHim(t *testing.T) {
	g, _, ral, _ := ralAndMonks(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B21Push(g, opp.ID, "Ogre", "Creature — Ogre", "", 1, 3)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: ogre, Target: ral, Amount: 1})
	})
	recorded := false
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == ogre {
			for _, ref := range c.DealtDamageThisGame {
				recorded = recorded || ref.ID == ral
			}
		}
	}
	if !recorded {
		t.Fatal("the Ogre keeps no record of the damage it dealt Ral: this test proves nothing")
	}
	effectstest.CastNoncreature(t, g)
	effectstest.SettleWithoutPrompts(t, g)
	if n := effectstest.CounterCount(g, ral, game.CounterLoyalty); n != 5 {
		t.Errorf("Ral has %d loyalty, want 5", n)
	}
}

// What does make the order matter: Inspired Tethermage's trigger on the
// loyalty counter goes on the stack above whatever of the batch is left.
// And what the check still asks about without knowing whether it would
// trigger (owner decision 3 of ADR 0018's #3013 amendment): Cloaked
// Cadet watches counters, though not loyalty counters.
func TestRalBesideProwessAsksBesideACounterWatcher(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Inspired Tethermage", "Creature — Human Wizard", i7455Tethermage},
		{"Cloaked Cadet", "Creature — Human Ranger", i7455Cadet},
	} {
		t.Run(w.name, func(t *testing.T) {
			g, me, _, _ := ralAndMonks(t)
			effectstest.B21Push(g, me.ID, w.name, w.typeLine, w.oracle, 2, 2)
			before := promptsByReason(t, game.TriggerOrderReasonReactor)
			effectstest.CastNoncreature(t, g)
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if ch == nil || len(ch.TriggerOrderIDs) != 4 {
				t.Fatalf("want an order prompt for four triggers, got %+v", ch)
			}
			if want := w.name + " watches counters being put on permanents."; ch.TriggerOrderWhy != want {
				t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
			}
			if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
				t.Errorf("counted %v under reactor, want 1", got)
			}
		})
	}
}

// Two draws put two of each Coatl's counters in one batch: four items,
// two pairs of the same ability of the same creature.
func TestTwoCoatlsOnTwoDrawsDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	a := effectstest.B21Push(g, me.ID, "Lorescale Coatl", "Creature — Snake", i7455Coatl, 2, 2)
	b := effectstest.B21Push(g, me.ID, "Lorescale Coatl", "Creature — Snake", i7455Coatl, 2, 2)
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("two Coatls on two draws asked for an order: %s", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 2 {
			t.Errorf("a Coatl has %d counters, want 2", n)
		}
	}
}

func TestTwoCoatlsOnTwoDrawsAskBesideACounterWatcher(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.B21Push(g, me.ID, "Lorescale Coatl", "Creature — Snake", i7455Coatl, 2, 2)
	effectstest.B21Push(g, me.ID, "Lorescale Coatl", "Creature — Snake", i7455Coatl, 2, 2)
	effectstest.B21Push(g, me.ID, "Cloaked Cadet", "Creature — Human Ranger", i7455Cadet, 2, 2)
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(me.ID, 2); err != nil {
			t.Fatal(err)
		}
	})
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil || !strings.HasPrefix(ch.TriggerOrderWhy, "Cloaked Cadet watches counters") {
		t.Fatalf("want a prompt naming Cloaked Cadet, got %+v", ch)
	}
}

func TestTrainingDeclaresItsCounter(t *testing.T) {
	want := game.FootprintStep{Kind: game.FootprintCounterOnSource, N: 1, Counter: game.CounterPlusOne}
	for name, oracle := range map[string]string{
		"Parish-Blade Trainee": i7455Trainee, "Gryff Rider": i7455GryffRider,
		"Apprentice Sharpshooter": i7455Sharp, "Hopeful Initiate": i7455Initiate,
	} {
		rows := game.CatalogTriggers(oracle)
		if len(rows) == 0 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != want.Kind ||
			rows[0].Footprint[0].N != want.N || rows[0].Footprint[0].Counter != want.Counter {
			t.Errorf("%s: rows %+v, want training first with %+v", name, rows, want)
		}
	}
}

// trainees7455 attacks with four trainees beside a bigger creature: the
// audit's seed 880103 batch.
func trainees7455(t *testing.T, watcher bool) (*game.Game, []uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	var team []uuid.UUID
	for _, c := range []struct{ name, oracle string }{
		{"Parish-Blade Trainee", i7455Trainee}, {"Gryff Rider", i7455GryffRider},
		{"Apprentice Sharpshooter", i7455Sharp}, {"Hopeful Initiate", i7455Initiate},
	} {
		team = append(team, effectstest.B21Push(g, me.ID, c.name, "Creature — Human", c.oracle, 1, 2))
	}
	if watcher {
		effectstest.B21Push(g, me.ID, "Cloaked Cadet", "Creature — Human Ranger", i7455Cadet, 2, 2)
	}
	big := effectstest.B21Push(g, me.ID, "Big Bear", "Creature — Bear", "", 5, 5)
	effectstest.DeclareAttack(t, g, g.Seats[1].ID, append(append([]uuid.UUID(nil), team...), big)...)
	return g, team, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestATeamOfTraineesDoesNotAsk(t *testing.T) {
	g, team, ch := trainees7455(t, false)
	if ch != nil {
		t.Fatalf("four trainees asked for an order: %s", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range team {
		if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 1 {
			t.Errorf("a trainee has %d counters, want 1", n)
		}
	}
}

// Cloaked Cadet draws once a turn for the first counters on a Human, so
// its draw lands between the counters.
func TestATeamOfTraineesAsksBesideCloakedCadet(t *testing.T) {
	_, _, ch := trainees7455(t, true)
	if ch == nil || !strings.HasPrefix(ch.TriggerOrderWhy, "Cloaked Cadet watches counters") {
		t.Fatalf("want a prompt naming Cloaked Cadet, got %+v", ch)
	}
}

func castFor7455(t *testing.T, g *game.Game, me *game.Player, cost string, n int) {
	t.Helper()
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Spell", TypeLine: i7455SorceryType, ManaCost: cost}, "G", n, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", cost, err)
	}
}

// Two increments grow two creatures: each checks its own size again as it
// resolves (CR 603.4), and the other's counter cannot change it.
func TestTwoIncrementsDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	a := effectstest.B21Push(g, me.ID, "Cuboid Colony", "Creature — Insect", i7455Colony, 1, 1)
	b := effectstest.B21Push(g, me.ID, "Hungry Graffalon", "Creature — Giraffe", i7455Graffalon, 3, 4)
	castFor7455(t, g, me, "{3}{G}", 4)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("two increments asked for an order: %s", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if n := effectstest.CounterCount(g, id, game.CounterPlusOne); n != 1 {
			t.Errorf("an increment creature has %d counters, want 1", n)
		}
	}
}

// What makes an increment's order matter: a static that could carry one
// creature's counter to the other's size, and a pump on the same
// creature (prowess first can put it past the mana spent).
func TestIncrementsAskWhenASizeCanMove(t *testing.T) {
	t.Run("a power and toughness static", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMain(t, g)
		effectstest.PushGloriousAnthemFor(g, me.ID)
		effectstest.B21Push(g, me.ID, "Cuboid Colony", "Creature — Insect", i7455Colony, 1, 1)
		effectstest.B21Push(g, me.ID, "Hungry Graffalon", "Creature — Giraffe", i7455Graffalon, 3, 4)
		before := promptsByReason(t, game.TriggerOrderReasonCharacteristic)
		castFor7455(t, g, me, "{4}{G}", 5)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Fatal("two increments under a static that sets sizes must ask")
		}
		if got := promptsByReason(t, game.TriggerOrderReasonCharacteristic) - before; got != 1 {
			t.Errorf("counted %v under characteristic, want 1", got)
		}
	})
	t.Run("prowess on the same creature", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMain(t, g)
		effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Cuboid Colony", TypeLine: "Creature — Insect", OracleID: i7455Colony,
			Power: 1, Toughness: 1, Keywords: []string{game.KeywordProwess}, Owner: me.ID, Controller: me.ID,
		})
		before := promptsByReason(t, game.TriggerOrderReasonObjectTie)
		castFor7455(t, g, me, "{1}{G}", 2)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
			t.Fatal("prowess can make the Colony 2/2 before a two-mana increment checks it: the order must be asked")
		}
		if got := promptsByReason(t, game.TriggerOrderReasonObjectTie) - before; got != 1 {
			t.Errorf("counted %v under object_tie, want 1", got)
		}
	})
}

// Two increments of one creature: with one amount they are the same
// ability twice and nothing is asked, even under an anthem; with two
// amounts (two spells cast in one resolution) the smaller one first can
// be two counters and the larger one first only one, so it asks.
func TestOneCreaturesTwoIncrementsAskOnlyWhenTheAmountsDiffer(t *testing.T) {
	for _, c := range []struct {
		name string
		amts [2]int
		ask  bool
	}{
		{"one amount", [2]int{4, 4}, false},
		{"two amounts", [2]int{3, 4}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.ToMain(t, g)
			effectstest.PushGloriousAnthemFor(g, me.ID)
			colony := effectstest.B21Push(g, me.ID, "Cuboid Colony", "Creature — Insect", i7455Colony, 1, 1)
			castFor7455(t, g, me, "{3}{G}", 4)
			g.WithWriteLock(func() {
				var real *game.StackItem
				for _, item := range g.StackMeta {
					if item != nil && item.Kind == game.StackItemTriggered && item.SourceCardID == colony {
						real = item
					}
				}
				if real == nil {
					t.Fatal("the Colony's increment is not on the stack")
				}
				for _, n := range c.amts {
					next := *real
					next.ID, next.Ordered, next.Params.Amount = uuid.New(), false, n
					g.PendingTriggers = append(g.PendingTriggers, &next)
				}
			})
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if (ch != nil) != c.ask {
				t.Fatalf("asked %v, want %v: %+v", ch != nil, c.ask, ch)
			}
		})
	}
}

// Every catalog row with an intervening "if" in its footprint, queued
// twice by one permanent: the copies are one ability of one object with
// nothing recorded for either alone, so no such batch asks (two of
// Runaway Steam-Kin's counters), a power and toughness static in play
// included.
func TestOnePermanentsTwoConditionalTriggersDoNotAsk(t *testing.T) {
	base := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, base)
	effectstest.PushGloriousAnthemFor(base, base.Seats[0].ID)
	rows, steamKin := 0, false
	for _, spec := range effects.All() {
		for i, row := range game.CatalogTriggers(spec.OracleID) {
			ref := game.TriggeredAbilityRef(row)
			if ref == nil || !slices.ContainsFunc(row.Footprint, func(s game.FootprintStep) bool { return s.Kind == game.FootprintCondition }) {
				continue
			}
			rows++
			steamKin = steamKin || spec.Name == "Runaway Steam-Kin"
			g := base.Clone()
			me := g.Seats[0].ID
			src := game.Card{
				InstanceID: uuid.New(), Name: spec.Name, TypeLine: "Creature — Test", OracleID: spec.OracleID,
				Power: 1, Toughness: 1, Owner: me, Controller: me,
			}
			effectstest.PushBattlefieldCardWithTimestamp(g, src)
			g.WithWriteLock(func() {
				for range 2 {
					item := game.NewTriggeredItem(&src, row.Key)
					item.ID, item.Body, item.Effect = uuid.New(), game.CatalogTriggeredBodyKey, row.Effect
					item.Params.Ability = ref
					g.PendingTriggers = append(g.PendingTriggers, item)
				}
			})
			g.RunStateChecksForTest()
			if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
				t.Errorf("%s row %d: two copies asked: %s", spec.Name, i, ch.TriggerOrderWhy)
			}
		}
	}
	if rows < 20 || !steamKin {
		t.Fatalf("read %d conditional rows (Steam-Kin %v): the scan is broken", rows, steamKin)
	}
}
