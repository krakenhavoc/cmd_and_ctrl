package effects

import (
	"reflect"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// own_entry_rows.go: which "When this enters" rows the trigger-order check
// may read before their object has entered (#8297,
// game.TriggeredAbility.OwnEntryRow), read off the row's own parts so no
// card file declares it.

// TargetAnOpponent is "target opponent" with nothing narrower: what
// TargetPlayer("target opponent", Opponent()) builds, whose predicate the
// registry can recognise. A closure over a predicate list can't be told
// from one that reads the board ("target opponent with more life than
// you").
func TargetAnOpponent() *game.TargetSpec {
	s := TargetPlayer("target opponent")
	s.PlayerOK = anOpponent
	return s
}

// anOpponent is Opponent()'s predicate as a named function.
func anOpponent(g *game.Game, caster uuid.UUID, p *game.Player) bool {
	return Opponent()(g, caster, p)
}

var anOpponentPC = reflect.ValueOf(anOpponent).Pointer()

// targetsAnOpponent reports a clause that is TargetAnOpponent's and holds
// nothing beside it.
func targetsAnOpponent(s *game.TargetSpec) bool {
	if s == nil || s.PlayerOK == nil || reflect.ValueOf(s.PlayerOK).Pointer() != anOpponentPC {
		return false
	}
	rest, want := *s, *TargetAnOpponent()
	rest.PlayerOK, want.PlayerOK = nil, nil
	return reflect.DeepEqual(rest, want)
}

// OwnEntryRowOf is how row t may be read before its object has entered, or
// "" when it may not.
func OwnEntryRowOf(t game.TriggeredAbility) game.OwnEntryRowKind {
	if !t.Enters || t.Build != nil || t.OptionalPrompt != nil || t.Modes != nil || t.TargetsFrom != nil || t.TargetsFromReadsBoard ||
		t.HasLegalTarget != nil || t.ActiveWhen.IsGate() || t.XFromCast || t.AppliesTo == nil {
		return ""
	}
	if pc := reflect.ValueOf(t.AppliesTo).Pointer(); pc != selfPC && pc != b06SelfETBPC {
		return ""
	}
	switch {
	case t.Targets == nil:
		return game.OwnEntryPlain
	case targetsAnOpponent(t.Targets):
		return game.OwnEntryTargetsOpponent
	}
	return ""
}

// classifyOwnEntryRows sets OwnEntryRow on every triggered row of a
// definition, overwriting whatever the row carried.
func classifyOwnEntryRows(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Triggered {
		d.Triggered[i].OwnEntryRow = OwnEntryRowOf(d.Triggered[i])
	}
}
