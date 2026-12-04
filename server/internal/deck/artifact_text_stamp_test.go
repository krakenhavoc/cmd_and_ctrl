package deck

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestImporterStampsArtifactTextRef: the importer reads the printed rules
// text once for the words artifact and Contraption (S82 GAP7 f147), for
// Kindly Cognician's "spells that refer to artifacts or Contraptions in
// their rules text". The type line, the reminder text and the card's own
// name are not rules text, and a double-faced card is judged on the face
// that is up.
func TestImporterStampsArtifactTextRef(t *testing.T) {
	dfc := cards.Card{
		Name: "Fake Tinker // Fake Scrap", Layout: "transform", TypeLine: "Creature — Gnome // Artifact",
		CardFaces: []cards.CardFace{
			{Name: "Fake Tinker", TypeLine: "Creature — Gnome", OracleText: "Draw a card."},
			{Name: "Fake Scrap", TypeLine: "Artifact", OracleText: "Destroy target artifact."},
		},
	}
	cases := []struct {
		name string
		card cards.Card
		want game.PrintedFact
	}{
		{"names artifacts", cards.Card{Name: "Fake Shatter", Layout: "normal", TypeLine: "Sorcery", OracleText: "Destroy target artifact."}, game.PrintedYes},
		{"names Contraptions", cards.Card{Name: "Fake Assemble", Layout: "normal", TypeLine: "Sorcery", OracleText: "Assemble a Contraption."}, game.PrintedYes},
		{"an artifact that never says so", cards.Card{Name: "Fake Rock", Layout: "normal", TypeLine: "Artifact", OracleText: "{T}: Add {C}."}, game.PrintedNo},
		{"only its own name", cards.Card{Name: "Artifact Mutation", Layout: "normal", TypeLine: "Instant", OracleText: "Artifact Mutation deals 2 damage to any target."}, game.PrintedNo},
		{"only reminder text", cards.Card{Name: "Fake Gear", Layout: "normal", TypeLine: "Sorcery", OracleText: "Draw a card. (An artifact is a type.)"}, game.PrintedNo},
		{"a transform card, front face up", dfc, game.PrintedNo},
	}
	for _, tc := range cases {
		if got := toGameCard(tc.card, false).ArtifactTextRef; got != tc.want {
			t.Errorf("%s: ArtifactTextRef = %v, want %v", tc.name, got, tc.want)
		}
	}
	back := toGameCard(dfc, false)
	back.SetFace(1)
	if back.ArtifactTextRef != game.PrintedYes {
		t.Error("the back face refers to artifacts and is up")
	}
}
