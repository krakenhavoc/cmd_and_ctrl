package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_team_pump_closures_8852_test.go — #8852, group 1:
// triggered rows that wrote "creatures you control get +N/+M until end of
// turn" as a closure around BoostUntilEOT{Match: And(Creature(),
// YouControl())} had no footprint, so each asked "The game can't yet
// compare X's trigger with the others" beside every trigger. They are
// Do(PumpEachCreatureYouControl{…}) now, #8757's step, with their labels
// kept.

var teamPumpClosures8852 = []string{
	"Brotherhood Scribe", "Dawnhart Wardens", "Defender of the Order", "Dwarven Lightsmith", "Earth-Origin Yak",
	"Goldnight Commander", "Hero of the Games", "Hero of the Nyxborn", "Hero of the Pride", "Hero of the Winds",
	"Heroes of the Revel", "Inspiring Captain", "Leonin Armorguard", "Leonin Lightscribe",
	"Master of Pearls", "Scourge Devil", "Tah-Crop Elite", "The Shattered States Era", "Trueheart Twins",
	"Erkenbrand, Lord of Westfold", "Leonardo, Leader in Blue",
}

func TestTeamPumpClosuresDeclareAPumpOfEachCreature8852(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range teamPumpClosures8852 {
		o := effectstest.OracleByName(name)
		if o == "" {
			t.Errorf("no catalog row for %s", name)
			continue
		}
		found := false
		for _, r := range game.CatalogTriggers(o) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintPumpEachCreature {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares FootprintPumpEachCreature", name)
		}
	}
}

// A Bear enters under me beside Goldnight Commander and Soul Warden: the
// pump and the life gain touch nothing the other reads, so no prompt; the
// Bear is pumped and I gain 1.
func TestGoldnightCommanderBesideSoulWardenDoesNotAsk8852(t *testing.T) {
	g, me := board8833(t, nil, "Goldnight Commander", "Soul Warden")
	life := me.Life
	if asked := cast8833(t, g, me, "Creature — Bear"); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's +1", life, me.Life)
	}
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Grizzly Bears" {
			if p := effectstest.EffectivePower(t, g, c.InstanceID); p != 3 {
				t.Errorf("the Bear's power is %d, want 3", p)
			}
		}
	}
}
