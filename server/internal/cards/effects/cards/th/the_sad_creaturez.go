package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Sad Creaturez — Legendary Creature — Elemental {R}{G}{W}, 2/4
// (Unknown Event playtest, S9-21 #6479):
//
//	"Creatures that haven't shared their feelings can't attack or block.
//	 All creatures have "{2}: Put a +1/+1 counter on this creature. You gain
//	 1 life. This creature shares its feelings. Activate only as a sorcery.
//	 (Creatures can continue to share their feelings.)"
//	 {T}: Add two mana of any one color."
//
// "Shared its feelings" is a note on the creature (Card.Notes, the
// per-object list game.AddNoteForEffect writes): it belongs to that object
// and is gone when the creature leaves the battlefield (CR 400.7), so a
// creature that returns has not shared. The restriction is a layer-6 static
// over every creature on the battlefield, any player's, that reads the note;
// the granted row is an ADR 0093 bundle, so a creature has it only while The
// Sad Creaturez is on the battlefield. Sharing again changes nothing more
// (the note is kept once), and the counter and the life still come.
//
// No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "170b33a2-86f2-4ca2-af4f-062a1c876c4a",
		Name:         "The Sad Creaturez",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: sadCreaturezShare,
			Activated: []effects.ActivatedAbility{{
				Label:        "{2}: Put a +1/+1 counter on this creature. You gain 1 life. This creature shares its feelings. Activate only as a sorcery.",
				Cost:         effects.ManaCost("{2}"),
				SorcerySpeed: true,
				Effect:       sadCreaturezShareFeelings,
			}},
			Text: "{2}: Put a +1/+1 counter on this creature. You gain 1 life. This creature shares its feelings. Activate only as a sorcery.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilities(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsCreature() }, sadCreaturezShare),
				`All creatures have "{2}: Put a +1/+1 counter on this creature. You gain 1 life. This creature shares its feelings. Activate only as a sorcery."`),
			{
				Label: "Creatures that haven't shared their feelings can't attack or block.",
				Layer: game.Layer6Ability,
				AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
					return target.IsCreature() && !game.NotedIn(target.Notes, SadCreaturezSharedFeelings)
				},
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Restrictions |= game.CantAttack | game.CantBlock
				},
			},
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: effects.OneColorOfAmount(2),
			Label:    "Add two mana of any one color",
		}},
	})
}

const sadCreaturezShare = "the-sad-creaturez/share-feelings"

// SadCreaturezSharedFeelings is the note a creature carries once it has
// shared its feelings.
const SadCreaturezSharedFeelings = "shared its feelings"

// sadCreaturezShareFeelings is the granted row's body: the counter and the
// feelings land on the creature only while it is still the object the
// ability came from (CR 400.7); the life is its controller's either way.
func sadCreaturezShareFeelings(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	still := !effects.SourceIsNewObject(g, item) && effects.SourceIsStillThisPermanent(g, item)
	if still {
		if err := g.AddCounterForEffect(item.SourceCardID, game.CounterPlusOne, 1); err != nil {
			return err
		}
	}
	if err := (effects.GainLife{Player: item.Controller, Amount: 1}).Apply(ctx); err != nil {
		return err
	}
	if still {
		g.AddNoteForEffect(item.SourceCardID, SadCreaturezSharedFeelings)
	}
	return nil
}
