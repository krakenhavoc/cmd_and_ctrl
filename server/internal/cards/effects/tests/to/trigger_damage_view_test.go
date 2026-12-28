package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_damage_view_test.go is #9418: a "that much damage" trigger's
// target prompt says how much.

const reflectReckonerOracle = "5f079a75-899e-467d-b443-3b87ce2fb548"

func TestReflectedDamagePromptCarriesTheAmount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	reck := effectstest.B27Push(g, me.ID, "Boros Reckoner", "Creature — Minotaur Wizard", reflectReckonerOracle, "{R/W}{R/W}{R/W}", 3, 3, "R", "W")
	src := effectstest.B16Creature(g, opp.ID, "Source", "Creature — Ogre", 5, 5, "R")
	amount := func() int {
		t.Helper()
		for _, viewer := range []*game.Player{me, opp} {
			for _, ch := range protocol.ViewOfGameFor(g, viewer.ID.String()).PendingChoices {
				if ch.Kind == "pick_target" && ch.Source == reck.String() {
					if viewer == opp {
						return ch.TriggerDamage
					}
				}
			}
		}
		t.Fatal("no target prompt for the Reckoner")
		return 0
	}
	// Twice in a turn: the second prompt says 1, not the 3 marked on it.
	effectstest.Cmdr2B08Damage(g, src, reck, 1)
	if got := amount(); got != 1 {
		t.Errorf("the prompt says %d damage, want 1", got)
	}
	effectstest.AnswerPickTargetPlayer(t, g, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Cmdr2B08Damage(g, src, reck, 1)
	if got := amount(); got != 1 {
		t.Errorf("the second prompt says %d damage, want 1", got)
	}
}

// Every trigger that deals the damage its creature was dealt to a target
// declares it, on the card, on its other face or on what it grants.
func TestThatMuchDamageTriggersDeclareIt(t *testing.T) {
	for name, oracle := range map[string]string{
		"Boros Reckoner":                 reflectReckonerOracle,
		"Spitemare":                      "cf4d8b19-fd11-4200-9871-896772019f4c",
		"Klement, Tempest Acolyte":       "7108939e-521f-4a1a-b148-d83e38708a6a",
		"Brash Taunter":                  "3e41648f-c5a9-4b26-b97e-8176fe5e9c85",
		"Black Panther, Most Dangerous":  "7ba593fd-93db-452f-ad80-7f0f37afb09d",
		"Truefire Captain":               "3677e743-8d3d-4ec7-8bfe-21e36979a79b",
		"Wrathful Raptors":               "1ba92b64-d821-4c24-aed6-fc90d0c63c10",
		"Wrathful Red Dragon":            "17c2a962-994a-49f1-8c4e-ebcc43c3c92a",
		"Mogg Maniac":                    "53b86704-4f16-498e-8c2c-e661cb85eb9c",
		"Wall of Souls":                  "2c85c9ea-c3fd-4981-a65c-4405bd87764e",
		"Spiteful Sliver":                "c4d2c804-1448-4639-b41b-0a86bac083b9",
		"Screaming Nemesis":              "fcb7c93c-46ab-49b5-a6e0-35d73f3be8f0",
		"Blazing Sunsteel":               "46c77100-ab2e-43eb-b1cb-c22ed114213e",
		"Ill-Tempered Loner":             "6e0b3317-394d-42cc-a350-cb5ce051787a",
		"Ill-Tempered Loner's back face": "6e0b3317-394d-42cc-a350-cb5ce051787a#1",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s: not registered", name)
			continue
		}
		rows := spec.Triggered
		for _, gr := range spec.Grants {
			rows = append(rows, gr.Triggered...)
		}
		declared := false
		for _, r := range rows {
			for _, e := range r.Purpose.Targets.List() {
				declared = declared || e.DamageIsEventAmount
			}
		}
		if !declared {
			t.Errorf("%s: no trigger declares DamageIsEventAmount", name)
		}
	}
}
