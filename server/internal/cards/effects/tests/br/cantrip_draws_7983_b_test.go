package testsbr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// cantrip_draws_7983_b_test.go — #7983, what judged65 left (bot308):
// instants and sorceries with an unconditional "Draw a card." (or "Draw
// two / three cards.") line whose row declared no Draws. Nineteen had a
// Purpose without the draw; fourteen had no Purpose at all, so the
// heuristic saw a spell that does nothing and its draw went unpriced.
// Implode is left out: its oracle ID carries Lashknife Barrier's row
// (#9655).

func TestMoreDrawSpellsDeclareTheirDraws7983(t *testing.T) {
	for _, c := range []struct {
		name, oracleID string
		draws          int
	}{
		{"Aang's Defense", "92b617f9-6e6b-42a0-9c45-6ff5f6193051", 1},
		{"Artifist Acumen", "129b41cf-8327-42f0-b186-1111b42c08ab", 1},
		{"Befuddle", "664c1219-acfa-41da-b811-503a63fc8d84", 1},
		{"Captain's Defense", "c3f83115-398f-4738-9bf2-b37bd363e9f6", 1},
		{"Cathartic Reunion", "0f3c3e5f-6af3-4af2-8703-4ccc8ed8f675", 3},
		{"Charge Through", "7e24b4da-9728-43a0-8af4-f513a3e1104b", 1},
		{"Conjurer's Ban", "5e6cbe03-6d6a-413e-9f3c-2770d408cc79", 1},
		{"Defiant Strike", "f8c2d9c5-6fe6-4698-9972-83cdd625d94b", 1},
		{"Depower", "33f89437-885b-4850-88b7-239f5dfcc8b1", 1},
		{"Evasive Maneuvers", "3b2f1364-56e7-461a-b03f-0e14d83b0f5e", 1},
		{"Fantastic Bounce", "71d09e00-e526-4899-beb3-0ee6d9b87f44", 1},
		{"Fatal Grudge", "37114872-9804-4ee8-a443-21ea6eaddb0c", 1},
		{"Flick a Coin", "990583ef-5bf4-4e14-a8f1-61d32c6a75df", 1},
		{"Gallantry", "e8cd7d7c-71b7-4924-bf9c-5e6fd91447f0", 1},
		{"Healing Hands", "3cc48835-3ac0-4774-b380-f9b21d2dc974", 1},
		{"I Am Iron Man", "deb16a9a-2fa9-4ad3-bb20-7c16066e3d14", 1},
		{"Impolite Entrance", "b77764fe-bc79-410a-995a-ac392f5b46b8", 1},
		{"Insist", "518684d9-467a-4936-a3d9-17d23db4622c", 1},
		{"Irresistible Prey", "cb102767-f8d8-4477-9a24-07686870bda7", 1},
		{"Last Thoughts", "649d983a-e861-4893-8ae8-fb0a22cfad0a", 1},
		{"Majestic Metamorphosis", "5779d9b2-4de1-4aa4-a56d-0da05146743a", 1},
		{"Needle Drop", "8622a2b2-fe07-41bd-bef3-e60731e0d701", 1},
		{"Overmaster", "acc842a4-26e8-435a-b717-c1043b581ff8", 1},
		{"Price of Freedom", "5e6faa98-cf55-430d-87ce-8085f68aa20a", 1},
		{"Pym Particles", "636b44dc-f7e4-42d2-abf6-ae49432b6052", 1},
		{"Rooftop Nuisance", "8843faa9-0cd5-4ef3-8e7b-b8833db9dc84", 1},
		{"Shocking Grasp", "2ebe4c68-87eb-474d-a4c4-0468835b4900", 1},
		{"Take the Fall", "279f3aa5-5807-4797-8cd1-e009984a3691", 1},
		{"Thoughtcast", "cce9bbff-82dc-4b2f-addd-d6715588de20", 2},
		{"Tormenting Voice", "f307b5b4-e949-4f69-8dc7-856e33a45a16", 2},
		{"Touch of Invisibility", "791fbaf1-43eb-4555-9275-c4b344f65942", 1},
		{"Warlord's Fury", "7340199d-60c7-4c27-9a0f-047790273db0", 1},
		{"Winged Words", "c623aeb1-e6d4-48fe-bd2a-a7a6729aa4df", 2},
	} {
		spec, ok := effects.Lookup(c.oracleID)
		if !ok {
			t.Errorf("%s (%s) is not registered", c.name, c.oracleID)
			continue
		}
		if spec.Name != c.name {
			t.Errorf("%s resolves to %q", c.oracleID, spec.Name)
		}
		if spec.Purpose.Draws != c.draws {
			t.Errorf("%s declares %d draws, want %d", c.name, spec.Purpose.Draws, c.draws)
		}
	}
}
