package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
)

// TestCreatureBeforePlainEquip is #7635 (creature_before_equip.go): with
// one Plains open on turn 2 the bot casts Mother of Runes, not
// Bonesplitter's equip.
func TestCreatureBeforePlainEquip(t *testing.T) {
	const id = "judged-e073b258-240-s1"
	const mother, equip = "Cast Mother of Runes", "Bonesplitter: Equip {1} targeting Usher of the Fallen"
	off := DefaultConfig()
	off.CreatureBeforeEquip = false
	for _, tc := range []struct {
		name   string
		mutate func(in aiseat.Input)
		want   string
	}{
		{"one land for one of them", func(aiseat.Input) {}, mother},
		{"the pumped attack reaches an opponent's last life", func(in aiseat.Input) {
			in.View.Seats[0].Life = 4 // Usher's 2 and the pump's 2, into Brontodon
		}, equip},
		{"an Equipment that gives a keyword too", func(in aiseat.Input) {
			ownCard(t, in, "Bonesplitter").AbilityRows[0].Label = "Attached creature gets +2/+0 and has trample."
		}, equip},
		{"mana for both", func(in aiseat.Input) {
			for i := range in.View.Battlefield.Cards {
				if c := &in.View.Battlefield.Cards[i]; c.Controller == in.Seat.String() && c.Name == "Plains" {
					c.Tapped = false
				}
			}
		}, equip},
	} {
		in := loadStrengthPosition(t, id)
		tc.mutate(in)
		if got := decideLabel(t, off, in); got != equip {
			t.Errorf("%s, CreatureBeforeEquip off: took %q, want %q", tc.name, got, equip)
		}
		if got := decideLabel(t, DefaultConfig(), in); got != tc.want {
			t.Errorf("%s: took %q, want %q", tc.name, got, tc.want)
		}
	}
}
