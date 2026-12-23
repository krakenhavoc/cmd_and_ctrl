package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d133_helpers.go — Mystery Booster 2 playtest cards, gap batch d133
// (#5465).

// EntersTappedIfPlayedFromHand is "This land enters the battlefield tapped if
// it was played from your hand" (Fetching Garden): a CR 614.1c replacement on
// the land's own entry that taps it only when the entry is a land PLAY from a
// hand (CR 305.1). A land an effect puts onto the battlefield from a hand, or
// one that comes from any other zone, was not played from a hand and enters
// untapped.
func EntersTappedIfPlayedFromHand() game.ReplacementEffect {
	return game.ReplacementEffect{
		RowLabel:  "Enters tapped if it was played from your hand.",
		EntryOnly: true,
		Watches:   []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			return ev.Kind == game.RepEventMove &&
				ev.NewZone == game.ZoneBattlefield &&
				src != nil && ev.CardID == src.InstanceID &&
				g.EntryLandPlayedFromHandForEffect(ev)
		},
		Commutes: game.CommuteEntersTapped,
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, _ *game.Card) error {
			ev.EntersTapped = true
			return nil
		},
	}
}

// ForsakenCrossroadsEntry is the land's enters trigger: "Scry 1. If you weren't
// the starting player, you may untap Forsaken Crossroads instead." The player
// who was not the starting player chooses as it resolves: yes untaps the land
// (if it is still the permanent that entered, CR 400.7) and the scry does not
// happen, no scries 1 (CR 701.22). The starting player always scries.
func ForsakenCrossroadsEntry(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if item.Controller == uuid.Nil {
		return nil
	}
	if startingSeatPlayer(g) == item.Controller {
		return Scry{N: 1}.Apply(ctx)
	}
	return MayChoice{
		Question: "Forsaken Crossroads — untap it instead of scrying 1?",
		Then:     forsakenCrossroadsAnswer,
	}.Apply(ctx)
}

func startingSeatPlayer(g *game.Game) uuid.UUID {
	seats := g.Seats
	if g.StartingSeat < 0 || g.StartingSeat >= len(seats) {
		return uuid.Nil
	}
	return seats[g.StartingSeat].ID
}

var forsakenCrossroadsAnswer = MayYesNo("then/forsaken-crossroads-untap-instead",
	func(ctx *Context, _ game.ConfirmAnswer) error {
		if !SourceIsStillThisPermanent(ctx.Game, ctx.Item) {
			return nil
		}
		return UntapTarget{Target: ctx.Item.SourceCardID}.Apply(ctx)
	},
	func(ctx *Context, _ game.ConfirmAnswer) error {
		return Scry{N: 1}.Apply(ctx)
	})
