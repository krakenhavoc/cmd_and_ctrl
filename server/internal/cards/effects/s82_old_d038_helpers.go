package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d038_helpers.go — shared pieces of the Legions cards in gap batch
// d038 (#5609, S82).

// OldD038ThisGainsFlyingAndShroudUntilEndOfTurn is Warped Researcher's
// "this creature gains flying and shroud until end of turn".
func OldD038ThisGainsFlyingAndShroudUntilEndOfTurn(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		if !OnBattlefield(g, item.SourceCardID) {
			return nil
		}
		return GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"flying", "shroud"}, Label: label}.Apply(NewContext(g, item))
	}
}

// OldD038AnotherNontokenCreatureOfTypeEntered is "Whenever another nontoken
// <subtype> enters": any player's creature card of that type other than the
// source. The type is a word of the source's text (CR 612.2).
func OldD038AnotherNontokenCreatureOfTypeEntered(subtype string) When {
	return func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		if ev.Kind != game.EventETB || ev.CardID == source.InstanceID {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		return ok && c.IsCreature() && !c.IsToken() && OnBattlefield(g, ev.CardID) && c.HasSubtype(source.TextSubtype(subtype))
	}
}

// OldD038TurnTargetsFaceDown is "turn <the targets> face down" for a trigger
// or spell with any number of targets (Weaver of Lies): each target still on
// the battlefield is turned over, one the rules refuse is skipped (CR 708.2b).
func OldD038TurnTargetsFaceDown(g *game.Game, item *game.StackItem) error {
	var ids []uuid.UUID
	for _, t := range item.Targets {
		if t.Kind == game.TargetCard {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return TurnFaceDown{Source: item.SourceCardID, Targets: ids}.Apply(NewContext(g, item))
}

// OldD038TurnThisFaceDown is Wall of Deceit's "Turn this creature face down."
func OldD038TurnThisFaceDown(g *game.Game, item *game.StackItem) error {
	return TurnFaceDown{Source: item.SourceCardID, Targets: []uuid.UUID{item.SourceCardID}}.Apply(NewContext(g, item))
}
