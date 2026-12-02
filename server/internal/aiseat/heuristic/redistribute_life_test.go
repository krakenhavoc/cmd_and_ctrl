package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestRedistributeLifeValuePrefersTheSuggestion — #5537: the engine's
// suggested life_from scores above every other answer, the identity
// included.
func TestRedistributeLifeValuePrefersTheSuggestion(t *testing.T) {
	ch := &protocol.PendingChoiceView{ChooseSuggested: []string{"b", "a", "c"}}
	if v := redistributeLifeValue(ch, []string{"b", "a", "c"}); v != 1 {
		t.Errorf("the suggestion scores %v, want 1", v)
	}
	if v := redistributeLifeValue(ch, []string{"a", "b", "c"}); v != 0 {
		t.Errorf("the identity scores %v, want 0", v)
	}
	if v := redistributeLifeValue(nil, []string{"a"}); v != 0 {
		t.Errorf("no prompt scores %v, want 0", v)
	}
}
