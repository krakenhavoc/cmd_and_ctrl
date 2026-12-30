package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_summoners_sending_8461_test.go — #8461, replayed
// by trig187: on data108's table T3 (seed 10810301 r11–r13), Murmuration's
// end-step Crows went on asking for an order beside Summoner's Sending, a
// closure with no footprint. The Sending exiles a creature card from a
// graveyard and makes a Spirit; the Crows touch neither, and nothing in
// the batch shows a hidden card before the Sending's "you may" is decided.

const t187SendingOracle = "46b01055-4839-4b95-aa53-b954e9669e03"

func TestSummonersSendingDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(t187SendingOracle)
	if len(rows) != 1 {
		t.Fatalf("%d rows", len(rows))
	}
	fp := rows[0].Footprint
	if len(fp) != 1 || fp[0].Kind != game.FootprintExileGraveyardCardByType || len(fp[0].Options) != 1 || fp[0].CounterAtManaValue != 4 {
		t.Fatalf("footprint %+v, want one %s step with the Spirit and its counter at mana value 4", fp, game.FootprintExileGraveyardCardByType)
	}
}

// t187SendingTable is my end step with Murmuration, Summoner's Sending,
// two spells cast and an opponent's creature card of the given cost in
// their graveyard, the Sending's target answered. monarch keeps me the
// monarch, whose draw joins the batch.
func t187SendingTable(t *testing.T, cost string, monarch bool) (*game.Game, *game.Player) {
	t.Helper()
	beast := uuid.New()
	g, me := t72EndStepTableWith(t, 2, func(g *game.Game, me *game.Player) {
		opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		opp.Graveyard.PushTop(game.Card{InstanceID: beast, Name: "Graveyard Beast", TypeLine: "Creature — Beast",
			ManaCost: cost, Power: 3, Toughness: 3, Owner: opp.ID, Controller: opp.ID})
		if !monarch {
			g.Monarch = uuid.Nil
		}
	},
		[3]string{"Murmuration", "Enchantment", t72MurmurationOracle},
		[3]string{"Summoner's Sending", "Enchantment", t187SendingOracle})
	effectstest.AnswerTriggerTargets(t, g, me.ID, beast)
	return g, me
}

// data108's batch: the Crows and the Sending, no draw. Neither order can
// change what either does, and the "you may" is decided on what every
// order shows alike. The Spirit gets its counter for a card of mana value
// 4 or more, as before.
func TestMurmurationBesideSummonersSendingDoesNotAsk(t *testing.T) {
	for _, c := range []struct {
		cost     string
		counters int
	}{{"{1}{G}", 0}, {"{3}{G}{G}", 1}} {
		g, me := t187SendingTable(t, c.cost, false)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%s: asked for an order: %q", c.cost, ch.TriggerOrderWhy)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.CountOnBattlefield(g, "Storm Crow", me.ID); got != 2 {
			t.Errorf("%s: %d Storm Crows, want 2", c.cost, got)
		}
		spirits := 0
		for _, p := range g.Battlefield.Cards {
			if p.Controller != me.ID || p.Name != "Spirit" {
				continue
			}
			spirits++
			if got := p.Counters[game.CounterPlusOne]; got != c.counters {
				t.Errorf("%s: the Spirit has %d +1/+1 counters, want %d", c.cost, got, c.counters)
			}
		}
		if spirits != 1 {
			t.Errorf("%s: %d Spirits, want 1", c.cost, spirits)
		}
	}
}

// With the monarch's draw in the batch the order still shows (#7821): draw
// first and I've seen a card before I choose whether to exile.
func TestSummonersSendingBesideTheMonarchsDrawStillAsks(t *testing.T) {
	g, _ := t187SendingTable(t, "{1}{G}", true)
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("the Sending's \"you may\" beside the monarch's draw didn't ask")
	}
	const want = "Summoner's Sending's \"you may\" is decided as it resolves, and another of these triggers could change what you know by then."
	if ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}
