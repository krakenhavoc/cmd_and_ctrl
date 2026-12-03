package game

import "testing"

func TestArtifactTextRefInText(t *testing.T) {
	for _, c := range []struct {
		name string
		text string
		want bool
	}{
		{"Shatter", "Destroy target artifact.", true},
		{"Assemble", "Assemble a Contraption.", true},
		{"plural", "Artifacts you control have hexproof.", true},
		{"nonartifact", "Destroy target nonartifact creature.", true},
		{"reminder text only", "Assemble. (Put the top card of your Artifact deck onto a sprocket.)", false},
		{"its own name", "Artifact Mutation deals 3 damage to any target.", false},
		{"no mention", "Draw two cards.", false},
		{"empty", "", false},
	} {
		names := []string{"Test Card"}
		if c.name == "its own name" {
			names = []string{"Artifact Mutation"}
		}
		if got := ArtifactTextRefInText(names, c.text); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRefersToArtifactsOrContraptions(t *testing.T) {
	if !RefersToArtifactsOrContraptions(Card{ArtifactTextRef: PrintedYes}) {
		t.Error("a stamped card does not refer")
	}
	if RefersToArtifactsOrContraptions(Card{}) || RefersToArtifactsOrContraptions(Card{ArtifactTextRef: PrintedNo}) {
		t.Error("an unread or unstamped card refers")
	}
	if RefersToArtifactsOrContraptions(Card{ArtifactTextRef: PrintedYes, FaceDown: true}) {
		t.Error("a face-down card refers")
	}
}
