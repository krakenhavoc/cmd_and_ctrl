package heuristic_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// opening_flood_test.go is Config.OpeningBottomSpells (#3615 mull1): the
// London mulligan's bottom pick keeps no more lands than spells past
// the lands an opening wants, so a six-card keep is not five lands and
// one spell.

func dual(id, name, produced string) protocol.CardView {
	c := land(id, 0)
	c.Name, c.TypeLine = name, "Land"
	c.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: produced}}
	return c
}

func bottomFlood(t *testing.T, on bool, hand []protocol.CardView, n int) string {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.OpeningBottomSpells = on
	if !on {
		// #8224's wanted rock keeps the Talisman by itself, so the
		// pre-switch pick is without it too.
		cfg.DiscardKeepsWantedRocks = false
		// #8590's no-play cost takes the Talisman's keep over the
		// seven-drop's too (opening_bottom_plays.go).
		cfg.OpeningBottomPlays = false
	}
	const choiceID = "choice-london"
	pick := handChoice(choiceID, fmt.Sprintf("London mulligan — put %d cards from your hand on the bottom of your library", n), n, n, hand...)
	pick.ChooseDestination = "library_bottom"
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)}, withChoice(pick))
	v.MulligansOpen = true
	var moves []legal.Move
	switch n {
	case 1:
		for _, c := range hand {
			moves = append(moves, choiceMove(t, 0, choiceID, "bottom "+c.Name, map[string]any{"card_ids": []string{c.InstanceID}}))
		}
	case 2:
		for i := range hand {
			for j := i + 1; j < len(hand); j++ {
				moves = append(moves, choiceMove(t, 0, choiceID, fmt.Sprintf("bottom %s + %s", hand[i].Name, hand[j].Name),
					map[string]any{"card_ids": []string{hand[i].InstanceID, hand[j].InstanceID}}))
			}
		}
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func isLandPick(got string, lands ...string) bool {
	for _, l := range lands {
		if got == "bottom "+l {
			return true
		}
	}
	return false
}

// Seed 155006 (blc-animated-army, two mulligans): Forest, Kalonian
// Hydra, Mountain, Temple of Abandon, Kodama of the East Tree, Forest,
// Forest. The bot bottomed Kalonian Hydra and kept five lands and one
// six-drop.
func TestOpeningBottomShedsTheFifthLandOverAFiveDrop(t *testing.T) {
	hand := []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		typed(cardID(2), "Kalonian Hydra", "{3}{G}{G}", "Creature — Hydra", 0, 0),
		basic(cardID(3), "Mountain", "{R}"),
		dual(cardID(4), "Temple of Abandon", "{R|G}"),
		typed(cardID(5), "Kodama of the East Tree", "{4}{G}{G}", "Legendary Creature — Spirit", 6, 6),
		basic(cardID(6), "Forest", "{G}"),
		basic(cardID(7), "Forest", "{G}"),
	}
	if got := bottomFlood(t, true, hand, 1); got != "bottom Forest" {
		t.Errorf("on: chose %q, want a Forest (four lands and two spells)", got)
	}
}

// Seed 160005 (m3c-creative-energy, forced keep after a mulligan): Mountain,
// Panharmonicon, Sulfur Falls, Island, Evacuation, Island, Shrine of
// the Forsaken Gods. The bot bottomed Panharmonicon.
func TestOpeningBottomShedsTheFifthLandOverAnArtifact(t *testing.T) {
	shrine := land(cardID(7), 0)
	shrine.Name, shrine.TypeLine = "Shrine of the Forsaken Gods", "Land"
	shrine.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	hand := []protocol.CardView{
		basic(cardID(1), "Mountain", "{R}"),
		typed(cardID(2), "Panharmonicon", "{4}", "Artifact", 0, 0),
		dual(cardID(3), "Sulfur Falls", "{U|R}"),
		basic(cardID(4), "Island", "{U}"),
		spell(cardID(5), 0, "Evacuation", "{3}{U}{U}"),
		basic(cardID(6), "Island", "{U}"),
		shrine,
	}
	if got := bottomFlood(t, true, hand, 1); !isLandPick(got, "Mountain", "Sulfur Falls", "Island", "Shrine of the Forsaken Gods") {
		t.Errorf("on: chose %q, want a land (four lands and two spells)", got)
	}
}

// Seed 155019 (blc-family-matters, three mulligans): Mountain, Plains,
// Island, Spectator Seating, Baird, Steward of Argive, Summon: Yojimbo,
// Plains, two to the bottom. The bot bottomed Mountain and Baird and
// kept four lands and one spell in five.
func TestOpeningBottomKeepsTwoSpellsInFive(t *testing.T) {
	hand := []protocol.CardView{
		basic(cardID(1), "Mountain", "{R}"),
		basic(cardID(2), "Plains", "{W}"),
		basic(cardID(3), "Island", "{U}"),
		dual(cardID(4), "Spectator Seating", "{R|W}"),
		typed(cardID(5), "Baird, Steward of Argive", "{2}{W}{W}", "Legendary Creature — Human Knight", 2, 4),
		typed(cardID(6), "Summon: Yojimbo", "{3}{W}", "Enchantment Creature — Saga Samurai", 5, 5),
		basic(cardID(7), "Plains", "{W}"),
	}
	got := bottomFlood(t, true, hand, 2)
	for _, spell := range []string{"Baird, Steward of Argive", "Summon: Yojimbo"} {
		if strings.Contains(got, spell) {
			t.Errorf("on: chose %q, want two lands on the bottom (three lands and two spells)", got)
		}
	}
}

// With the switch off the bottom is OpeningBottom's, as before.
func TestOpeningBottomSpellsOff(t *testing.T) {
	hand := []protocol.CardView{
		basic(cardID(1), "Forest", "{G}"),
		typed(cardID(2), "Kalonian Hydra", "{3}{G}{G}", "Creature — Hydra", 0, 0),
		basic(cardID(3), "Mountain", "{R}"),
		dual(cardID(4), "Temple of Abandon", "{R|G}"),
		typed(cardID(5), "Kodama of the East Tree", "{4}{G}{G}", "Legendary Creature — Spirit", 6, 6),
		basic(cardID(6), "Forest", "{G}"),
		basic(cardID(7), "Forest", "{G}"),
	}
	if got := bottomFlood(t, false, hand, 1); got != "bottom Kalonian Hydra" {
		t.Errorf("off: chose %q, want today's pick, Kalonian Hydra", got)
	}
}

// Seed 160008 (m3c-eldrazi-incursion, forced keep after a mulligan):
// Bismuth Mindrender, Talisman of Hierarchy, Swamp, Abrade, Benthic
// Anomaly, Forest, Commander's Sphere. The bot bottomed the Talisman
// and kept the seven-drop beside two lands: the Sphere makes blue, and
// the colour cover paid for the blue the Anomaly added to the need.
func TestOpeningBottomKeepsTheTalismanOverASevenDrop(t *testing.T) {
	hand := []protocol.CardView{
		typed(cardID(1), "Bismuth Mindrender", "{3}{B}", "Creature — Phyrexian Wizard", 5, 3),
		rock(cardID(2), 0, "Talisman of Hierarchy", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}"}, protocol.ManaAbilityView{TapCost: true, Produced: "{W|B}"}),
		basic(cardID(3), "Swamp", "{B}"),
		spell(cardID(4), 0, "Abrade", "{1}{R}"),
		typed(cardID(5), "Benthic Anomaly", "{6}{U}", "Creature — Eldrazi", 7, 7),
		basic(cardID(6), "Forest", "{G}"),
		rock(cardID(7), 0, "Commander's Sphere", "{3}", protocol.ManaAbilityView{TapCost: true, Produced: "{W|U|B|R|G}"}),
	}
	if got := bottomFlood(t, true, hand, 1); got != "bottom Benthic Anomaly" {
		t.Errorf("on: chose %q, want the seven-drop on the bottom", got)
	}
	if got := bottomFlood(t, false, hand, 1); got != "bottom Talisman of Hierarchy" {
		t.Errorf("off: chose %q, want today's pick, the Talisman", got)
	}
}

// Seed 160012 (m3c-eldrazi-incursion, forced keep after a mulligan):
// Urza's Power Plant, Forest, Swamp, Swamp, Talisman of Indulgence,
// Sunken Hollow, Spawnbed Protector. The bot bottomed the Talisman and
// kept five lands and a seven-drop.
func TestOpeningBottomKeepsTheTalismanOverAFifthLand(t *testing.T) {
	plant := land(cardID(1), 0)
	plant.Name, plant.TypeLine = "Urza's Power Plant", "Land — Urza's Power-Plant"
	plant.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, Produced: "{C}"}}
	hand := []protocol.CardView{
		plant,
		basic(cardID(2), "Forest", "{G}"),
		basic(cardID(3), "Swamp", "{B}"),
		basic(cardID(4), "Swamp", "{B}"),
		rock(cardID(5), 0, "Talisman of Indulgence", "{2}", protocol.ManaAbilityView{TapCost: true, Produced: "{C}"}, protocol.ManaAbilityView{TapCost: true, Produced: "{B|R}"}),
		dual(cardID(6), "Sunken Hollow", "{U|B}"),
		typed(cardID(7), "Spawnbed Protector", "{7}", "Creature — Eldrazi", 6, 8),
	}
	got := bottomFlood(t, true, hand, 1)
	if got == "bottom Talisman of Indulgence" || got == "bottom Spawnbed Protector" {
		t.Errorf("on: chose %q, want a land on the bottom", got)
	}
}
