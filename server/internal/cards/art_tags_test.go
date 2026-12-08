package cards

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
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

// S82 seam S8-22: the checked-in file holds the Tagger data the lead pulled
// on 2026-12-07 (s82/data/art_tag_lists.json): its source is named, its
// vocabulary is the slugs the catalog's art cards read, and the artworks of
// those cards answer as Tagger tags them.
func TestEmbeddedArtTagsHoldTheTaggerData(t *testing.T) {
	f, err := ParseArtTags(artTagsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if f.Source == "" || f.Updated == "" {
		t.Errorf("source %q, updated %q", f.Source, f.Updated)
	}
	want := []string{"alien", "armor", "blood", "book", "bottle", "construct", "elf", "facing-left", "facing-right", "fang", "fire", "flying", "food", "goblin", "hat", "horns", "hot", "humanoid-animal", "open-mouth", "robot", "scroll", "spear", "squirrel", "sword", "tail", "teeth", "tree", "tusks", "water"}
	if !slices.Equal(f.Vocabulary, want) {
		t.Errorf("vocabulary %v, want %v", f.Vocabulary, want)
	}
	if len(f.Illustrations) < 30000 {
		t.Errorf("only %d illustrations listed", len(f.Illustrations))
	}
	for id, tags := range map[string][]string{
		"9209c1a6-bc1b-4e03-9011-c9485c0adb96": {"facing-right", "fang", "fire", "hot", "humanoid-animal", "teeth"},                 // Ignacio of Myra's Marvels
		"58a2b093-24a8-41f9-b496-781ea945dbb3": {"robot"},                                                                           // Assembled Ensemble
		"9027e19f-4264-40d9-89ab-d2194efbc9be": {"facing-left", "food", "hat", "humanoid-animal", "open-mouth", "squirrel", "tail"}, // Acornelia, Fashionable Filcher
		"d307444f-0648-40d0-a06d-fcca3b874c66": {"armor", "facing-left", "hat", "robot", "sword"},                                   // Knight of the Kitchen Sink
		"3406f4f9-a4ce-4203-91a8-61c73de9799e": {"fire", "goblin", "hot", "open-mouth"},                                             // Don't Try This at Home
		"75065f59-569d-49cd-8963-55849c42088b": {"facing-right", "hat"},                                                             // Sly Spy (facing right)
		"00de1484-8510-4d32-ada8-4472fe2e0414": {"facing-right", "fire", "hot", "open-mouth", "tail"},                               // a token illustration (Q25 b)
		"026eab38-a320-4e17-922e-2525808a3aab": {"facing-left", "goblin", "open-mouth", "spear"},                                    // a token illustration (Q25 b)
		// S9-08: basic lands, known with or without a tree.
		"53de2234-ad4c-4a93-9a52-cbc02e7f1f99": {"fire", "hot", "open-mouth", "tail", "tree"}, // Selfie Preservation's own art
	} {
		if got, ok := ArtTagsOf(id); !ok || !slices.Equal(got, tags) {
			t.Errorf("%s: %v %v, want %v", id, got, ok, tags)
		}
	}
}

// S82 seam S9-08: every basic land artwork is known (the lead's list of
// every basic land illustration_id, s82/data/basic_land_illustrations.json),
// so "if there's a tree in its art ... otherwise" (Selfie Preservation)
// always has an answer. With the real dump, every basic land printing in it
// is checked too.
func TestEveryBasicLandArtworkIsKnown(t *testing.T) {
	for _, id := range []string{
		"005a8bd6-e482-4cae-ac90-44d46e5adfe6", // a Swamp in no Tagger list
		"00784647-d887-43e7-ace5-ace26e0cbd55", // a Mountain
	} {
		if _, ok := ArtTagsOf(id); !ok {
			t.Errorf("basic land artwork %s is unknown", id)
		}
	}
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("CMDCTRL_SCRYFALL_DUMP not set")
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var dump []struct {
		Name           string `json:"name"`
		TypeLine       string `json:"type_line"`
		IllustrationID string `json:"illustration_id"`
		Layout         string `json:"layout"`
	}
	if err := json.NewDecoder(f).Decode(&dump); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range dump {
		if !strings.HasPrefix(c.TypeLine, "Basic Land") || c.IllustrationID == "" || c.Layout == "art_series" {
			continue
		}
		n++
		if _, ok := ArtTagsOf(c.IllustrationID); !ok {
			t.Errorf("%s artwork %s is not in art_tags.json", c.Name, c.IllustrationID)
		}
	}
	if n == 0 {
		t.Error("no basic land in the dump")
	}
}

// S82 GAP9 (Q25 b): a printing id, a card's or a token's, answers with its
// illustration's tags through the index.
func TestPrintingArtTagsHookReadsThePrintingsIllustration(t *testing.T) {
	if PrintingArtTagsHook(nil) != nil {
		t.Error("a nil index gave a hook")
	}
	idx := NewIndex()
	token := uuid.New()
	idx.Put(Card{ID: token, Name: "Goblin", Layout: "token", IllustrationID: "00de1484-8510-4d32-ada8-4472fe2e0414"})
	untagged := uuid.New()
	idx.Put(Card{ID: untagged, Name: "Plain Token", Layout: "token", IllustrationID: uuid.NewString()})
	hook := PrintingArtTagsHook(idx)
	ill, tags, ok := hook(token.String())
	if !ok || ill != "00de1484-8510-4d32-ada8-4472fe2e0414" || !slices.Equal(tags, []string{"facing-right", "fire", "hot", "open-mouth", "tail"}) {
		t.Errorf("tagged token printing: %q %v %v", ill, tags, ok)
	}
	if ill, tags, ok := hook(untagged.String()); ok || ill == "" || tags != nil {
		t.Errorf("a printing whose art the file does not list: %q %v %v, want its illustration and unknown", ill, tags, ok)
	}
	if _, _, ok := hook(uuid.NewString()); ok {
		t.Error("a printing the index does not hold is known")
	}
	if _, _, ok := hook("not-a-uuid"); ok {
		t.Error("a malformed id is known")
	}
}
