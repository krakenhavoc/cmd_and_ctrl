package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9045: what each card's "becomes the target" trigger declares. The bot
// reads who loses what, and for which targetings.
func TestTargetPunishDeclarations(t *testing.T) {
	want := map[string]game.TargetPunish{
		"Ashenmoor Liege":         {LifeLoss: 4, Hits: game.PunishTargeter, OpponentsOnly: true},
		"Bonecrusher Giant":       {Damage: 2, Hits: game.PunishTargeter, SpellsOnly: true},
		"Forsaken Wastes":         {LifeLoss: 5, Hits: game.PunishTargeter, SpellsOnly: true},
		"Giggling Skitterspike":   {DamageSourcePower: true, Hits: game.PunishEachOpponent, SpellsOnly: true},
		"Leyline of Combustion":   {Damage: 2, Hits: game.PunishTargeter, Watches: game.PunishWatchesYours, OpponentsOnly: true},
		"Livewire Lash":           {Damage: 2, Hits: game.PunishAnyTarget, SpellsOnly: true},
		"Retromancer":             {Damage: 3, Hits: game.PunishTargeter},
		"Tectonic Giant":          {Damage: 3, Hits: game.PunishEachOpponent, SpellsOnly: true, OpponentsOnly: true},
		"Tethered Skirge":         {LifeLoss: 1, Hits: game.PunishController},
		"The Howling Abomination": {Damage: 2, Hits: game.PunishEachOpponent, SpellsOnly: true},
		"Thunderbreak Regent":     {Damage: 3, Hits: game.PunishTargeter, Watches: game.PunishWatchesDragons, OpponentsOnly: true},
	}
	seen := map[string]bool{}
	for _, spec := range effects.All() {
		rows := append([]game.TriggeredAbility{}, spec.Triggered...)
		for _, gr := range spec.Grants {
			rows = append(rows, gr.Triggered...)
		}
		for _, row := range rows {
			got := row.Purpose.TargetPunish
			if got == nil {
				continue
			}
			seen[spec.Name] = true
			if *got != want[spec.Name] {
				t.Errorf("%s declares %+v, want %+v", spec.Name, *got, want[spec.Name])
			}
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("%s declares no TargetPunish", name)
		}
	}
}

// #9047: Chalice of the Void says which spells it counters.
func TestChaliceOfTheVoidDeclaresTheManaValueItCounters(t *testing.T) {
	n := 0
	for _, spec := range effects.All() {
		for _, row := range spec.Triggered {
			if row.Purpose.CountersManaValue == "" {
				continue
			}
			n++
			if spec.Name != "Chalice of the Void" || row.Purpose.CountersManaValue != game.CountersMVChargeCounters {
				t.Errorf("%s declares CountersManaValue %q", spec.Name, row.Purpose.CountersManaValue)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d rows declare CountersManaValue, want Chalice of the Void's alone", n)
	}
}
