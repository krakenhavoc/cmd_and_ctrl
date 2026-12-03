package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f117_helpers.go — S82 GAP7 batch f117 (#6479): perpetual
// changes (seam S7-04), the last of the Alchemy: Jumpstart 2021 and
// Alchemy Horizons: Baldur's Gate / Bloomburrow cards.

// Gap7F117ChooseInHand is "choose a <kind> card in your hand. It
// perpetually <does something>": the controller picks one matching card in
// their hand as the ability resolves (a choice, not a target, hidden from
// the table) and `apply` changes it. A hand with no matching card asks
// nothing. `key` is the pick's on-disk identity: never renamed, never
// reused. Call it from the card's init, once.
func Gap7F117ChooseInHand(key, question string, match func(c game.Card) bool, apply func(g *game.Game, id uuid.UUID) error) Effect {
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

// Gap7F117LibraryCreaturesGrow is Bramblearmor Brawler's body: every creature
// card in your library perpetually gets +1/+1.
func Gap7F117LibraryCreaturesGrow(g *game.Game, item *game.StackItem) error {
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Library == nil {
		return nil
	}
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range p.Library.Cards {
		if c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
	}
	return nil
}

// Gap7F117LeafLeapGrow is Leaf-Leap Guide's trigger body: it and the creature
// that entered perpetually get +1/+1.
func Gap7F117LeafLeapGrow(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	if err := PerpetuallyModifyCard(ctx, ctx.Source(), game.ModifyPTMod(1, 1)); err != nil {
		return err
	}
	if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
		return nil
	}
	return PerpetuallyModifyCard(ctx, item.Trigger.Event.CardID, game.ModifyPTMod(1, 1))
}

// Gap7F117LizardEntered is "this creature or another Lizard you control
// enters": the source itself, or a Lizard that entered under your control.
func Gap7F117LizardEntered(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventETB {
		return false
	}
	if ev.CardID == source.InstanceID {
		return true
	}
	c, ok := EnteredUnderYourControl(ev, source, g, true)
	return ok && c.HasSubtypeWord("Lizard")
}

// Gap7F117LizardDied is "this creature or another Lizard you control dies".
func Gap7F117LizardDied(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	dead, ok := DiedCreature(ev, g)
	if !ok {
		return false
	}
	if ev.CardID == source.InstanceID {
		return true
	}
	return LeftUnderControlOf(ev, dead) == source.Controller && dead.HasSubtypeWord("Lizard")
}

// TargetOpponentLosesOneYouGainOne is "target opponent loses 1 life and you
// gain 1 life" (Psychomancer, Marshland Hordemaster).
func TargetOpponentLosesOneYouGainOne(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	t, ok := FirstLegalTarget(ctx)
	if !ok || t.Kind != game.TargetPlayer {
		return nil
	}
	if err := (GainLife{Player: t.ID, Amount: -1}).Apply(ctx); err != nil {
		return err
	}
	return GainLife{Amount: 1}.Apply(ctx)
}

// Gap7F117CollectorFoodify is Resourceful Collector's end-step body: a random
// non-Food permanent card in your graveyard perpetually becomes a Food
// artifact in addition to its other types and gains the bundle `grant`, and
// you may play it for as long as it's in your graveyard.
func Gap7F117CollectorFoodify(grant string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		p := g.PlayerByIDForEffect(item.Controller)
		if p == nil || p.Graveyard == nil {
			return nil
		}
		var ids []uuid.UUID
		for _, c := range p.Graveyard.Cards {
			if IsPermanentCard(c) && !c.HasSubtype("Food") {
				ids = append(ids, c.InstanceID)
			}
		}
		if len(ids) == 0 {
			return nil
		}
		picked := g.ChooseAtRandomForEffect(RandomDraw(ctx), ids, 1)
		if len(picked) == 0 {
			return nil
		}
		id := picked[0]
		if err := PerpetuallyModifyCard(ctx, id, game.AddTypesMod("Artifact"), game.AddSubtypesMod("Food"), game.GrantAbilitiesMod(grant)); err != nil {
			return err
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			return nil
		}
		g.GrantCastPermissionForEffect(game.CastPermission{
			Player:   item.Controller,
			Zone:     game.ZoneGraveyard,
			Cards:    []game.PermissionCardRef{{ID: id, Epoch: c.ObjectEpoch}},
			Source:   ctx.Source(),
			Label:    "Resourceful Collector — play it from your graveyard",
			Duration: game.WhileInZoneDuration(),
		})
		return nil
	}
}
