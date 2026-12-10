package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Monet, Sensei of the Sewers — Legendary Creature — Rat Ninja Mutant
// {5}{B}{G}, 4/4 (Unknown Event playtest):
//
//		"Fixed commander ninjutsu {3}{B}{G} (It's commander ninjutsu, except
//		 the command tax applies, like it should have originally.)
//		 When Monet enters, create four 1/1 green Turtle creature tokens with
//		 training. If Monet was ninjutsu'd, those tokens enter tapped and
//		 attacking. (Whenever a creature with training attacks with another
//		 creature with greater power, put a +1/+1 counter on it. This doesn't
//		 work if it enteres tapped and attacking.)"
//
//	  - Fixed commander ninjutsu is S8-15's FixedCommanderNinjutsu (the
//	    commander tax applies from the command zone).
//	  - The Turtle is a token the text describes in full (S82 seams S8-36 and
//	    S9-01, Q18 (a)): a 1/1 green Turtle creature with training (the
//	    shared Training trigger, CR 702.149a), its ability under its token
//	    key.
//	  - "Was ninjutsu'd" is whether the entry that triggered this was made by
//	    a ninjutsu ability (game.EnteredByNinjutsu reads the ETB's stamped
//	    cause, #3933), its own or one granted to it. Then the four enter
//	    tapped and attacking, each attacking what its controller chooses
//	    (CR 508.4; CreateTokensAttackingYourChoice, what Monet attacks
//	    offered first). They were never declared as attackers, so training
//	    does not trigger for them (CR 508.4, as the reminder says).
//
// No simplification.
func init() {
	const oracle = "29690252-2136-4990-af75-8393eaff72cb"
	turtle := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "monet-turtle",
		Card: game.Card{Name: "Turtle", TypeLine: "Token Creature — Turtle", Power: 1, Toughness: 1, Colors: []string{"G"}, Keywords: []string{"training"}},
		Text: "Training (Whenever this creature attacks with another creature with greater power, put a +1/+1 counter on this creature.)",
		Triggered: []game.TriggeredAbility{
			effects.Training("Turtle — training: put a +1/+1 counter on it"),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Monet, Sensei of the Sewers",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 4},
		Activated: []effects.ActivatedAbility{
			monetNinjutsu(),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Monet, Sensei of the Sewers — create four 1/1 green Turtle creature tokens with training; if Monet was ninjutsu'd, they enter tapped and attacking",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if item.Trigger != nil && game.EnteredByNinjutsu(item.Trigger.Event) {
						prefer := monetAttacking(g, item.SourceCardID)
						return effects.CreateTokensAttackingYourChoice{
							Template: turtle, N: 4, Tapped: true, Prefer: prefer,
							Label: "Monet, Sensei of the Sewers",
						}.Apply(ctx)
					}
					return g.CreateTokenForEffect(item.Controller, ctx.TextToken(turtle), 4)
				}),
		},
	})
}

// monetAttacking is what the permanent `id` is attacking, or nil.
func monetAttacking(g *game.Game, id uuid.UUID) uuid.UUID {
	if c, ok := g.LookupCardForEffect(id); ok && effects.OnBattlefield(g, id) {
		return c.AttackingTarget
	}
	return uuid.Nil
}

// monetNinjutsu is FixedCommanderNinjutsu with the label as Monet prints it:
// no dash after the keyword (The Multifaceted Phyrexian prints one).
func monetNinjutsu() effects.ActivatedAbility {
	a := effects.FixedCommanderNinjutsu("{3}{B}{G}", effects.ManaCost("{3}{B}{G}"))
	a.Label = "Fixed commander ninjutsu {3}{B}{G} ({3}{B}{G}, Return an unblocked attacker you control to hand: " +
		"Put this card onto the battlefield from your hand or the command zone tapped and attacking. The commander tax applies.)"
	return a
}
