package testsi

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// issue7974_declarations_test.go pins what #7974 declares, on the judged
// windows' cards and on every card with the same clause.

func specs7974(t *testing.T) map[string]effects.Spec {
	t.Helper()
	out := map[string]effects.Spec{}
	for _, s := range effects.All() {
		out[s.Name] = s
	}
	return out
}

func TestIssue7974FreeHandCasts(t *testing.T) {
	all := specs7974(t)
	for name, mv := range map[string]int{
		"Rishkar's Expertise": 5, "Baral's Expertise": 4, "Yahenni's Expertise": 3, "Sram's Expertise": 3, "Kari Zev's Expertise": 2,
	} {
		if got := all[name].Purpose.FreeCastFromHandMaxMV; got != mv {
			t.Errorf("%s: FreeCastFromHandMaxMV %d, want %d", name, got, mv)
		}
	}
	if got := all["Rishkar's Expertise"].Purpose.DrawsCounted; got != game.DrawCountGreatestPower {
		t.Errorf("Rishkar's Expertise counts its draw by %q", got)
	}
	if m := all["Season of Gathering"].Modes; m == nil || m.Options[2].Purpose.DrawsCounted != game.DrawCountGreatestPower {
		t.Error("Season of Gathering's third mode does not count its draw by the greatest power")
	}
}

func TestIssue7974SpareSubtypes(t *testing.T) {
	all := specs7974(t)
	const kin = "Insect,Rat,Spider,Squirrel"
	if s := all["Swarmyard Massacre"].Purpose.Sweep; s.Amount != 2 || s.AmountCounted != game.SweepCountSubtypeYouControl ||
		s.CountSubtype != kin || s.SparesSubtype != kin || s.Partial {
		t.Errorf("Swarmyard Massacre's sweep: %+v", s)
	}
	for name, spares := range map[string]string{
		"Whelming Wave": "Kraken,Leviathan,Octopus,Serpent", "Stonehide Ancient": "Dragon", "Rat of God": "Rat",
		"Breath Weapon": "Dragon", "Wakening Sun's Avatar": "Dinosaur",
	} {
		if s := all[name].Purpose.Sweep; s.SparesSubtype != spares || s.Partial {
			t.Errorf("%s: %+v, want it to spare %s and nothing else", name, s, spares)
		}
	}
}

// Every card with the commander cycle's cost declares it, and no other.
func TestFreeWithCommanderMatchesTheCost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Seats[0]
	n := 0
	for _, s := range effects.All() {
		free := false
		for _, a := range s.AlternativeCosts {
			if a.Key != "free" || a.ManaCost != "" || a.Condition == nil {
				continue
			}
			before := a.Condition(g, seat.ID)
			g.Battlefield.PushTop(game.Card{Name: "Commander", TypeLine: "Legendary Creature", IsCommander: true, Owner: seat.ID, Controller: seat.ID})
			after := a.Condition(g, seat.ID)
			g.Battlefield.Cards = nil
			free = free || !before && after
		}
		if free {
			n++
		}
		if free != s.Purpose.FreeWithCommander {
			t.Errorf("%s: a commander frees it: %v, declared %v", s.Name, free, s.Purpose.FreeWithCommander)
		}
	}
	if n < 5 {
		t.Errorf("found %d cards of the cycle, want at least 5", n)
	}
}

func TestIssue7974TriggerDeclarations(t *testing.T) {
	all := specs7974(t)
	row := func(name string, ok func(game.Purpose) bool) {
		t.Helper()
		for _, tr := range all[name].Triggered {
			if ok(tr.Purpose) {
				return
			}
		}
		t.Errorf("%s declares no such trigger", name)
	}
	for name, n := range map[string]int{
		"Howling Mine": 1, "Rites of Flourishing": 1, "Kami of the Crescent Moon": 1, "Dictate of Kruphix": 1,
		"Font of Mythos": 2, "Anvil of Bogardan": 1, "Nekusar, the Mindrazer": 1, "Spiteful Visions": 1,
	} {
		row(name, func(p game.Purpose) bool { return p.DrawStepDraws == n })
	}
	for name, want := range map[string]game.Purpose{
		"Faerie Mastermind": {Draws: 1}, "The Unagi of Kyoshi Island": {Draws: 2}, "Trouble in Pairs": {Draws: 1},
		"Black Widow, Agile Avenger": {Draws: 1, SourceCounters: 1}, "Gleaming Splendor": {Tokens: 1},
	} {
		row(name, func(p game.Purpose) bool {
			return p.Fires == game.FiresOpponentSecondDraw && p.Draws == want.Draws && p.Tokens == want.Tokens && p.SourceCounters == want.SourceCounters
		})
	}
}
