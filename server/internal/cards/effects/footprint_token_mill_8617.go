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

// WatchingCreaturesDie is WatchingCreaturesLeave for a row that sees only a
// creature put into a graveyard from the battlefield ("whenever another
// creature you control dies": Meren of Clan Nel Toth,
// game.LeaveWatch.DiesOnly, #10346). TestLeaveWatchRowsMatchOnlyTheirFilter
// holds it to that too: an exiled creature never matches.
func WatchingCreaturesDie(t game.TriggeredAbility) game.TriggeredAbility {
	t.LeaveWatch.Creature, t.LeaveWatch.DiesOnly = true, true
	return t
}

// WatchingYourCreaturesDie is WatchingCreaturesDie for a row that sees
// only creatures its controller controlled as they last existed
// (game.LeaveWatch.YourControlOnly, #10346): Bastion of Remembrance's
// "whenever a creature you control dies". TestLeaveWatchRowsMatchOnlyTheirFilter
// holds it to that too.
func WatchingYourCreaturesDie(t game.TriggeredAbility) game.TriggeredAbility {
	t.LeaveWatch.Creature, t.LeaveWatch.DiesOnly, t.LeaveWatch.YourControlOnly = true, true, true
	return t
}

// WatchingOpponentsCreaturesLeave is WatchingCreaturesLeave for a row that
// sees only creatures an opponent controlled as they last existed
// (game.LeaveWatch.OpponentsOnly, #10216): Overseer of the Damned.
// TestLeaveWatchRowsMatchOnlyTheirFilter holds it to that too.
func WatchingOpponentsCreaturesLeave(t game.TriggeredAbility) game.TriggeredAbility {
	t.LeaveWatch.Creature, t.LeaveWatch.OpponentsOnly = true, true
	return t
}

// WatchingCreaturesOfSubtypeLeave is WatchingCreaturesLeave for a row that
// sees only creatures with the creature type subtype as they last existed
// (game.LeaveWatch.Subtype, #10216): Plague Belcher's "another Zombie".
// TestLeaveWatchRowsMatchOnlyTheirFilter holds it to that too.
func WatchingCreaturesOfSubtypeLeave(subtype string, t game.TriggeredAbility) game.TriggeredAbility {
	t.LeaveWatch.Creature, t.LeaveWatch.Subtype = true, subtype
	return t
}
