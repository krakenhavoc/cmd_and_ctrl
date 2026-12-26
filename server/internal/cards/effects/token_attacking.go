package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CreateTokensAttackingThatPlayer is "create N <token>s that are tapped
// and attacking that player" on an attack trigger (Soaring Lightbringer's
// Glimmer, #8537): the tokens enter tapped and attacking the player the
// triggering attack is at (CR 506.3c); with that player gone they enter
// attacking nothing, as token creation decides. ForAttacker has the attacking player, the attack's Actor, create
// them instead of the item's controller (Combat Calligrapher's "that
// attacking player creates a tapped 2/1 … Inkling … that's attacking that
// opponent").
//
// Its footprint is a game.FootprintCreateToken with TokenAttacking (and
// TokenForAttacker).
type CreateTokensAttackingThatPlayer struct {
	Template    game.Card
	N           int
	ForAttacker bool
}

func (s CreateTokensAttackingThatPlayer) Apply(ctx *Context) error {
	item := ctx.Item
	if s.N <= 0 || item == nil || item.Trigger == nil || item.Trigger.Event.Kind != game.EventAttack {
		return nil
	}
	ev := item.Trigger.Event
	creator := ctx.Controller()
	if s.ForAttacker {
		p := ctx.Game.PlayerByIDForEffect(ev.Actor)
		if p == nil || p.Eliminated {
			return nil
		}
		creator = p.ID
	}
	tmpl := ctx.TextToken(s.Template)
	tmpl.Tapped = true
	return ctx.Game.CreateTokensAttackingForEffect(creator, tmpl, s.N, ev.Target)
}

// Footprint: the tokens, tapped and attacking, under their creator.
func (s CreateTokensAttackingThatPlayer) Footprint() (game.FootprintStep, bool) {
	tmpl := s.Template
	tmpl.Tapped = true
	step := game.FootprintTokenStep(game.FootprintCreateToken, s.N, tmpl)
	step.TokenAttacking = true
	step.TokenForAttacker = s.ForAttacker
	return step, s.N > 0
}
