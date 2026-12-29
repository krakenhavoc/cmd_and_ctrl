package heuristic

import (
	"strings"
	"testing"
)

// judged129, seed 12910102 (jund-landfall, atraxa-superfriends, group-hug,
// dimir-ninjas), round 8, seq 1307: twelve lands, Heroic Intervention and a
// Swamp in hand, Lord Windgrace at 3 and Earthbender Ascension past its
// quest with an earthbent Woodland Cemetery to take the counter. Develop
// played the Swamp, and the +2 then had only Heroic Intervention to throw
// (#9991).
func TestWindgraceLootsTheSpareLandBesideEarthbenderAscension(t *testing.T) {
	in := loadTestdataInput(t, "testdata/judged129-windgrace-loot.json.gz")
	if off := choseWith(t, in, func(c *Config) { c.LandLootRisksLandfall = false }); off != "Play Swamp" {
		t.Fatalf("with the switch off the bot chose %q, not the Swamp: this test shows nothing", off)
	}
	if on := choseWith(t, in, nil); !strings.HasPrefix(on, "Lord Windgrace: +2:") {
		t.Errorf("chose %q, want Lord Windgrace's +2 before the land drop", on)
	}
}
