package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// token_copy_haste_purpose_test.go — #8072 (bot87): the red "copy with
// haste" casts declare that they make a token copy of their pick
// (TargetPurpose.MakesTokenCopy, #7575), so the bot's held-legend rule
// reads them. Seed 8700001 turn 5: Electroduplicate, declaring nothing,
// copied the bot's own commander Riku at +2.65, and the legend rule took one.
func TestTokenCopyHasteCastsDeclareTheCopy(t *testing.T) {
	for name, oracle := range map[string]string{
		"Electroduplicate":       "112f2b3f-32e7-40b1-b80e-0b99184a840c",
		"Heat Shimmer":           "5c80d39e-f3af-4d24-bca0-19f0bd0f5082",
		"Molten Duplication":     "92b91910-9b65-4421-8eef-a33793161089",
		"Twinflame":              "83cf1169-5853-4332-b897-7b17d72d76ab",
		"Kindle the Inner Flame": "c7ca6371-73bb-4717-a148-0804b8f4c1e6",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s is not in the catalog", name)
		}
		if spec.Purpose.Targets == nil || len(*spec.Purpose.Targets) != 1 || !(*spec.Purpose.Targets)[0].MakesTokenCopy || (*spec.Purpose.Targets)[0].Slot != 0 {
			t.Errorf("%s: want its target declared as a token copy (TokenCopyTarget(0)), got %+v", name, spec.Purpose.Targets)
		}
	}
}
