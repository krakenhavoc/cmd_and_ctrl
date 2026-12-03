package cards

import (
	"slices"
	"strings"
	"testing"
)

// S82 seam S7-31: the checked-in Scryfall Tagger file parses and keeps its
// own rules, and the lookup tells a known artwork from an unknown one.

func TestEmbeddedArtTagsFileIsValid(t *testing.T) {
	if _, err := ParseArtTags(artTagsJSON); err != nil {
		t.Fatal(err)
	}
}

func TestParseArtTagsRefusesABadFile(t *testing.T) {
	const id = "53de2234-ad4c-4a93-9a52-cbc02e7f1f99"
	for name, body := range map[string]string{
		"not json":            `{`,
		"unsorted vocabulary": `{"vocabulary":["tree","bird"],"illustrations":{}}`,
		"repeated vocabulary": `{"vocabulary":["tree","tree"],"illustrations":{}}`,
		"uppercase slug":      `{"vocabulary":["Tree"],"illustrations":{}}`,
		"bad id":              `{"vocabulary":["tree"],"illustrations":{"nope":["tree"]}}`,
		"tag outside vocab":   `{"vocabulary":["tree"],"illustrations":{"` + id + `":["bird"]}}`,
		"unsorted tags":       `{"vocabulary":["bird","tree"],"illustrations":{"` + id + `":["tree","bird"]}}`,
	} {
		if _, err := ParseArtTags([]byte(body)); err == nil {
			t.Errorf("%s: parsed without error", name)
		}
	}
}

func TestArtTagsOfKnownAndUnknownArtwork(t *testing.T) {
	const tree = "53de2234-ad4c-4a93-9a52-cbc02e7f1f99"
	const bare = "d307444f-0648-40d0-a06d-fcca3b874c66"
	f, err := ParseArtTags([]byte(`{"vocabulary":["open-mouth","tree"],"illustrations":{"` +
		tree + `":["tree"],"` + bare + `":[]}}`))
	if err != nil {
		t.Fatal(err)
	}
	defer SwapArtTagsForTest(f)()

	if tags, ok := ArtTagsOf(strings.ToUpper(tree)); !ok || !slices.Equal(tags, []string{"tree"}) {
		t.Errorf("tree art: %v %v", tags, ok)
	}
	if tags, ok := ArtTagsOf(bare); !ok || len(tags) != 0 {
		t.Errorf("a known artwork with no vocabulary tag: %v %v, want [] true", tags, ok)
	}
	if _, ok := ArtTagsOf("75065f59-569d-49cd-8963-55849c42088b"); ok {
		t.Error("an artwork the file does not list read as known")
	}
	if _, ok := ArtTagsOf(""); ok {
		t.Error("no artwork read as known")
	}
	got, _ := ArtTagsOf(tree)
	got[0] = "changed"
	if again, _ := ArtTagsOf(tree); again[0] != "tree" {
		t.Error("ArtTagsOf returned the file's own slice")
	}
	if v := ArtTagVocabulary(); !slices.Equal(v, []string{"open-mouth", "tree"}) {
		t.Errorf("vocabulary %v", v)
	}
}

func TestPrintedIllustrationIDFallsBackToTheFrontFace(t *testing.T) {
	if got := (Card{IllustrationID: "a"}).PrintedIllustrationID(); got != "a" {
		t.Errorf("own id: %q", got)
	}
	dfc := Card{CardFaces: []CardFace{{Name: "Front", IllustrationID: "front"}, {Name: "Back", IllustrationID: "back"}}}
	if got := dfc.PrintedIllustrationID(); got != "front" {
		t.Errorf("faces: %q, want front", got)
	}
	if got := (Card{}).PrintedIllustrationID(); got != "" {
		t.Errorf("none: %q", got)
	}
}
