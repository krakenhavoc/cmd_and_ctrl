package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tatsumasa, the Dragon's Fang — Legendary Artifact — Equipment {6} (Champions
// of Kamigawa, #5603):
//
//	"Equipped creature gets +5/+5.
//	 {6}, Exile Tatsumasa: Create a 5/5 blue Dragon Spirit creature token with
//	 flying. Return Tatsumasa to the battlefield under its owner's control when
//	 that token dies.
//	 Equip {3}"
//
// The exile is a cost, so Tatsumasa is a new object in exile when the ability
// resolves; the token is created and a delayed trigger with no duration (CR
// 603.7, 611.2a) waits for that token, as the object it is, to die (CR 700.4).
// Its body returns the exiled Tatsumasa, if it is still that object in exile,
// under its owner's control. A token that never dies, or is exiled instead,
// brings it back never.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ab739c7e-246a-45ac-bbec-ba44d044dd03",
		Name:         "Tatsumasa, the Dragon's Fang",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.PumpAttached(5, 5)},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{6}, Exile Tatsumasa: Create a 5/5 blue Dragon Spirit creature token with flying. Return Tatsumasa to the battlefield under its owner's control when that token dies.",
				Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
				Cost:    effects.Plus(effects.ManaCost("{6}"), effects.ExileThis()),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return g.CreateTokensKeyedForEffect(game.TokenCreation{
						Controller: ctx.Controller(),
						Source:     ctx.Source(),
						Groups:     []game.TokenGroup{{Template: ctx.TextToken(effects.TokenCard("5/5 blue Dragon Spirit with flying")), Count: 1}},
					}, ctx.ItemTail(tatsumasaDragonCreated))
				},
			},
			effects.EquipAbility("{3}"),
		},
	})
}

// tatsumasaDragonCreated schedules the return, told the token created. An
// on-disk key.
var tatsumasaDragonCreated = effects.CardTail("tatsumasa/the-dragon-is-created", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	token, ok := effects.BattlefieldCardForEffect(ctx.Game, o.IDs[0])
	if !ok {
		return nil
	}
	fang, ok := ctx.Game.LookupCardForEffect(ctx.Source())
	if !ok {
		return nil
	}
	forever := game.IndefiniteDuration()
	return effects.DelayedOnEvent{
		Label:      "Tatsumasa — return it to the battlefield under its owner's control",
		On:         []game.EventKind{game.EventLTB},
		Condition:  effects.ThatCreatureDiedCondition,
		CondParams: game.EffectParams{Object: game.ObjectRef{ID: token.InstanceID, Epoch: token.ObjectEpoch}},
		Body:       tatsumasaReturnBody,
		Params:     game.EffectParams{Objects: []game.ObjectRef{{ID: fang.InstanceID, Epoch: fang.ObjectEpoch}}},
		Duration:   &forever,
	}.Apply(ctx)
})

// tatsumasaReturnBody puts the exiled Tatsumasa onto the battlefield under its
// owner's control, if it is still the object that was exiled (CR 400.7). An
// on-disk key.
var tatsumasaReturnBody = game.DelayedBody("tatsumasa/return-the-equipment",
	func(g *game.Game, _ *game.StackItem, p game.EffectParams) error {
		for _, ref := range p.Objects {
			c, ok := g.LookupCardForEffect(ref.ID)
			if !ok || c.ObjectEpoch != ref.Epoch {
				continue
			}
			if z := g.FindCardZoneForEffect(ref.ID); z == nil || z.Kind != game.ZoneExile {
				continue
			}
			if _, err := g.ReturnFromExileToBattlefieldForEffect(ref.ID, c.Owner, false); err != nil {
				return err
			}
		}
		return nil
	})
