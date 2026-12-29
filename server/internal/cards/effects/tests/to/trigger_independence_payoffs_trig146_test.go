package teststo

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_payoffs_trig146_test.go — #8726 and #8817: death
// and lifegain payoffs whose bodies were closures, so beside Blood Artist
// or Ajani's Pridemate the batch asked "The game can't yet compare X's
// trigger with the others". Fleshmad Steed's tap is TapThis
// (FootprintTapSource), Sanguinary Priest's ping DamageChosenTargets
// (FootprintDamageTargetPlayer), Fallen Angel Avatar's drain Blood
// Artist's pair of steps, and Cat Café's "that many counters on target
// creature you control, then trample" reads the gain's amount
// (FootprintStep.AmountFromEvent).

const (
	t146SteedOracle  = "5acf1424-6886-4777-be9c-a845502e08bd"
	t146PriestOracle = "22f5f39d-0898-4c47-8fa8-7d97102d3229"
	t146AvatarOracle = "3c06f0f8-c069-4354-bf7e-031c9e50b224"
)

var t146CatCafe = effectstest.PlaneFixture{Oracle: "5a930dfc-0ab2-4b36-a11e-57f5e92e627e", Name: "Cat Café", TypeLine: "Plane — Amsterdam"}

// t146Board builds a board and returns the event that fires the batch. aim
// is the card a card-target pick picks; a player-target pick picks the
// first opponent.
type t146Board struct {
	plane bool
	setup func(t *testing.T, g *game.Game, me *game.Player) (fire func(), aim uuid.UUID)
}

func t146Play(t *testing.T, b t146Board, order string) (asked bool, final, why string) {
	t.Helper()
	var g *game.Game
	if b.plane {
		g, _ = effectstest.NewPlaneGame(t, t146CatCafe)
		effectstest.AdvanceToMain(t, g)
	} else {
		g = effectstest.NewCatalogGame(t)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	fire, aim := b.setup(t, g, me)
	if !b.plane {
		effectstest.ToMain(t, g)
	}
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		if order != "" {
			p.TriggerOrder = game.TriggerOrderAlways
		}
	}
	fire()
	g.RunStateChecksForTest()
	for range 256 {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				asked, why = true, ch.TriggerOrderWhy
				ids := slices.Clone(ch.TriggerOrderIDs)
				if order == "reversed" {
					slices.Reverse(ids)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, ids)
			case game.PendingChoicePickTarget:
				refs := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
				if len(ch.PickTargetPlayers) == 0 || !slices.Contains(ch.PickTargetPlayers, opp.ID) {
					refs = []game.TargetRef{{Kind: game.TargetCard, ID: aim}}
				}
				err = g.ResolvePickTargets(ch.ID, ch.Chooser, refs)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(ch.ID, ch.Chooser, true)
			default:
				t.Fatalf("a %q prompt opened", ch.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", ch.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) || g.State != game.StateActive {
			return asked, k8089Final(g), why
		}
		if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	t.Fatal("the stack never settled")
	return false, "", ""
}

// t146Death puts Blood Artist, the board's cards and a Bear on my side, and
// fires by destroying the Bear.
func t146Death(push func(g *game.Game, me *game.Player)) t146Board {
	return t146Board{setup: func(t *testing.T, g *game.Game, me *game.Player) (func(), uuid.UUID) {
		effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		push(g, me)
		return func() {
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(bear); err != nil {
					t.Fatal(err)
				}
			})
		}, uuid.Nil
	}}
}

// t146Gain puts Ajani's Pridemate, the board's cards and a Bear (the aim)
// on my side, and fires by gaining me 3 life.
func t146Gain(plane bool, push func(g *game.Game, me *game.Player)) t146Board {
	return t146Board{plane: plane, setup: func(_ *testing.T, g *game.Game, me *game.Player) (func(), uuid.UUID) {
		pushPridemate(g, me.ID)
		bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
		push(g, me)
		return func() { g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) }) }, bear
	}}
}

var t146Quiet = map[string]t146Board{
	"Fleshmad Steed beside Blood Artist": t146Death(func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Fleshmad Steed", "Creature — Horse", t146SteedOracle, 2, 2)
	}),
	"Sanguinary Priest beside Blood Artist": t146Death(func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Sanguinary Priest", "Creature — Astartes Cleric", t146PriestOracle, 2, 4)
	}),
	"Cat Café beside Ajani's Pridemate": t146Gain(true, func(*game.Game, *game.Player) {}),
}

func TestTrig146PayoffsBesideAnotherPayoffDoNotAsk(t *testing.T) {
	for name, b := range t146Quiet {
		t.Run(name, func(t *testing.T) {
			asked, quiet, why := t146Play(t, b, "")
			if asked {
				t.Fatalf("asked: %q", why)
			}
			for _, mode := range []string{"offered", "reversed"} {
				askedAlways, final, _ := t146Play(t, b, mode)
				if !askedAlways {
					t.Fatalf("%s: always ask did not ask, so the orders are not compared", mode)
				}
				if final != quiet {
					t.Errorf("the %s order gives another game:\n%s\n\nskipped:\n%s", mode, final, quiet)
				}
			}
		})
	}
}

func TestFallenAngelAvatarBesideBloodArtistDoesNotAsk(t *testing.T) {
	b := t146Death(func(g *game.Game, me *game.Player) {
		effectstest.GiveVanguard(t, g, me, t146AvatarOracle, 0, 0)
	})
	if asked, _, why := t146Play(t, b, ""); asked {
		t.Fatalf("asked: %q", why)
	}
}

// t146Asks plays a board that must keep its prompt.
func t146Asks(t *testing.T, b t146Board) {
	t.Helper()
	if asked, _, _ := t146Play(t, b, ""); !asked {
		t.Error("no prompt, though the order can matter")
	}
}

// The Priest's lifelink gains life mid-batch, and Ajani's Pridemate
// watches gains.
func TestSanguinaryPriestBesideAGainWatcherStillAsks(t *testing.T) {
	t146Asks(t, t146Death(func(g *game.Game, me *game.Player) {
		effectstest.B12Push(g, me.ID, "Sanguinary Priest", "Creature — Astartes Cleric", t146PriestOracle, 2, 4)
		pushPridemate(g, me.ID)
	}))
}

// Cat Café's counters on a Voice of the Blessed at three counters cross its
// four-counter threshold partway through the batch.
func TestCatCafeOnAVoiceAtItsThresholdStillAsks(t *testing.T) {
	t146Asks(t, t146Board{plane: true, setup: func(t *testing.T, g *game.Game, me *game.Player) (func(), uuid.UUID) {
		voice := effectstest.PushCatalogPermanent(g, me.ID, "Voice of the Blessed", "Creature — Spirit Cleric", effectstest.OracleByName("Voice of the Blessed"), false)
		g.WithWriteLock(func() {
			if err := g.AddCounterForEffect(voice, game.CounterPlusOne, 3); err != nil {
				t.Fatal(err)
			}
		})
		return func() { g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) }) }, voice
	}})
}

// Cat Café puts as many counters as the life gained, and trample.
func TestCatCafePutsThatManyCountersAndTrample(t *testing.T) {
	_, final, _ := t146Play(t, t146Gain(true, func(*game.Game, *game.Player) {}), "")
	if !strings.Contains(final, "Bear (token false) seat 0 [Creature] [Bear] 2/2 [trample] counters map[+1/+1:3]") {
		t.Errorf("no trampling Bear with three counters:\n%s", final)
	}
}
