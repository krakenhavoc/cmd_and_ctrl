package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fear of Change — Enchantment Creature — Nightmare {G}{U}, 2/3 (Alchemy:
// Duskmourn remix, S82 GAP7 f203, #6479):
//
//	"When this creature enters or dies, exile another creature you control. If
//	 you do, conjure a duplicate of a random creature card with mana value X
//	 onto the battlefield, where X is 2 plus the exiled creature's mana value."
//
// The creature is chosen as the trigger resolves, not targeted; with no other
// creature nothing happens. The exiled creature's mana value is read before the
// exile (CR 608.2h). The duplicate is a conjured copy of a random catalog creature card with that
// mana value (S7-17, game/random_catalog_card.go), conjured only if the exile
// really happened.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4b23689b-7375-4ef6-8ba1-1d384b569c8b",
		Name:         "Fear of Change",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrDies("Fear of Change — exile another creature you control; if you do, conjure a duplicate of a random creature card with mana value 2 plus its mana value onto the battlefield",
				fearOfChangeChoose),
		},
	})
}

func fearOfChangeChoose(g *game.Game, item *game.StackItem) error {
	src := item.SourceCardID
	return effects.ChoosePermanents{
		Question:   "Fear of Change — exile another creature you control",
		Candidates: effects.OtherCreaturesYouControlToExile(src),
		Keyed:      fearOfChangeChosen,
	}.Apply(effects.NewContext(g, item))
}

// fearOfChangeChosen exiles the chosen creature, remembering its mana value.
// An on-disk key.
var fearOfChangeChosen = effects.RegisterPermanentsPick("prompt-run/fear-of-change-chosen", effects.PermanentsDef{
	Then: func(ctx *effects.Context, picked game.PromptedPicks) error {
		cards := picked.Cards()
		if len(cards) == 0 {
			return nil
		}
		c, ok := ctx.Game.LookupCardForEffect(cards[0])
		if !ok || !effects.OnBattlefield(ctx.Game, cards[0]) {
			return nil
		}
		mv, _ := c.ParsedManaValue()
		tail := ctx.ItemTail(fearOfChangeExiled)
		tail.N = mv
		return effects.ExileTarget{Target: cards[0], ThenTail: tail}.Apply(ctx.AsGroupMember())
	},
})

// fearOfChangeExiled is "if you do": the duplicate, X being 2 plus the exiled
// creature's mana value. An on-disk key.
var fearOfChangeExiled = effects.CardTail("fear-of-change/exiled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, effects.RandomCreatureWithManaValue(o.Tail.N+2))
	return err
})
