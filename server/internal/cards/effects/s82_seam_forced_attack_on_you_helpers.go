package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_forced_attack_on_you_helpers.go — S82 seam forced-attack-on-you
// (#5458, #5630).

// PlayersCreaturesAttackYouIfAble is "During <Player>'s next turn,
// creatures that player controls attack you if able" (Taunt): Gideon Jura's
// record (PlayersCreaturesAttackThisIfAble) with the requirement naming a
// player rather than a permanent. The affected set is the live rule
// "creatures that player controls" (game.ScopeYourCreatures with Player as
// its "you"), so a creature that player gains or casts before that turn's
// declaration must attack too (CR 611.2c: a requirement changes no
// characteristic). The requirement is game.ModAttackPlayerIfAble naming
// "you", the resolving ability's controller: obeyed only by attacking that
// player, not their planeswalkers or battles (CR 508.1d), and held back
// until a turn after the one it was made in, lasting until the end of
// Player's next turn.
type PlayersCreaturesAttackYouIfAble struct {
	// Player is the player whose creatures, and whose next turn.
	Player uuid.UUID
	// Label is attribution for logs and tests.
	Label string
}

// Apply registers the requirement as a data record.
func (a PlayersCreaturesAttackYouIfAble) Apply(ctx *Context) error {
	you := ctx.Controller()
	if a.Player == uuid.Nil || you == uuid.Nil {
		return nil
	}
	g := ctx.Game
	g.RegisterScopedRuleEffectForEffect(ctx.Source(), game.ScopeYourCreatures, a.Player,
		[]game.Mod{game.AttackPlayerIfAbleAfterTurnMod(you, g.Turn.Seq)},
		g.UntilEndOfYourNextTurnDuration(a.Player),
		eotLabel(a.Label, "creatures that player controls attack you if able"))
	return nil
}
