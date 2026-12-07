package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Adaptive Armorer — Creature — Giant Warrior {2}{W}{W}, 4/3 (Alchemy:
// Eldraine, Arena; S82 gap7 batch f208, #6479):
//
//	"Vigilance
//	 When this creature enters, draft a card from Adaptive Armorer's spellbook
//	 and put it onto the battlefield. When an Equipment enters this way, attach
//	 it to target creature you control."
//
// The enter trigger drafts through the S7-18 seam (spellbooks.go), the pick
// conjured straight onto the battlefield. When it is an Equipment, the second
// sentence is a reflexive trigger (queued above the first, its target chosen as
// it goes on the stack, CR 603.3d) carrying the Equipment; it attaches it to
// the creature if both are still where they were (CR 301.5c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2c4a0410-0dfc-461f-8dd5-2a91cf85ffef",
		Name:            "Adaptive Armorer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Adaptive Armorer — draft a card from Adaptive Armorer's spellbook and put it onto the battlefield",
				effects.Do(effects.DraftFromSpellbook{
					Book: effects.CheckSpellbook("Adaptive Armorer"), Zone: game.ZoneBattlefield,
					ThenTail: adaptiveArmorerEntered, Asked: true,
				})),
		},
	})
}

// adaptiveArmorerEntered is "When an Equipment enters this way": the reflexive
// attach, once the drafted card has landed. An on-disk key: never renamed,
// never reused.
var adaptiveArmorerEntered = effects.CardTail("spellbook/adaptive-armorer-entered", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok || !c.HasSubtype("Equipment") {
			continue
		}
		return effects.ReflexiveTrigger{
			Label: "Adaptive Armorer — attach " + c.Name + " to target creature you control",
			Cards: []uuid.UUID{id},
			Body:  adaptiveArmorerAttachBody,
		}.Apply(ctx)
	}
	return nil
})

// adaptiveArmorerAttachBody attaches the Equipment to the chosen creature.
var adaptiveArmorerAttachBody = game.ReflexiveBody("adaptive-armorer/attach", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	equipment := ctx.PayloadCards()
	t, ok := effects.FirstLegalTarget(ctx)
	if len(equipment) == 0 || !ok {
		return nil
	}
	return g.AttachForEffect(equipment[0], t)
}), effects.ConstTargets(func() *game.TargetSpec {
	return effects.TargetCreature("target creature you control", effects.YouControl())
}))
