package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f219_helpers.go — shared shapes of the GAP7 scheme batches f219 and
// f220 (Archenemy, ADR 0231, seam S7-19, #6479).

// F219PlayersSacrificeN is "<these players> each sacrifice N <noun>s of their
// choice": every player in `players`, in APNAP order, chooses their own N
// permanents matching `match` (or all they have, when fewer) and the choices
// are sacrificed together (CR 701.21a, ADR 0175's ordered collector). A player
// with none is not asked; the choice is not a target, so hexproof is
// irrelevant.
func F219PlayersSacrificeN(g *game.Game, item *game.StackItem, players []uuid.UUID, n int, noun string, match CardPredicate, question string) error {
	var legs []game.ChooseCardsPrompt
	source := item.SourceCardID
	spec := SacrificeSpec(noun, match)
	for _, seat := range ApnapLivingSeats(g) {
		if !containsID(players, seat) || !g.CanEffectCauseSacrificeForEffect(seat) {
			continue
		}
		candidates := g.EffectSacrificeCandidatesForEffect(seat, spec)
		if len(candidates) == 0 {
			continue
		}
		k := min(n, len(candidates))
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser: seat, FromPlayer: seat, Source: source,
			Question: question,
			Cards:    candidates, Min: k, Max: k, Zone: game.ZoneBattlefield,
			Destination: game.ChooseSacrifice,
		})
	}
	return g.ChoosePermanentsInOrderSacrificeForEffect(source, legs)
}

func containsID(list []uuid.UUID, id uuid.UUID) bool {
	for _, x := range list {
		if x == id {
			return true
		}
	}
	return false
}

// F219OtherOpponents is the archenemy's opponents other than `target`.
func F219OtherOpponents(g *game.Game, you, target uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, seat := range ApnapLivingSeats(g) {
		if g.IsOpponent(you, seat) && seat != target {
			out = append(out, seat)
		}
	}
	return out
}
