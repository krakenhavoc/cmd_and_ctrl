package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d001_helpers.go — S82 gap batch d001 (Torment, #5612).

// OwnGraveyardToLibraryBottomPayment is "put N cards from your graveyard on the
// bottom of your library" as a pay-unless payment (Anurid Scavenger, Gurzigost):
// the options are the payer's OWN graveyard alone, and a payer with fewer than n
// cards can't pay (CR 118.3).
func OwnGraveyardToLibraryBottomPayment(n int) UpkeepPayment {
	words := "Put a card from your graveyard on the bottom of your library"
	if n != 1 {
		words = "Put " + NumberWord(n) + " cards from your graveyard on the bottom of your library"
	}
	return UpkeepPayment{Action: &game.PayAction{Kind: game.PayActionGraveyardToLibraryBottom, Count: n, GroupSize: 1, OwnOnly: true}, Words: words}
}

// S82OldD001UpkeepSacrificeUnlessBottom is "At the beginning of your upkeep,
// sacrifice this creature unless you put N cards from your graveyard on the
// bottom of your library": the upkeep tax paid in cards. Declining, or a
// graveyard with fewer than n cards, sacrifices the creature.
func S82OldD001UpkeepSacrificeUnlessBottom(name string, n int) game.TriggeredAbility {
	pay := OwnGraveyardToLibraryBottomPayment(n)
	label := name + " — sacrifice this creature unless you put " + NumberWord(n) + " card"
	if n != 1 {
		label += "s"
	}
	label += " from your graveyard on the bottom of your library"
	return AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
		a := *pay.Action
		return UpkeepPayUnless{
			Chooser:  item.Controller,
			Cost:     pay.Words,
			Action:   &a,
			Question: name + " — " + pay.Words + ", or sacrifice " + name + "?",
			Else:     UpkeepSacrificeSource,
		}.Apply(NewContext(g, item))
	})
}

// S82OldD001ThresholdSelfSacrificeWhenTargeted is Boneshard Slasher's second
// threshold half: the layer 6 static that gives the creature itself "When this
// creature becomes the target of a spell or ability, sacrifice it" while there
// are seven or more cards in its controller's graveyard, and the grant bundle
// carrying the one triggered ability.
func S82OldD001ThresholdSelfSacrificeWhenTargeted(name, key string) (AbilityGrant, game.StaticAbility) {
	text := "When this creature becomes the target of a spell or ability, sacrifice it."
	grant := AbilityGrant{
		Key: key,
		Triggered: []game.TriggeredAbility{
			On(game.EventBecomesTarget, Self, name+" — sacrifice it", SacrificeThisIfStillOnBattlefield),
		},
		Text: text,
	}
	static := Labelled(GrantAbilities(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
	}, key), "Threshold — As long as there are seven or more cards in your graveyard, this creature has \""+text+"\"")
	return grant, static
}

// S82OldD001TargetLosesKeywordUntilEOT is "Target creature loses <keyword> until
// end of turn": a layer 6 ability-removing effect with its own timestamp (CR
// 613.1f) on the still-legal target (CR 608.2b).
func S82OldD001TargetLosesKeywordUntilEOT(keyword, label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		id := FirstLegalBattlefieldTarget(ctx)
		if id == uuid.Nil {
			return nil
		}
		return UntilEndOfTurn(ctx, id, nil, label, game.RemoveKeywordsMod(keyword))
	}
}
