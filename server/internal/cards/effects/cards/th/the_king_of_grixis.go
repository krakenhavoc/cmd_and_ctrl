package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The King of Grixis — {3}{U}{B}{R} Legendary Creature — Human Noble 7/7
// (Unknown Event, GAP9 batch h002, #6479):
//
//	"Attacking creatures you control have deathtouch.
//	 Whenever one or more other creatures you control deal combat damage to
//	 a player, sacrifice one of them. You may cast a Grixis spell from your
//	 hand without paying its mana cost. If you don't, choose a random Grixis
//	 card and create a copy of it. You may cast the copy without paying its
//	 mana cost. (A Grixis spell is exactly blue, black, and red.)
//	 Partner—King and Queen (You can have two commanders if they both have
//	 this ability)"
//
// The static is AttackingCreaturesHave's layer-6 deathtouch, the King
// included while it attacks. The trigger is one per player the King's
// other creatures connect with in a combat damage step (CR 603.2c); "one of
// them" is a creature of that batch (Event.Batch, Descendants' Fury's
// reading) still on the battlefield under its controller's control, chosen
// as the trigger resolves and sacrificed (none left: nothing is sacrificed,
// and the rest still happens). Then a free cast from the hand during the
// resolution (CR 608.2g) of a spell that is exactly blue, black and red
// (PermissionFilter.ColorsExactly, judged on the face cast, CR 105.2); if
// nothing is cast, one catalog card that is exactly those colours is chosen
// at random (the owner's Q2 a: the C2 catalog is the pool, S8-03), a copy of
// it is made outside the game (CR 707.13) and its free cast is offered
// during the resolution; a copy not cast ceases to exist (CR 707.10a).
// Partner—King and Queen is a deck-construction rule the deck checker reads
// off the oracle text (CR 702.124i).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0099011e-af71-41cf-9faa-f43d651a4b23",
		Name:         "The King of Grixis",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.AttackingCreaturesHave("Attacking creatures you control have deathtouch.", nil, "deathtouch"),
		},
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatchPerPlayer(effects.OnCombatDamage(
				func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return ev.Source != source.InstanceID && effects.CombatDamageToPlayerBy(ev, source.Controller, g)
				},
				"The King of Grixis — sacrifice one of them; you may cast a Grixis spell from your hand free, or else cast a copy of a random Grixis card free",
				theKingOfGrixisSacrifice)),
		},
	})
}

// theKingOfGrixisSacrifice asks which creature of the batch to sacrifice,
// then goes on to the cast. With none left it goes straight on.
func theKingOfGrixisSacrifice(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ev := item.Trigger.Event
	var candidates []uuid.UUID
	seen := map[uuid.UUID]bool{}
	for _, prior := range g.Events {
		if prior.Batch != ev.Batch || prior.Kind != game.EventDealDamage || !prior.Combat ||
			prior.Amount <= 0 || prior.Target != ev.Target || seen[prior.Source] || prior.Source == item.SourceCardID {
			continue
		}
		seen[prior.Source] = true
		c, ok := g.LookupCardForEffect(prior.Source)
		if ok && c.IsCreature() && c.Controller == item.Controller && g.Battlefield.Contains(prior.Source) && !effects.MovedSince(g, prior.Source, prior.Seq) &&
			!g.CantBeSacrificedForEffect(prior.Source) {
			candidates = append(candidates, prior.Source)
		}
	}
	ctx := effects.NewContext(g, item)
	if len(candidates) == 0 {
		return theKingOfGrixisOfferCast(g, item.Controller, ctx.Source())
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: item.Controller,
		Source:     ctx.Source(),
		Question:   "The King of Grixis — sacrifice one of the creatures that dealt combat damage",
		Cards:      candidates,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneBattlefield,
		ThenKey:    theKingOfGrixisSacrificePicked,
	})
	return nil
}

// theKingOfGrixisSacrificePicked sacrifices the pick, then offers the cast.
// An on-disk key: never renamed, never reused.
var theKingOfGrixisSacrificePicked = game.RegisterChooseCardsThen("choose-cards/the-king-of-grixis-sacrifice",
	func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return theKingOfGrixisOfferCast(g, r.Chooser, r.Source)
		}
		return g.SacrificeAllKeyedForEffect(uuid.Nil, r.Picked, game.KeyedTail{
			Ref: theKingOfGrixisSacrificed, Player: r.Chooser, Source: r.Source,
		})
	})

// theKingOfGrixisSacrificed runs once the sacrifice is done, whatever it
// moved. An on-disk key.
var theKingOfGrixisSacrificed = effects.CardTail("then/the-king-of-grixis-sacrificed", func(ctx *effects.Context, o game.TailOutcome) error {
	return theKingOfGrixisOfferCast(ctx.Game, o.Tail.Player, o.Tail.Source)
})

// theKingOfGrixisSpell is "a Grixis spell".
var theKingOfGrixisSpell = effects.FreeCastSpell{Filter: game.PermissionFilter{ColorsExactly: "UBR"}}

// theKingOfGrixisOfferCast is "You may cast a Grixis spell from your hand
// without paying its mana cost. If you don't, …": the resolution_cast
// prompt over the hand's Grixis spells, its tail the random copy. With no
// such card in the hand nothing can be cast, so the copy follows at once.
func theKingOfGrixisOfferCast(g *game.Game, you, source uuid.UUID) error {
	perm := theKingOfGrixisSpell.On(g.FreeCastFromHandPermission(you, source, "The King of Grixis"))
	candidates := effects.FreeCastCandidates(g, &perm, effects.AllHandCardIDs(g, you))
	if len(candidates) > 0 && g.OfferResolutionCastForEffect(game.ResolutionCastOffer{
		Chooser:      you,
		Source:       source,
		Reason:       "The King of Grixis",
		Cards:        candidates,
		Permission:   &perm,
		Keyword:      game.MayCastKeywordHandCast,
		AcceptLabel:  "Cast it free",
		DeclineLabel: "Keep it in your hand",
		Then:         theKingOfGrixisIfNotCast,
		Carry:        candidates,
	}) {
		return nil
	}
	return theKingOfGrixisCopyRandom(g, you, source)
}

// theKingOfGrixisIfNotCast is "If you don't": the offer's tail, told the
// cards that were cast. An on-disk key, never renamed.
var theKingOfGrixisIfNotCast = game.RegisterChooseCardsThen("resolution-cast/the-king-of-grixis-if-not-cast",
	func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) > 0 {
			return nil
		}
		return theKingOfGrixisCopyRandom(g, r.Chooser, r.Source)
	})

// theKingOfGrixisCopyRandom is "choose a random Grixis card and create a
// copy of it. You may cast the copy without paying its mana cost."
func theKingOfGrixisCopyRandom(g *game.Game, you, source uuid.UUID) error {
	t, ok := g.RandomCatalogCardForEffect(game.RandomDraw{Player: you, Source: source},
		game.CatalogCardFilter{Colors: []string{"U", "B", "R"}, HasColors: true})
	if !ok {
		return nil
	}
	g.CopyCatalogCardsAndOfferCastForEffect(game.CardCopyOffer{
		Player:           you,
		Source:           source,
		SourceName:       "The King of Grixis",
		Timing:           game.TimingFlash,
		Cost:             "{0}",
		DuringResolution: true,
	}, []game.Card{t})
	return nil
}
