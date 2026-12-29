package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_trig164_10063_test.go — #10063, rows trig157's
// trigger-order audit left asking where the order can't matter:
//   - Polluted Cistern's "each opponent loses 1 life for each card type
//     among those cards" was a closure, so beside a draw it asked "The game
//     can't yet compare Polluted Cistern's trigger" (2HG 157200 T8, beside
//     They Came from the Pipes; FFA 157572 T12, beside Garruk's Uprising).
//     Its count is now frozen as the trigger is put on the stack, and the
//     loss is the described EachOpponentLosesCardTypesMilled step.

const t164CisternOracle = "cfcf34ba-b412-447f-b200-d841371c0a1c"

// t164CisternBesideUprising has Polluted Cistern // Dim Oubliette under
// seat 0 with the Cistern unlocked, Garruk's Uprising (and any other cards
// named) on the battlefield, and the top three of seat 0's library a land,
// an artifact and a 4/4. Dim Oubliette is unlocked: it mills the three and
// returns the 4/4, so the Cistern's drain and the Uprising's draw trigger
// together. It returns the first order prompt, if any, the lives before
// (and, under uuid.Nil, seat 0's hand size before), and the 4/4.
func t164CisternBesideUprising(t *testing.T, extra ...[2]string) (*game.Game, *game.Player, *game.PendingChoice, map[uuid.UUID]int, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	room := effectstest.RoomsBCard(me.ID, t164CisternOracle, "Polluted Cistern", "{1}{B}", "Dim Oubliette", "{4}{B}")
	effectstest.RoomsBCast(t, g, me, room, 0)
	effectstest.RoomsBSettle(t, g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "Garruk's Uprising", "Enchantment", effectstest.OracleByName("Garruk's Uprising"), false)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], effectstest.OracleByName(e[0]), false)
	}
	var ids []uuid.UUID
	for _, c := range []game.Card{
		{Name: "Milled Forest", TypeLine: "Basic Land — Forest"},
		{Name: "Milled Golem", TypeLine: "Artifact — Equipment"},
		{Name: "Milled Wurm", TypeLine: "Creature — Wurm", Power: 4, Toughness: 4},
	} {
		c.InstanceID = uuid.New()
		c.Owner, c.Controller = me.ID, me.ID
		ids = append(ids, c.InstanceID)
		me.Library.PushTop(c)
	}
	lives := map[uuid.UUID]int{}
	for _, s := range g.Seats {
		lives[s.ID] = s.Life
	}
	lives[uuid.Nil] = me.Hand.Size()
	effectstest.RoomsBUnlock(t, g, me, room, game.DoorRight)
	wurm := ids[2]
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		answered := false
		for _, c := range g.PendingChoices {
			if c == nil {
				continue
			}
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
					t.Fatalf("order: %v", err)
				}
				answered = true
			case game.PendingChoiceChooseCards:
				if err := g.ResolveChooseCards(c.ID, c.Chooser, []uuid.UUID{wurm}); err != nil {
					t.Fatalf("choose: %v", err)
				}
				answered = true
			case game.PendingChoicePickTarget:
				if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[1].ID}); err != nil {
					t.Fatalf("target: %v", err)
				}
				answered = true
			}
			if answered {
				break
			}
		}
		if answered {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return g, me, first, lives, wurm
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	t.Fatal("the stack never settled")
	return nil, nil, nil, nil, uuid.Nil
}

// The Cistern's drain beside the Uprising's draw: the count was fixed by
// the mill, and a draw touches neither it nor any opponent's life. On
// develop it asked "can't compare Polluted Cistern's trigger".
func TestPollutedCisternsDrainBesideADrawDoesNotAsk(t *testing.T) {
	g, me, ch, lives, wurm := t164CisternBesideUprising(t)
	if ch != nil {
		t.Fatalf("the Cistern's drain beside Garruk's Uprising's draw asked: %q", ch.TriggerOrderWhy)
	}
	if !g.Battlefield.Contains(wurm) {
		t.Fatal("Dim Oubliette did not return the Wurm")
	}
	if got := me.Hand.Size(); got != lives[uuid.Nil]+1 {
		t.Errorf("hand %d -> %d: Garruk's Uprising did not draw one", lives[uuid.Nil], got)
	}
	for _, s := range g.Seats {
		want := lives[s.ID]
		if s.ID != me.ID {
			want -= 3 // land, artifact, creature
		}
		if s.Life != want {
			t.Errorf("%s life = %d, want %d", s.Name, s.Life, want)
		}
	}
}

// The counter-case: a watcher of an opponent losing life (Exquisite
// Blood) still makes the batch ask, and the prompt names it.
func TestPollutedCisternsDrainStillAsksBesideALifeLossWatcher(t *testing.T) {
	_, _, ch, _, _ := t164CisternBesideUprising(t, [2]string{"Exquisite Blood", "Enchantment"})
	if ch == nil {
		t.Fatal("the Cistern's drain beside Exquisite Blood must ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Exquisite Blood") {
		t.Errorf("asked for another reason: %q", ch.TriggerOrderWhy)
	}
}
