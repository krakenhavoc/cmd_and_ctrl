package game

import "strings"

// artifact_text.go — "spells that refer to artifacts or Contraptions in
// their rules text" (Kindly Cognician, Unstable; S82 GAP7 f147, #6479).
//
// A spell refers to artifacts or Contraptions when its rules text uses
// either word. game.Card carries no oracle text, so the deck importer
// reads the text once and stamps Card.ArtifactTextRef, the way it stamps
// FlashbackText, and SetFace re-derives it from the face that is up.
//
// What counts as rules text: the printed text without its reminder text
// (the parentheses, which explain and are no rule) and without the
// card's own name, which a card's text prints for itself ("Artifact
// Mutation" refers to nothing by being called that). The type line is
// not rules text, so an artifact spell that never mentions artifacts
// does not refer to them. A word inside a longer one counts
// ("nonartifact", "Contraptions", "artifacts"): the text still names the
// quality.

// ArtifactTextRefInText reports whether any of the texts refers to
// artifacts or Contraptions. names are the card's own names (the card's
// and each face's), cut from the text first.
func ArtifactTextRefInText(names []string, texts ...string) bool {
	for _, t := range texts {
		t = strings.ToLower(withoutReminderText(t))
		for _, n := range names {
			if n = strings.ToLower(strings.TrimSpace(n)); n != "" {
				t = strings.ReplaceAll(t, n, "")
			}
		}
		if strings.Contains(t, "artifact") || strings.Contains(t, "contraption") {
			return true
		}
	}
	return false
}

// withoutReminderText cuts every parenthesised span out of the text.
func withoutReminderText(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// RefersToArtifactsOrContraptions reports whether the card's printed rules
// text uses the word artifact or Contraption (Card.ArtifactTextRef, read
// when the importer read the text). A card it never read is no such
// card: nothing about its text is known. A face-down card answers false
// wherever it is (CR 708.2a).
func RefersToArtifactsOrContraptions(c Card) bool {
	return !c.FaceDown && c.ArtifactTextRef == PrintedYes
}

// faceNames are the names of every face of the card, for cutting the
// card's own name out of a face's text.
func faceNames(c *Card, f Face) []string {
	out := []string{c.Name, f.Name}
	for _, o := range c.Faces {
		out = append(out, o.Name)
	}
	return out
}
