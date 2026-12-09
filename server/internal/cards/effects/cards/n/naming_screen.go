package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Naming Screen — Enchantment {4}{W}{W} (Unknown Event playtest card, S82
// GAP11 batch k018, seam S11-14):
//
//		"As a creature token you control enters, name it using up to four
//		 letters. (It keeps its types. It just has a new name. Remember this is
//		 a family event.)
//		 When this enchantment enters, create four 1/1 colorless Hero tokens.
//		 Each creature you control that doesn't share a name with any other
//		 creature you control gets +1/+1."
//
//	  - The naming is an "as enters" clause of this permanent on another
//	    permanent's entry (CR 614.1c, 614.12): Spec.AsAnotherEnters, run for
//	    each creature token entering under your control while Naming Screen
//	    is on the battlefield. By the owner's answer to Q29 (a) the name is a
//	    closed choice, no typing: "a new name", a unique word of up to four
//	    letters from a fixed, reviewed list (NamingScreenWords), or the name
//	    of a creature you control. It is a name-setting effect (CR 612.8).
//	  - The Heroes are the 1/1 colorless Hero row; each is named as it
//	    enters, as any creature token you control is.
//	  - The anthem is layer 7c, read on post-layer names: a creature you
//	    control gets +1/+1 when no other creature you control shares a name
//	    with it (CR 201.2a; game.CharacteristicSharesName, so Omnipresent
//	    Impostor's "all card names" counts).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7f7cae48-b811-4e23-b273-6b7626bce40d",
		Name:            "Naming Screen",
		Completeness:    effects.CompletenessFull,
		Purpose:         game.Purpose{Tokens: 4},
		AsAnotherEnters: namingScreenNamesTheToken,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Naming Screen — create four 1/1 colorless Hero tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Hero"), N: 4})),
		},
		Static: []game.StaticAbility{{
			Label:    "Each creature you control that doesn't share a name with any other creature you control gets +1/+1.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, target *game.Card, g *game.Game, source *game.Card) {
				for i := range g.Battlefield.Cards {
					o := &g.Battlefield.Cards[i]
					if o.InstanceID == target.InstanceID || o.Controller != source.Controller || !o.IsCreature() {
						continue
					}
					if game.CharacteristicSharesName(*c, *o) {
						return
					}
				}
				c.Power++
				c.Toughness++
			},
		}},
	})
}

// namingScreenNamesTheToken is "As a creature token you control enters,
// name it": a token creature entering under Naming Screen's controller.
func namingScreenNamesTheToken(source, entering *game.Card, ctx *effects.Context) error {
	if !effects.IsToken(*entering) || !entering.IsCreature() || entering.Controller != source.Controller {
		return nil
	}
	g := ctx.Game
	names := effects.NamesOfYourPermanents(g, entering.Controller, entering.InstanceID, func(c *game.Card) bool { return c.IsCreature() })
	return effects.NameTheToken(g, entering.Controller, source.InstanceID, entering.InstanceID,
		"Naming Screen — name the creature token", effects.NewNameWord, names)
}
