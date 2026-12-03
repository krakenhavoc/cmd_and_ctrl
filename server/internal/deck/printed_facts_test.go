package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
)

// S82 seam S7-10: ToGameCard stamps the printing's facts on
// game.Card.Printed, copied rather than aliased, and stamps nil when the
// record carries none.
func TestToGameCardStampsThePrintedFacts(t *testing.T) {
	c := basicLegal("Spatula of the Ages", "Artifact")
	c.SetCode = "ugl"
	c.SetName = "Unglued"
	c.CollectorNo = "79"
	c.ReleasedAt = "1998-08-11"
	c.Rarity = "uncommon"
	c.Artist = "Melissa A. Benson"
	c.BorderColor = "silver"
	c.SecurityStamp = "acorn"
	c.Watermark = "crossbreedlabs"
	c.FlavorText = "Flavor."
	c.FrameEffects = []string{"legendary"}
	c.PromoTypes = []string{"playtest"}
	c.Promo = true
	c.FullArt = true

	got := toGameCard(c, false)
	p := got.Printed
	if p == nil {
		t.Fatal("Printed is nil")
	}
	if p.SetCode != "ugl" || p.SetName != "Unglued" || p.CollectorNumber != "79" || p.ReleasedAt != "1998-08-11" ||
		p.Rarity != "uncommon" || p.Artist != "Melissa A. Benson" || p.BorderColor != "silver" ||
		p.SecurityStamp != "acorn" || p.Watermark != "crossbreedlabs" || p.FlavorText != "Flavor." ||
		len(p.FrameEffects) != 1 || len(p.PromoTypes) != 1 || !p.Promo || !p.FullArt {
		t.Fatalf("Printed = %+v", p)
	}
	if !got.PrintedSilverBordered() || !got.PrintedAcorn() || !got.PrintedPlaytest() {
		t.Error("the stamped card does not answer its printing predicates")
	}
	p.FrameEffects[0] = "changed"
	if c.FrameEffects[0] != "legendary" {
		t.Error("toGameCard aliased the index record's FrameEffects")
	}

	if got := toGameCard(cards.Card{Name: "Bare"}, false); got.Printed != nil {
		t.Errorf("a record with no printing facts stamped %+v", got.Printed)
	}
}

// S82 gap7 f164: the card's release history rides the printed facts.
func TestToGameCardStampsTheReleaseHistory(t *testing.T) {
	c := basicLegal("Old Spatula", "Artifact")
	c.SetCode = "xyz"
	c.OriginalSetCode = "mrd"
	c.PrintingSets = 6
	p := toGameCard(c, false).Printed
	if p == nil || p.OriginalSet != "mrd" || p.PrintingSets != 6 {
		t.Fatalf("Printed = %+v", p)
	}
}
