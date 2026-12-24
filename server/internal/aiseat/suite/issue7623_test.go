package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookStamps7623 is what the server sends today for the cards two frozen
// looks offered before a look's options carried a purpose and rows.
var lookStamps7623 = map[string]protocol.CardView{
	"Pongify": {Purpose: &protocol.PurposeView{Answers: &[]string{"remove"}, Targets: &[]protocol.TargetPurposeView{
		{Returns: &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}}}}},
	"Esper Sentinel": {AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Draw unless caster pays {X}",
		Purpose: &protocol.PurposeView{Draws: 1, Fires: "opponent_cast"}}}},
	"Plains":            {Purpose: &protocol.PurposeView{LandEntry: "untapped"}},
	"Shivan Reef":       {Purpose: &protocol.PurposeView{LandEntry: "untapped"}},
	"Swiftwater Cliffs": {Purpose: &protocol.PurposeView{LandEntry: "tapped"}},
	"Reliquary Tower": {Purpose: &protocol.PurposeView{LandEntry: "untapped"},
		AbilityRows: []protocol.AbilityRowView{{Kind: "static", Label: "You have no maximum hand size."}}},
	"Thermo-Alchemist": {AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Untap"},
		{Kind: "activated", Label: "{T}: This creature deals 1 damage to each opponent.", Purpose: &protocol.PurposeView{Answers: &[]string{"value"}}}}},
	"Faithless Looting":   {Purpose: &protocol.PurposeView{Draws: 2, Discards: 2, Answers: &[]string{"value"}}},
	"Thousand-Year Storm": {AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Copy the spell for each instant and sorcery cast before it this turn"}}},
}

// TestLookPicks7623WithTheirOptionsStamped replays two known misses with
// what the server sends for the offered cards now. As captured, nothing in
// them says that Pongify removes a creature or that Thermo-Alchemist does
// anything, so they stay known misses. Stamped, Dragonlord Ojutai takes
// Pongify for the Aurelia that kills the bot in three more hits
// (Config.LookPicksPriceAnswers), and Dig Through Time takes
// Thermo-Alchemist over a third land (Config.ReadLookPurposes).
func TestLookPicks7623WithTheirOptionsStamped(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-391e1346-1611-s3": func(c *heuristic.Config) { c.LookPicksPriceAnswers = false },
		"judged-8faad35d-1174-s1": func(c *heuristic.Config) { c.ReadLookPurposes = false },
	}
	found := 0
	for _, shared := range loadStrength(t) {
		sw := off[shared.ID]
		if sw == nil {
			continue
		}
		found++
		// A private copy: loadStrength's positions are shared.
		p, err := LoadFile(shared.path)
		if err != nil {
			t.Fatal(err)
		}
		for i := range p.Input.View.PendingChoices {
			opts := p.Input.View.PendingChoices[i].Options
			for j := range opts {
				s, ok := lookStamps7623[opts[j].Name]
				if !ok {
					t.Fatalf("%s: no stamp for %s", p.ID, opts[j].Name)
				}
				opts[j].Purpose, opts[j].AbilityRows = s.Purpose, s.AbilityRows
			}
		}
		ctx := context.Background()
		for _, r := range Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", p.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		sw(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", p.ID)
			}
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of %d positions in %s", found, len(off), strengthDir)
	}
}
