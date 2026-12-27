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
		{"Gravestone Strider", "9ea58a77-9b2e-4ae2-8a31-a51804900a3b", "{2}, Exile this card from your graveyard: Exile target card"},
		{"Keen-Eyed Curator", "46ce3698-e4e6-44e9-8b99-2b12a703e91e", "{1}: Exile target card"},
		{"Magic Pot", "caed9999-74b8-43e3-a319-fa505c04c71c", "{2}, {T}: Exile target card"},
		{"Thraben Heretic", "67247945-17b7-4cb8-ba65-d0dfec367b77", "{T}: Exile target creature card"},
		{"Trained Blessed Mind", "7a1ff7f3-0b3e-47fe-9e89-522c04f53869", "{T}: Exile target card"},
		{"Jack-o'-Lantern", "192b5dd7-f420-4d5b-86d6-66e86fa67f41", "{1}, {T}, Sacrifice this artifact: Exile up to one target card"},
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
		// A sticker sheet's row is on the ability it grants.
		for i := range spec.Grants {
			for j := range spec.Grants[i].Activated {
				if strings.HasPrefix(spec.Grants[i].Activated[j].Label, tc.label) {
					row = &spec.Grants[i].Activated[j]
				}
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
