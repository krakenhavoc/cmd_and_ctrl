package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Orcish Bowmasters — Creature — Orc Archer {1}{B}, 1/1 (EDHREC rank
// 257):
//
//	"Flash
//	 When this creature enters and whenever an opponent draws a card
//	 except the first one they draw in each of their draw steps, this
//	 creature deals 1 damage to any target. Then amass Orcs 1."
//
// The card #1236 was filed for, and the reason it stayed unregistered:
// dropping "amass Orcs 1" would have lost the whole army-building half
// of a two-mana creature, which is not a caveat, it is a different
// card. Amass is a primitive now (amass.go, ADR 0087) and the Orc Army
// is the token the keyword mints.
//
// ONE printed ability with TWO trigger conditions, not two abilities:
// `OnAny` over EventETB and EventDrawCard with a predicate that knows
// which is which. Two declarations would queue a CR 603.3b ordering
// prompt whenever both could fire and would ask for one target each.
//
// Flash rides PrintedKeywords, which is what makes the Bowmasters a
// wheel's instant-speed punish: it enters in response to the draw
// spell and its ETB half fires before the wheel resolves.
//
// Only the first completed draw of an opponent's own draw step is
// exempt; replaced draws leave that exemption available.
//
// The row declares `Fires: FiresOpponentDraw` beside its 1 damage
// (#6920, owner decision 2026-12-22): a bot about to draw charges the
// ping to its own life, the worst of the targets its controller can
// pick. It also declares SparesDrawStepDraw: the draw-step draw it
// exempts is the one smart auto-pass guards in its controller's
// opponents' upkeeps (#7590), so removing it there saves nothing (#7747).
func init() {
	shot := effects.ForTargets(effects.DamageToTarget(0, 1))
	shot.Fires = game.FiresOpponentDraw
	shot.SparesDrawStepDraw = true
	effects.Register(effects.Spec{
		OracleID:        "ea5103f5-27e0-4eb1-902c-7f34652d6bf3",
		Name:            "Orcish Bowmasters",
		Purpose:         game.Purpose{Amass: 1, Answers: game.AnswerPump | game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WithOwnEntry(effects.OnAny([]game.EventKind{game.EventETB, game.EventDrawCard},
					orcishBowmastersFires,
					"Orcish Bowmasters — 1 damage to any target, then amass Orcs 1",
					orcishBowmastersShoot)),
				effects.TargetAny()), shot),
		},
	})
}

// orcishBowmastersFires is the printed condition, both halves: the
// Bowmasters entering, or an opponent drawing a card other than the
// first one in their own draw step.
func orcishBowmastersFires(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
	switch ev.Kind {
	case game.EventETB:
		return effects.Self(ev, source, ch, g)
	case game.EventDrawCard:
		return effects.ByAnOpponent(ev, source, ch, g) && !g.FirstCompletedDrawInOwnDrawStepForEffect(ev.Actor)
	}
	return false
}

// orcishBowmastersShoot is "this creature deals 1 damage to any
// target. Then amass Orcs 1."
//
// The amass is unconditional on the damage landing — "then", not "if
// you do" — but a trigger whose only target became illegal never
// resolves at all (CR 608.2b), so the Army is not amassed either, and
// that is the printed behaviour rather than an omission.
func orcishBowmastersShoot(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if targets := ctx.LegalTargets(); len(targets) > 0 {
		if err := (effects.DealDamage{Source: item.SourceCardID, Target: targets[0].ID, Amount: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.Amass{Subtype: "Orc", N: 1}.Apply(ctx)
}
