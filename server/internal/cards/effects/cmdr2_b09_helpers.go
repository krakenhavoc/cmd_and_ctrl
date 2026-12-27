package effects

import (
	"errors"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cmdr2_b09_helpers.go — Commander wave 2, batches 9 and 10 (#5368).

// cmdr2B09FlorianLook is Florian, Voldaren Scion's postcombat clause:
// "look at the top X cards of your library, where X is the total amount of
// life your opponents lost this turn. Exile one of those cards and put the
// rest on the bottom of your library in a random order. You may play the
// exiled card this turn." X is counted as the trigger resolves; with X of
// zero, or an empty library, nothing is looked at. The exile is mandatory
// (a floor of one), so the player picks which card of the look they keep.
func Cmdr2B09FlorianLook(g *game.Game, item *game.StackItem) error {
	player := item.Controller
	x := OpponentLifeLostThisTurn(g, player)
	if x <= 0 {
		return nil
	}
	cards := g.LookAtTopOfLibraryForEffect(player, x)
	if len(cards) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  player,
		Source:   item.SourceCardID,
		Question: "Florian, Voldaren Scion — exile one of those cards (you may play it this turn); the rest go on the bottom in a random order",
		Cards:    cards,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneLibrary,
		ThenKey:  cmdr2B09FlorianExile,
		Carry:    cards,
	})
	return nil
}

// cmdr2B09FlorianExile is the answer: the picked card is exiled with a
// permission to play it this turn, and the rest still in the library go to
// the bottom in a random order. An on-disk key: never renamed, never reused.
var cmdr2B09FlorianExile = game.RegisterChooseCardsThen("choose-cards/cmdr2-b09-florian-exile", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	picked := r.Picked[0]
	var rest []uuid.UUID
	for _, id := range CardsStillInALibrary(g, r.Carry) {
		if id != picked {
			rest = append(rest, id)
		}
	}
	if err := g.ExileCardWithPermissionForEffect(picked, game.CastPermission{
		Player: r.Chooser,
		Label:  "Florian, Voldaren Scion — play the exiled card this turn",
	}); err != nil {
		return err
	}
	return g.PutOnBottomInRandomOrderForEffect(r.Chooser, game.ZoneLibrary, rest)
})

// cmdr2B09TimotharOffer is Timothar, Baron of Bats' trigger as it resolves:
// "you may pay {1} and exile it. If you do, create a 1/1 black Bat creature
// token with flying. It gains 'When this token deals combat damage to a
// player, sacrifice it and return the exiled card to the battlefield
// tapped.'" The dead Vampire must still be in a graveyard to be exiled, so
// a card that has already left is not offered.
func Cmdr2B09TimotharOffer(g *game.Game, item *game.StackItem) error {
	dead := item.Trigger.Event.CardID
	if z := g.FindCardZoneForEffect(dead); z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	return MayPay{
		Chooser:  item.Controller,
		Cost:     "{1}",
		Question: "Timothar, Baron of Bats — pay {1} and exile that Vampire card to create a 1/1 Bat?",
		Then:     cmdr2B09TimotharPaid,
		Carry:    []uuid.UUID{dead},
	}.Apply(NewContext(g, item))
}

// cmdr2B09TimotharPaid exiles the card once {1} is paid; the Bat is made in
// the exile's tail, only for a card that really reached exile ("if you do",
// CR 608.2c; a commander may go to the command zone instead, CR 903.9).
var cmdr2B09TimotharPaid = PayUnlessBranches("pay-unless/cmdr2-b09-timothar-exile",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		dead := r.Carry[0]
		return ExileTarget{Target: dead, ThenTail: WithCarry(ctx.ItemTail(cmdr2B09TimotharExiled), dead)}.Apply(ctx)
	}, nil)

// cmdr2B09TimotharExiled makes the Bat for an exiled card; its own tail
// links the card to the Bat and grants the Bat its trigger. An on-disk key:
// never renamed, never reused.
var cmdr2B09TimotharExiled = CardTail("cmdr2-b09-timothar/after-exile", func(ctx *Context, o game.TailOutcome) error {
	dead := TailCarry0(o)
	if len(o.IDs) != 1 {
		return nil
	}
	return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: ctx.Controller(),
		Source:     ctx.Source(),
		Groups: []game.TokenGroup{{
			Template: ctx.TextToken(TokenCard("1/1 black Bat with flying")),
			Count:    1,
		}},
	}, WithCarry(ctx.ItemTail(cmdr2B09TimotharBat), dead))
})

// cmdr2B09TimotharBat links the new Bat to the exiled card (CR 607.2a) and
// gives the Bat the combat-damage trigger. It gains it with no stated
// duration, so for as long as it is on the battlefield (CR 611.2a). An
// on-disk key: never renamed, never reused.
//
// A token replacement can make more than one token (Anointed Procession,
// Chatterfang), and "it gains" applies to each of them (the Timothar and
// Chatterfang rulings), so each gets the trigger and its own link: the
// exiled object in the token's Card.LinkedPermanent, which the snapshot and
// the last-known information carry. Card.ExiledWith names one object only,
// so it names the first token; it is what the table shows, and what a Bat
// made before the per-token link (#8895) is read by.
var cmdr2B09TimotharBat = CardTail("cmdr2-b09-timothar/bat", func(ctx *Context, o game.TailOutcome) error {
	dead := TailCarry0(o)
	if dead == uuid.Nil {
		return nil
	}
	exiled := game.ObjectRef{ID: dead, Epoch: ctx.Game.ObjectEpochForEffect(dead)}
	shown := false
	for _, bat := range o.IDs {
		ref, ok := ctx.Game.PermanentRefForEffect(bat)
		if !ok {
			continue
		}
		if !shown {
			ctx.Game.RelinkExiledWithForEffect(dead, game.PermissionCardRef(ref))
			shown = true
		}
		ctx.Game.SetLinkedPermanentForEffect(bat, exiled)
		if err := (GrantAbilitiesFor{
			Target:   bat,
			Keys:     []string{Cmdr2B09TimotharBatKey},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), bat),
			Label:    "Timothar, Baron of Bats — the Bat returns the exiled card",
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})

// cmdr2B09TimotharBatKey is the granted ability's bundle key.
const Cmdr2B09TimotharBatKey = "timothar-baron-of-bats/bat-returns"

// cmdr2B09BatReturnsTheCard is the Bat's granted effect: "sacrifice it and
// return the exiled card to the battlefield tapped". The card is read off
// the link first (the Bat is gone after the sacrifice), then the Bat is
// sacrificed, then the card returns tapped under the Bat controller's
// control (CR 110.2a); with no linked card in exile (another Bat returned
// it, say) only the sacrifice happens.
func Cmdr2B09BatReturnsTheCard(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	cards := cmdr2B09BatsExiledCard(g, item)
	if OnBattlefield(g, item.SourceCardID) {
		if err := (SacrificePermanent{Target: item.SourceCardID}).Apply(ctx); err != nil {
			return err
		}
	}
	for _, id := range cards {
		if err := (ReturnFromExile{Target: id, Controller: ctx.Controller(), Tapped: true}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

// cmdr2B09BatsExiledCard is "the exiled card" of the Bat whose trigger
// `item` is: the object its link names, while that object is still in exile
// (a card that left exile and came back is a new one, CR 400.7). The link is
// read off the Bat as it last existed when it has left (CR 608.2h). A Bat
// with no link was made by a binary from before #8895, and its card names it
// in Card.ExiledWith instead.
func cmdr2B09BatsExiledCard(g *game.Game, item *game.StackItem) []uuid.UUID {
	ref, ok := g.SourceObjectForEffect(item)
	if !ok {
		return nil
	}
	if info, ok := g.PermanentForEffect(ref); ok && info.LinkedPermanent != nil {
		link := *info.LinkedPermanent
		if z := g.FindCardZoneForEffect(link.ID); z == nil || z.Kind != game.ZoneExile || g.ObjectEpochForEffect(link.ID) != link.Epoch {
			return nil
		}
		return []uuid.UUID{link.ID}
	}
	var cards []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		cards = append(cards, c.InstanceID)
	}
	return cards
}

// cmdr2B09ReturnTheEventCardUnderYourControl is "return that card to the
// battlefield under your control" for a trigger whose event names the card
// (Kaya's Ghostform, Athreos, Shroud-Veiled): the card that left the
// battlefield returns as a new object (CR 400.7) under the trigger's
// controller, and a card that has since left its zone is "nothing to
// return".
func Cmdr2B09ReturnTheEventCardUnderYourControl(g *game.Game, item *game.StackItem) error {
	_, err := g.ReturnToBattlefieldForEffect(item.Trigger.Event.CardID, item.Controller, false)
	if errors.Is(err, game.ErrCardNotFound) {
		return nil
	}
	return err
}

// cmdr2B09DrawForEachCounterOnIt is "draw a card for each +1/+1 counter on
// it" when the source has left the battlefield (Toothy, Imaginary Friend,
// Bloodtracker): it counts the +1/+1 counters the permanent had as it left
// (last-known information, CR 608.2h).
func Cmdr2B09DrawForEachCounterOnIt(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	info, ok := ctx.SourcePermanent()
	if !ok {
		return nil
	}
	return DrawCards{Player: item.Controller, N: info.Counters[game.CounterPlusOne]}.Apply(ctx)
}
