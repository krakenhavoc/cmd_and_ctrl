package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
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

// S82 gap7 f158 (#6479): the printing's reminder text, read off the oracle
// text of the card or any face; a card with none and no other fact still
// stamps nil.
func TestToGameCardStampsReminderText(t *testing.T) {
	with := basicLegal("Serra Angel", "Creature")
	with.OracleText = "Flying, vigilance (Flying means this creature can't be blocked except by creatures with flying or reach.)"
	if p := toGameCard(with, false).Printed; p == nil || !p.ReminderText {
		t.Errorf("a card with parenthesised rules text: Printed = %+v", p)
	}
	faced := basicLegal("Two Faces", "Creature")
	faced.CardFaces = []cards.CardFace{{Name: "Front", OracleText: "Nothing."}, {Name: "Back", OracleText: "Menace (It can't be blocked except by two or more creatures.)"}}
	if p := toGameCard(faced, false).Printed; p == nil || !p.ReminderText {
		t.Errorf("reminder text on the back face: Printed = %+v", p)
	}
	without := basicLegal("Grizzly Bears", "Creature")
	without.OracleText = "Just a bear."
	if p := toGameCard(without, false).Printed; p != nil {
		t.Errorf("a card with no reminder text and no other fact stamped %+v", p)
	}
	if game.ReminderTextIn("A ) b (") || !game.ReminderTextIn("x (y)") {
		t.Error("ReminderTextIn wants an open parenthesis followed by a close one")
	}
}

// S82 seam S7-31: ToGameCard stamps the printing's illustration and, when
// the checked-in Tagger file knows that artwork, its tags; an artwork the
// file does not list is stamped untagged, so every art question about it
// stays unanswered.
func TestToGameCardStampsTheArtTags(t *testing.T) {
	const tree = "53de2234-ad4c-4a93-9a52-cbc02e7f1f99"
	f, err := cards.ParseArtTags([]byte(`{"vocabulary":["open-mouth","tree"],"illustrations":{"` + tree + `":["tree"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer cards.SwapArtTagsForTest(f)()

	land := basicLegal("Forest", "Basic Land — Forest")
	land.IllustrationID = tree
	got := toGameCard(land, false)
	if p := got.Printed; p == nil || p.IllustrationID != tree || !p.ArtTagged || len(p.ArtTags) != 1 {
		t.Fatalf("tagged artwork: Printed = %+v", got.Printed)
	}
	if shows, known := got.PrintedArtShows("tree"); !shows || !known {
		t.Errorf("tree: shows %v known %v", shows, known)
	}
	if shows, known := got.PrintedArtShows("open-mouth"); shows || !known {
		t.Errorf("open-mouth on a tagged artwork without it: shows %v known %v", shows, known)
	}

	other := basicLegal("Island", "Basic Land — Island")
	other.IllustrationID = "75065f59-569d-49cd-8963-55849c42088b"
	got = toGameCard(other, false)
	if p := got.Printed; p == nil || p.IllustrationID == "" || p.ArtTagged || len(p.ArtTags) != 0 {
		t.Fatalf("untagged artwork: Printed = %+v", got.Printed)
	}
	if shows, known := got.PrintedArtShows("tree"); shows || known {
		t.Errorf("untagged artwork answered: shows %v known %v", shows, known)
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

// S82 seam S8-22: a double-faced card's faces each carry their own
// artwork, so ToGameCard stamps each face's tags and the art question is
// answered for the face that is up; a card with one artwork gets no
// per-face entries.
func TestToGameCardStampsEachFacesArt(t *testing.T) {
	const front, back = "53de2234-ad4c-4a93-9a52-cbc02e7f1f99", "d307444f-0648-40d0-a06d-fcca3b874c66"
	f, err := cards.ParseArtTags([]byte(`{"vocabulary":["fire","tree"],"illustrations":{"` + front + `":["tree"],"` + back + `":["fire"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer cards.SwapArtTagsForTest(f)()

	mdfc := basicLegal("Front // Back", "Sorcery // Land")
	mdfc.Layout = "modal_dfc"
	mdfc.CardFaces = []cards.CardFace{
		{Name: "Front", TypeLine: "Sorcery", IllustrationID: front},
		{Name: "Back", TypeLine: "Land", IllustrationID: back},
	}
	got := toGameCard(mdfc, false)
	p := got.Printed
	if p == nil || len(p.FaceArt) != 2 || p.FaceArt[1].IllustrationID != back || !p.FaceArt[1].ArtTagged {
		t.Fatalf("Printed = %+v", p)
	}
	if shows, known := got.PrintedArtShows("tree"); !shows || !known {
		t.Errorf("front: tree shows %v known %v", shows, known)
	}
	got.SetFace(1)
	if shows, known := got.PrintedArtShows("fire"); !shows || !known {
		t.Errorf("back: fire shows %v known %v", shows, known)
	}
	if shows, known := got.PrintedArtShows("tree"); shows || !known {
		t.Errorf("back: tree shows %v known %v", shows, known)
	}

	one := basicLegal("Forest", "Basic Land — Forest")
	one.IllustrationID = front
	if p := toGameCard(one, false).Printed; p == nil || len(p.FaceArt) != 0 {
		t.Errorf("single-art card: Printed = %+v", p)
	}
}

// S82 gap9 Q26 (#6479): "decorated" (Topdeck the Halls) is stamped from the
// record's promo flag and Load's derived alternate frame and art, and from
// the deck entry's foil mark; a plain printing is not decorated.
func TestToGameCardStampsDecorated(t *testing.T) {
	plain := basicLegal("Plain Spatula", "Artifact")
	plain.SetCode = "xyz"
	if g := toGameCard(plain, false); g.PrintedDecorated() {
		t.Errorf("a plain printing is decorated: %+v", g.Printed)
	}
	for name, mod := range map[string]func(*cards.Card){
		"foil":  func(c *cards.Card) { c.Foil = true },
		"promo": func(c *cards.Card) { c.Promo = true },
		"frame": func(c *cards.Card) { c.AlternateFrame = true },
		"art":   func(c *cards.Card) { c.AlternateArt = true },
	} {
		c := plain
		mod(&c)
		g := toGameCard(c, false)
		if !g.PrintedDecorated() || g.Printed == nil || !g.Printed.Decorated {
			t.Errorf("%s: not decorated: %+v", name, g.Printed)
		}
	}
	// Decorated alone is a printed fact: the record is not "no printing".
	only := basicLegal("Bare Spatula", "Artifact")
	only.AlternateArt = true
	if g := toGameCard(only, false); g.Printed == nil || !g.Printed.Decorated {
		t.Errorf("a record whose only fact is its alternate art stamped %+v", g.Printed)
	}
	var none *game.Card
	if none.PrintedDecorated() {
		t.Error("a nil card is decorated")
	}
}
