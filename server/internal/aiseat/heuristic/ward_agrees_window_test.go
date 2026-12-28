package heuristic

import (
	"strings"
	"testing"
)

// Seed 9400001, turn 9, as recorded: on 6 life the bot casts Kenrith's
// Transformation at Valgavoth, Harrower of Souls, and is asked for 2 life.
func TestTheTransformationAtValgavothIsPaidFor(t *testing.T) {
	cast := loadTestdataInput(t, "testdata/9414-transformation-at-valgavoth.json.gz")
	if got := windowPick(t, cast, nil); !strings.HasPrefix(got, "Cast Kenrith's Transformation targeting Valgavoth") {
		t.Errorf("chose %q, want the Aura on Valgavoth: the bot pays for it now", got)
	}
	ward := loadTestdataInput(t, "testdata/9414-ward-on-the-transformation.json.gz")
	const paid = "Pay 2 life"
	if got := windowPick(t, ward, nil); !strings.HasSuffix(got, paid) {
		t.Errorf("chose %q, want the ward paid", got)
	}
	if got := windowPick(t, ward, func(c *Config) { c.WardPaysForHarm = false }); strings.HasSuffix(got, paid) {
		t.Errorf("with the switch off chose %q; the test shows no difference", got)
	}
}
