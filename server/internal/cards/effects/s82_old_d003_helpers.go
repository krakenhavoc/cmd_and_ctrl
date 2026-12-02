package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d003_helpers.go — S82 gap batch d003 (Torment, #5612).

// S82OldD003SpellTargetsACreatureYouControl is the clause "target spell that
// targets a creature you control" (Hydromorph Guardian, Hydromorph Gull): the
// candidate is a spell on the stack with at least one target that is a creature
// on the battlefield the chooser controls, as it stands now (CR 115.1). A
// player does not count, and neither does a creature that has left.
func S82OldD003SpellTargetsACreatureYouControl(g *game.Game, chooser uuid.UUID, c game.Card) bool {
	item := g.StackItemForEffect(c.InstanceID)
	if item == nil || item.Kind != game.StackItemSpell {
		return false
	}
	for _, t := range item.Targets {
		if t.Kind != game.TargetCard {
			continue
		}
		if z := g.FindCardZoneForEffect(t.ID); z == nil || z.Kind != game.ZoneBattlefield {
			continue
		}
		if tc, ok := g.LookupCardForEffect(t.ID); ok && tc.IsCreature() && tc.Controller == chooser {
			return true
		}
	}
	return false
}

// S82OldD003FalseMemories is "Mill seven cards. At the beginning of the next end
// step, exile seven cards from your graveyard."
func S82OldD003FalseMemories(_ *game.StackItem, ctx *Context) error {
	if err := (MillCards{N: 7}).Apply(ctx); err != nil {
		return err
	}
	return ScheduleDelayedTrigger{
		Label: "False Memories — exile seven cards from your graveyard",
		Body:  s82OldD003FalseMemoriesBody,
	}.Apply(ctx)
}

// s82OldD003FalseMemoriesBody is the delayed trigger: its controller picks seven
// cards from their graveyard as it resolves (all of them when it holds seven or
// fewer) and they are exiled. An on-disk key.
var s82OldD003FalseMemoriesBody = game.SimpleDelayedBody("s82-old-d003/false-memories-exile-seven",
	func(g *game.Game, item *game.StackItem) error {
		p := g.PlayerByIDForEffect(item.Controller)
		if p == nil || p.Graveyard == nil || p.Graveyard.Size() == 0 {
			return nil
		}
		ids := make([]uuid.UUID, 0, p.Graveyard.Size())
		for _, c := range p.Graveyard.Cards {
			ids = append(ids, c.InstanceID)
		}
		if len(ids) <= 7 {
			return g.ExileCardsKeyedForEffect(ids, game.KeyedTail{})
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    item.Controller,
			FromPlayer: item.Controller,
			Source:     item.SourceCardID,
			Question:   "False Memories — exile seven cards from your graveyard",
			Cards:      ids,
			Min:        7,
			Max:        7,
			LiveZone:   game.ZoneGraveyard,
			ThenKey:    s82OldD003FalseMemoriesExiled,
			Asked:      game.NewAskedItem(item),
		})
		return nil
	})

// s82OldD003FalseMemoriesExiled is the pick answered: exile the seven. An
// on-disk key: never renamed, never reused.
var s82OldD003FalseMemoriesExiled = AskedPick("choose-cards/s82-old-d003-false-memories-exile", func(ctx *Context, r game.CardsChosen) error {
	return ctx.Game.ExileCardsKeyedForEffect(r.Picked, game.KeyedTail{})
})

// S82OldD003FlamingGambit is "Flaming Gambit deals X damage to target player or
// planeswalker. That player or that planeswalker's controller may choose a
// creature they control and have Flaming Gambit deal that damage to it instead."
// The player (or the planeswalker's controller) is asked as the spell resolves;
// naming nothing, or controlling no creature, leaves the damage on the target.
func S82OldD003FlamingGambit(_ *game.StackItem, ctx *Context) error {
	var target game.TargetRef
	found := false
	for _, t := range ctx.LegalTargets() {
		target, found = t, true
		break
	}
	x := ctx.X()
	if !found || x <= 0 {
		return nil
	}
	chooser := target.ID
	if target.Kind == game.TargetCard {
		c, ok := ctx.Game.LookupCardForEffect(target.ID)
		if !ok {
			return nil
		}
		chooser = c.Controller
	}
	var creatures []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.Controller == chooser {
			creatures = append(creatures, c.InstanceID)
		}
	}
	if p := ctx.Game.PlayerByIDForEffect(chooser); p == nil || p.Eliminated || len(creatures) == 0 {
		return DealDamage{Source: ctx.Source(), Target: target.ID, Amount: x}.Apply(ctx)
	}
	return RevealPick{
		Player:   chooser,
		Owner:    chooser,
		Question: "Flaming Gambit — choose a creature you control to be dealt the damage instead, or none",
		Cards:    creatures,
		Min:      0,
		Max:      1,
		Keyed:    s82OldD003GambitPicked,
		Nums:     []int{x},
	}.Apply(ctx)
}

// s82OldD003GambitPicked is the answer: a creature named takes the damage
// instead of the target. An on-disk key.
var s82OldD003GambitPicked = RegisterRevealPick("choose-cards/s82-old-d003-flaming-gambit", func(ctx *Context, picked, _ []uuid.UUID, nums []int) error {
	if len(nums) == 0 {
		return nil
	}
	dest := uuid.Nil
	if len(picked) > 0 {
		dest = picked[0]
	} else {
		for _, t := range ctx.Item.Targets {
			dest = t.ID
			break
		}
	}
	if dest == uuid.Nil {
		return nil
	}
	return DealDamage{Source: ctx.Source(), Target: dest, Amount: nums[0]}.Apply(ctx)
})

// S82OldD003GrantsUntilEOT is "<this> gains <keywords> until end of turn" for
// several keywords as one layer 6 effect on the ability's own source.
func S82OldD003GrantsUntilEOT(label string, keywords ...string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return UntilEndOfTurn(NewContext(g, item), item.SourceCardID, nil, label, game.AddKeywordsMod(keywords...))
	}
}

// S82OldD003AssignsAsThoughUnblockedUntilEOT is Gurzigost's "You may have this
// creature assign its combat damage this turn as though it weren't blocked": the
// layer 6 grant (CR 510.1c), whose "may" is asked as the damage is assigned.
func S82OldD003AssignsAsThoughUnblockedUntilEOT(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		return UntilEndOfTurn(NewContext(g, item), item.SourceCardID, nil, label, game.AssignsAsThoughUnblockedMod())
	}
}

// S82OldD003ProtectionFromTheChosenColor is Floating Shield's "Sacrifice this
// Aura: Target creature gains protection from the chosen color until end of
// turn": the color is the one the Aura had as it last existed (CR 608.2h), since
// the sacrifice is its cost.
func S82OldD003ProtectionFromTheChosenColor(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	info, ok := g.LastKnownPermanentForEffect(item.SourceCardID)
	if !ok || info.ChosenColor == "" {
		return nil
	}
	id := FirstLegalBattlefieldTarget(ctx)
	if id == uuid.Nil {
		return nil
	}
	token := game.ProtectionFromColor(info.ChosenColor)
	if token == "" {
		return nil
	}
	return GrantKeywordUntilEOT{Target: id, Keywords: []string{token}, Label: "Floating Shield — " + token}.Apply(ctx)
}

// S82OldD003HypnoxExile is Hypnox's enters ability: if it was cast from its
// controller's hand, every card in the target opponent's hand is exiled, each
// linked to this object (CR 607.2a) so the leaves trigger can return them.
func S82OldD003HypnoxExile(g *game.Game, item *game.StackItem) error {
	if !B30CastFromHand(g, item.SourceCardID) {
		return nil
	}
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetPlayer {
			continue
		}
		p := g.PlayerByIDForEffect(t.ID)
		if p == nil || p.Hand == nil {
			return nil
		}
		ids := make([]uuid.UUID, 0, p.Hand.Size())
		for _, c := range p.Hand.Cards {
			ids = append(ids, c.InstanceID)
		}
		for _, id := range ids {
			if err := (ExileTarget{Target: id, Linked: true}).Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}
	return nil
}
