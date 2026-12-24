package legal

import (
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// end_step_tap.go is #7542 (owner decision, Ian, 2026-12-23; ADR 0009's
// amendment of 2026-12-24). A {T} ability not used by the end step
// before your turn is lost, because the permanent untaps in your untap
// step (CR 502.3): "end of turn, I tap this" (Thermo-Alchemist, Hangarback
// Walker, Steel Overseer). So at the empty end step of the player whose
// turn comes just before yours (oppEndBeforeYou), an activation of a
// permanent you control matches when its cost includes {T}, it doesn't
// give up its source (removesSource), and it targets nothing. It is one end step per
// round, so it adds at most one stop a round. Mind Stone's "{1}, {T},
// Sacrifice Mind Stone: Draw a card" and a fetch land sacrifice their
// source and don't match; a targeted {T} row (Merfolk Sovereign) keeps
// its verdict.

// endBeforeSeat reports whether the current turn is the one just before
// seat's: the player who takes the next turn is seat
// (NextTurnSeatForEffect, which reads extra turns and skips).
func endBeforeSeat(g *game.Game, seat uuid.UUID) bool {
	next, ok := g.NextTurnSeatForEffect()
	return ok && next >= 0 && next < len(g.Seats) && g.Seats[next] != nil && g.Seats[next].ID == seat
}

// endStepTapVerdict is v, or true for an untargeted {T} activation that
// doesn't give up its source (removesSource), of a permanent the seat
// controls, at the empty end step before the seat's turn. sacs are the
// permanents the activation sacrifices.
func (w *answerWindow) endStepTapVerdict(seat uuid.UUID, source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape, targets []game.TargetRef, sacs []uuid.UUID, v *bool) *bool {
	if !w.oppEndBeforeYou || zone != game.ZoneBattlefield || source == nil || source.Controller != seat ||
		!ab.Cost.Tap || hasTargets(targets) || removesSource(ab, source, sacs) {
		return v
	}
	yes := true
	return &yes
}

// removesSource reports whether the activation gives up its source, the
// one-shot rows the owner left out (Mind Stone's sacrifice, a fetch
// land): a cost that sacrifices, exiles, returns or bottoms it, a
// sacrifice of another kind that names it (Scavenger Grounds' "Sacrifice a
// Desert"), or printed text that sacrifices or exiles "this" or the card
// by name as part of the ability (Silent Gravestone's "Exile this
// artifact and all cards from all graveyards").
func removesSource(ab game.ActivatedAbilityShape, source *game.Card, sacs []uuid.UUID) bool {
	c := ab.Cost
	if c.SacrificeSelf || c.ExileSelf || c.ReturnSelf || c.BottomSelf {
		return true
	}
	for _, id := range sacs {
		if id == source.InstanceID {
			return true
		}
	}
	label := strings.ToLower(ab.Label)
	if selfRemoval.MatchString(label) {
		return true
	}
	if name := strings.ToLower(source.Name); name != "" {
		return strings.Contains(label, "sacrifice "+name) || strings.Contains(label, "exile "+name)
	}
	return false
}

// selfRemoval is "sacrifice this …" or "exile this …" in a printed label.
var selfRemoval = regexp.MustCompile(`\b(?:sacrifice|exile) this\b`)
