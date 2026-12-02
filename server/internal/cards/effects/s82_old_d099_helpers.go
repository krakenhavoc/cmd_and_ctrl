package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d099_helpers.go — helpers shared by the cards of gap batch d099
// (Time Spiral, #5596).

// RestoreBalanceSteps is Restore Balance's text in printed order: lands, then
// creatures, then cards in hand ("Players sacrifice creatures and discard cards
// the same way"), each balanced to the player who has the fewest as the step
// begins. It is Balance's step (balanceStep) in Restore Balance's order, which
// differs from Balance's own (lands, cards, creatures).
func RestoreBalanceSteps() []Applier {
	controlled := func(match func(game.Card) bool) func(*game.Game, uuid.UUID) int {
		return func(g *game.Game, player uuid.UUID) int { return CountControlled(g, player, match) }
	}
	return []Applier{
		balanceStep{label: "Restore Balance — sacrifice lands down to the fewest any player controls",
			count: controlled(game.Card.IsLand), spec: SacrificeSpec("a land", Land())},
		balanceStep{label: "Restore Balance — sacrifice creatures down to the fewest any player controls",
			count: controlled(game.Card.IsCreature), spec: SacrificeSpec("a creature", Creature())},
		balanceStep{label: "Restore Balance — discard cards down to the fewest any player holds", discard: true,
			count: CardsInHand},
	}
}

// ThatCreatureWasPutIntoYourGraveyardCondition is the delayed trigger's "when
// target creature is put into your graveyard from the battlefield": the one
// creature CondParams.Object names, as that object (CR 603.7c), that went to
// the graveyard of the delayed ability's controller (the owner's graveyard, CR
// 404.2). A creature that died into another player's graveyard does not fire it.
var ThatCreatureWasPutIntoYourGraveyardCondition = game.DelayedEachCondition("dies/that-creature-into-your-graveyard",
	func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, p game.EffectParams) []uuid.UUID {
		ids := ThatCreatureDied(ev, dt, g, p)
		if len(ids) == 0 || dt == nil {
			return nil
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || c.Owner != dt.Controller {
			return nil
		}
		return ids
	})

// SaffiReturnBody is Saffi Eriksdotter's fired trigger: the dead creature's
// card, if it is still in the graveyard it went to, returns to the battlefield
// (under its owner's control: nothing says otherwise). A token, or a card
// exiled in response, is not returned. An on-disk key: never renamed.
var SaffiReturnBody = game.DelayedBody("old-d099/saffi-return",
	func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
		ctx := NewContext(g, item)
		obj, ok := PayloadObject(ctx)
		if !ok {
			return nil
		}
		z := g.FindCardZoneForEffect(obj.ID)
		if z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		return ReturnFromGraveyard{Target: obj.ID, Dest: game.ZoneBattlefield}.Apply(ctx)
	})

// SarpadianEmpiresTokens maps each of Sarpadian Empires, Vol. VII's five
// as-enters options to the token it makes.
var SarpadianEmpiresTokens = []struct{ Option, Token string }{
	{"white Citizen", "1/1 white Citizen"},
	{"blue Camarid", "1/1 blue Camarid"},
	{"black Thrull", "1/1 black Thrull"},
	{"red Goblin", "1/1 red Goblin"},
	{"green Saproling", "1/1 green Saproling"},
}

// SarpadianEmpiresMakeToken is "Create a 1/1 creature token of the chosen color
// and type": the option chosen as the artifact entered, read as it last existed
// if it has left (CR 608.2h). No option chosen makes nothing.
func SarpadianEmpiresMakeToken(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	info, ok := g.PermanentForEffect(ref)
	if !ok {
		return nil
	}
	for _, t := range SarpadianEmpiresTokens {
		if t.Option == info.ChosenOption {
			return CreateToken{Controller: ctx.Controller(), Template: TokenCard(t.Token), N: 1}.Apply(ctx)
		}
	}
	return nil
}

// --- Sengir Nosferatu's Bat ----------------------------------------------

// PrintedSengirNosferatuBatToken is the 1/2 black Bat creature token with
// flying and "{1}{B}, Sacrifice this creature: Return an exiled card named
// Sengir Nosferatu to the battlefield under its owner's control." that Sengir
// Nosferatu makes (Time Spiral, #5596). Its slug is an on-disk identity: never
// renamed, never reused.
func PrintedSengirNosferatuBatToken() TokenTemplate {
	return TokenTemplate{
		Slug: "bat-sengir-nosferatu",
		Card: game.Card{
			Name:      "Bat",
			TypeLine:  "Token Creature — Bat",
			Power:     1,
			Toughness: 2,
			Colors:    []string{"B"},
			Keywords:  []string{"flying"},
		},
		Text: "Flying\n{1}{B}, Sacrifice this creature: Return an exiled card named Sengir Nosferatu to the battlefield under its owner's control.",
		Activated: []game.ActivatedAbilityShape{{
			Label:   "{1}{B}, Sacrifice this creature: Return an exiled card named Sengir Nosferatu to the battlefield under its owner's control",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    game.AbilityCost{Mana: "{1}{B}", SacrificeSelf: true},
			Effect:  SengirNosferatuBatReturn,
		}},
	}
}

// SengirNosferatuBatToken is the Bat's card value for CreateToken.
func SengirNosferatuBatToken() game.Card { return TokenFromCatalog(PrintedSengirNosferatuBatToken) }

// SengirNosferatuBatReturn is the Bat's ability as it resolves: one face-up
// exiled card named Sengir Nosferatu returns to the battlefield under its
// owner's control. With one such card there is no choice; with several, the
// ability's controller chooses. With none it does nothing (the cost is paid).
func SengirNosferatuBatReturn(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.Exile.Cards {
		if c.Name == "Sengir Nosferatu" && !c.FaceDown && !c.IsToken() {
			ids = append(ids, c.InstanceID)
		}
	}
	switch len(ids) {
	case 0:
		return nil
	case 1:
		return returnExiledToItsOwner(ctx, ids[0])
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Sengir Nosferatu's Bat — choose an exiled card named Sengir Nosferatu to return to the battlefield",
		Cards:    ids,
		Min:      1, Max: 1,
		Zone:    game.ZoneExile,
		ThenKey: sengirBatPick,
	})
	return nil
}

func returnExiledToItsOwner(ctx *Context, id uuid.UUID) error {
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	return PutCardsFromZoneTogether(ctx, game.ZoneExile, []uuid.UUID{id}, c.Owner, false)
}

// sengirBatPick is the controller's choice among several. An on-disk key:
// never renamed, never reused.
var sengirBatPick = AskedPick("choose-cards/sengir-nosferatu-bat-return", func(ctx *Context, r game.CardsChosen) error {
	for _, id := range r.Picked {
		return returnExiledToItsOwner(ctx, id)
	}
	return nil
})
