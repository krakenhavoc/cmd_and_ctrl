package suite

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue7627_test.go holds the positions #7627 and #7629 name. The frozen
// views predate the taps and the edict the cards now declare
// (TargetPurpose.Taps, .Sacrifices), so those positions stay known misses
// and the declaration is made here on a copy, as a live view has it.

// declareTargets puts entry on every row and mode bullet of the position
// that match names by card and label, and fails when none does.
func declareTargets(t *testing.T, pos *Position, card, label string, entry protocol.TargetPurposeView) {
	t.Helper()
	declared := 0
	set := func(name, l string, pu **protocol.PurposeView) {
		if name != card || !strings.Contains(strings.ToLower(l), label) {
			return
		}
		var n protocol.PurposeView
		if *pu != nil {
			n = **pu
		}
		if n.Targets != nil {
			t.Fatalf("%s already declares its targets; the position should pass by itself", card)
		}
		n.Targets = &[]protocol.TargetPurposeView{entry}
		*pu = &n
		declared++
	}
	name := map[string]string{}
	for i := range pos.Input.View.Battlefield.Cards {
		c := &pos.Input.View.Battlefield.Cards[i]
		name[c.InstanceID] = c.Name
		for j := range c.AbilityRows {
			set(c.Name, c.AbilityRows[j].Label, &c.AbilityRows[j].Purpose)
		}
		for j := range c.ActivatedAbilities {
			set(c.Name, c.ActivatedAbilities[j].Label, &c.ActivatedAbilities[j].Purpose)
		}
	}
	for i := range pos.Input.View.PendingChoices {
		ch := &pos.Input.View.PendingChoices[i]
		for j := range ch.ModeBullets {
			set(name[ch.Source], ch.ModeBullets[j].Label, &ch.ModeBullets[j].Purpose)
		}
	}
	if declared == 0 {
		t.Fatalf("no row of %s matches %q", card, label)
	}
}

func TestTapsAndEdictsAreAimedWhereTheyDoSomething(t *testing.T) {
	edict := protocol.TargetPurposeView{Sacrifices: "creature or planeswalker", Discards: 1, LifeLoss: 3}
	tap, either := protocol.TargetPurposeView{Taps: "tap"}, protocol.TargetPurposeView{Taps: "tap_or_untap"}
	for _, tc := range []struct {
		id, card, label string
		entry           protocol.TargetPurposeView
		off             func(*heuristic.Config)
	}{
		{"judged-560c3b2e-1817-s2", "Gustcloak Cavalier", "you may tap target creature", tap,
			func(c *heuristic.Config) { c.PriceTapEntries = false }},
		{"judged-c55f4351-1442-s0", "Merrow Reejerey", "tap or untap target permanent", either,
			func(c *heuristic.Config) { c.PriceTapEntries = false }},
		{"judged-bb466bb7-751-s2", "Laser Screwdriver", "tap target artifact", tap,
			func(c *heuristic.Config) { c.PriceTapEntries = false }},
		{"judged-f5e81586-1154-s2", "Retreat to Coralhelm", "you may tap or untap target creature", either,
			func(c *heuristic.Config) { c.PriceTapEntries = false }},
		{"judged-d611acb5-1439-s1", "Archon of Cruelty", "", edict,
			func(c *heuristic.Config) { c.PriceEdictEntries = false }},
		// These two need no declaration the frozen view lacks.
		{"judged-f8be8075-1132-s0", "", "", protocol.TargetPurposeView{},
			func(c *heuristic.Config) { c.OpenedAttackBeatsOthers = false }},
		{"judged-eb932d80-102-s3", "", "", protocol.TargetPurposeView{},
			func(c *heuristic.Config) { c.SealsKeepForCreatures = false }},
	} {
		pos, err := LoadFile(filepath.Join(strengthDir, tc.id+".json.gz"))
		if err != nil {
			t.Fatal(err)
		}
		if tc.card != "" {
			declareTargets(t, &pos, tc.card, tc.label, tc.entry)
		}
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			if !on {
				tc.off(&cfg)
			}
			for _, r := range Run(context.Background(), []Position{pos}, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
				if agree := r.Outcome == OutcomeAgree; agree != on {
					t.Errorf("%s with the switch on %v chose %q", tc.id, on, r.Label)
				}
			}
		}
	}
}
