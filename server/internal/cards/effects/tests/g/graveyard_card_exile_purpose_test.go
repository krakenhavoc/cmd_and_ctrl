package testsg

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestGraveyardCardExileRowsDeclareTheExile holds #8220 (bot122): each
// activated "Exile target card from a graveyard." row declares
// TargetPurpose.Exiles (effects.ExilesFromGraveyard) and the graveyard
// answer, so the bot prices the pick by what the exile takes away
// (graveyardExileValue). Undeclared, Ghost Vacuum and Withered Wretch
// exiled the bot's own graveyard: their pick was priced as recursion.
func TestGraveyardCardExileRowsDeclareTheExile(t *testing.T) {
	for _, tc := range []struct{ name, oracle, label string }{
		{"Ghost Vacuum", "4ef583ab-e0a0-4e4b-bd65-af766038b1fd", "{T}: Exile target card"},
		{"Withered Wretch", "29e13ec1-a239-4217-a2bd-24ff90745ec0", "{1}: Exile target card"},
		{"Moratorium Stone", "bb0d89e7-4ae6-4ac2-a0e6-51ab08226069", "{2}, {T}: Exile target card"},
		{"Intrepid Paleontologist", "d6026309-aae9-43e7-938b-69db7af7139c", "{2}: Exile target card"},
		{"Heap Doll", "aa7f0f15-bcbb-4af5-ad31-ff215dd81e71", "Sacrifice this creature: Exile target card"},
		{"Creakwood Ghoul", "94c47804-bb64-4a91-85c5-9241c39685aa", "{B/G}{B/G}: Exile target card"},
		{"Crypt Creeper", "00b3971b-5bf7-4a3f-9607-6265f9af9098", "Sacrifice this creature: Exile target card"},
		{"Crook of Condemnation", "afc8df6d-7291-400e-b768-0c0c3e3fdc32", "{1}, {T}: Exile target card"},
		{"Phyrexian Furnace", "4aafb7e7-b9fc-44ae-9c54-da11fd9dcc17", "{1}, Sacrifice this artifact: Exile target card"},
		{"Sewerdreg", "f05e3fb4-a7e0-4dfa-9f3e-5109be79ef16", "Sacrifice this creature: Exile target card"},
		{"Scrabbling Claws", "4538ec2c-867e-412b-b6e3-a57f8e29ba84", "{1}, Sacrifice this artifact: Exile target card"},
		{"Apostle of Purifying Light", "0b49dbdc-4f1d-4895-b263-a48c7b7e6b44", "{2}: Exile target card"},
		{"Steamclaw", "8cbc0fa4-4f62-47e1-90dc-c21d2682a493", "{3}, {T}: Exile target card"},
		{"Steamclaw", "8cbc0fa4-4f62-47e1-90dc-c21d2682a493", "{1}, Sacrifice this artifact: Exile target card"},
	} {
		spec, ok := effects.Lookup(tc.oracle)
		if !ok || spec.Name != tc.name {
			t.Fatalf("%s: not in the catalog under %s", tc.name, tc.oracle)
		}
		var row *effects.ActivatedAbility
		for i := range spec.Activated {
			if strings.HasPrefix(spec.Activated[i].Label, tc.label) {
				row = &spec.Activated[i]
			}
		}
		if row == nil {
			t.Fatalf("%s: no row %q", tc.name, tc.label)
		}
		if row.Purpose.Answers&game.AnswerGraveyard == 0 || row.Purpose.Answers&game.AnswerRemove != 0 {
			t.Errorf("%s %q: answers %v, want the graveyard answer and not removal", tc.name, tc.label, row.Purpose.Answers)
		}
		ts := row.Purpose.Targets.List()
		if len(ts) != 1 || !ts[0].Exiles || ts[0].Slot != 0 {
			t.Errorf("%s %q: targets %+v, want one exile entry on slot 0", tc.name, tc.label, ts)
		}
	}
}
