package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// KinshipUpkeep is the kinship ability word (Morningtide): "At the beginning of
// your upkeep, you may look at the top card of your library. If it shares a
// creature type with this creature, you may reveal it. If you do, <then>."
//
// The look is private to its controller. The reveal is offered only when the
// card shares a creature type with the source (a changeling shares one with
// every creature that has a type, CR 702.73a), because revealing any other
// card changes nothing in the game. A source that has left the battlefield is
// read as it last was. `then` is the card's own consequence, registered under
// its own on-disk key; it runs only after the card is revealed.
func KinshipUpkeep(cardName string, then game.ChooseCardsThen, effect string) game.TriggeredAbility {
	return AtYourUpkeep(cardName+" — kinship: "+effect, func(g *game.Game, item *game.StackItem) error {
		player := item.Controller
		looked := g.LookAtTopOfLibraryForEffect(player, 1)
		if len(looked) == 0 {
			return nil
		}
		top, ok := g.LookupCardForEffect(looked[0])
		if !ok {
			return nil
		}
		self, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok || !game.SharesCreatureType(&top, &self) {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: cardName + " — reveal the top card of your library?",
			Cards:    looked,
			Min:      0,
			Max:      1,
			LiveZone: game.ZoneLibrary,
			ThenKey:  then,
			Carry:    looked,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	})
}

// KinshipReveal reveals the looked-at card for a kinship pick; it reports false
// when the player declined, so the caller does nothing more.
func KinshipReveal(ctx *Context, r game.CardsChosen, cardName string) (bool, error) {
	if len(r.Picked) == 0 || len(r.Carry) == 0 {
		return false, nil
	}
	err := RevealCards{Player: r.Chooser, Cards: []uuid.UUID{r.Carry[0]},
		Reason: cardName + " — reveal the top card of your library"}.Apply(ctx)
	return err == nil, err
}
