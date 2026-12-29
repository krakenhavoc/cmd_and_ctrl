package teststo

import (
	"reflect"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_opponent_land_entry_10057_test.go — #10057:
// Nightshade Harvester's "whenever a land an opponent controls enters"
// declared no entry filter, so the trigger-order check read it as
// watching every permanent entering. At trig151's seed 151401 turn 9 an
// opponent's Harvester kept Arvinox's exile and Demonic Covenant's Demon,
// mill and sacrifice asking, though the batch puts no land onto the
// battlefield. Shattered Angel and Tunnel Ignus share its predicate
// (B43ALandAnOpponentControlsEntered) and declare the same filter.

var t158OpponentLandWatchers = []string{"Nightshade Harvester", "Shattered Angel", "Tunnel Ignus"}

var t158TypeLines = map[string]string{
	"Nightshade Harvester": "Creature — Elf Shaman",
	"Shattered Angel":      "Creature — Phyrexian Angel",
	"Tunnel Ignus":         "Creature — Elemental",
}

func TestOpponentLandEntryRowsDeclareALandWatch(t *testing.T) {
	for _, name := range t158OpponentLandWatchers {
		rows := game.CatalogTriggers(effectstest.OracleByName(name))
		if len(rows) != 1 {
			t.Fatalf("%s: %d rows, want 1", name, len(rows))
		}
		if !reflect.DeepEqual(rows[0].EntryWatch, game.EntryWatch{Land: true}) {
			t.Errorf("%s: entry watch %+v, want a land entering", name, rows[0].EntryWatch)
		}
	}
}

// Sai's Thopter beside Vedalken Archmage's draw under an opponent's
// watcher: a Thopter is no land, so the watcher can't trigger in any
// order and the batch opens no prompt. On develop each of the three asked.
func TestAThopterBesideADrawUnderAnOpponentsLandWatcherDoesNotAsk(t *testing.T) {
	for _, name := range t158OpponentLandWatchers {
		t.Run(name, func(t *testing.T) {
			if ch := d112ThopterAndDraw(t, name, t158TypeLines[name], effectstest.OracleByName(name)); ch != nil {
				t.Fatalf("Sai's Thopter and Archmage's draw beside an opponent's %s asked: %q", name, ch.TriggerOrderWhy)
			}
		})
	}
}

// Uro enters (not escaped) under the active player beside an opponent's
// Nightshade Harvester. Uro's life-and-draw row may put a land onto the
// battlefield under the Harvester's opponent, which the Harvester sees,
// so its trigger lands above or below Uro's sacrifice: the pair still
// asks, and the Harvester is why. With no watcher the pair doesn't ask.
func TestUrosLandDropStillAsksBesideAnOpponentsNightshadeHarvester(t *testing.T) {
	for _, watcher := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		if watcher {
			effectstest.PushCatalogPermanent(g, opp.ID, "Nightshade Harvester", "Creature — Elf Shaman", effectstest.OracleByName("Nightshade Harvester"), false)
		}
		effectstest.ToMain(t, g)
		land := effectstest.HandCardForTest(me, "Forest", "Basic Land — Forest", "")
		myLife, oppLife := me.Life, opp.Life
		uro := effectstest.SeedGraveyardCard(t, g, "Uro, Titan of Nature's Wrath", "Legendary Creature — Elder Giant", uroOracle)
		g.WithWriteLock(func() {
			if err := g.ReturnFromGraveyardForEffect(uro, game.ZoneBattlefield); err != nil {
				t.Fatalf("ReturnFromGraveyardForEffect: %v", err)
			}
		})
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		switch {
		case watcher && ch == nil:
			t.Fatal("Uro's land drop beside an opponent's Nightshade Harvester must ask")
		case watcher && !strings.Contains(ch.TriggerOrderWhy, "Nightshade Harvester"):
			t.Errorf("the prompt doesn't name Nightshade Harvester: %q", ch.TriggerOrderWhy)
		case !watcher && ch != nil:
			t.Fatalf("Uro's pair with no watcher asked: %q", ch.TriggerOrderWhy)
		}
		settleLandfall(t, g, me, land)
		if !g.Battlefield.Contains(land) {
			t.Fatal("Uro's land drop did not put the land onto the battlefield")
		}
		if watcher && opp.Life != oppLife {
			t.Errorf("the Harvester's controller went %d → %d; the land's controller loses the life", oppLife, opp.Life)
		}
		want := 3 // Uro's gain
		if watcher {
			want-- // the Harvester's drain on the land's controller
		}
		if got := me.Life - myLife; got != want {
			t.Errorf("Uro's controller's life changed by %d, want %d", got, want)
		}
	}
}
