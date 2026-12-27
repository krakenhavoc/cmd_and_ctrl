package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_lifegain_counters_8726_test.go — #8726's counter group.
// Exemplar of Light, Ageless Entity, Lyra, Archangel of Dawn, Minwu, White
// Mage, Citizen V, Helmut Zemo, Comforting Counsel and Excalbian
// Gamemaster's death trigger put counters with closures, so beside Ajani's
// Pridemate, Archangel of Thune or Blood Artist the batch asked "The game
// can't yet compare X's trigger with the others". They are Do steps now:
// CounterOnThis, CounterOnThisThatMany (FootprintCounterOnSource with
// AmountFromEvent), CounterOnEachOfTypeYouControl and CounterOnChosenTarget.

// t8726Card is a catalog card and the type line it is pushed with.
type t8726Card struct{ name, typeLine string }

var (
	t8726Pridemate = t8726Card{"Ajani's Pridemate", "Creature — Cat Soldier"}
	t8726Thune     = t8726Card{"Archangel of Thune", "Creature — Angel"}
	t8726Voice     = t8726Card{"Voice of the Blessed", "Creature — Spirit Cleric"}
)

// t8726Board is a four-seat game with every seat on "when it matters",
// the cards under the active player in their main phase.
func t8726Board(t *testing.T, cards ...t8726Card) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g, me := t8616Game(t)
	var ids []uuid.UUID
	for _, c := range cards {
		o := effectstest.OracleByName(c.name)
		if o == "" {
			t.Fatalf("no catalog row for %s", c.name)
		}
		ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, o, false))
	}
	effectstest.ToMain(t, g)
	return g, me, ids
}

// Each pair, with 3 life gained: no prompt, and the counters the printed
// text gives. Where both items put +1/+1 counters on one creature they sum
// the same in either order (#8709's plusCountersCommuteOn).
func TestLifegainCounterPayoffsDoNotAsk(t *testing.T) {
	for _, tc := range []struct {
		pair    [2]t8726Card
		counter string
		want    [2]int // counters of that kind on each of the pair after the batch
	}{
		{[2]t8726Card{{"Ageless Entity", "Creature — Elemental"}, t8726Pridemate}, game.CounterPlusOne, [2]int{3, 1}},
		{[2]t8726Card{{"Ageless Entity", "Creature — Elemental"}, t8726Thune}, game.CounterPlusOne, [2]int{4, 1}},
		// Lyra and Archangel of Thune are both Angels: each puts one on both.
		{[2]t8726Card{{"Lyra, Archangel of Dawn", "Legendary Creature — Angel"}, t8726Thune}, game.CounterPlusOne, [2]int{2, 2}},
		{[2]t8726Card{{"Lyra, Archangel of Dawn", "Legendary Creature — Angel"}, t8726Pridemate}, game.CounterPlusOne, [2]int{1, 1}},
		{[2]t8726Card{{"Minwu, White Mage", "Legendary Creature — Human Cleric"}, t8726Thune}, game.CounterPlusOne, [2]int{2, 1}},
		{[2]t8726Card{{"Minwu, White Mage", "Legendary Creature — Human Cleric"}, t8726Pridemate}, game.CounterPlusOne, [2]int{1, 1}},
		{[2]t8726Card{{"Citizen V, Helmut Zemo", "Legendary Creature — Human Villain"}, t8726Thune}, game.CounterPlusOne, [2]int{2, 1}},
		{[2]t8726Card{{"Citizen V, Helmut Zemo", "Legendary Creature — Human Villain"}, t8726Pridemate}, game.CounterPlusOne, [2]int{1, 1}},
	} {
		t.Run(tc.pair[0].name+"+"+tc.pair[1].name, func(t *testing.T) {
			g, me, ids := t8726Board(t, tc.pair[0], tc.pair[1])
			if ch := t8709Gain(t, g, me, 3); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			for i, id := range ids {
				if got := effectstest.CardByID(g, id).Counters[tc.counter]; got != tc.want[i] {
					t.Errorf("%s has %d %s counters, want %d", tc.pair[i].name, got, tc.counter, tc.want[i])
				}
			}
		})
	}
}

// Ageless Entity's "that many" is the gain: 1 and then 4 in two gains.
func TestAgelessEntityPutsThatManyCounters(t *testing.T) {
	g, me, ids := t8726Board(t, t8726Card{"Ageless Entity", "Creature — Elemental"})
	t8709Gain(t, g, me, 1)
	t8709Gain(t, g, me, 4)
	if got := t8709Counters(g, ids[0]); got != 5 {
		t.Errorf("Ageless Entity has %d +1/+1 counters, want 5", got)
	}
}

// Minwu puts its counter on Voice of the Blessed, a Cleric, by an item the
// threshold check can't bound for Voice. At three counters Voice crosses
// four partway through the batch, so the prompt stays.
func TestMinwuBesideVoiceAtThreeCountersStillAsks(t *testing.T) {
	g, me, ids := t8726Board(t, t8726Card{"Minwu, White Mage", "Legendary Creature — Human Cleric"}, t8726Voice)
	voice := ids[1]
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(voice, game.CounterPlusOne, 3); err != nil {
			t.Fatal(err)
		}
	})
	ch := t8709Gain(t, g, me, 1)
	if ch == nil {
		t.Fatal("Minwu beside Voice at three counters did not ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Voice of the Blessed") {
		t.Errorf("the prompt says %q, want it to name Voice of the Blessed", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, voice); got != 5 {
		t.Errorf("Voice has %d counters, want 5", got)
	}
}

// Excalbian Gamemaster's "whenever it or another creature you control
// dies, put a +1/+1 counter on target creature you control" beside Blood
// Artist, as one of my creatures dies: no prompt, the counter on the
// target and the drain on the opponent.
func TestExcalbianGamemasterBesideBloodArtistDoesNotAsk(t *testing.T) {
	g, me, ids := t8726Board(t,
		t8726Card{"Excalbian Gamemaster", "Creature — Alien"},
		t8726Card{"Blood Artist", "Creature — Vampire"})
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Grizzly Bears", "Creature — Bear", "", false)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	if ch := t8709Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if got := t8709Counters(g, ids[0]) + t8709Counters(g, ids[1]); got != 1 {
		t.Errorf("%d +1/+1 counters between the Gamemaster and the Artist, want 1", got)
	}
	if got := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].Life; got != 39 {
		t.Errorf("the opponent is at %d, want 39", got)
	}
}

// Two rows have a footprint now but still ask, each for a reason of its
// own rather than "can't yet compare". Exemplar of Light's draw watches
// counters put on it, which its own counter item does mid-batch, and
// Comforting Counsel's anthem reads its own growth counters (at five,
// creatures you control get +3/+3), which the check reads as a change to
// the rules every item resolves under.
func TestLifegainCounterPayoffsThatStillAskSayWhy(t *testing.T) {
	for _, tc := range []struct {
		card    t8726Card
		counter string
		why     string
	}{
		{t8726Card{"Exemplar of Light", "Creature — Angel"}, game.CounterPlusOne, "watches counters"},
		{t8726Card{"Comforting Counsel", "Enchantment"}, "growth", "changes the rules"},
	} {
		t.Run(tc.card.name, func(t *testing.T) {
			g, me, ids := t8726Board(t, tc.card, t8726Pridemate)
			ch := t8709Gain(t, g, me, 3)
			if ch == nil {
				t.Fatal("no prompt")
			}
			if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") || !strings.Contains(ch.TriggerOrderWhy, tc.why) {
				t.Errorf("the prompt says %q, want it to say %q", ch.TriggerOrderWhy, tc.why)
			}
			if got := effectstest.CardByID(g, ids[0]).Counters[tc.counter]; got != 1 {
				t.Errorf("%s has %d %s counters, want 1", tc.card.name, got, tc.counter)
			}
		})
	}
}
