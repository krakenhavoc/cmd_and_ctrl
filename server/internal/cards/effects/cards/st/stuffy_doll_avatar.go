package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stuffy Doll Avatar — Vanguard (MTGO Vanguard, hand +0, life -6):
//
//	"{0}: If damage would be dealt to you this turn by a source of your
//	 choice, prevent that damage. Stuffy Doll Avatar deals damage to you and
//	 target opponent or planeswalker equal to half the damage prevented this
//	 way, rounded up. Activate only once each turn."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232), at most once each turn (announced, so a countered
// activation counts, CR 602.5b). The target is an opponent or a planeswalker,
// picked as the ability goes on the stack. As it resolves the source is chosen
// (CR 609.7a) from the permanents, spells and objects that can deal damage;
// the shield then prevents every instance of damage that source would deal to
// its owner this turn (CR 615.1, a Circle of Protection for one chosen
// source), and each prevention is followed (CR 615.5) by damage from the
// vanguard to its owner and to the target, each half the damage prevented,
// rounded up, dealt together as one instance. Damage that can't be prevented
// is dealt and makes none (CR 615.12). No simplification.
func init() {
	const label = "{0}: If damage would be dealt to you this turn by a source of your choice, prevent that damage. Stuffy Doll Avatar deals damage to you and target opponent or planeswalker equal to half the damage prevented this way, rounded up. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "0560653f-b78e-48b3-b166-9106a0b8e57d",
		Name:         "Stuffy Doll Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Zones:     effects.VanguardZone,
			Purpose:   effects.PreventsDamageToYou(),
			Cost:      effects.ManaCost("{0}"),
			Condition: effects.OncePerTurnActivation(label),
			Targets:   effects.TargetOpponentOrPlaneswalker(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PreventDamageFromChosenSource(effects.ShieldYou).
					WithThen(stuffyDollAvatarHalfBody).DealingTo(0).Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// stuffyDollAvatarHalfBody is the CR 615.5 follow-up: half the damage prevented,
// rounded up, from the vanguard to its owner and to the chosen target at once.
// An on-disk key: never renamed, never reused.
var stuffyDollAvatarHalfBody = game.DelayedBody("prevention/stuffy-doll-avatar-half-to-you-and-the-target",
	func(g *game.Game, item *game.StackItem, p game.EffectParams) error {
		if p.Amount <= 0 {
			return nil
		}
		half := (p.Amount + 1) / 2
		return g.DamageInstanceForEffect(func() error {
			if err := g.DealMarkedDamageForEffect(item.SourceCardID, nil, item.Controller, half, game.DamageMarks{}); err != nil {
				return err
			}
			if len(item.Targets) == 1 {
				return g.DealMarkedDamageForEffect(item.SourceCardID, nil, item.Targets[0].ID, half, game.DamageMarks{})
			}
			return nil
		})
	})
