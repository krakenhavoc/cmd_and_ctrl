package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_face_down_entry_trig176_test.go — trig176's audit
// (seeds 176200 turns 7 and 8, 176202 turns 9 and 10, 176404 turn 10):
// Trail of Mystery's "whenever a face-down creature you control enters"
// declared no entry filter, so Ethereal Investigator's Spirit beside
// Morska's counters, and Nelly Borca's suspect beside Sword of the
// Animist's land, asked "Trail of Mystery watches permanents entering the
// battlefield". A token enters face up, so Trail can't trigger on it and
// the order can't change the game (CR 603.3b). A manifest enters face
// down (CR 708.2a): beside it the batch still asks.

const (
	deathGainTrig176     = "test-trig176-death-gain"
	deathSpiritTrig176   = "test-trig176-death-spirit"
	deathManifestTrig176 = "test-trig176-death-manifest"
)

func registerFaceDownProbesTrig176(t *testing.T) {
	t.Helper()
	died := func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		dead, ok := effects.DiedCreature(ev, g)
		return ok && effects.LeftUnderControlOf(ev, dead) != source.Controller
	}
	effectstest.RegisterForTest(t, effects.Spec{OracleID: deathGainTrig176, Name: "Death Gainer", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, died, "Death Gainer — gain 1 life", effects.Do(effects.GainLife{Amount: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: deathSpiritTrig176, Name: "Death Spirit", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, died, "Death Spirit — create a 1/1 Spirit",
			effects.Do(effects.CreateTokenAdvanced{Spec: effects.Token(effects.TokenCard("1/1 white Spirit with flying")), N: 1})),
	}})
	effectstest.RegisterForTest(t, effects.Spec{OracleID: deathManifestTrig176, Name: "Death Manifester", Triggered: []game.TriggeredAbility{
		effects.On(game.EventLTB, died, "Death Manifester — manifest the top card of your library", effects.Do(effects.Manifest{N: 1})),
	}})
}

// faceDownBoardTrig176 is my Trail of Mystery, Death Gainer and maker, and
// an opponent's Bear. It kills the Bear and returns the first order prompt.
func faceDownBoardTrig176(t *testing.T, watcher [2]string, maker [2]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	registerFaceDownProbesTrig176(t)
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, watcher[0], watcher[1], effectstest.OracleByName(watcher[0]), false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.PushCatalogPermanent(g, me.ID, maker[0], "Enchantment", maker[1], false)
	effectstest.PushCatalogPermanent(g, me.ID, "Death Gainer", "Enchantment", deathGainTrig176, false)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

func TestFaceDownEntryWatchersDeclareTheirFilter(t *testing.T) {
	for _, name := range []string{"Trail of Mystery", "Kadena, Slinking Sorcerer"} {
		found := false
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			if w := r.EntryWatch; w.FaceDown && w.Creature && w.YourControl {
				found = true
			}
		}
		if !found {
			t.Errorf("no %s row declares a face-down creature entering under its controller", name)
		}
	}
}

// On develop this asked "Trail of Mystery watches permanents entering the
// battlefield."
func TestASpiritTokenBesideTrailOfMysteryDoesNotAsk(t *testing.T) {
	for _, watcher := range [][2]string{{"Trail of Mystery", "Enchantment"}, {"Kadena, Slinking Sorcerer", "Legendary Creature — Snake Wizard"}} {
		t.Run(watcher[0], func(t *testing.T) {
			g, me, ch := faceDownBoardTrig176(t, watcher, [2]string{"Death Spirit", deathSpiritTrig176})
			if ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n, _ := effectstest.CountTokensNamed(g, me.ID, "Spirit"); n != 1 {
				t.Errorf("Spirit tokens %d, want 1", n)
			}
		})
	}
}

// A manifested card enters face down, so Trail sees it: the batch asks.
func TestAManifestBesideTrailOfMysteryStillAsks(t *testing.T) {
	_, _, ch := faceDownBoardTrig176(t, [2]string{"Trail of Mystery", "Enchantment"}, [2]string{"Death Manifester", deathManifestTrig176})
	if ch == nil {
		t.Fatal("a manifest beside Trail of Mystery did not ask")
	}
	if want := "Trail of Mystery watches permanents entering the battlefield."; ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}
