package cards

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// art_tags.go is S82 seam S7-31 (owner answer Q15 (b), #6479): what a
// card's printed artwork shows, for the Un cards that ask ("if there's a
// tree in its art", "nothing with an open mouth in its artwork", "facing
// left in its art"). Scryfall's card objects carry no art contents; its
// community tagging project, Tagger, does, as illustration tags. The owner
// chose to source those tags as a checked-in data file, tags only,
// refreshed with the Scryfall refresh, and to leave out any card whose
// tag set is missing.
//
// art_tags.json holds:
//
//   - vocabulary: the Tagger slugs some catalog card reads, sorted. A tag
//     outside it is never stored, so the file stays small and a refresh
//     cannot change what an unrelated card means.
//   - illustrations: Scryfall illustration_id -> the vocabulary tags that
//     artwork carries, sorted. An illustration listed with no tags is a
//     KNOWN artwork that shows none of them; one not listed is unknown,
//     and every art question about it has no answer (game.Card.
//     PrintedArtShows reports known == false).
//
// The file is read once, at first use, and never changes in a running
// server. The deck importer stamps the answer on game.PrintedFacts, so a
// game in progress and its snapshots keep the tags they started with.

//go:embed art_tags.json
var artTagsJSON []byte

// ArtTagsFile is the shape of art_tags.json.
type ArtTagsFile struct {
	// Source and Updated say where the tags came from ("Scryfall Tagger
	// illustration tags") and the bulk file's date; both empty until the
	// first refresh.
	Source        string              `json:"source"`
	Updated       string              `json:"updated"`
	Vocabulary    []string            `json:"vocabulary"`
	Illustrations map[string][]string `json:"illustrations"`
}

var (
	artTagsOnce sync.Once
	artTags     ArtTagsFile
	artTagsErr  error
)

// loadArtTags parses and checks the embedded file once.
func loadArtTags() (ArtTagsFile, error) {
	artTagsOnce.Do(func() {
		artTags, artTagsErr = ParseArtTags(artTagsJSON)
	})
	return artTags, artTagsErr
}

// ParseArtTags decodes an art-tags file and checks it: the vocabulary is
// sorted lowercase slugs without repeats, every key is a UUID, and every
// tag list is sorted, without repeats, and inside the vocabulary.
func ParseArtTags(b []byte) (ArtTagsFile, error) {
	var f ArtTagsFile
	if err := json.Unmarshal(b, &f); err != nil {
		return ArtTagsFile{}, fmt.Errorf("art tags: %w", err)
	}
	vocab := make(map[string]bool, len(f.Vocabulary))
	for i, t := range f.Vocabulary {
		if t == "" || t != strings.ToLower(t) || strings.TrimSpace(t) != t {
			return ArtTagsFile{}, fmt.Errorf("art tags: vocabulary slug %q is not a lowercase slug", t)
		}
		if i > 0 && f.Vocabulary[i-1] >= t {
			return ArtTagsFile{}, fmt.Errorf("art tags: vocabulary not sorted or repeats at %q", t)
		}
		vocab[t] = true
	}
	for id, tags := range f.Illustrations {
		if _, err := uuid.Parse(id); err != nil {
			return ArtTagsFile{}, fmt.Errorf("art tags: illustration id %q: %w", id, err)
		}
		for i, t := range tags {
			if !vocab[t] {
				return ArtTagsFile{}, fmt.Errorf("art tags: illustration %s has tag %q outside the vocabulary", id, t)
			}
			if i > 0 && tags[i-1] >= t {
				return ArtTagsFile{}, fmt.Errorf("art tags: illustration %s tags not sorted or repeat at %q", id, t)
			}
		}
	}
	return f, nil
}

// ArtTagsOf returns the vocabulary tags of the artwork illustrationID and
// whether its tag set is known (the file lists it). An unknown or empty
// id, or a file that failed to parse, is (nil, false). The slice is a
// copy.
func ArtTagsOf(illustrationID string) ([]string, bool) {
	if illustrationID == "" {
		return nil, false
	}
	f, err := loadArtTags()
	if err != nil {
		return nil, false
	}
	tags, ok := f.Illustrations[strings.ToLower(illustrationID)]
	if !ok {
		return nil, false
	}
	return slices.Clone(tags), true
}

// ArtTagVocabulary returns the slugs the file can answer for, a copy.
func ArtTagVocabulary() []string {
	f, err := loadArtTags()
	if err != nil {
		return nil
	}
	return slices.Clone(f.Vocabulary)
}

// PrintedIllustrationID is c's artwork id: the card's own, else its first
// face's (double-faced layouts put it on the faces).
func (c Card) PrintedIllustrationID() string {
	if c.IllustrationID != "" {
		return c.IllustrationID
	}
	for _, f := range c.CardFaces {
		if f.IllustrationID != "" {
			return f.IllustrationID
		}
	}
	return ""
}

// SwapArtTagsForTest replaces the loaded art tags with f and returns the
// function that puts the embedded file back. For tests only: the checked-in
// file lists only real Tagger data, so a test that needs a tagged artwork
// brings its own. Not safe for concurrent use with a running lookup.
func SwapArtTagsForTest(f ArtTagsFile) (restore func()) {
	prev, prevErr := loadArtTags()
	artTags, artTagsErr = f, nil
	return func() { artTags, artTagsErr = prev, prevErr }
}

// PrintingArtTagsHook is the game.PrintingArtTags hook over idx (S82 GAP9,
// owner answer Q25 (b)): a Scryfall printing id, a card's or a token's, to
// its illustration and that artwork's tags. A printing the index does not
// hold, or one with no illustration, answers ("", nil, false). A nil idx
// yields a nil func, which leaves the hook unset.
func PrintingArtTagsHook(idx *Index) func(scryfallID string) (string, []string, bool) {
	if idx == nil {
		return nil
	}
	return func(scryfallID string) (string, []string, bool) {
		id, err := uuid.Parse(scryfallID)
		if err != nil {
			return "", nil, false
		}
		c, ok := idx.Get(id)
		if !ok {
			return "", nil, false
		}
		illustration := c.PrintedIllustrationID()
		tags, tagged := ArtTagsOf(illustration)
		return illustration, tags, tagged
	}
}
