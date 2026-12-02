package effects

import (
	"strconv"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d011_helpers.go — Odyssey, gap batch d011 (#5613).

// OldD011ItsFlashbackCost passes on a spell cast for its flashback cost
// (CostQuery.AltFlashback): Catalyst Stone's "Flashback costs".
func OldD011ItsFlashbackCost() CostPredicate {
	return func(q game.CostQuery) bool { return q.AltFlashback }
}

// OldD011EnchantmentCardsInAllGraveyards counts the enchantment cards in every
// graveyard (Cantivore's characteristic-defining ability).
func OldD011EnchantmentCardsInAllGraveyards(g *game.Game) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.IsEnchantment() {
				n++
			}
		}
	}
	return n
}

// OldD011CabalShrineDiscard is "that player discards X cards, where X is the
// number of cards in all graveyards with the same name as that spell", counted
// as the trigger resolves, before the spell does.
func OldD011CabalShrineDiscard(g *game.Game, item *game.StackItem) error {
	ev := item.Trigger.Event
	spell, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || ev.Actor == uuid.Nil {
		return nil
	}
	return DiscardCards{Player: ev.Actor, N: OldB560CardsNamedInEachGraveyard(g, spell.Name)}.Apply(NewContext(g, item))
}

// OldD011CephalidShrineCost is the payment of Cephalid Shrine: {X}, X being the
// number of cards in all graveyards with the spell's name.
func OldD011CephalidShrineCost(g *game.Game, spell game.Card) string {
	return "{" + strconv.Itoa(OldB560CardsNamedInEachGraveyard(g, spell.Name)) + "}"
}

// OldD011BurningSandsSacrifice is "that creature's controller sacrifices a land
// of their choice": the player it died under (CR 603.10a), who picks the land.
func OldD011BurningSandsSacrifice(g *game.Game, item *game.StackItem) error {
	ev := item.Trigger.Event
	c, ok := DiedCreature(ev, g)
	if !ok {
		return nil
	}
	g.PlayerSacrificesForEffect(item.SourceCardID, LeftUnderControlOf(ev, c), SacrificeSpec("a land", Land()), "Burning Sands — sacrifice a land")
	return nil
}

// OldD011ExileTwoFromYourGraveyard is "exile two cards from your graveyard" as an
// effect: its controller chooses which two (all of them if they have two or
// fewer).
func OldD011ExileTwoFromYourGraveyard(g *game.Game, item *game.StackItem) error {
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Graveyard == nil || p.Graveyard.Size() == 0 {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		ids = append(ids, c.InstanceID)
	}
	if len(ids) <= 2 {
		return g.ExileCardsKeyedForEffect(ids, game.KeyedTail{})
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Exile two cards from your graveyard",
		Cards:    ids,
		Min:      2,
		Max:      2,
		ThenKey:  oldD011ExilePicked,
		LiveZone: game.ZoneGraveyard,
	})
	return nil
}

// oldD011ExilePicked exiles the picked cards. An on-disk key.
var oldD011ExilePicked = game.RegisterChooseCardsThen("choose-cards/old-d011-exile-picked", func(g *game.Game, r game.CardsChosen) error {
	return g.ExileCardsKeyedForEffect(r.Picked, game.KeyedTail{})
})

// OldD011BloodcurdlerGrant is Bloodcurdler's threshold ability: the grant (an
// end-step trigger that exiles two cards from your graveyard) and the static
// that gives it to the creature itself while there are seven or more cards in
// your graveyard.
func OldD011BloodcurdlerGrant() (AbilityGrant, game.StaticAbility) {
	const key = "bloodcurdler/threshold-end-step"
	const text = "At the beginning of your end step, exile two cards from your graveyard."
	grant := AbilityGrant{
		Key: key,
		Triggered: []game.TriggeredAbility{
			AtYourEndStep("Bloodcurdler — exile two cards from your graveyard", OldD011ExileTwoFromYourGraveyard),
		},
		Text: text,
	}
	static := Labelled(GrantAbilities(func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.InstanceID == source.InstanceID && FraThresholdMet(g, source.Controller)
	}, key), "Threshold — As long as there are seven or more cards in your graveyard, this creature has \""+text+"\"")
	return grant, static
}
