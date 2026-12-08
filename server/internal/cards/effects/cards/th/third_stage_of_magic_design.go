package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Third Stage of Magic Design — Sorcery {3}{W}{W} (Unknown Event playtest):
//
//	"Choose a word that's four letters or longer. For each nonland
//	 permanent you control and each nonland card in your graveyard with the
//	 chosen word in its rules text or type line, create a colorless 2/2
//	 creature token with no name or creature types."
//
// S82 seam S8-35 (#6479, Q17 (a)): the word is letters only, four or more,
// chosen as the spell resolves, and matched case-insensitively and as a
// whole word (effects.RulesTextOrTypeLineHasWord). The token is the one this
// text describes in full (Q18 (a)): a colorless 2/2 creature with no name,
// no creature types and no abilities, so it is built here rather than read
// from the token table, whose rows all carry a name. The objects are counted
// once, after the word is chosen.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "50294968-e03a-4e09-8a84-7fe74a5bcbd9",
		Name:         "Third Stage of Magic Design",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.ChooseWordThen(ctx, "Third Stage of Magic Design — choose a word that's four letters or longer", 4, ctx.ItemTail(thirdStageOfMagicDesignWordChosen))
			return nil
		},
	})
}

// namelessToken is "a colorless 2/2 creature token with no name or creature
// types".
func namelessToken() game.Card {
	return game.Card{TypeLine: "Token Creature", Power: 2, Toughness: 2}
}

// thirdStageOfMagicDesignWordChosen counts and creates. An on-disk key:
// never renamed, never reused.
var thirdStageOfMagicDesignWordChosen = effects.CardTail("then/third-stage-of-magic-design-word-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	word := o.Tail.Word
	if word == "" {
		return nil
	}
	g, me := ctx.Game, ctx.Controller()
	n := 0
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == me && !c.IsLand() && effects.RulesTextOrTypeLineHasWord(c, word) {
			n++
		}
	}
	if p := g.PlayerByIDForEffect(me); p != nil && p.Graveyard != nil {
		for i := range p.Graveyard.Cards {
			c := &p.Graveyard.Cards[i]
			if !c.IsLand() && effects.RulesTextOrTypeLineHasWord(c, word) {
				n++
			}
		}
	}
	if n == 0 {
		return nil
	}
	return g.CreateTokenForEffect(me, ctx.TextToken(namelessToken()), n)
})
