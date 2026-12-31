package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_landfall_closures_9992_test.go — #9992 section 1.
// Hedron Crab and Bristly Bill, Spine Sower write "a land you control
// enters" as a closure, so they declared no EntryWatch and the
// trigger-order check could not set them aside: beside a token maker they
// asked "… watches permanents entering the battlefield", though no item
// makes a land (trig148's audit: Hedron Crab at 248707 T7, Bristly Bill at
// 248205 T5). Koth of the Homestead, Necklace of Girion and Dread Presence
// declare their subtypes since trig141 (WithEntrySubtypes).

var landfallClosureRows = map[string]string{
	"Hedron Crab":               "Hedron Crab — target player mills three cards",
	"Bristly Bill, Spine Sower": "Bristly Bill, Spine Sower — a +1/+1 counter on target creature",
}

func TestLandfallClosureRowsDeclareTheirEntryWatch(t *testing.T) {
	for name, key := range landfallClosureRows {
		var row *game.TriggeredAbility
		for i := range effectstest.SpecByName(t, name).Triggered {
			if r := &effectstest.SpecByName(t, name).Triggered[i]; r.Key == key {
				row = r
			}
		}
		if row == nil {
			t.Errorf("%s: no row %q", name, key)
			continue
		}
		if w := row.EntryWatch; !w.Land || !w.YourControl {
			t.Errorf("%s: entry watch %+v, want a land you control", name, w)
		}
	}
}

// landfallBesideTracker plays a Forest with Tireless Tracker (a Clue, a
// nonland token) and Tatyova (a gain and a draw) on my battlefield, mine
// the permanents named in mine and the next player's those in theirs, and
// returns the trigger-order prompt, if the batch asks one.
func landfallBesideTracker(t *testing.T, mine, theirs [][2]string) *game.PendingChoice {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	tracker := pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	for _, c := range mine {
		pushLandfallCard(t, g, me, c[0], c[1])
	}
	for _, c := range theirs {
		pushLandfallCard(t, g, opp, c[0], c[1])
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	playAForest(t, g)
	// Bristly Bill targets a creature: the Tracker.
	for i := 0; i < 8; i++ {
		p := effectstest.LatestPickTarget(g, me.ID)
		if p == nil {
			break
		}
		if err := g.ResolvePickTarget(p.ID, p.Chooser, game.TargetRef{Kind: game.TargetCard, ID: tracker}); err != nil {
			t.Fatal(err)
		}
	}
	return effectstest.SettleUntilOrderPrompt(t, g)
}

// The audit's shape: the Crab watches a batch it isn't in (248707 T7,
// beside a Detective token). An opponent's Crab sees only its own
// controller's lands, and my Bristly Bill sees a Clue as no land.
func TestHedronCrabAndBristlyBillBesideATrackerClueDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	crab := [][2]string{{"Hedron Crab", "Creature — Crab"}}
	if ch := landfallBesideTracker(t, nil, crab); ch != nil {
		t.Errorf("an opponent's Hedron Crab: asked %q, want no prompt: no item puts a land onto the battlefield", ch.TriggerOrderWhy)
	}
	if ch := landfallBesideTracker(t, [][2]string{{"Bristly Bill, Spine Sower", "Legendary Creature — Human Druid"}}, nil); ch != nil {
		t.Errorf("Bristly Bill: asked %q, want no prompt: no item puts a land onto the battlefield", ch.TriggerOrderWhy)
	}
}

// Life and Limb can make an entering token a land, so beside it the
// declared watch can't set Hedron Crab aside, and the batch asks.
func TestHedronCrabBesideLifeAndLimbStillAsks(t *testing.T) {
	parallelUnlessRace(t)
	if ch := landfallBesideTracker(t, [][2]string{{"Life and Limb", "Enchantment"}}, [][2]string{{"Hedron Crab", "Creature — Crab"}, {"Life and Limb", "Enchantment"}}); ch == nil {
		t.Fatal("no prompt beside Life and Limb, want one: its type change can make an entering token a land")
	}
}

// #9992 section 2: Summon: Yojimbo's chapter I ("exile target artifact,
// enchantment, or tapped creature an opponent controls") was a closure, so
// beside its own evolve or offspring (248500 T4, 248504 T6) the batch said
// "can't yet compare". It is ExileChosenTarget now, which declares
// exile_targets.
func TestSummonYojimboChapterOneDeclaresItsExile(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Summon: Yojimbo"))
	for _, r := range rows {
		if r.Chapter != 1 {
			continue
		}
		if len(r.Footprint) != 1 || r.Footprint[0].Kind != game.FootprintExileTargets {
			t.Fatalf("chapter I footprint %+v, want one exile_targets step", r.Footprint)
		}
		return
	}
	t.Fatal("no chapter I row")
}
