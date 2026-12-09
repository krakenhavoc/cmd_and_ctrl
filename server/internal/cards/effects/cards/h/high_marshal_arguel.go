package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// High Marshal Arguel — Legendary Creature — Vampire Knight {1}{W}{B}, 3/1
// (Alchemy):
//
//	"When High Marshal Arguel dies, conjure a card named Arguel's Blood
//	 Fast onto the battlefield and you may transform it. If you control
//	 an enchantment named Arguel's Blood Fast and a land named Temple of
//	 Aclazotz, instead create two 4/3 white and black Vampire Demon
//	 creature tokens with flying."
//
// The "if you control" is read as the trigger resolves (it is part of the
// effect, not an intervening if). The conjured Blood Fast is a real
// double-faced card (a conjurable record carries its faces, CR 712), and
// the transform is a "you may" asked once it has landed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6d236c5-b537-4428-b438-7a60a251297b",
		Name:         "High Marshal Arguel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("High Marshal Arguel — conjure a card named Arguel's Blood Fast onto the battlefield and you may transform it; if you control an enchantment named Arguel's Blood Fast and a land named Temple of Aclazotz, instead create two 4/3 Vampire Demon tokens with flying",
				arguelDies),
		},
	})
}

var arguelConjure = effects.CheckConjure("High Marshal Arguel", effects.Conjure{
	Names:    []string{"Arguel's Blood Fast"},
	Zone:     game.ZoneBattlefield,
	ThenTail: arguelLanded,
})

func arguelDies(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	if arguelControlsBoth(ctx) {
		return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("4/3 white and black Vampire Demon with flying"), N: 2}.Apply(ctx)
	}
	return arguelConjure.Apply(ctx)
}

func arguelControlsBoth(ctx *effects.Context) bool {
	fast, temple := false, false
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller != ctx.Controller() {
			continue
		}
		fast = fast || (game.PermanentHasName(c, "Arguel's Blood Fast") && c.HasCardType("enchantment"))
		temple = temple || (game.PermanentHasName(c, "Temple of Aclazotz") && c.HasCardType("land"))
	}
	return fast && temple
}

// arguelLanded is "and you may transform it", asked once the conjured card
// is on the battlefield. An on-disk key.
var arguelLanded = effects.CardTail("tail/gap7-f033-high-marshal-arguel-landed", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) != 1 {
		return nil
	}
	return effects.MayChoice{
		Question: "High Marshal Arguel — transform Arguel's Blood Fast?",
		Then:     arguelTransform,
		Carry:    []uuid.UUID{o.IDs[0]},
	}.Apply(ctx)
})

var arguelTransform = effects.MayYes("confirm/gap7-f033-high-marshal-arguel-transform", func(ctx *effects.Context, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	return ctx.Game.TransformPermanentForEffect(r.Carry[0])
})
