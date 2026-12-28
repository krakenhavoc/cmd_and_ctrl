package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f092_helpers.go — gap7 batch f092 (S82, #6479): the "a number from
// A to B chosen at random" draws the Astral cards share.

// OldF092RandomBetween is "a number from lo to hi chosen at random": each
// whole number in the range equally likely, drawn from the keyed pick stream
// (ADR 0054) for the resolving ability's controller and source, so a restore
// and an undo replay it.
func OldF092RandomBetween(g *game.Game, player, source uuid.UUID, lo, hi int) int {
	if hi < lo {
		return lo
	}
	i := g.ChooseIndexAtRandomForEffect(game.RandomDraw{Player: player, Source: source}, hi-lo+1)
	if i < 0 {
		return lo
	}
	return lo + i
}

// OldF092AssembleTheTeamTake is the registered take behind Assemble the Team:
// the card chosen from the top third goes to the hand, and then the library is
// shuffled. An on-disk key.
var OldF092AssembleTheTeamTake = RegisterTake("choose-cards/assemble-the-team-take",
	TakeDef{Then: func(g *game.Game, res TakeFromLibraryResult) error {
		return g.ShuffleLibraryForEffect(res.Player)
	}})

// OldF092TapChosenCreatures is the answer to Saji's Torrent's pick: the chosen
// creatures that are still untapped creatures on the battlefield become tapped.
// An on-disk key.
var OldF092TapChosenCreatures = AskedPick("choose-cards/saji-s-torrent-tap", func(ctx *Context, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
})
