package teststo

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_data121_8616_test.go — #8616 (the data121 audit):
// Salinae's copy beside Arixmethes' slumber counter, Kederekt Parasite
// beside Scrawling Crawler, and two of Garruk's Wolves dying together
// each asked for an order that changes nothing. (Tataru Taru beside
// Scrawling Crawler, the audit's fourth group, is
// trigger_independence_closures_8572_test.go's.)

// --- Salinae and Arixmethes ----------------------------------------------

func t8616Game(t *testing.T) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		effectstest.AuraSeedLibrary(p, 10)
	}
	return g, g.Seats[g.Turn.ActiveSeat]
}

// t8616SalinaeAndArixmethes is both cards under the active player in their
// main phase, Arixmethes with n slumber counters.
func t8616SalinaeAndArixmethes(t *testing.T, n int) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g, me := t8616Game(t)
	pushUpkeepCard(t, g, me, "Salinae, the Ocean Mother", "Legendary Creature — Whale God")
	arix := effectstest.PushCatalogPermanent(g, me.ID, "Arixmethes, Slumbering Isle", "Legendary Creature — Kraken",
		effectstest.OracleByName("Arixmethes, Slumbering Isle"), false)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(arix, "slumber", n); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.ToMain(t, g)
	return g, me, arix
}

// t8616Settle resolves the stack, answering every "you may" yes and every
// target with the first one offered, and returns the first order prompt.
func t8616Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTargets(c.ID, c.Chooser, nil)
			default:
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

func t8616Named(g *game.Game, name string) (cards, tokens int) {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			if c.IsToken() {
				tokens++
			} else {
				cards++
			}
		}
	}
	return cards, tokens
}

// The issue's 19 prompts: a creature or artifact spell cast with both in
// play. The copy lands and the counter comes off with no prompt.
func TestSalinaesCopyBesideArixmethesDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct{ name, typeLine, oracle string }{
		{"Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle},
		{"Arcane Signet", "Artifact", effectstest.OracleByName("Arcane Signet")},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, _, arix := t8616SalinaeAndArixmethes(t, 4)
			t61CastCreature(t, g, c.name, c.typeLine, c.oracle)
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("Salinae's copy beside Arixmethes asked: %q", ch.TriggerOrderWhy)
			}
			if cards, tokens := t8616Named(g, c.name); cards != 1 || tokens != 1 {
				t.Errorf("%d %s and %d copies, want one each", cards, c.name, tokens)
			}
			if got := effectstest.CardByID(g, arix).Counters["slumber"]; got != 3 {
				t.Errorf("%d slumber counters, want 3", got)
			}
		})
	}
}

// Where the order can show, the prompt stays.
func TestSalinaesCopyBesideArixmethesStillAsksWhereItMatters(t *testing.T) {
	parallelUnlessRace(t)
	bears := func(t *testing.T, g *game.Game) {
		t61CastCreature(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle)
	}
	for name, c := range map[string]struct {
		counters int
		board    func(t *testing.T, g *game.Game, me *game.Player)
		cast     func(t *testing.T, g *game.Game)
	}{
		// The last counter makes Arixmethes a creature, before or after
		// the token enters.
		"the last slumber counter": {counters: 1, cast: bears},
		// "You may remove a counter" is decided before or after the copy's
		// draw is seen (#7821).
		"a copy that draws": {counters: 4, cast: func(t *testing.T, g *game.Game) {
			t61CastCreature(t, g, "Baleful Strix", "Artifact Creature — Bird", effectstest.OracleByName("Baleful Strix"))
		}},
		// The copy's own trigger picks a target, which the check can't read.
		"a copy with a targeted entry": {counters: 4, cast: func(t *testing.T, g *game.Game) {
			t61CastCreature(t, g, "Eternal Witness", "Creature — Human Shaman", effectstest.OracleByName("Eternal Witness"))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			g, _, _ := t8616SalinaeAndArixmethes(t, c.counters)
			c.cast(t, g)
			if effectstest.SettleUntilOrderPrompt(t, g) == nil {
				t.Error("no order prompt")
			}
		})
	}
}

// A legendary copy that would meet its own name (CR 704.5j) isn't read.
func TestSalinaesCopyOfALegendYouControlStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	const name, typeLine = "Probe Legend", "Legendary Creature — Bear"
	for _, already := range []bool{false, true} {
		g, me, _ := t8616SalinaeAndArixmethes(t, 4)
		if already {
			effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, "", false)
		}
		t61CastCreature(t, g, name, typeLine, "")
		if ch := effectstest.SettleUntilOrderPrompt(t, g); (ch != nil) != already {
			t.Errorf("with one in play %v: prompt %v", already, ch != nil)
		}
	}
}

// Every static that declares WhileOwnCounter gives its source the same
// characteristics with one such counter as with seven (with its
// WhileOwnCounterAtLeast, at that count as six past it), and leaves every
// other object alone (TestSelfOnlyStaticsApplyToTheirSourceOnly's probe,
// which SelfOnly puts it under).
func TestWhileOwnCounterStaticsReadOnlyWhetherOneIsThere(t *testing.T) {
	declared := 0
	for _, spec := range effects.All() {
		for i, st := range spec.Static {
			if st.WhileOwnCounter == "" {
				continue
			}
			declared++
			if !st.SelfOnly {
				t.Errorf("%s static %d declares WhileOwnCounter without SelfOnly", spec.Name, i)
			}
			g := effectstest.NewCatalogGame(t)
			src := effectstest.PushCatalogPermanent(g, g.Seats[0].ID, spec.Name, "Creature — Kraken", spec.OracleID, false)
			at := func(n int) (applies bool, got game.Characteristic) {
				g.WithWriteLock(func() {
					for j := range g.Battlefield.Cards {
						if c := &g.Battlefield.Cards[j]; c.InstanceID == src {
							c.Counters = map[string]int{st.WhileOwnCounter: n}
							if applies = st.AppliesTo(c, g, c); applies {
								got = game.Characteristic{Types: []string{"Creature"}, Subtypes: []string{"Kraken"}, Power: 12, Toughness: 12}
								st.Apply(&got, c, g, c)
							}
						}
					}
				})
				return applies, got
			}
			// WhileOwnCounterAtLeast moves the count it turns on at
			// (#8709): off below it, the same at it as six past it.
			n := max(st.WhileOwnCounterAtLeast, 1)
			none, _ := at(n - 1)
			one, atOne := at(n)
			seven, atSeven := at(n + 6)
			if none == one || one != seven || !reflect.DeepEqual(atOne, atSeven) {
				t.Errorf("%s static %d: applies at %d, %d and %d counters: %v, %v, %v; the same at %d and %d: %v",
					spec.Name, i, n-1, n, n+6, none, one, seven, n, n+6, reflect.DeepEqual(atOne, atSeven))
			}
			if n > 1 {
				if below, _ := at(0); below {
					t.Errorf("%s static %d applies with no counter, below its %d", spec.Name, i, n)
				}
			}
		}
	}
	if declared == 0 {
		t.Error("no WhileOwnCounter static: the test has lost sight of Arixmethes")
	}
}

// --- Kederekt Parasite ---------------------------------------------------

// t8616OpponentDraws has the next seat, at oppLife, draw a card with
// Kederekt Parasite, Scrawling Crawler and a red permanent under me.
func t8616OpponentDraws(t *testing.T, oppLife int) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g, me := t8616Game(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushUpkeepCard(t, g, me, "Kederekt Parasite", "Creature — Horror")
	pushUpkeepCard(t, g, me, "Scrawling Crawler", "Artifact Creature — Phyrexian Construct")
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Red Thing", TypeLine: "Enchantment",
		Colors: []string{"R"}, ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.ToMain(t, g)
	t8616Settle(t, g)
	opp.Life = oppLife
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(opp.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	return g, opp, t8616Settle(t, g)
}

func TestKederektParasiteBesideScrawlingCrawlerDoesNotAsk(t *testing.T) {
	_, opp, ch := t8616OpponentDraws(t, 20)
	if ch != nil {
		t.Fatalf("Kederekt Parasite beside Scrawling Crawler asked: %q", ch.TriggerOrderWhy)
	}
	if opp.Life != 18 {
		t.Errorf("the drawer went from 20 to %d life, want both losses", opp.Life)
	}
	// A drawer the two could kill can take permanents with them, and the
	// Parasite's "if" reads the board.
	if _, _, ch := t8616OpponentDraws(t, 2); ch == nil {
		t.Error("a drawer at 2 life: no order prompt")
	}
}

// The "if" is checked again as it resolves (CR 603.4): with the red
// permanent gone the Parasite deals nothing, and asks nothing.
func TestKederektParasiteDoesNothingOnceTheRedPermanentIsGone(t *testing.T) {
	g, me := t8616Game(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushUpkeepCard(t, g, me, "Kederekt Parasite", "Creature — Horror")
	red := uuid.New()
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: red, Name: "Red Thing", TypeLine: "Enchantment",
		Colors: []string{"R"}, ManaCost: "{R}", Owner: me.ID, Controller: me.ID})
	effectstest.ToMain(t, g)
	life := opp.Life
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(opp.ID, 1); err != nil {
			t.Fatal(err)
		}
	})
	for i := 0; i < len(g.Seats) && len(g.StackMeta) == 0; i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d items on the stack, want the Parasite's trigger", len(g.StackMeta))
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(red); err != nil {
			t.Fatal(err)
		}
	})
	for i := 0; i < 8 && len(g.PendingChoices) == 0 && !effectstest.StackFullyEmpty(g); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.PendingChoices) > 0 {
		t.Fatalf("asked %q with no red permanent", g.PendingChoices[0].Kind)
	}
	if opp.Life != life {
		t.Errorf("the drawer went from %d to %d life, want no damage", life, opp.Life)
	}
}

// --- Garruk's Wolves -----------------------------------------------------

func TestGarruksWolvesDyingTogetherDoNotAsk(t *testing.T) {
	g, me := t8616Game(t)
	garruk := effectstest.PushCatalogPermanent(g, me.ID, "Garruk, Cursed Huntsman", "Legendary Planeswalker — Garruk",
		effectstest.OracleByName("Garruk, Cursed Huntsman"), false)
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(garruk, game.CounterLoyalty, 5); err != nil {
			t.Fatal(err)
		}
	})
	wolves := effectstest.PushTokens(g, me.ID, effects.Cmdr2S51WolfToken(), 3)
	effectstest.ToMain(t, g)
	before := effectstest.CardByID(g, garruk).Counters[game.CounterLoyalty]
	g.WithWriteLock(func() {
		for _, w := range wolves {
			if err := g.DestroyPermanentForEffect(w); err != nil {
				t.Fatal(err)
			}
		}
	})
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("three Wolves dying together asked: %q", ch.TriggerOrderWhy)
	}
	if got := effectstest.CardByID(g, garruk).Counters[game.CounterLoyalty]; got != before+3 {
		t.Errorf("Garruk's loyalty %d → %d, want +3", before, got)
	}
}
