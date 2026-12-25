package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Joiner of Cats — {2}{R}{W} Legendary Creature — Human Warrior 3/4
// (Unknown Event, GAP8 batch g011, #6479):
//
//	"Whenever this creature attacks, look at the top six cards of your
//	 library. You may put a Cat creature card from among them onto the
//	 battlefield tapped and attacking. Put the rest of the cards on the
//	 bottom of your library in a random order. If you don't put a card onto
//	 the battlefield this way, create a token that's a tapped and attacking
//	 copy of Lurrus of the Dream-Den."
//
// Arthur, Marigold Knight's look-and-put with a Cat filter: the controller
// may pick one Cat creature card among the six, the rest go to the bottom in
// a random order, and the Cat enters tapped and attacking what its
// controller chooses (CR 508.4; never declared, so no attack trigger fires
// for it). When nothing entered this way (no Cat, the pick declined, or the
// entry replaced away) a token copy of the catalog's Lurrus of the Dream-Den
// (CR 707.2, seam S8-03) is created tapped and attacking instead. No
// simplification.
const theJoinerOfCatsLurrus = "3bc757c1-3adb-4321-8832-8e1cc9e687f7"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "c6b6e42c-dfd4-43c1-a301-78b07918c686",
		Name:         "The Joiner of Cats",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("The Joiner of Cats — look at the top six cards; you may put a Cat creature card onto the battlefield tapped and attacking; if you don't, create a tapped and attacking token copy of Lurrus of the Dream-Den",
				theJoinerOfCatsLook),
		},
	})
}

func theJoinerOfCatsLook(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	player := ctx.Controller()
	looked := g.LookAtTopOfLibraryForEffect(player, 6)
	cat := ctx.TextSubtype("Cat")
	var cats []uuid.UUID
	for _, id := range looked {
		if c, ok := g.LookupCardForEffect(id); ok && c.IsCreature() && c.HasSubtype(cat) && !effects.IsToken(c) {
			cats = append(cats, id)
		}
	}
	if len(cats) == 0 {
		if len(looked) > 0 {
			if err := g.PutOnBottomInRandomOrderForEffect(player, game.ZoneLibrary, looked); err != nil {
				return err
			}
		}
		return theJoinerOfCatsLurrusToken(ctx)
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:     player,
		Source:      ctx.Source(),
		Question:    "The Joiner of Cats — you may put a Cat creature card from among them onto the battlefield tapped and attacking (the rest go to the bottom in a random order)",
		Destination: game.ChooseOntoBattlefieldTapped, // #8329
		Cards:       cats,
		Min:         0,
		Max:         1,
		LiveZone:    game.ZoneLibrary,
		ThenKey:     theJoinerOfCatsPicked,
		Carry:       looked,
		Asked:       game.NewAskedItem(item),
	})
	return nil
}

// theJoinerOfCatsLurrusToken is "create a token that's a tapped and
// attacking copy of Lurrus of the Dream-Den".
func theJoinerOfCatsLurrusToken(ctx *effects.Context) error {
	t, ok := game.CatalogTemplateForEffect(theJoinerOfCatsLurrus)
	if !ok {
		return nil
	}
	return effects.CreateTappedAttackingTokenCopyOf(ctx, t, "The Joiner of Cats")
}

// The keys below are on-disk identities: never renamed, never reused.

var theJoinerOfCatsPicked = effects.AskedPick("choose-cards/the-joiner-of-cats-cat", func(ctx *effects.Context, r game.CardsChosen) error {
	var picked uuid.UUID
	if len(r.Picked) > 0 {
		picked = r.Picked[0]
	}
	var rest []uuid.UUID
	for _, id := range r.Carry {
		if id != picked {
			rest = append(rest, id)
		}
	}
	if len(rest) > 0 {
		if err := ctx.Game.PutOnBottomInRandomOrderForEffect(ctx.Controller(), game.ZoneLibrary, rest); err != nil {
			return err
		}
	}
	if picked == uuid.Nil {
		return theJoinerOfCatsLurrusToken(ctx)
	}
	return effects.FinB11PutAttackingThen(ctx, picked, game.ZoneLibrary, "The Joiner of Cats", theJoinerOfCatsEntered, theJoinerOfCatsAttackPicked)
})

var theJoinerOfCatsAttackPicked = effects.OptionPickThen("option-pick/the-joiner-of-cats-attack", func(ctx *effects.Context, r game.OptionPicked) error {
	card, target, err := effects.FinB11PickedAttack(r)
	if err != nil {
		return nil
	}
	return effects.FinB11PutAttacking(ctx.Game, ctx.Controller(), card, game.ZoneLibrary, target, ctx.Tail(theJoinerOfCatsEntered))
})

// theJoinerOfCatsEntered is "if you don't put a card onto the battlefield
// this way": the Lurrus token when the Cat did not arrive.
var theJoinerOfCatsEntered = effects.EnteredTail("the-joiner-of-cats/entered", func(ctx *effects.Context, entered uuid.UUID, _ game.TailOutcome) error {
	if entered != uuid.Nil {
		return nil
	}
	return theJoinerOfCatsLurrusToken(ctx)
})
