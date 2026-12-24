package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_rpr_b33_helpers.go — shared bodies for the S82 reprint pass, batch 33.

// demandingDragonName is the label stem of the Dragon's trigger.
const demandingDragonName = "Demanding Dragon"

const (
	demandingDragonTakeLabel = "Take 5 damage"
	demandingDragonSacLabel  = "Sacrifice a creature"
)

// demandingDragonAsk is "it deals 5 damage to target opponent unless that
// player sacrifices a creature of their choice": the opponent decides, and
// with no creature to sacrifice the damage is simply dealt.
func DemandingDragonAsk(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ts := ctx.LegalTargets()
	if len(ts) == 0 || ts[0].Kind != game.TargetPlayer {
		return nil
	}
	victim := ts[0].ID
	p := g.PlayerByIDForEffect(victim)
	if p == nil || p.Eliminated {
		return nil
	}
	creatures := CreaturesControlledByPlayer(g, victim)
	if len(creatures) == 0 {
		return demandingDragonDamage(ctx, victim)
	}
	return PickOption{
		Player:   victim,
		Question: demandingDragonName + " — take 5 damage, or sacrifice a creature?",
		Options: []game.ChoiceOption{
			{Label: demandingDragonTakeLabel, LifeCost: 5},
			{Label: demandingDragonSacLabel, Harm: SacrificeHarm(g, creatures, 1)},
		},
		ThenKey: demandingDragonAnswer,
	}.Apply(ctx)
}

func demandingDragonDamage(ctx *Context, victim uuid.UUID) error {
	return DealDamage{Source: ctx.Source(), Target: victim, Amount: 5}.Apply(ctx)
}

// demandingDragonAnswer is the opponent's answer. An on-disk key: never
// renamed, never reused. A refusal to answer takes the damage.
var demandingDragonAnswer = OptionPickThen("option-pick/demanding-dragon-answer", func(ctx *Context, r game.OptionPicked) error {
	victim := r.Chooser
	if r.Option != nil && r.Option.Label == demandingDragonSacLabel {
		return SacrificeChoice{
			Player:     victim,
			Candidates: CreaturesControlledByPlayer(ctx.Game, victim),
			Question:   demandingDragonName + " — sacrifice a creature",
		}.Apply(ctx)
	}
	return demandingDragonDamage(ctx, victim)
})

// CurseYouAndEachAttackingOpponent is a Curse's "Whenever enchanted player
// is attacked, you <do X>. Each opponent attacking that player does the
// same." It is ONE ability, controlled by the Curse's controller like every
// ability of their Curse (CR 603.3a), so it goes on the stack with their
// other triggers in APNAP order (CR 603.3b, #7466). As it resolves, effect
// runs for the Curse's controller and then for the attacking player, unless
// that is the Curse's controller. One declaration is one "is attacked"
// (CR 506.3), so two creatures from the same player trigger it once, and
// only the active player declares attackers (CR 508.1), so there is at most
// one attacking opponent. Curse of Opulence, Verbosity, Bounty, Disturbance
// and Vitality.
//
// Until #7466 the two halves were two rows, and the attacking player
// controlled the second. Both are kept, retired (they never trigger), so an
// item restored from before #7466 still resolves as it was put on the stack:
// retiredMine for the Curse's controller, retiredTheirs for the attacking
// player who controls it.
func CurseYouAndEachAttackingOpponent(label, retiredMine, retiredTheirs string, effect func(ctx *Context, player uuid.UUID) error) []game.TriggeredAbility {
	attacked := func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return source.AttachedTo.Kind == game.TargetPlayer && source.AttachedTo.ID == ev.Target
	}
	never := func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return false }
	return []game.TriggeredAbility{
		OncePerBatch(On(game.EventAttack, attacked, label, Do(curseStep{effect: effect}, curseStep{effect: effect, attacker: true}))),
		On(game.EventAttack, never, retiredMine, func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			return effect(ctx, ctx.Controller())
		}),
		On(game.EventAttack, never, retiredTheirs, func(g *game.Game, item *game.StackItem) error {
			ctx := NewContext(g, item)
			return effect(ctx, TheAttackingPlayer(ctx))
		}),
	}
}

// curseStep is one player's half of CurseYouAndEachAttackingOpponent: the
// Curse's controller's, or with attacker set the attacking opponent's. It is
// a Do step, so a prompt the first half asks holds the second (CR 608.2c).
type curseStep struct {
	effect   func(ctx *Context, player uuid.UUID) error
	attacker bool
}

func (c curseStep) Apply(ctx *Context) error {
	if !c.attacker {
		return c.effect(ctx, ctx.Controller())
	}
	p := TheAttackingPlayer(ctx)
	if p == ctx.Controller() {
		// The Curse's controller attacking is no opponent attacking.
		return nil
	}
	if pl := ctx.Game.PlayerByIDForEffect(p); pl == nil || pl.Eliminated {
		return nil
	}
	return c.effect(ctx, p)
}

// TheAttackingPlayer is "that attacking player" of a Curse's attack
// trigger: the player whose declaration triggered it (the attack event's
// actor). An item restored from before #7466, which that player controlled,
// may carry no trigger record; its controller is that player.
func TheAttackingPlayer(ctx *Context) uuid.UUID {
	if p := ctx.Trigger().Event.Actor; p != uuid.Nil {
		return p
	}
	return ctx.Controller()
}

// CurseOfVerbosityTriggers is the Curse's one ability (and its two retired
// rows), CurseYouAndEachAttackingOpponent's draw.
func CurseOfVerbosityTriggers() []game.TriggeredAbility {
	return CurseYouAndEachAttackingOpponent("Curse of Verbosity — you draw a card; the attacking opponent does the same",
		"Curse of Verbosity — you draw a card", "Curse of Verbosity — the attacking opponent draws a card",
		func(ctx *Context, player uuid.UUID) error {
			return DrawCards{N: 1, Player: player}.Apply(ctx)
		})
}
