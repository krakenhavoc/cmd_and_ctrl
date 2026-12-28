package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cycle_trigger_view.go is ActivatedAbilityView.CycleTrigger (#8753): what
// the card's own "when you cycle this card" trigger does and could target,
// on the cycling row that sets it off.
//
// The trigger fires from the graveyard with the card already discarded
// (CR 702.29c) and picks its target only then, so the cycling row alone
// never said that Webstrike Elite's draw comes with a destroy. A row whose
// payoff needs no target declares it on itself instead
// (PurposeView.CycledPayoff, #8705).

// CycleTriggerView is the triggered ability a cycling row sets off. It goes
// to the hand's owner alone, as the row does, and its targets are public
// objects.
type CycleTriggerView struct {
	// Label is the trigger's row label, as AbilityRows carries it.
	Label string `json:"label"`
	// May marks a "you may" trigger, answered as it resolves.
	May bool `json:"may,omitempty"`
	// Purpose is what the trigger's row declares it does, absent when it
	// declares nothing.
	Purpose *PurposeView `json:"purpose,omitempty"`
	// Targets is the trigger's one target clause and what it could take
	// now, absent for a trigger that targets nothing. A clause sized or
	// bounded by the cycling's X reads as one sized or bounded by an
	// announced X (count_from_x, mana_value_equals_x).
	Targets *LegalTargetsView `json:"targets,omitempty"`
}

// cycleTriggerView is the CycleTrigger of row a of hand card c, nil when
// cycling c with it sets off no one trigger of c's own that says anything:
// a row with neither a purpose nor a target is left out. Caller must hold
// g.mu.
func cycleTriggerView(g *game.Game, player uuid.UUID, c game.Card, a game.ActivatedAbilityShape) *CycleTriggerView {
	if !a.Cycling {
		return nil
	}
	t, ok := g.OwnCycleTriggerForEffect(player, c, a)
	if !ok {
		return nil
	}
	v := &CycleTriggerView{Label: t.Key, May: t.OptionalPrompt != nil, Purpose: viewOfPurpose(t.Purpose)}
	if spec := game.CycleTriggerClauseForEffect(t); spec != nil && len(spec.Rest) == 0 {
		c.Controller = player
		src := game.SourceObject(player, &c)
		v.Targets = viewOfTargetClause(g, src, "", g.LegalTargetsForEffect(src, spec), spec)
	} else if spec != nil || v.Purpose == nil {
		return nil
	}
	return v
}
