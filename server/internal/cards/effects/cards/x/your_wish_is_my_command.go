package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Wish Is My Command — Sorcery {1}{U} (Mystery Booster 2 playtest
// card, S82 GAP10 seam S10-10, #6479):
//
//	"You may cast an instant or sorcery spell from your sideboard. If you
//	 cast a modal spell this way, you may choose an additional mode. (A
//	 modal spell lets you choose one or more modes from a bulleted list.)"
//
// As it resolves you may pick an instant or sorcery card from your
// sideboard (the outside-the-game pool: the seated sideboard, or the card
// database for a deck that seated none, ADR 0191, ADR 0198), then cast it
// during the resolution (CR 608.2g), paying its costs. The permission that
// cast goes through allows one more mode than the spell's count
// (game.CastPermission.ExtraModes); a spell resolving with more modes than
// it was written for performs each of them (game/far_out.go). A card you
// pick and don't cast stays outside the game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "47a6a5e9-61a2-45a8-b2b9-90d12d16658d",
		Name:         "Your Wish Is My Command",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			ctx.Game.QueueOutsidePickForEffect(game.OutsidePickPrompt{
				Player:   item.Controller,
				Source:   item.SourceCardID,
				Question: "Your Wish Is My Command — you may cast an instant or sorcery spell from your sideboard",
				Min:      0,
				Max:      1,
				Keyed:    yourWishPick,
			})
			return nil
		},
	})
}

// yourWishPick is the instant or sorcery card picked: it is offered to be
// cast now, paying its costs, with one additional mode. An on-disk key:
// never renamed, never reused.
var yourWishPick = game.RegisterOutsidePick("outside-pick/s82-seam10-10-your-wish-is-my-command",
	func(c game.Card, _ string) bool { return c.IsInstant() || c.IsSorcery() },
	func(g *game.Game, r game.CardsChosen) error {
		if !r.Answered {
			return nil
		}
		picked := g.StillOutsideForEffect(r.Chooser, r.Picked)
		if len(picked) == 0 {
			return nil
		}
		const name = "Your Wish Is My Command"
		perm := game.CastPermission{
			Player:      r.Chooser,
			Zone:        game.ZoneOutside,
			Duration:    g.UntilEndOfTurnDuration(),
			Timing:      game.TimingFlash,
			CastOnly:    true,
			LapseOnPass: game.LapseStaysOutside,
			ExtraModes:  1,
			Source:      r.Source,
			SourceName:  name,
			Label:       name + " — cast it; a modal spell may choose an additional mode",
		}
		if !g.GrantOutsideCastForEffect(picked[0], perm) {
			return nil
		}
		g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
			Chooser:      r.Chooser,
			Source:       r.Source,
			Reason:       name,
			Cards:        []uuid.UUID{picked[0]},
			Keyword:      game.MayCastKeywordPaidCast,
			AcceptLabel:  "Cast it",
			DeclineLabel: "Leave it outside the game",
		})
		return nil
	})
