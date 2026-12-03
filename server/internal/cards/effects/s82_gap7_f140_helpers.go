package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f140_helpers.go — shared pieces for GAP7 batches f140 to f143,
// the specialized Alchemy: Baldur's Gate cards (S82, #6479, seams S7-03,
// S7-04, S7-07).

// WhenThisEntersOrSpecializes is "When this creature enters or specializes":
// one ability, two conditions (Lae'zel's specialized cards).
func WhenThisEntersOrSpecializes(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventETB, game.EventSpecialize}, Self, label, effect)
}

// WhenThisSpecializesOrAttacks is "Whenever this creature specializes or
// attacks": one ability, two conditions (Lukamina, Wolf Form).
func WhenThisSpecializesOrAttacks(label string, effect Effect) game.TriggeredAbility {
	return OnAny([]game.EventKind{game.EventSpecialize, game.EventAttack}, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return ev.CardID == source.InstanceID
	}, label, effect)
}

// WhenThisCardSpecializesFromAnyZone is "When this card specializes from any
// zone": the specialized card's trigger, working wherever the card was
// as it specialized (the battlefield, a hand, the graveyard, exile, the
// library or the command zone).
func WhenThisCardSpecializesFromAnyZone(label string, effect Effect) game.TriggeredAbility {
	t := WhenThisSpecializes(label, effect)
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard, game.ZoneHand, game.ZoneExile, game.ZoneLibrary, game.ZoneCommand}
	return t
}

// WhenThisCardSpecializesFromYourGraveyard is "When this card specializes
// from your graveyard": it works only from the graveyard (CR 113.6k).
func WhenThisCardSpecializesFromYourGraveyard(label string, effect Effect) game.TriggeredAbility {
	return InGraveyard(WhenThisSpecializes(label, effect))
}

// SeekNonlandPermanentMVAtMost is the seek quality "a nonland permanent
// card with mana value n or less".
func SeekNonlandPermanentMVAtMost(n int) func(c game.Card) bool {
	return func(c game.Card) bool {
		return !c.IsLand() && !c.HasCardType("instant") && !c.HasCardType("sorcery") && c.ManaValue() <= n
	}
}

// SeekNonlandPermanent is the seek quality "a nonland permanent card".
func SeekNonlandPermanent(c game.Card) bool {
	return !c.IsLand() && !c.HasCardType("instant") && !c.HasCardType("sorcery")
}

// SeekNonlandPermanentMVAtMost3 is Lae'zel, Blessed Warrior's whole effect:
// "seek a nonland permanent card with mana value 3 or less".
func SeekNonlandPermanentMVAtMost3(g *game.Game, item *game.StackItem) error {
	return Seek{N: 1, Match: SeekNonlandPermanentMVAtMost(3)}.Apply(NewContext(g, item))
}

// KarlachCantBlockBundle is the AbilityGrant a Karlach card registers in its
// Spec.Grants under its own key (grant keys are catalog-wide, ADR 0093):
// "This creature can't block."
func KarlachCantBlockBundle(key string) AbilityGrant {
	return AbilityGrant{
		Key:    key,
		Static: []game.StaticAbility{RestrictSelf(game.CantBlock)},
		Text:   "This creature can't block.",
	}
}

// KarlachReturnFromYourGraveyard is "return it from your graveyard to the
// battlefield. It perpetually gains 'This creature can't block.'": the
// card must still be in the graveyard it specialized in (CR 400.7). `key`
// is the card's own grant bundle (KarlachCantBlockBundle).
func KarlachReturnFromYourGraveyard(key string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		id := item.SourceCardID
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			return nil
		}
		ctx := NewContext(g, item)
		if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
			return err
		}
		return PerpetuallyModifyCard(ctx, id, game.GrantAbilitiesMod(key))
	}
}

// KarlachSeekSpellThenMayCastFree is "seek an instant or sorcery card with
// mana value 3 or less. Until end of turn, you may cast that card without
// paying its mana cost." The card goes to the hand; the permission is the
// ordinary free cast over it, with the card's own timing (a sorcery waits
// for an empty stack in a main phase) for the rest of the turn.
func KarlachSeekSpellThenMayCastFree(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ids := SeekPick(ctx, ctx.Controller(), func(c game.Card) bool {
		return (c.HasCardType("instant") || c.HasCardType("sorcery")) && c.ManaValue() <= 3
	}, 1)
	if len(ids) == 0 {
		return nil
	}
	return g.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, ctx.Tail(karlachSoughtSpell))
}

var karlachSoughtSpell = CardTail("then/s82-gap7-f140-karlach-sought-spell", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	name := ""
	if src, ok := ctx.Game.LookupCardForEffect(ctx.Source()); ok {
		name = src.Name
	}
	perm := ctx.Game.FreeCastFromHandPermission(ctx.Controller(), ctx.Source(), name)
	perm.LapseOnPass = ""
	perm.Timing = game.TimingNormal
	ctx.Game.GrantCastPermissionOverCardForEffect(o.IDs[0], perm)
	return nil
})

// KarlachZealotTokenAndTeam is "create a 2/2 white Knight creature token.
// Creatures you control get +1/+1 and gain haste until end of turn." The
// creatures are read after the token exists, so it is pumped too (CR 611.2c).
func KarlachZealotTokenAndTeam(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if err := (CreateToken{Template: TokenCard("2/2 white Knight"), N: 1}).Apply(ctx); err != nil {
		return err
	}
	return UntilEndOfTurn(ctx, uuid.Nil, And(Creature(), YouControl()),
		"Karlach, Tiefling Zealot — +1/+1 and haste", game.ModifyPTMod(1, 1), game.AddKeywordsMod("haste"))
}

// PerpetuallyPumpHandCreatures is "creature cards in your hand perpetually
// get +p/+t" (S7-04), over the cards in the hand as the ability resolves.
func PerpetuallyPumpHandCreatures(ctx *Context, power, toughness int) error {
	p := ctx.Game.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Hand == nil {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Hand.Cards {
		if c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(power, toughness)); err != nil {
			return err
		}
	}
	return nil
}

// LaezelPrimalPump is "other creatures you control and creature cards in
// your hand perpetually get +1/+1".
func LaezelPrimalPump(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.IsCreature() && c.InstanceID != ctx.Source() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
	}
	return PerpetuallyPumpHandCreatures(ctx, 1, 1)
}

// PutEveryLegalTargetCardFromGraveyardOntoBattlefield puts every target card
// still legal as the ability resolves onto the battlefield under the
// controller's control, together: "return up to two target creature cards ...
// from your graveyard to the battlefield" (Lae'zel, Callous Warrior) and
// "put any number of target creature cards ... onto the battlefield" (The
// Rise of Sozin).
func PutEveryLegalTargetCardFromGraveyardOntoBattlefield(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			ids = append(ids, t.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return PutCardsFromZoneTogether(ctx, game.ZoneGraveyard, ids, item.Controller, false)
}

// KlementKnowledgeSeek is "seek three nonland permanent cards. Choose one of
// those cards and shuffle the rest into your library": the cards go to the
// hand, the controller picks the one that stays (with one card sought it is
// that one), and the others go back to the library, which is then shuffled.
func KlementKnowledgeSeek(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ids := SeekPick(ctx, ctx.Controller(), SeekNonlandPermanent, 3)
	if len(ids) == 0 {
		return nil
	}
	return g.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), ids, ctx.Tail(klementKnowledgeSought))
}

var klementKnowledgeSought = CardTail("then/s82-gap7-f140-klement-knowledge-sought", func(ctx *Context, o game.TailOutcome) error {
	var inHand []uuid.UUID
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			inHand = append(inHand, id)
		}
	}
	if len(inHand) < 2 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Klement, Knowledge Acolyte — choose one of the sought cards; the rest are shuffled into your library",
		Cards:    inHand,
		Min:      1,
		Max:      1,
		Zone:     game.ZoneHand,
		ThenKey:  klementKnowledgePick,
		Carry:    inHand,
	})
	return nil
})

var klementKnowledgePick = game.RegisterChooseCardsThen("choose-cards/s82-gap7-f140-klement-knowledge-pick", func(g *game.Game, r game.CardsChosen) error {
	var rest []uuid.UUID
	for _, id := range r.Carry {
		if len(r.Picked) > 0 && id == r.Picked[0] {
			continue
		}
		if z := g.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneHand {
			rest = append(rest, id)
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return g.TuckCardsToLibraryKeyedForEffect(rest, game.TuckOptions{}, game.KeyedTail{
		Ref: klementKnowledgeShuffle, Player: r.Chooser, Source: r.Source,
	})
})

var klementKnowledgeShuffle = CardTail("then/s82-gap7-f140-klement-knowledge-shuffle", func(ctx *Context, _ game.TailOutcome) error {
	return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
})

// KlementLifeBoonText is the boon Klement, Life Acolyte gives.
const KlementLifeBoonText = "When you cast a creature spell, that creature enters with a lifelink counter on it."

// KlementLifeBoonTrigger is the boon's one ability: on resolution it marks
// the creature spell it watched with a lifelink counter, as Tenacious Pup's
// boon marks its three, so the counter rides the creature's entry.
func KlementLifeBoonTrigger() game.TriggeredAbility {
	const label = "Klement, Life Acolyte boon — that creature enters with a lifelink counter on it"
	t := On(game.EventCast, YouCast(Creature()), label, func(g *game.Game, item *game.StackItem) error {
		g.MarkSpellEntersWithCountersForEffect(item.Params.Object, game.PromisedCounter{
			Kind:       game.CounterLifelink,
			Count:      1,
			Source:     item.SourceCardID,
			SourceName: "Klement, Life Acolyte",
		})
		return nil
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Object = game.ObjectRef{ID: ev.CardID, Epoch: g.ObjectEpochForEffect(ev.CardID)}
		return item
	}
	return t
}
