package effects

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f116_helpers.go — S82 GAP7 batch f116 (#6479): perpetual changes
// (seam S7-04), the Alchemy: Jumpstart 2021 and Historic Horizons cards.

// Gap7F116ChooseInHand is "choose a <kind> card in your hand. It
// perpetually <does something>": the controller picks one matching card in
// their hand as the ability resolves (a choice, not a target, hidden from
// the table) and `apply` changes it. A hand with no matching card asks
// nothing. `key` is the pick's on-disk identity ("choose-cards/<card>-<what>"):
// never renamed, never reused. Call it from the card's init, once.
func Gap7F116ChooseInHand(key, question string, match func(c game.Card) bool, apply func(g *game.Game, id uuid.UUID) error) Effect {
	then := game.RegisterChooseCardsThen(key, func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return apply(g, r.Picked[0])
	})
	return func(g *game.Game, item *game.StackItem) error {
		var ids []uuid.UUID
		if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if match(c) {
					ids = append(ids, c.InstanceID)
				}
			}
		}
		if len(ids) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   question,
			Cards:      ids,
			Min:        1,
			Max:        1,
			ThenKey:    then,
			LiveZone:   game.ZoneHand,
		})
		return nil
	}
}

// Gap7F116WhenThisEntersChooseCreatureGainsKeyword is the whole of Leonin
// Sanctifier, Mentor of Evos Isle, Plaguecrafter's Familiar and Reckless
// Ringleader: "When this creature enters, choose a creature card in your
// hand. It perpetually gains <keyword>."
func Gap7F116WhenThisEntersChooseCreatureGainsKeyword(name, key, keyword string) game.TriggeredAbility {
	label := name + " — choose a creature card in your hand; it perpetually gains " + keyword
	return WhenThisEnters(label, Gap7F116ChooseInHand(key, label,
		func(c game.Card) bool { return c.IsCreature() },
		func(g *game.Game, id uuid.UUID) error { return g.GainKeywordPerpetuallyForEffect(id, keyword) }))
}

// Gap7F116MayChooseInHand is Gap7F116ChooseInHand for "you may choose": the
// pick has a minimum of none, so the player may decline.
func Gap7F116MayChooseInHand(key, question string, match func(c game.Card) bool, apply func(g *game.Game, id uuid.UUID) error) Effect {
	then := game.RegisterChooseCardsThen(key, func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return apply(g, r.Picked[0])
	})
	return func(g *game.Game, item *game.StackItem) error {
		var ids []uuid.UUID
		if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if match(c) {
					ids = append(ids, c.InstanceID)
				}
			}
		}
		if len(ids) == 0 {
			return nil
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   question,
			Cards:      ids,
			Min:        0,
			Max:        1,
			ThenKey:    then,
			LiveZone:   game.ZoneHand,
		})
		return nil
	}
}

var gap7F116LongtuskChoose = Gap7F116MayChooseInHand("choose-cards/gap7-f116-longtusk-stalker-pump",
	"Longtusk Stalker — you may choose a creature card in your hand; it perpetually gets +1/+0",
	func(c game.Card) bool { return c.IsCreature() },
	func(g *game.Game, id uuid.UUID) error {
		return g.PerpetuallyModifyForEffect(id, "Longtusk Stalker", game.ModifyPTMod(1, 0))
	})

// Gap7F116LongtuskGrow is Longtusk Stalker's energy ability: this creature
// perpetually gets +1/+0, then its controller may choose a creature card in
// their hand, which perpetually gets +1/+0 too.
func Gap7F116LongtuskGrow(g *game.Game, item *game.StackItem) error {
	if err := (PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(1, 0)}}).Apply(NewContext(g, item)); err != nil {
		return err
	}
	return gap7F116LongtuskChoose(g, item)
}

// Gap7F116ManagorgerFlame is Managorger Phoenix's trigger body.
func Gap7F116ManagorgerFlame(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	id := item.SourceCardID
	z := g.FindCardZoneForEffect(id)
	if z == nil || z.Kind != game.ZoneGraveyard || item.Trigger == nil {
		return nil
	}
	// CR 400.7: still the object that was in the graveyard as it triggered.
	if c, ok := g.LookupCardForEffect(id); !ok || (item.SourceObject.ID == id && c.ObjectEpoch != item.SourceObject.Epoch) {
		return nil
	}
	spell, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	n := strings.Count(spell.ManaCost, "{R}")
	then := ctx.ItemTail(gap7F116ManagorgerCheck)
	if n == 0 {
		return then.RunTold(g, []uuid.UUID{id}, 0)
	}
	return g.AddCounterByKeyedForEffect(item.Controller, id, "flame", n, then)
}

// gap7F116ManagorgerCheck is the rest of Managorger Phoenix's ability once
// its flame counters have landed: with five or more, it returns to the
// battlefield and perpetually gets +1/+1. An on-disk key: never renamed,
// never reused.
var gap7F116ManagorgerCheck = CardTail("tail/gap7-f116-managorger-phoenix-return", func(ctx *Context, _ game.TailOutcome) error {
	id := ctx.Source()
	z := ctx.Game.FindCardZoneForEffect(id)
	if z == nil || z.Kind != game.ZoneGraveyard {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(id)
	if !ok || c.Counters["flame"] < 5 {
		return nil
	}
	// CR 122.2: the counters cease to exist as the card leaves the graveyard.
	if err := (AddCounter{Target: id, Kind: "flame", N: -c.Counters["flame"]}).Apply(ctx); err != nil {
		return err
	}
	if err := (ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
		return err
	}
	return PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1))
})

// Gap7F116FreyaliseUntap is Freyalise's +1: untap up to one target Elf; that
// Elf and a random Elf creature card in your hand perpetually get +1/+1.
func Gap7F116FreyaliseUntap(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (UntapTarget{Target: t.ID}).Apply(ctx); err != nil {
			return err
		}
		if err := PerpetuallyModifyCard(ctx, t.ID, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
	}
	var elves []uuid.UUID
	if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.IsCreature() && c.HasSubtype("Elf") {
				elves = append(elves, c.InstanceID)
			}
		}
	}
	if len(elves) == 0 {
		return nil
	}
	for _, id := range g.ChooseAtRandomForEffect(RandomDraw(ctx), elves, 1) {
		if err := PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
	}
	return nil
}
