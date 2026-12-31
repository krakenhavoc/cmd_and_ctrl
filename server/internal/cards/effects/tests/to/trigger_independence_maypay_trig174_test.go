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

// trigger_independence_maypay_trig174_test.go — #8726's "you may pay"
// group: lifegain payoffs whose "you may pay <mana>. If you do, <step>" was
// a closure, so beside Ajani's Pridemate a gain asked "The game can't yet
// compare X's trigger with the others". Each is now a Do of a MayPay whose
// paid half is one declared step (MayPayStep, the extort precedent):
// Trudge Garden's token, Serene Steward's counter, Cradle of Vitality's
// counters for the life gained, and Searing Meditation's 2 damage.

// t174Play gains me 3 life beside Ajani's Pridemate and the cards push
// puts on my side, with three untapped Plains to pay from, and settles the
// stack, paying every "you may pay". order "" leaves every seat on "when it
// matters"; "offered" and "reversed" ask always and answer the prompt in
// that order. A card-target pick picks the Bear; a player pick the first
// opponent.
func t174Play(t *testing.T, push func(g *game.Game, me *game.Player), order string) (asked bool, final, why string) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushPridemate(g, me.ID)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for range 3 {
		effectstest.SeedManaLand(g, me.ID, "Plains", "Basic Land — Plains", "W")
	}
	push(g, me)
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		if order != "" {
			p.TriggerOrder = game.TriggerOrderAlways
		}
	}
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) })
	g.RunStateChecksForTest()
	for range 256 {
		if len(g.PendingChoices) > 0 {
			ch := g.PendingChoices[0]
			var err error
			switch ch.Kind {
			case game.PendingChoiceTriggerOrder:
				if !asked {
					asked, why = true, ch.TriggerOrderWhy
				}
				ids := slices.Clone(ch.TriggerOrderIDs)
				if order == "reversed" {
					slices.Reverse(ids)
				}
				err = g.ResolveTriggerOrder(ch.ID, ch.Chooser, ids)
			case game.PendingChoicePickTarget:
				refs := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
				if len(ch.PickTargetPlayers) == 0 || !slices.Contains(ch.PickTargetPlayers, opp.ID) {
					refs = []game.TargetRef{{Kind: game.TargetCard, ID: bear}}
				}
				err = g.ResolvePickTargets(ch.ID, ch.Chooser, refs)
			case game.PendingChoicePayUnless:
				err = g.ResolvePayUnless(ch.ID, ch.Chooser, true)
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

func t174Push(name, typeLine string) func(g *game.Game, me *game.Player) {
	return func(g *game.Game, me *game.Player) {
		effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, effectstest.OracleByName(name), false)
	}
}

// t174Rows is each converted row, with what its paid half leaves on the
// board (a line of k8089Final's dump, or the opponent's life).
var t174Rows = []struct {
	name, typeLine, want string
}{
	{"Trudge Garden", "Enchantment", "Fungus Beast (token true)"},
	{"Serene Steward", "Creature — Human Cleric", "Bear (token false) seat 0 [Creature] [Bear] 2/2 [] counters map[+1/+1:1]"},
	{"Cradle of Vitality", "Enchantment", "Bear (token false) seat 0 [Creature] [Bear] 2/2 [] counters map[+1/+1:3]"},
	{"Searing Meditation", "Enchantment", "seat 1: life 38"},
}

// Beside Ajani's Pridemate each pays and does its step without a prompt,
// and asked always, both orders end in the same game.
func TestTrig174MayPayGainPayoffsBesidePridemateDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, r := range t174Rows {
		t.Run(r.name, func(t *testing.T) {
			push := t174Push(r.name, r.typeLine)
			asked, quiet, why := t174Play(t, push, "")
			if asked {
				t.Fatalf("asked: %q", why)
			}
			if !strings.Contains(quiet, r.want) {
				t.Errorf("the paid half did not happen (want %q):\n%s", r.want, quiet)
			}
			for _, mode := range []string{"offered", "reversed"} {
				askedAlways, final, _ := t174Play(t, push, mode)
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

// Two of them pay from the same three Plains: the first payment can leave
// the second unpayable, so they still ask, and not because a row is
// undescribed.
func TestTrig174TwoMayPayGainPayoffsStillAsk(t *testing.T) {
	asked, _, why := t174Play(t, func(g *game.Game, me *game.Player) {
		t174Push("Trudge Garden", "Enchantment")(g, me)
		t174Push("Cradle of Vitality", "Enchantment")(g, me)
	}, "")
	if !asked {
		t.Fatal("no prompt, though the two payments share the mana")
	}
	if strings.Contains(why, "can't yet compare") {
		t.Errorf("asked because a row is undescribed: %q", why)
	}
}
