package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_seven_lands_9992_test.go — #9992 section 1, the two
// rows trig149 left for their intervening "if": Nissa, Vastwood Seer's and
// Twists and Turns' "whenever a land you control enters, if you control
// seven or more lands, …" wrote the land filter as a closure and declared
// no EntryWatch, so beside a token maker they asked "… watches permanents
// entering the battlefield". The "if" is read only once a land has entered
// (CR 603.4), so a batch that puts no land onto the battlefield can't
// trigger either row, whatever it does to the lands already there.

var sevenLandsRows = map[string]string{
	"Nissa, Vastwood Seer": "Nissa, Vastwood Seer — exile Nissa, then return her to the battlefield transformed",
	"Twists and Turns":     "Twists and Turns — transform it if you control seven or more lands",
}

func TestSevenLandsRowsDeclareALandYouControl9992(t *testing.T) {
	for name, key := range sevenLandsRows {
		found := false
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			if r.Key != key {
				continue
			}
			found = true
			if w := r.EntryWatch; !w.Land || !w.YourControl {
				t.Errorf("%s: entry watch %+v, want a land you control", name, w)
			}
		}
		if !found {
			t.Errorf("%s: no row %q", name, key)
		}
	}
}

// An opponent's Nissa or Twists and Turns beside my Tireless Tracker's
// Clue and Tatyova: on develop each asked "… watches permanents entering
// the battlefield", though no item puts a land onto the battlefield.
func TestSevenLandsRowsBesideATrackerClueDoNotAsk9992(t *testing.T) {
	parallelUnlessRace(t)
	for name, typeLine := range map[string]string{"Nissa, Vastwood Seer": "Legendary Creature — Elf", "Twists and Turns": "Enchantment"} {
		if ch := landfallBesideTracker(t, nil, [][2]string{{name, typeLine}}); ch != nil {
			t.Errorf("an opponent's %s: asked %q, want no prompt", name, ch.TriggerOrderWhy)
		}
	}
}

// Life and Limb can make the entering Clue a land, so beside it the
// declared watch can't set the row aside.
func TestSevenLandsRowBesideLifeAndLimbStillAsks9992(t *testing.T) {
	parallelUnlessRace(t)
	if ch := landfallBesideTracker(t, [][2]string{{"Life and Limb", "Enchantment"}}, [][2]string{{"Twists and Turns", "Enchantment"}, {"Life and Limb", "Enchantment"}}); ch == nil {
		t.Fatal("no prompt beside Life and Limb, want one: its type change can make an entering token a land")
	}
}
