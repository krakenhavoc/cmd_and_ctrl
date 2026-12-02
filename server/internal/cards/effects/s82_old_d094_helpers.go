package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldD094TargetBecomesWhiteUntilEndOfTurn is "Target permanent becomes white
// until end of turn" (Cloudchaser Kestrel): the layer-5 colour set, white and
// no other colour (CR 105.3), on the first target still legal as the ability
// resolves (CR 608.2b).
func OldD094TargetBecomesWhiteUntilEndOfTurn(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		targets := ctx.LegalTargets()
		if len(targets) == 0 {
			return nil
		}
		return UntilEndOfTurn(ctx, targets[0].ID, nil, name+" — becomes white until end of turn",
			game.SetColorsMod(ctx.TextColors("W")...))
	}
}

// OldD094TargetGetsMinusOneMinusOne is "Target creature gets -1/-1 until end
// of turn" (Deathspore Thallid), on the first target still legal as the
// ability resolves (CR 608.2b).
func OldD094TargetGetsMinusOneMinusOne(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		targets := ctx.LegalTargets()
		if len(targets) == 0 {
			return nil
		}
		return BoostUntilEOT{Target: targets[0].ID, Power: -1, Toughness: -1, Label: name + " — -1/-1 until end of turn"}.Apply(ctx)
	}
}

// OldD094CounterSpellThenCounters is "Counter target spell. Put X +1/+1
// counters on this creature, where X is that spell's mana value" (Draining
// Whelk). The value is read before the counter takes the spell off the stack
// (CR 608.2h); a spell that can't be countered still gives it.
func OldD094CounterSpellThenCounters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	targets := ctx.LegalTargets()
	if len(targets) == 0 {
		return nil
	}
	x := SpellManaValueForEffect(g, targets[0].ID)
	if err := (CounterTarget{StackID: targets[0].ID}).Apply(ctx); err != nil {
		return err
	}
	return AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: x}.Apply(ctx)
}

// OldD094DementiaSliverName is Dementia Sliver's granted ability as it
// resolves: the Sliver's controller names a card (free text, CR 201.2).
func OldD094DementiaSliverName(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	g.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
		"Dementia Sliver — choose a card name", ctx.ItemTail(oldD094DementiaSliverNamed))
	return nil
}

// oldD094DementiaSliverNamed is the second half: the target opponent reveals a
// card at random from their hand, and discards it if it has the chosen name.
// An empty hand reveals nothing. An on-disk key.
var oldD094DementiaSliverNamed = CardTail("card-name/old-d094-dementia-sliver", func(ctx *Context, o game.TailOutcome) error {
	opp := TargetedPlayerOf(ctx)
	if opp == uuid.Nil || o.Tail.Word == "" {
		return nil
	}
	id, ok := OldB639RevealRandomFromHand(ctx, opp, "Dementia Sliver — a card at random from the hand")
	if !ok {
		return nil
	}
	c, found := ctx.Game.LookupCardForEffect(id)
	if !found || !game.CardNameMatches(c, o.Tail.Word) {
		return nil
	}
	return ctx.Game.DiscardCardsKeyedForEffect(opp, []uuid.UUID{id}, ctx.Source(), game.KeyedTail{})
})

// OldD094SacrificeHalfOfTargetPlayersPermanents is "Target player sacrifices
// half the permanents they control of their choice, rounded down" (Curse of the
// Cabal): counted as the spell resolves, chosen by that player (CR 701.21a), and
// all leaving together.
func OldD094SacrificeHalfOfTargetPlayersPermanents(_ *game.StackItem, ctx *Context) error {
	victim := TargetedPlayerOf(ctx)
	if victim == uuid.Nil {
		return nil
	}
	if p := ctx.PlayerByID(victim); p == nil || p.Eliminated {
		return nil
	}
	owed := len(PermanentsControlledByMatching(ctx.Game, victim, nil)) / 2
	if owed == 0 {
		return nil
	}
	asks := make([]uuid.UUID, owed)
	for i := range asks {
		asks[i] = victim
	}
	ctx.Game.PlayersSacrificeForEffect(ctx.Source(), asks, nil, "Curse of the Cabal — sacrifice half the permanents you control")
	return nil
}

// OldD094SuspendedAtAnUpkeep is the condition of Curse of the Cabal's second
// ability, read off the exiled card: "if this card is suspended" (CR 702.62b).
func OldD094SuspendedAtAnUpkeep(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return source != nil && game.CardIsSuspended(*source)
}

// OldD094CurseOfTheCabalUpkeep is "that player may sacrifice a permanent of
// their choice. If the player does, put two time counters on this card": the
// player is the one whose upkeep it is, asked through MayPay with a sacrifice
// payment (a player with no permanent can't pay, CR 118.3). The "if" is checked
// again as the ability resolves (CR 603.4), and the counters go only on the
// card as it was then (CR 400.7).
func OldD094CurseOfTheCabalUpkeep(g *game.Game, item *game.StackItem) error {
	if item == nil || item.Trigger == nil {
		return nil
	}
	ctx := NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	c, ok := g.LookupCardForEffect(ref.ID)
	if !ok || c.ObjectEpoch != ref.Epoch || !game.CardIsSuspended(c) {
		return nil
	}
	player := item.Trigger.Event.Actor
	if player == uuid.Nil {
		return nil
	}
	return MayPay{
		Chooser:      player,
		Pay:          SacrificePayment(1, "permanent", "permanents", game.PermanentQuery{}),
		Question:     "Curse of the Cabal — sacrifice a permanent to put two time counters on it?",
		Then:         oldD094CurseOfTheCabalSacrificed,
		CarryObjects: []game.ObjectRef{ref},
	}.Apply(ctx)
}

// oldD094CurseOfTheCabalSacrificed is the paid branch, keyed: two time counters
// on the card, if it is still the suspended card that triggered.
var oldD094CurseOfTheCabalSacrificed = PayUnlessBranches("pay-unless/old-d094-curse-of-the-cabal-time-counters",
	func(ctx *Context, r game.PayUnlessAnswer) error {
		if len(r.Objects) == 0 {
			return nil
		}
		ref := r.Objects[0]
		c, ok := ctx.Game.LookupCardForEffect(ref.ID)
		if !ok || c.ObjectEpoch != ref.Epoch || !game.CardIsSuspended(c) {
			return nil
		}
		return ctx.Game.AddCounterForEffect(ref.ID, game.CounterTime, 2)
	}, nil)
