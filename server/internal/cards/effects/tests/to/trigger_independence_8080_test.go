package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8080_test.go — #8080: "each opponent loses N life
// and you gain life equal to the life lost this way" (Kokusho, the Evening
// Star; Agent of Masks; Subversion; Servant of Tymaret) declares its
// footprint, so Kokusho's death trigger is compared with the rest of its
// batch instead of always asking.

const (
	kokusho8080Oracle      = "cf631c93-b7fb-4e4f-b405-3778c15b1117"
	agentOfMasks8080Oracle = "632ccf7e-eaf4-42a6-9069-6ad915d03a5b"
	subversion8080Oracle   = "0772c5d2-9189-47e2-b0ee-13babd94ea93"
	servantTymaret8080     = "1ea5a8c2-d8c4-4028-b1fe-9951514ea882"
	grimHaruspex8080Oracle = "72aef1d8-11df-4bc2-af83-907b05df73a8"
)

func TestGainTheTotalDrainRowsDeclareTheirFootprint(t *testing.T) {
	for _, c := range []struct {
		name   string
		oracle string
		n      int
	}{
		{"Kokusho", kokusho8080Oracle, 5},
		{"Agent of Masks", agentOfMasks8080Oracle, 1},
		{"Subversion", subversion8080Oracle, 1},
		{"Servant of Tymaret", servantTymaret8080, 1},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) != 1 {
			t.Fatalf("%s: %d rows", c.name, len(rows))
		}
		fp := rows[0].Footprint
		if len(fp) != 2 || fp[0].Kind != game.FootprintLoseLifeEachOpponent || fp[0].N != c.n || fp[1].Kind != game.FootprintGainLife {
			t.Errorf("%s: footprint %+v, want each opponent loses %d, then a gain", c.name, fp, c.n)
		}
	}
}

// The issue's repros: Kokusho dies beside Grim Haruspex (which sees it),
// and beside Falkenrath Noble's drain. Neither asks, and every loss, gain
// and draw lands.
func TestKokushoBesideOtherDeathTriggersDoesNotAsk(t *testing.T) {
	for _, c := range []struct {
		name   string
		oracle string
		tline  string
		// lost is what each opponent loses, gained what I gain, drawn
		// the cards I draw.
		target       bool
		lost, gained int
		drawn        int
	}{
		{"Grim Haruspex", grimHaruspex8080Oracle, "Creature — Human Wizard", false, 5, 15, 1},
		{"Falkenrath Noble", effectstest.FalkenrathNobleOracle, "Creature — Vampire Noble", true, 5, 16, 0},
	} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		kokusho := effectstest.PushCatalogPermanent(g, me.ID, "Kokusho, the Evening Star", "Legendary Creature — Dragon Spirit", kokusho8080Oracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, c.name, c.tline, c.oracle, false)
		life, oppLife, hand := me.Life, opp.Life, me.Hand.Size()
		wipe(g, kokusho)
		if ch := settleTargetingPlayer(t, g, me.ID, opp.ID); ch != nil {
			t.Fatalf("%s: asked for an order: %q", c.name, ch.TriggerOrderWhy)
		}
		wantOpp := oppLife - c.lost
		if c.target {
			wantOpp--
		}
		if opp.Life != wantOpp {
			t.Errorf("%s: opponent at %d, want %d", c.name, opp.Life, wantOpp)
		}
		if me.Life != life+c.gained {
			t.Errorf("%s: I am at %d, want %d", c.name, me.Life, life+c.gained)
		}
		if got := me.Hand.Size() - hand; got != c.drawn {
			t.Errorf("%s: drew %d, want %d", c.name, got, c.drawn)
		}
	}
}

// Where an opponent can be taken out partway the gain can shrink, so the
// prompt stays.
func TestKokushoStillAsksWhenAnOpponentCanDie(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	kokusho := effectstest.PushCatalogPermanent(g, me.ID, "Kokusho, the Evening Star", "Legendary Creature — Dragon Spirit", kokusho8080Oracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Falkenrath Noble", "Creature — Vampire Noble", effectstest.FalkenrathNobleOracle, false)
	opp.Life = 5
	wipe(g, kokusho)
	if ch := settleTargetingPlayer(t, g, me.ID, opp.ID); ch == nil {
		t.Fatal("no prompt with the opponent at 5, want one")
	} else {
		t.Logf("%q", ch.TriggerOrderWhy)
	}
}
