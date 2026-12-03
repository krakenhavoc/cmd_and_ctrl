package game

import (
	"reflect"
	"testing"

	"github.com/google/uuid"
)

// printed_facts_test.go — S82 seam S7-10: a card's printing facts
// (Card.Printed) answer the printing predicates, survive a clone, an
// undo and a capture → JSON → restore, and are never a copiable value.

func silverAcornFacts() *PrintedFacts {
	return &PrintedFacts{
		SetCode:         "UNF",
		SetName:         "Unfinity",
		CollectorNumber: "42",
		Rarity:          "uncommon",
		Artist:          "Some Artist",
		BorderColor:     "silver",
		SecurityStamp:   "acorn",
		Watermark:       "crossbreedlabs",
		FlavorText:      "Flavor.",
		FrameEffects:    []string{"legendary"},
		PromoTypes:      []string{"playtest"},
		Promo:           true,
		FullArt:         true,
	}
}

func TestPrintedFactsAnswerThePrintingPredicates(t *testing.T) {
	c := Card{Name: "Fixture", Printed: silverAcornFacts()}
	if !c.PrintedSilverBordered() || !c.PrintedAcorn() || !c.PrintedPlaytest() {
		t.Errorf("silver %v acorn %v playtest %v, want all true",
			c.PrintedSilverBordered(), c.PrintedAcorn(), c.PrintedPlaytest())
	}
	if !c.PrintedInSet("unf") || c.PrintedInSet("war") {
		t.Errorf("PrintedInSet: unf %v war %v", c.PrintedInSet("unf"), c.PrintedInSet("war"))
	}
	if c.PrintedSecretLair() {
		t.Error("an Unfinity printing read as Secret Lair")
	}
	if c.PrintedRarity() != "uncommon" || c.PrintedArtist() != "Some Artist" || c.PrintedWatermark() != "crossbreedlabs" {
		t.Errorf("rarity %q artist %q watermark %q", c.PrintedRarity(), c.PrintedArtist(), c.PrintedWatermark())
	}

	sld := Card{Printed: &PrintedFacts{SetCode: "sld", SetName: "Secret Lair Drop", BorderColor: "black"}}
	if !sld.PrintedSecretLair() || sld.PrintedSilverBordered() || sld.PrintedAcorn() {
		t.Errorf("Secret Lair printing: lair %v silver %v acorn %v", sld.PrintedSecretLair(), sld.PrintedSilverBordered(), sld.PrintedAcorn())
	}

	// No printing (a token, a copy, a card the importer never saw):
	// every predicate is false and every string is empty.
	var bare Card
	if bare.PrintedSilverBordered() || bare.PrintedAcorn() || bare.PrintedPlaytest() ||
		bare.PrintedSecretLair() || bare.PrintedInSet("") || bare.PrintedRarity() != "" ||
		bare.PrintedArtist() != "" || bare.PrintedWatermark() != "" {
		t.Error("a card with no printing answered a printing predicate")
	}
	var nilCard *Card
	if nilCard.Facts() != nil {
		t.Error("a nil card has facts")
	}
}

func TestPrintedFactsCloneIsDeepAndEmptyIsNil(t *testing.T) {
	var nilFacts *PrintedFacts
	if nilFacts.Clone() != nil || !nilFacts.Empty() || !(&PrintedFacts{}).Empty() {
		t.Fatal("nil / zero facts: Clone or Empty wrong")
	}
	p := silverAcornFacts()
	if p.Empty() {
		t.Fatal("filled facts read as empty")
	}
	q := p.Clone()
	if !reflect.DeepEqual(p, q) || p == q {
		t.Fatalf("clone %+v not an equal distinct copy of %+v", q, p)
	}
	q.FrameEffects[0] = "changed"
	q.PromoTypes[0] = "changed"
	if p.FrameEffects[0] != "legendary" || p.PromoTypes[0] != "playtest" {
		t.Error("the clone shares its slices with the original")
	}
}

func TestPrintedFactsSurviveUndoAndRestore(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[0]
	c := Card{InstanceID: uuid.New(), Name: "Silver Thing", TypeLine: "Artifact",
		Owner: me.ID, Controller: me.ID, Printed: silverAcornFacts()}
	g.Battlefield.Cards = append(g.Battlefield.Cards, c)

	_, restored := roundTrip(t, g)
	got, ok := battlefieldCardByID(restored, c.InstanceID)
	if !ok || !reflect.DeepEqual(got.Printed, c.Printed) {
		t.Fatalf("restored Printed = %+v, want %+v", got.Printed, c.Printed)
	}

	snap := g.Clone()
	cloned, ok := battlefieldCardByID(snap, c.InstanceID)
	if !ok || !reflect.DeepEqual(cloned.Printed, c.Printed) {
		t.Fatalf("cloned Printed = %+v", cloned.Printed)
	}
	if cloned.Printed == c.Printed {
		t.Error("Clone shares the Printed pointer with the live game")
	}
}

// CR 707.2: the printing's facts are not copiable values, so a copy of
// a silver-bordered card is not silver-bordered.
func TestPrintedFactsAreNotCopiableValues(t *testing.T) {
	src := Card{Name: "Silver Thing", TypeLine: "Artifact", Printed: silverAcornFacts()}
	if reflect.ValueOf(CopiableValuesOf(src)).FieldByName("Printed").IsValid() {
		t.Fatal("PrintedValues carries Printed; CR 707.2 lists no printing fact")
	}
}

func TestSecretLairOnlyFilterReadsThePrinting(t *testing.T) {
	f := PermissionFilter{SecretLairOnly: true}
	lair := Card{TypeLine: "Instant", Printed: &PrintedFacts{SetName: "Secret Lair Drop"}}
	other := Card{TypeLine: "Instant", Printed: &PrintedFacts{SetName: "Unfinity"}}
	bare := Card{TypeLine: "Instant"}
	if !f.Matches(lair) || f.Matches(other) || f.Matches(bare) {
		t.Errorf("SecretLairOnly: lair %v other %v bare %v", f.Matches(lair), f.Matches(other), f.Matches(bare))
	}
	if !(PermissionFilter{}).Matches(bare) {
		t.Error("the zero filter refused a card")
	}
}

func TestPrintedRarityFilterReadsThePrinting(t *testing.T) {
	f := PermissionFilter{PrintedRarity: "common"}
	common := Card{TypeLine: "Instant", Printed: &PrintedFacts{Rarity: "common"}}
	rare := Card{TypeLine: "Instant", Printed: &PrintedFacts{Rarity: "rare"}}
	bare := Card{TypeLine: "Instant"}
	if !f.Matches(common) || f.Matches(rare) || f.Matches(bare) {
		t.Errorf("PrintedRarity: common %v rare %v bare %v", f.Matches(common), f.Matches(rare), f.Matches(bare))
	}
}
