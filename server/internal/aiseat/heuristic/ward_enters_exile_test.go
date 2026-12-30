package heuristic

import (
	"strings"
	"testing"
)

// Seed 13110503, round 7, as recorded (#10005): on 16 life the bot's
// Bronzebeak Foragers trigger targets Valgavoth, Harrower of Souls, and its
// ward asks for 2 life.
func TestBronzebeakForagersPaysValgavothsWard(t *testing.T) {
	ward := loadTestdataInput(t, "testdata/10005-ward-on-bronzebeak.json.gz")
	const paid = "Pay 2 life"
	if got := windowPick(t, ward, nil); !strings.HasSuffix(got, paid) {
		t.Errorf("chose %q, want the ward paid: the exile answers a 6/6 flier at 15 commander damage", got)
	}
	// #10224 (ward_trigger_pick.go): the trigger's own exile row is read as
	// the bot's removal too, under WardPaysForRemoval, so both are off here.
	if got := windowPick(t, ward, func(c *Config) { c.WardPaysForEntersExile, c.WardPaysForRemoval = false, false }); strings.HasSuffix(got, paid) {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}
