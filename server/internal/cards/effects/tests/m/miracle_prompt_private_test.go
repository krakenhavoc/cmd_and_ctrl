package testsm

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// miracle_prompt_private_test.go — #7776: miracle's "you may reveal this
// card as you draw it" is asked while the card is still in its owner's
// hidden hand, so the question naming it is the owner's alone
// (private_text, ADR 0133). The table sees who it waits on, and no card.
func TestMiracleRevealPromptNamesTheCardOnlyToItsOwner(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[1], g.Seats[2]
	term := effectstest.DrawMiracleInOwnDrawStep(t, g, 1, "Terminus", "Sorcery", "{4}{W}{W}", effectstest.TerminusOracle)
	prompt := func(viewer string) protocol.PendingChoiceView {
		t.Helper()
		for _, c := range protocol.ViewOfGameFor(g, viewer).PendingChoices {
			if c.Kind == "trigger_prompt" {
				return c
			}
		}
		t.Fatalf("viewer %s sees no reveal prompt", viewer)
		return protocol.PendingChoiceView{}
	}
	mine := prompt(me.ID.String())
	if mine.Reason != "Reveal Terminus for its miracle cost {W}?" || mine.Source != term.String() || !mine.PrivateText {
		t.Errorf("owner's prompt = %q from %q (private %v), want the question about Terminus", mine.Reason, mine.Source, mine.PrivateText)
	}
	theirs := prompt(them.ID.String())
	if strings.Contains(theirs.Reason, "Terminus") || theirs.Source != "" {
		t.Errorf("an opponent's prompt names the card: %q from %q", theirs.Reason, theirs.Source)
	}
	if theirs.Reason != "Deciding whether to reveal the card they drew" || theirs.Chooser != me.ID.String() {
		t.Errorf("an opponent's prompt = %q owed by %q, want the neutral line owed by the owner", theirs.Reason, theirs.Chooser)
	}
	// Answering it is unchanged: the reveal goes ahead.
	effectstest.RevealAndResolve(t, g, me)
	if !effectstest.HasMiracleGrant(me, term) {
		t.Error("the private prompt's Yes granted no cast")
	}
}
