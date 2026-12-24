package suite

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookDeclares7147 is what the server sends today for the cards #7147's
// frozen looks offer. The views predate #7411, which put purpose and
// ability_rows on a look's options.
var lookDeclares7147 = map[string]string{
	"Faithless Looting":   `{"purpose":{"answers":["value"],"draws":2,"discards":2}}`,
	"Pongify":             `{"purpose":{"answers":["remove"],"targets":[{"slot":0,"returns":{"creature_tokens":1,"token_power":3,"token_toughness":3}}]}}`,
	"Reliquary Tower":     `{"purpose":{"land_entry":"untapped"},"ability_rows":[{"kind":"static","label":"You have no maximum hand size."}]}`,
	"Shimmer Myr":         `{"purpose":{"answers":["makes_blocker"]},"ability_rows":[{"kind":"static","label":"You may cast artifact spells as though they had flash."}]}`,
	"Shivan Reef":         `{"purpose":{"land_entry":"untapped"}}`,
	"Stroke of Midnight":  `{"purpose":{"answers":["remove"],"targets":[{"slot":0,"returns":{"creature_tokens":1,"token_power":1,"token_toughness":1}}]}}`,
	"Swiftwater Cliffs":   `{"purpose":{"land_entry":"tapped"},"ability_rows":[{"kind":"triggered","label":"You gain 1 life"},{"kind":"static","label":"Enters tapped."}]}`,
	"Thermo-Alchemist":    `{"ability_rows":[{"kind":"triggered","label":"Untap"},{"kind":"activated","label":"{T}: This creature deals 1 damage to each opponent.","purpose":{"answers":["value"]}}]}`,
	"Thousand-Year Storm": `{"ability_rows":[{"kind":"triggered","label":"Copy the spell for each instant and sorcery cast before it this turn"}]}`,
	"Welcoming Vampire":   `{"ability_rows":[{"kind":"triggered","label":"Draw a card"}]}`,
}

// TestLookPicks7147WithTheirOptionsStamped plays #7147's look windows as a
// live table shows them. Their frozen views predate the purpose, ability
// rows and legal targets on a look's options, so as captured they stay
// known misses, and their seeds (371501, 371603) no longer reach
// the windows. With what the server sends now:
//
//   - Dig Through Time takes Thermo-Alchemist over Reliquary Tower, which
//     reading its rows (ReadLookPurposes) already did;
//   - Dragonlord Ojutai takes Stroke of Midnight over Welcoming Vampire,
//     which LookWantsAnswer adds.
func TestLookPicks7147WithTheirOptionsStamped(t *testing.T) {
	off := map[string]func(*heuristic.Config){
		"judged-8faad35d-1174-s1": func(c *heuristic.Config) { c.ReadLookPurposes = false },
		"judged-879cd731-1569-s1": func(c *heuristic.Config) { c.LookWantsAnswer = false },
	}
	ctx := context.Background()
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
		stampLook7147(t, p)
		for _, r := range Run(ctx, []Position{p}, heuristic.New(), RunOptions{}).Results {
			if r.Outcome != OutcomeAgree {
				t.Errorf("%s: today's heuristic chose %q (%s)", r.ID, r.Label, r.Reason)
			}
		}
		cfg := heuristic.DefaultConfig()
		sw(&cfg)
		for _, r := range Run(ctx, []Position{p}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: with its switch off it still agrees; the switch is not what fixes it", r.ID)
			}
		}
	}
	if found != len(off) {
		t.Fatalf("found %d of %d #7147 positions in %s", found, len(off), strengthDir)
	}
}

// stampLook7147 adds to p's look options the fields the server sends now.
func stampLook7147(t *testing.T, p Position) {
	t.Helper()
	view := p.Input.View
	for i := range view.PendingChoices {
		opts := view.PendingChoices[i].Options
		for j := range opts {
			o := &opts[j]
			if o.Purpose != nil || o.AbilityRows != nil || o.LegalTargets != nil {
				t.Fatalf("%s: %s already carries its declarations", p.ID, o.Name)
			}
			if err := json.Unmarshal([]byte(lookDeclares7147[o.Name]), o); err != nil {
				t.Fatalf("%s: %s: %v", p.ID, o.Name, err)
			}
			if o.TargetMode == "creature" || o.TargetMode == "permanent" {
				o.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: targetable7147(&view, p.Input.Seat.String(), o.TargetMode == "creature")}
			}
		}
	}
}

// targetable7147 is the legal targets of "target creature" or "target
// nonland permanent" for me.
func targetable7147(view *protocol.GameView, me string, creatures bool) []string {
	var out []string
	for i := range view.Battlefield.Cards {
		c := &view.Battlefield.Cards[i]
		creature := strings.Contains(c.TypeLine, "Creature")
		if creatures && !creature || strings.Contains(c.TypeLine, "Land") ||
			slices.Contains(c.Abilities, "shroud") || c.Controller != me && slices.Contains(c.Abilities, "hexproof") {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}
