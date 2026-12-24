package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// enters_board_purpose_test.go — #6655: Purpose.EntersDrawsWith and
// Purpose.EntersTreasuresPer are held to the printed words in both
// directions.

var (
	entersDrawWords     = regexp.MustCompile(`(?m)^When [^\n]*? enters(?: the battlefield)?, if you control (a creature with power 4 or greater|an artifact), draw a card\.$`)
	entersTreasureWords = regexp.MustCompile(`(?m)^When [^\n]*? enters(?: the battlefield)?, create X (?:tapped )?Treasure tokens, where X is the number of (artifacts and enchantments|artifacts) your opponents control\.`)
)

var entersBoardKinds = map[string]string{
	"a creature with power 4 or greater": game.EntersDrawsWithPower4,
	"an artifact":                        game.EntersDrawsWithArtifact,
	"artifacts and enchantments":         game.EntersTreasuresPerArtifactOrEnchantment,
	"artifacts":                          game.EntersTreasuresPerArtifact,
}

func TestEntersBoardPurposesMatchThePrintedCard(t *testing.T) {
	fx := loadOracleFixture(t)
	draws, treasures := 0, 0
	for _, spec := range effects.All() {
		base, _, _ := strings.Cut(spec.OracleID, "#")
		p := spec.Purpose
		if p.EntersDrawsWith != "" {
			draws++
		}
		if p.EntersTreasuresPer != "" {
			treasures++
		}
		card, ok := fx[base]
		if !ok {
			if p.EntersDrawsWith != "" || p.EntersTreasuresPer != "" {
				t.Errorf("%s declares an enters count and has no oracle fixture", spec.Name)
			}
			continue
		}
		var wantDraw, wantTreasure string
		for _, f := range card.AllFaces() {
			if m := entersDrawWords.FindStringSubmatch(f.Text); m != nil {
				wantDraw = entersBoardKinds[m[1]]
			}
			if m := entersTreasureWords.FindStringSubmatch(f.Text); m != nil {
				wantTreasure = entersBoardKinds[m[1]]
			}
		}
		if p.EntersDrawsWith != wantDraw {
			t.Errorf("%s declares EntersDrawsWith %q, its printed enters trigger gives %q", spec.Name, p.EntersDrawsWith, wantDraw)
		}
		if p.EntersTreasuresPer != wantTreasure {
			t.Errorf("%s declares EntersTreasuresPer %q, its printed enters trigger gives %q", spec.Name, p.EntersTreasuresPer, wantTreasure)
		}
	}
	if draws == 0 || treasures == 0 {
		t.Errorf("%d cards declare EntersDrawsWith and %d EntersTreasuresPer; want both above none", draws, treasures)
	}
}
