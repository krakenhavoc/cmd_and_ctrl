package decks

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TEMPORARY (#4734 slice 6, last batch): prints every undeclared
// instant-speed card as one JSON line so the sweep can read it from
// the CI log. Removed before merge.
func TestRealDumpPurposeExportUndeclaredTmp(t *testing.T) {
	idx := loadDumpForPurpose(t)
	declared := map[string]bool{}
	names := map[string]string{}
	kinds := map[string]game.Answers{}
	for _, s := range effects.All() {
		base, _, _ := strings.Cut(s.OracleID, "#")
		if _, ok := names[base]; !ok {
			names[base] = s.Name
		}
		declared[base] = declared[base] || spellDeclaresAnswers(s)
		kinds[base] |= spellAnswers(s)
	}
	n := 0
	for base, name := range names {
		id, err := uuid.Parse(base)
		if err != nil {
			continue
		}
		card, ok := idx.FindByOracleID(id)
		if !ok {
			continue
		}
		typeLine, text := printed(card)
		if !strings.Contains(typeLine, "Instant") && !slices.Contains(card.Keywords, "Flash") {
			continue
		}
		b, _ := json.Marshal(map[string]any{"id": base, "name": name, "type": typeLine, "text": text, "kw": card.Keywords, "mana": card.ManaCost, "answers": kinds[base].Wire()})
		if declared[base] {
			t.Logf("DECL %s", b)
			continue
		}
		t.Logf("UNDECL %s", b)
		n++
	}
	t.Logf("UNDECL-COUNT %d", n)
}
