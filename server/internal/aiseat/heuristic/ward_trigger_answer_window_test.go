package heuristic

import (
	"strings"
	"testing"
)

// Seed 17510203, round 10, decision seq 1802, as recorded (#10224): on 27
// life, in an opponent's declare attackers step, the bot's Summon: Ixion
// chapter I targets Valgavoth, Harrower of Souls, and its ward asks for 2
// life. Develop declined at -4.14 and the chapter was countered.
func TestIxionsChapterPaysValgavothsWard(t *testing.T) {
	ward := loadTestdataInput(t, "testdata/10224-ward-on-ixion.json.gz")
	const paid = "Pay 2 life"
	if got := windowPick(t, ward, nil); !strings.HasSuffix(got, paid) {
		t.Errorf("chose %q, want the ward paid: the chapter exiles the opposing commander", got)
	}
	if got := windowPick(t, ward, func(c *Config) { c.WardPaysForHarm = false }); strings.HasSuffix(got, paid) {
		t.Errorf("with WardPaysForHarm off chose %q; the test shows no difference", got)
	}
}
