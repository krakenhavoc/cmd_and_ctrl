package decks

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// preview_test.go holds the preview decks (preview.go, #8363) to the
// curated bar. everyDeck includes them, so the shape tests in
// decks_test.go (registered, names, one hundred, singleton, colours)
// already run on them; this adds the full grade with no exemptions and
// the registry rules particular to a preview deck.

func TestPreviewDecksAreFullWithNoExemptions(t *testing.T) {
	covs := Coverages(nil)
	for _, d := range Preview() {
		t.Run(d.ID, func(t *testing.T) {
			var bad []string
			for _, c := range covs[d.ID].Imperfect {
				why := strings.Join(c.Caveats, " / ")
				if c.Unreviewed {
					why = "not yet reviewed"
				}
				bad = append(bad, c.Name+": "+why)
			}
			if len(bad) > 0 {
				t.Errorf("%d card(s) are not graded full:\n\t%s", len(bad), strings.Join(bad, "\n\t"))
			}
			if cov := covs[d.ID]; cov.Unregistered > 0 {
				t.Errorf("%d card(s) are not in the effect catalog", cov.Unregistered)
			}
		})
	}
}

func TestPreviewDecksAreMarkedAndOutsideAll(t *testing.T) {
	if len(Preview()) == 0 {
		t.Fatal("no preview deck")
	}
	inAll := map[string]bool{}
	for _, d := range All() {
		inAll[d.ID] = true
		if d.Preview {
			t.Errorf("%s is in All() but marked Preview", d.ID)
		}
	}
	every := map[string]bool{}
	for _, d := range Every() {
		every[d.ID] = true
	}
	commander := map[string]bool{}
	for _, d := range In(game.FormatCommander) {
		commander[d.ID] = true
	}
	for _, d := range Every() {
		if d.Preview && d.FormatOf() != game.FormatCommander {
			t.Errorf("%s: a preview deck is a Commander deck", d.ID)
		}
	}
	for _, d := range Preview() {
		if !d.Preview {
			t.Errorf("%s is in the preview registry but not marked Preview", d.ID)
		}
		if inAll[d.ID] {
			t.Errorf("%s is in All(): the bot arena and the Commander-catalog tests must not see it", d.ID)
		}
		if !every[d.ID] {
			t.Errorf("%s is not offered by Every(), which the pickers serve", d.ID)
		}
		if commander[d.ID] {
			t.Errorf("%s is in In(commander), which must stay All()", d.ID)
		}
		if got, ok := Lookup(d.ID); !ok || !got.Preview {
			t.Errorf("Lookup(%q) = %v, %v", d.ID, got.ID, ok)
		}
		if !strings.HasPrefix(d.ID, "preview-") || !strings.Contains(d.Summary, "Casual") {
			t.Errorf("%s: a preview deck's id starts preview- and its summary names Casual tables", d.ID)
		}
	}
}
