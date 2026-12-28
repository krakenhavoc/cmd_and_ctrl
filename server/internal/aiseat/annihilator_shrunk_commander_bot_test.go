package aiseat_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// annihilator_shrunk_commander_bot_test.go is #9463's board: the bot's
// commander Ulalek is at -2/1 under Finality until end of turn as Artisan of
// Kozilek's Annihilator 2 asks the bot for two permanents, and it controls
// eight lands, three rocks and Oblivion Sower.

func ulalekBoard(t *testing.T) (g *game.Game, me, ulalek uuid.UUID) {
	t.Helper()
	g = giveUpTable(t, 9463)
	foe, bot := g.Seats[0], g.Seats[1]
	rock := func(name, cost, oracle string) {
		giveUpPut(g, bot, game.Card{Name: name, TypeLine: "Artifact", ManaCost: cost, OracleID: oracle})
	}
	for _, l := range []string{"Basic Land", "Basic Land"} {
		giveUpPut(g, bot, game.Card{Name: "Wastes", TypeLine: l})
	}
	for _, l := range []string{"Plains", "Island", "Swamp", "Mountain", "Forest", "Forest"} {
		giveUpPut(g, bot, game.Card{Name: l, TypeLine: "Basic Land — " + l})
	}
	rock("Sol Ring", "{1}", "6ad8011d-3471-4369-9d68-b264cc027487")
	rock("Talisman of Resilience", "{2}", "42b8aa14-10bc-4bd6-88d9-4bb287eadd19")
	rock("Thought Vessel", "{2}", "9965d9c5-2ebf-4a6c-930e-55c5890979be")
	giveUpPut(g, bot, game.Card{Name: "Oblivion Sower", TypeLine: "Creature — Eldrazi", ManaCost: "{6}", Power: 5, Toughness: 8,
		OracleID: "d39b9f64-dc9b-413f-8d05-e21ef46d6756"})
	ulalek = giveUpPut(g, bot, game.Card{Name: "Ulalek, Fused Atrocity", TypeLine: "Legendary Creature — Eldrazi",
		ManaCost: "{C/W}{C/U}{C/B}{C/R}{C/G}", Power: 2, Toughness: 5, IsCommander: true, OracleID: "9f6828e3-39d9-45d9-9bf1-0e3737a0321e"})
	artisan := giveUpPut(g, foe, game.Card{Name: "Artisan of Kozilek", TypeLine: "Creature — Eldrazi", ManaCost: "{9}",
		Power: 14, Toughness: 13, OracleID: "19409704-09c4-4a4b-a5a7-f95120b425db"})
	g.WithWriteLock(func() {
		ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: foe.ID})
		if err := (effects.BoostUntilEOT{Match: effects.Creature(), Power: -4, Toughness: -4, Label: "Finality — -4/-4 until end of turn"}).Apply(ctx); err != nil {
			t.Fatal(err)
		}
		// Tapped is this test's assumption: the issue does not say. Untapped,
		// a -2/1 body is priced 1.05, a hair over an untapped land, and the
		// pick does not show the bug.
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == ulalek {
				c.Tapped = true
			}
		}
	})
	g.BumpLayerVersionForTest()
	queueAnnihilator(t, g, artisan, bot.ID, 2)
	return g, bot.ID, ulalek
}

// setsWith counts the offered answers, and those that name id.
func setsWith(moves []legal.Move, id uuid.UUID) (sets, with int) {
	for _, m := range moves {
		var p struct {
			CardIDs []uuid.UUID `json:"card_ids"`
		}
		if json.Unmarshal(m.Params, &p) != nil || len(p.CardIDs) == 0 {
			continue
		}
		sets++
		if slices.Contains(p.CardIDs, id) {
			with++
		}
	}
	return sets, with
}

func isBasic(name string) bool {
	return slices.Contains([]string{"Wastes", "Plains", "Island", "Swamp", "Mountain", "Forest"}, name)
}

// The enumerator offers 12 pairs, each a prefix of the bot's own order. With
// the switch off Ulalek is the first card of every one of them. With it on
// only Oblivion Sower ranks behind Ulalek, so pairs of two lands are offered
// and the bot takes one.
func TestHeuristicPaysAnnihilatorWithLandsNotItsShrunkCommander(t *testing.T) {
	g, me, ulalek := ulalekBoard(t)
	on := heuristic.New()
	if sets, with := setsWith(giveUpWindow(g, on, me).Moves, ulalek); sets != 12 || with > 1 {
		t.Errorf("%d of the %d pairs offered hold Ulalek, want at most the last but one of 12", with, sets)
	}
	if got := giveUpNames(t, g, giveUpDecide(t, g, on, me)); len(got) != 2 || !isBasic(got[0]) || !isBasic(got[1]) {
		t.Errorf("the bot gave up %v, want two lands", got)
	}

	off := giveUpPolicy(func(c *heuristic.Config) { c.FuelReadsLastingBody = false })
	if sets, with := setsWith(giveUpWindow(g, off, me).Moves, ulalek); sets != 12 || with != sets {
		t.Errorf("switch off: %d of the %d pairs offered hold Ulalek, want all of them; the test no longer shows #9463", with, sets)
	}
	if got := giveUpNames(t, g, giveUpDecide(t, g, off, me)); !slices.Contains(got, "Ulalek, Fused Atrocity") {
		t.Errorf("switch off: the bot gave up %v, want Ulalek among them; the test no longer shows #9463", got)
	}
}
