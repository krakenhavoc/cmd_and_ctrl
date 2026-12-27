package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_active_player.go — "the active player" under shared team turns
// (CR 805.9, ADR 0248 §7): "Any ability that refers to the 'active
// player' refers to one specific active player, not to all of the active
// players. The ability's controller chooses which one the ability refers
// to at the time its effect is applied."
//
// At a free-for-all table there is one active player and nothing is
// asked: the body runs at once, exactly as the card ran before. At a
// Two-Headed Giant table the ability's controller names one of the
// active team's players through an ordinary choose-a-player prompt, and
// the body runs with that player.
//
// A target that reads "the active player" ("target creature the active
// player has controlled ...") is ControlledByAnActivePlayer: the target
// is chosen as the ability is put on the stack, so the choice of creature
// is the choice of active player.

// ActivePlayerThen is a card's "the active player" clause: the rest of
// the card, run with the one active player it refers to. Build it with
// TheActivePlayerThen at package level, as every keyed continuation is.
type ActivePlayerThen struct {
	then game.OptionPickThen
	body func(ctx *Context, active uuid.UUID) error
}

// TheActivePlayerThen registers a card's "the active player" clause under
// key, an on-disk identity ("option-pick/<card>-active-player", ledgered
// "option <key>"): never renamed, never reused. body runs with the
// chosen active player. If the prompt ends with nobody chosen (its
// chooser left the game), the clause refers to the active seat's player,
// so the card still finishes (#544).
func TheActivePlayerThen(key string, body func(ctx *Context, active uuid.UUID) error) ActivePlayerThen {
	return ActivePlayerThen{
		then: ChoosePlayerThen(key, func(ctx *Context, chosen uuid.UUID, _ []uuid.UUID) error {
			if chosen == uuid.Nil {
				if actives := ctx.Game.ActivePlayersLocked(); len(actives) > 0 {
					chosen = actives[0]
				} else {
					return nil
				}
			}
			return body(ctx, chosen)
		}),
		body: body,
	}
}

// Apply asks the ability's controller which active player the clause
// refers to when there is more than one, and runs the body with that
// player; with one it runs the body at once, and with none it does
// nothing. question is the prompt's header and purpose what the clause
// does to the player chosen, for a bot.
func (t ActivePlayerThen) Apply(ctx *Context, question string, purpose game.ControlPurpose) error {
	return t.ApplyAmong(ctx, ctx.Game.ActivePlayersLocked(), question, purpose)
}

// ApplyAmong is Apply over fewer of the active players: the attacking
// players an ability could mean (AttackingPlayersOf, CR 805.10c).
func (t ActivePlayerThen) ApplyAmong(ctx *Context, players []uuid.UUID, question string, purpose game.ControlPurpose) error {
	switch len(players) {
	case 0:
		return nil
	case 1:
		return t.body(ctx, players[0])
	}
	return ChoosePlayer{
		Only:     players,
		Question: question,
		Purpose:  purpose,
		ThenKey:  t.then,
	}.Apply(ctx)
}

// ControlledByAnActivePlayer is a target's "the active player controls"
// (CR 805.9): under shared team turns a permanent either active player
// controls, since choosing the target chooses the active player it
// refers to. At a free-for-all table it is ControlledByTheActivePlayer.
func ControlledByAnActivePlayer() CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		return g.IsActiveTeamPlayerLocked(c.Controller)
	}
}
