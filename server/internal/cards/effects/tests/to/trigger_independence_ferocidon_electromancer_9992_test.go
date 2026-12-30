package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_ferocidon_electromancer_9992_test.go — #9992
// section 2 (trig148's audit). Two rows were closures, so the
// trigger-order check couldn't read them and every batch they were in
// asked "can't yet compare …":
//
//   - Rampaging Ferocidon's "this creature deals 1 damage to that
//     creature's controller" (248600 T8, 248606 T9 and T10, beside
//     Topography Tracker's Map and Llanowar Reborn's graft). It declares
//     damage_subject_controller now.
//   - Overclocked Electromancer's "whenever this creature attacks, double
//     its power until end of turn" (148502 T8, 148503 T8, beside Stone
//     Idol Generator's energy). It is the DoubleThisPower step now, which
//     declares double_source_power.
//
// Each has a pair: a batch where the order can't change the game doesn't
// ask, and one where it can still asks.

const (
	enterCounterTrig178   = "test-trig178-enter-counter"
	damageWatchTrig178    = "test-trig178-damage-watch"
	attackDrainTrig178    = "test-trig178-attack-drain"
	attackCountersTrig178 = "test-trig178-attack-counters"
)

func registerProbesTrig178(t *testing.T) {
	t.Helper()
	anyCreatureEnters := func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature()
	}
	myCreatureAttacks := func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.Controller == source.Controller
	}
	effectstest.RegisterForTest(t, effects.Spec{OracleID: enterCounterTrig178, Name: "Entry Counter", Triggered: []game.TriggeredAbility{
		effects.On(game.EventETB, anyCreatureEnters, "Entry Counter — a +1/+1 counter on it",
			effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: damageWatchTrig178, Name: "Damage Watcher", Triggered: []game.TriggeredAbility{
		effects.On(game.EventDealDamage, func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool { return ev.Amount > 0 },
			"Damage Watcher — a +1/+1 counter on it", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: attackDrainTrig178, Name: "Attack Drainer", Triggered: []game.TriggeredAbility{
		effects.On(game.EventAttack, myCreatureAttacks, "Attack Drainer — each opponent loses 1 life",
			effects.Do(effects.EachOpponentLosesLife{N: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: attackCountersTrig178, Name: "Attack Counters", Triggered: []game.TriggeredAbility{
		effects.On(game.EventAttack, myCreatureAttacks, "Attack Counters — a +1/+1 counter on each creature you control",
			effects.Do(effects.CounterOnEachCreatureYouControl{N: 1})),
	}})
}

func TestFerocidonAndElectromancerDeclareTheirFootprints9992(t *testing.T) {
	want := map[string]struct {
		key  string
		kind game.FootprintKind
	}{
		"Rampaging Ferocidon":       {"Rampaging Ferocidon — 1 damage to that creature's controller", game.FootprintDamageSubjectController},
		"Overclocked Electromancer": {"Overclocked Electromancer — double its power until end of turn", game.FootprintDoubleSourcePower},
	}
	for name, w := range want {
		found := false
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			if r.Key != w.key {
				continue
			}
			found = true
			if len(r.Footprint) != 1 || r.Footprint[0].Kind != w.kind {
				t.Errorf("%s: footprint %+v, want one %s step", name, r.Footprint, w.kind)
			}
		}
		if !found {
			t.Errorf("%s: no row %q", name, w.key)
		}
	}
}

// ferocidonBoardTrig178 is my Rampaging Ferocidon and Entry Counter, with
// extra on my side too. An opponent's Bear token enters; it returns the
// game, the opponent, and the first order prompt.
func ferocidonBoardTrig178(t *testing.T, extra ...[2]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	registerProbesTrig178(t)
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "Rampaging Ferocidon", "Creature — Dinosaur", effectstest.OracleByName("Rampaging Ferocidon"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Entry Counter", "Enchantment", enterCounterTrig178, false)
	for _, c := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], "Enchantment", c[1], false)
	}
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(opp.ID, game.Card{Name: "Bear", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2}, 1); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	return g, opp, effectstest.SettleUntilOrderPrompt(t, g)
}

// On develop this asked "can't yet compare Rampaging Ferocidon's trigger".
func TestRampagingFerocidonBesideACounterDoesNotAsk9992(t *testing.T) {
	g, opp, ch := ferocidonBoardTrig178(t)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if want := g.Settings.EffectiveStartingLife() - 1; opp.Life != want {
		t.Errorf("the Bear's controller is at %d life, want %d: Ferocidon deals 1 damage to them", opp.Life, want)
	}
}

// A row that watches damage reacts to the ping, so the batch asks.
func TestRampagingFerocidonBesideADamageWatcherStillAsks9992(t *testing.T) {
	_, _, ch := ferocidonBoardTrig178(t, [2]string{"Damage Watcher", damageWatchTrig178})
	if ch == nil {
		t.Fatal("Ferocidon's ping beside a damage watcher did not ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want a reason read off the footprint", ch.TriggerOrderWhy)
	}
}

// electromancerAttackTrig178 is my Overclocked Electromancer and the
// probe named; the Electromancer attacks the next player. It returns the
// game, the Electromancer, and the first order prompt.
func electromancerAttackTrig178(t *testing.T, probe [2]string) (*game.Game, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	registerProbesTrig178(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.M3cb1Opponent(g)
	mancer := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Overclocked Electromancer", TypeLine: "Creature — Lizard Wizard",
		OracleID: effectstest.OracleByName("Overclocked Electromancer"), ManaCost: "{2}{R}", Power: 2, Toughness: 2})
	effectstest.PushCatalogPermanent(g, me.ID, probe[0], "Enchantment", probe[1], false)
	for i := 0; i < 40 && g.Turn.Step != game.StepDeclareAttackers; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			c := effectstest.EnergyPrompt(g, me.ID)
			if c == nil {
				t.Fatalf("AdvanceStep: %v", err)
			}
			if err := g.ResolvePayUnless(c.ID, me.ID, false); err != nil {
				t.Fatalf("answer: %v", err)
			}
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	effectstest.DeclareAttack(t, g, opp.ID, mancer)
	return g, mancer, effectstest.SettleUntilOrderPrompt(t, g)
}

// On develop this asked "can't yet compare Overclocked Electromancer's
// trigger" (148502 T8, beside an energy payoff).
func TestOverclockedElectromancerBesideADrainDoesNotAsk9992(t *testing.T) {
	g, mancer, ch := electromancerAttackTrig178(t, [2]string{"Attack Drainer", attackDrainTrig178})
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if p := effectstest.EffectivePower(t, g, mancer); p != 4 {
		t.Errorf("power %d, want 4: the attack doubles it", p)
	}
}

// A counter on each of my creatures before the doubling makes it 6 power,
// after it 5, so the batch asks.
func TestOverclockedElectromancerBesideACounterOnItStillAsks9992(t *testing.T) {
	_, _, ch := electromancerAttackTrig178(t, [2]string{"Attack Counters", attackCountersTrig178})
	if ch == nil {
		t.Fatal("the doubling beside a counter on the Electromancer did not ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked %q, want a reason read off the footprint", ch.TriggerOrderWhy)
	}
}
