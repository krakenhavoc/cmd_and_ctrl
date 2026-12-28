package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b876_helpers.go — shared pieces for Legends, S82 OLD batch 876 (#5639).

// OldB876ColorAndLandHoser is the spec of a Legends "choose one — destroy target
// <color> permanent; or return target <land> to its owner's hand" instant
// (Active Volcano, Flash Flood). The bullets each name their own target (CR 700.2),
// and an illegal one does nothing as it resolves (CR 608.2b).
func OldB876ColorAndLandHoser(oracleID, name, color, colorWord, landType string) Spec {
	return Spec{
		OracleID:     oracleID,
		Name:         name,
		Completeness: CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Modes: ChooseOne(
			ModeDoing("Destroy target "+colorWord+" permanent.",
				TargetPermanent("target "+colorWord+" permanent", OfColor(color)),
				DestroyTheModesTarget),
			ModeWithPurpose(ModeDoing("Return target "+landType+" to its owner's hand.",
				TargetPermanent("target "+landType, Subtype(landType)),
				BounceTheModesTarget), game.Purpose{RemovesByBounce: true}),
		),
	}
}

// OldB876CreaturesBlockedByThisTurn is "creatures that were blocked by <id> this
// turn", read from the turn's block declarations (one EventBlock per pair: CardID the
// blocker, Target the attacker), in the order declared. Objects, not names (CR 400.7):
// a battlefield entry by `id` starts a new object that has blocked nothing, and any zone
// move by the other creature ends that object. Caller holds g.mu.
func OldB876CreaturesBlockedByThisTurn(g *game.Game, id uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, ev := range g.EventsThisTurn() {
		switch ev.Kind {
		case game.EventZoneMove:
			if ev.CardID == id && ev.NewZone == game.ZoneBattlefield {
				out = out[:0]
				continue
			}
			for i, o := range out {
				if o == ev.CardID {
					out = append(out[:i], out[i+1:]...)
					break
				}
			}
		case game.EventBlock:
			if ev.CardID != id || ev.Target == uuid.Nil || ev.Target == id {
				continue
			}
			seen := false
			for _, o := range out {
				if o == ev.Target {
					seen = true
				}
			}
			if !seen {
				out = append(out, ev.Target)
			}
		}
	}
	return out
}

// OldB876GlyphOfDoomBody is the delayed trigger Glyph of Doom schedules: "at this turn's
// next end of combat, destroy all creatures that were blocked by that creature this turn".
// The trigger's target is the Wall, its Amount the end of combat steps that had begun when
// it was scheduled, so it acts only at the first one after (a later extra combat is not
// "next"). The set is read as the trigger resolves, so a creature the Wall blocked is
// destroyed even when the Wall has since left.
var OldB876GlyphOfDoomBody = game.SimpleDelayedBody("s82-old-b876/glyph-of-doom-destroy", oldB876GlyphOfDoomDestroy)

func oldB876GlyphOfDoomDestroy(g *game.Game, item *game.StackItem) error {
	if EndCombatsBegunThisTurn(g) != item.Params.Amount+1 {
		return nil
	}
	set := map[uuid.UUID]bool{}
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard {
			continue
		}
		for _, id := range OldB876CreaturesBlockedByThisTurn(g, t.ID) {
			set[id] = true
		}
	}
	if len(set) == 0 {
		return nil
	}
	return DestroyAllMatching{
		Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return set[c.InstanceID] && c.IsCreature() },
	}.Apply(NewContext(g, item))
}
