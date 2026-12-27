package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CreateTokenThenMillMaySacrificeThis is "create a token, then mill N
// cards. If <something about the cards milled this way>, sacrifice this
// permanent" (Demonic Covenant's end step, #8617). The creation is the
// step's own; Then is the registered tail that mills Mill cards for the
// item's controller and asks the question over them, so the tail's key,
// which a saved game names, stays the card's.
//
// Its footprint is the token, the mill, and FootprintSacrificeSource as if
// the sacrifice always happened: Then may do nothing but those two.
type CreateTokenThenMillMaySacrificeThis struct {
	Template game.Card
	Mill     int
	Then     game.TailRef
}

func (s CreateTokenThenMillMaySacrificeThis) Apply(ctx *Context) error {
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups:     []game.TokenGroup{{Template: ctx.TextToken(s.Template), Count: 1}},
	}, ctx.ItemTail(s.Then))
}

func (s CreateTokenThenMillMaySacrificeThis) footprints() ([]game.FootprintStep, bool) {
	if s.Mill <= 0 {
		return nil, false
	}
	return []game.FootprintStep{
		game.FootprintTokenStep(game.FootprintCreateToken, 1, s.Template),
		{Kind: game.FootprintMill, N: s.Mill},
		{Kind: game.FootprintSacrificeSource},
	}, true
}

// WatchingCreaturesLeave declares that a row watching permanents leave the
// battlefield sees only creatures (game.LeaveWatch, #8617).
// TestLeaveWatchRowsMatchOnlyTheirFilter holds every row that declares it
// to it.
func WatchingCreaturesLeave(t game.TriggeredAbility) game.TriggeredAbility {
	t.LeaveWatch.Creature = true
	return t
}
