package effects

import (
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f188_helpers.go — shared pieces of S82 GAP7 batches f188 and
// f189 (#6479), the Intensity cards (seam S7-14, intensity.go).

// IntensityAnthem is "<creatures you control matching match> get +X/+0,
// where X is <this card>'s intensity" (Minthara of the Absolute, Teysa
// of the Ghost Council): a layer 7c static read as the layer pass runs,
// so an intensify (which re-runs the pass) moves it at once.
func IntensityAnthem(label string, match func(target, source *game.Card) bool) game.StaticAbility {
	return game.StaticAbility{
		Label:    label,
		Layer:    game.Layer7PT,
		SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.IsCreature() && target.Controller == source.Controller && match(target, source)
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
			n, _ := game.IntensityOf(source)
			c.Power += n
		},
	}
}

// IntensityGreenMana is Runaway Growth's "adds an additional amount of {G}
// equal to this enchantment's intensity": n green mana, or nothing at 0.
func IntensityGreenMana(_ game.ManaProduced, source *game.Card, _ *game.Game) string {
	n, _ := game.IntensityOf(source)
	if n <= 0 {
		return ""
	}
	return strings.Repeat("{G}", n)
}

// F188ExileUntilYourNextUpkeep is "exile <this creature>. At the beginning
// of your next upkeep, return it to the battlefield under its owner's
// control. It gains haste." (Teysa of the Ghost Council, which says "you
// may" and "If you do", and Sundering Sentinel): the same permanent that
// triggered is exiled (CR 400.7), and only what reached exile is
// returned, at the beginning of the controller's next upkeep
// (ControllerTurnOnly, CR 603.7), under its owner's control as a new
// object with haste for as long as it stays (CR 611.2a). An intensity is
// the card's, so it comes back with it.
func F188ExileUntilYourNextUpkeep(g *game.Game, item *game.StackItem) error {
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	ctx := NewContext(g, item)
	return g.ExileCardsKeyedForEffect([]uuid.UUID{item.SourceCardID}, ctx.ItemTail(f188ScheduleReturn))
}

// f188ScheduleReturn schedules the return for what reached exile. An
// on-disk key: never renamed, never reused.
var f188ScheduleReturn = CardTail("s82-gap7-f188/exile-until-next-upkeep-schedule", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	name := ""
	if c, ok := ctx.Game.LookupCardForEffect(o.IDs[0]); ok {
		name = c.Name
	}
	return ScheduleDelayedTrigger{
		At:                 game.StepUpkeep,
		ControllerTurnOnly: true,
		Label:              name + " — return it to the battlefield under its owner's control; it gains haste",
		Cards:              o.IDs,
		Body:               f188Return,
	}.Apply(ctx)
})

// f188Return returns the exiled cards under their owners' control. An
// on-disk key.
var f188Return = game.SimpleDelayedBody("s82-gap7-f188/exile-until-next-upkeep-return", func(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	var ids []uuid.UUID
	for _, t := range item.Targets {
		if t.Kind == game.TargetCard && t.ID != uuid.Nil {
			ids = append(ids, t.ID)
		}
	}
	return ReturnFromExileTogether{Targets: ids, ThenTail: f188Haste}.Apply(ctx)
}).PinsCards(game.ZoneExile)

// f188Haste is "It gains haste": for as long as it stays. An on-disk key.
var f188Haste = CardTail("s82-gap7-f188/exile-until-next-upkeep-haste", func(ctx *Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		if !OnBattlefield(ctx.Game, id) {
			continue
		}
		if err := (ScopedEffectFor{
			Target:   id,
			Mods:     []game.Mod{game.AddKeywordsMod("haste")},
			Duration: ctx.Game.PinnedTo(game.IndefiniteDuration(), id),
			Label:    "Returned at the beginning of the upkeep — haste",
		}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
})

// F188HellionUpkeep is Great Desert Hellion's "At the beginning of your
// upkeep, sacrifice Great Desert Hellion unless you discard a card. If you
// discard a card this way, Great Desert Hellion intensifies by 1." Only
// the permanent that triggered is asked about (CR 400.7). An empty hand
// cannot discard, so it is sacrificed.
func F188HellionUpkeep(g *game.Game, item *game.StackItem) error {
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Eliminated {
		return nil
	}
	if p.Hand == nil || p.Hand.Size() == 0 {
		return SacrificePermanent{Target: item.SourceCardID}.Apply(NewContext(g, item))
	}
	return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   item.Controller,
		Source:   item.SourceCardID,
		N:        1,
		UpTo:     true,
		Question: "Great Desert Hellion — discard a card, or sacrifice it?",
		Asked:    game.NewAskedItem(item),
	}, f188HellionDiscardOrSacrifice, nil)
}

// f188HellionDiscardOrSacrifice is the answer: a card discarded keeps the
// Hellion and intensifies it; none sacrifices it. An on-disk key.
var f188HellionDiscardOrSacrifice = game.RegisterDiscardThen("choose-cards/s82-gap7-f188-hellion-discard-or-sacrifice", func(g *game.Game, r game.DiscardsDone) error {
	if r.Item == nil || !SourceIsStillThisPermanent(g, r.Item) {
		return nil
	}
	if len(r.Discarded.Cards()) > 0 {
		g.IntensifyForEffect("Great Desert Hellion", 1, r.Item.SourceCardID)
		return nil
	}
	return SacrificePermanent{Target: r.Item.SourceCardID}.Apply(NewContext(g, r.Item))
})

// F188HellionDiscardHand is the yes to Great Desert Hellion's "you may
// discard your hand. If you do, draw cards equal to Great Desert
// Hellion's intensity": an empty hand may be discarded, and the intensity
// is the card's wherever it went. An on-disk key.
var F188HellionDiscardHand = MayYes("confirm/s82-gap7-f188-hellion-discard-hand", func(ctx *Context, r game.ConfirmAnswer) error {
	if _, err := DiscardWholeHand(ctx.Game, r.Chooser); err != nil {
		return err
	}
	return DrawCards{Player: r.Chooser, N: SourceIntensity(ctx)}.Apply(ctx)
})

// F188JarsylCast is Jarsyl, Dark Age Scion's "you may cast a spell with
// mana value equal to Jarsyl's intensity from your graveyard without
// paying its mana cost. If you do, Jarsyl intensifies by 1." The cast is
// a grant over every card in the controller's graveyard with such a spell
// (judged face by face, a land never being one), spent by one cast and
// offered during the resolution (CR 608.2g); "If you do" is the grant's
// follow-up, which runs only when a spell is cast through it.
func F188JarsylCast(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	n := SourceIntensity(ctx)
	perm := AnySpell.WithManaValueAtLeast(n).WithManaValueAtMost(n).On(game.CastPermission{
		Player:      item.Controller,
		Zone:        game.ZoneGraveyard,
		Duration:    g.UntilEndOfTurnDuration(),
		Cost:        "{0}",
		AltCostKey:  game.AltCostKeyGrantedCost,
		Timing:      game.TimingFlash,
		CastOnly:    true,
		CastsLeft:   1,
		LapseOnPass: game.LapseStaysInHand,
		Source:      item.SourceCardID,
		SourceName:  "Jarsyl, Dark Age Scion",
		Label:       "Jarsyl, Dark Age Scion — cast a spell from your graveyard without paying its mana cost",
		FollowUp:    f188JarsylIntensifies,
	})
	ids := FreeCastCandidates(g, &perm, GraveyardCardIDs(ctx, item.Controller, func(game.Card) bool { return true }))
	if len(ids) == 0 {
		return nil
	}
	cards := make([]game.Card, 0, len(ids))
	for _, id := range ids {
		if c, ok := g.LookupCardForEffect(id); ok {
			cards = append(cards, c)
		}
	}
	g.GrantCastPermissionToCardsForEffect(perm, cards)
	OfferResolutionCastOver(g, item.Controller, item.SourceCardID, "Jarsyl, Dark Age Scion", game.MayCastKeywordFreeCast, DeclineLeaveInGraveyard, ids...)
	return nil
}

// f188JarsylIntensifies is "If you do, Jarsyl intensifies by 1": the card
// that granted the cast. An on-disk key.
var f188JarsylIntensifies = game.RegisterCastFollowUp("s82-gap7-f188/jarsyl-intensifies", func(g *game.Game, f game.CastFollowUp) error {
	g.IntensifyForEffect("Jarsyl, Dark Age Scion", 1, f.Source)
	return nil
})

// F189LegionsChantReturn is Legion's Chant's "Return any number of
// creature cards with total mana value X or less from your graveyard to
// the battlefield, where X is Legion's Chant's intensity." X is read as
// the spell resolves. The cards are chosen one at a time against what is
// left of X (each pick offers only the cards that still fit), which is
// every set the sentence allows, and they enter together once the player
// stops or nothing more fits.
func F189LegionsChantReturn(ctx *Context, x int) {
	f189LegionsChantAsk(ctx, x, nil)
}

func f189LegionsChantAsk(ctx *Context, budget int, picked []uuid.UUID) {
	controller := ctx.Controller()
	candidates := GraveyardCardIDs(ctx, controller, func(c game.Card) bool {
		return c.IsCreature() && c.ManaValue() <= budget
	})
	candidates = withoutIDs(candidates, picked)
	if len(candidates) == 0 {
		if len(picked) > 0 {
			_ = PutCardsFromZoneTogether(ctx, game.ZoneGraveyard, picked, controller, false)
		}
		return
	}
	asked := ctx.Item
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    controller,
		FromPlayer: controller,
		Source:     ctx.Source(),
		Question:   "Legion's Chant — return a creature card with mana value " + strconv.Itoa(budget) + " or less (choose none to stop)",
		Cards:      candidates,
		Min:        0,
		Max:        1,
		ThenKey:    f189LegionsChantPicked,
		Carry:      picked,
		CarryNums:  []int{budget},
		LiveZone:   game.ZoneGraveyard,
		Asked:      game.NewAskedItem(asked),
	})
}

// f189LegionsChantPicked is one pick: it spends the card's mana value and
// asks again, or, with none picked, returns what was chosen. An on-disk
// key. It is set by the registration below rather than by its own
// initializer, because the answer asks again under the same key and a
// self-referencing initializer is an initialization cycle.
var f189LegionsChantPicked game.ChooseCardsThen

var _ = registerF189LegionsChantPicked()

func registerF189LegionsChantPicked() bool {
	f189LegionsChantPicked = AskedPick("choose-cards/s82-gap7-f189-legions-chant-return", f189LegionsChantAnswered)
	return true
}

func f189LegionsChantAnswered(ctx *Context, r game.CardsChosen) error {
	picked := append([]uuid.UUID(nil), r.Carry...)
	budget := 0
	if len(r.Nums) > 0 {
		budget = r.Nums[0]
	}
	if len(r.Picked) == 0 {
		if len(picked) > 0 {
			return PutCardsFromZoneTogether(ctx, game.ZoneGraveyard, picked, ctx.Controller(), false)
		}
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(r.Picked[0])
	if !ok {
		return nil
	}
	picked = append(picked, r.Picked[0])
	f189LegionsChantAsk(ctx, budget-c.ManaValue(), picked)
	return nil
}

func withoutIDs(ids, drop []uuid.UUID) []uuid.UUID {
	if len(drop) == 0 {
		return ids
	}
	out := ids[:0:0]
	for _, id := range ids {
		keep := true
		for _, d := range drop {
			if d == id {
				keep = false
				break
			}
		}
		if keep {
			out = append(out, id)
		}
	}
	return out
}
