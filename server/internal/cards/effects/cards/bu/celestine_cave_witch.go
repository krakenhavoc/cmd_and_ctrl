package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Celestine Cave Witch — Creature — Human Warlock {3}{B}, 2/3 (Mystery Booster
// 2 playtest, S82 gap7 f037, #6479):
//
//	"When Celestine Cave Witch enters, create two 1/1 black Insect creature
//	 tokens.
//	 Whenever Celestine Cave Witch attacks, you may sacrifice an Insect. When
//	 you do, curse defending player. (Create a black Aura Curse enchantment
//	 token that's attached to that player. It has enchant player and "At the
//	 beginning of your upkeep, you lose 1 life.")"
//
// The Fugitive Doctor's shape: the attack trigger remembers the defending
// player when it is put on the stack (Specimen Freighter's read, an attack at
// a planeswalker names its controller), asks "you may sacrifice an Insect" as it
// resolves, and a sacrifice that happened raises the printed "when you do" as a
// CR 603.12 reflexive trigger carrying that player. The Curse is Selenia's
// Curse's shape: a token created attached to the player (CR 303.4), with the
// printed upkeep trigger on the token; "you" there is the Curse's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4963011a-a49c-46ae-8868-dd975817cb1f",
		Name:         "Celestine Cave Witch",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 2},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Celestine Cave Witch — create two 1/1 black Insect creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 black Insect"), N: 2})),
			{
				Watches: []game.EventKind{game.EventAttack},
				AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return effects.AttackDeclared(ev, source)
				},
				Key: "Celestine Cave Witch — you may sacrifice an Insect",
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, "Celestine Cave Witch — you may sacrifice an Insect")
					item.Params.Player = effects.B17DefendingPlayer(g, ev)
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.F037MaySacrificeOneCarrying(g, item, "Celestine Cave Witch — sacrifice an Insect to curse defending player?",
						effects.OfSubtype("Insect"), celestineCaveWitchSacrificed, item.Params.Player)
				},
			},
		},
	})
}

var celestineCaveWitchSacrificed = effects.RegisterSacrificedOneRun("prompt-run/celestine-cave-witch-sacrifice", func(ctx *effects.Context, _ uuid.UUID, r game.RunDone) error {
	return effects.ReflexiveTrigger{
		Label:   "Celestine Cave Witch — curse defending player",
		Players: r.Carry,
		Body:    celestineCaveWitchCurseBody,
	}.Apply(ctx)
})

var celestineCaveWitchCurseBody = game.ReflexiveBody("celestine-cave-witch/curse",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		for _, ref := range ctx.Payload() {
			if ref.Kind != game.TargetPlayer || g.PlayerByIDForEffect(ref.ID) == nil {
				continue
			}
			_, err := g.CreateTokensForEffect(ctx.Controller(), ctx.TextToken(effects.F037CurseToken()), 1, game.TokenEntryOptions{
				AttachedTo: game.TargetRef{Kind: game.TargetPlayer, ID: ref.ID},
			})
			return err
		}
		return nil
	}), nil)
