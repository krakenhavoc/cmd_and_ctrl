package game

import (
	"strings"

	"github.com/google/uuid"
)

// mana_trigger_optional.go — a triggered mana ability whose mana is a
// "may" (Snowfall: "Whenever an Island is tapped for mana, its controller
// may add an additional {U}", #5458). ADR 0074 amendment 2026-11-30.
//
// CR 605.4a: a mana ability does not use the stack; it simply resolves.
// The player who would get the mana decides as it resolves, so on a
// manual tap the engine asks with a keyed confirm and adds the mana on a
// yes. The auto-tapper never asks (it declines), and its planner never
// counts the mana (manaTriggerFiring.plannable), so a payment is never
// planned on a "may".

// optionalManaTriggerAdd is the answer to that confirm: on a yes, the mana
// the prompt names is added to the chooser's pool, from the trigger's
// permanent, with the restrictions the prompt names (CR 106.6). The prompt
// carries them as data in its Word: the produced mana on the first line,
// one restriction on each line after it. An on-disk key: never renamed,
// never reused.
var optionalManaTriggerAdd = RegisterConfirmThen("engine/mana-trigger-may-add", func(g *Game, r ConfirmAnswer) error {
	if !r.Accepted {
		return nil
	}
	produced, restrictions := decodeOptionalManaWord(r.Word)
	if produced == "" {
		return nil
	}
	poolBefore, choicesBefore := 0, len(g.PendingChoices)
	if p := g.playerByIDLocked(r.Chooser); p != nil {
		poolBefore = p.ManaPool.Total()
	}
	g.addTriggeredManaLocked(r.Chooser, r.Source, "", produced, nil, nil, restrictions)
	g.manaTriggerResolvedLocked(r.Chooser, r.Source, "", poolBefore, choicesBefore)
	return nil
})

// encodeOptionalManaWord is the confirm's Word for a firing.
func encodeOptionalManaWord(produced string, restrictions []string) string {
	return strings.Join(append([]string{produced}, restrictions...), "\n")
}

// decodeOptionalManaWord is encodeOptionalManaWord's inverse.
func decodeOptionalManaWord(word string) (produced string, restrictions []string) {
	parts := strings.Split(word, "\n")
	if len(parts) == 0 {
		return "", nil
	}
	return parts[0], parts[1:]
}

// askOptionalManaTriggerLocked asks the player whose pool the mana would
// land in whether to add an optional trigger's mana. A player who cannot be
// asked (they have left) gets nothing, which is the decline.
//
// Caller must hold g.mu in write mode.
func (g *Game) askOptionalManaTriggerLocked(controller uuid.UUID, f manaTriggerFiring) {
	question := f.label
	if question == "" {
		question = "Add " + f.produced + "?"
	}
	_, _ = g.QueueConfirmKeyedForEffect(ConfirmPrompt{
		Chooser:      controller,
		Source:       f.source,
		Question:     question,
		AcceptLabel:  "Add " + f.produced,
		DeclineLabel: "Don't add it",
		Word:         encodeOptionalManaWord(f.produced, f.restrictions),
	}, optionalManaTriggerAdd, nil)
}
