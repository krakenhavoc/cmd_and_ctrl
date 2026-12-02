package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Helm of Kaldra — Legendary Artifact — Equipment {3} (Fifth Dawn, #5604):
//
//	"Equipped creature has first strike, trample, and haste.
//	 {1}: If you control Equipment named Helm of Kaldra, Sword of Kaldra, and
//	 Shield of Kaldra, create Kaldra, a legendary 4/4 colorless Avatar
//	 creature token. Attach those Equipment to it.
//	 Equip {2}"
//
// The condition is read as the ability resolves (it is part of the effect,
// not a restriction on activating it): each of the three names must be an
// Equipment you control. The attach rides the token creation's keyed
// continuation, as living weapon's does, so a replacement window over the
// token cannot separate them; each Equipment attaches through the ordinary
// attach (an Equipment that can't equip the token stays where it was).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "38a3c87f-006e-4fc2-8c67-77b5bbb0471f",
		Name:         "Helm of Kaldra",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.GrantToAttached("first strike", "trample", "haste")},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{1}: If you control Equipment named Helm of Kaldra, Sword of Kaldra, and Shield of Kaldra, create Kaldra, a legendary 4/4 colorless Avatar creature token. Attach those Equipment to it.",
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1, CreatureTokens: 1},
				Cost:    effects.ManaCost("{1}"),
				Effect:  helmOfKaldraAssemble,
			},
			effects.EquipAbility("{2}"),
		},
	})
}

var helmOfKaldraNames = []string{"Helm of Kaldra", "Sword of Kaldra", "Shield of Kaldra"}

func helmOfKaldraAssemble(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var equipment []uuid.UUID
	for _, name := range helmOfKaldraNames {
		found := uuid.Nil
		for _, id := range effects.PermanentsYouControlNamed(g, item.Controller, name) {
			if c, ok := g.LookupCardForEffect(id); ok && c.HasSubtype("Equipment") {
				found = id
				break
			}
		}
		if found == uuid.Nil {
			return nil
		}
		equipment = append(equipment, found)
	}
	tail := ctx.ItemTail(helmOfKaldraAttach)
	tail.Carry = equipment
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Groups: []game.TokenGroup{{
			Template: ctx.TextToken(effects.TokenCard("4/4 colorless Legendary Avatar named Kaldra")),
			Count:    1,
		}},
	}, tail)
}

// helmOfKaldraAttach is "attach those Equipment to it", told the token.
// An on-disk key; never renamed, never reused.
var helmOfKaldraAttach = effects.CardTail("helm-of-kaldra/attach-the-three", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	host := game.TargetRef{Kind: game.TargetCard, ID: o.IDs[0]}
	for _, id := range o.Tail.Carry {
		if err := ctx.Game.AttachForEffect(id, host); err != nil {
			return err
		}
	}
	return nil
})
