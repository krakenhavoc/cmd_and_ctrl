package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d016_helpers.go — shapes the fourth Odyssey gap batch (d016, #5613)
// shares. Its own file so a concurrent batch never collides here.
//
// Append-only: add a builder, never change what one means.

// OldD016SorceryCardsInAllGraveyards is Magnivore's count: every sorcery card in
// every player's graveyard. Printed types, which is all a card in a graveyard
// has. It walks the graveyards directly, since it runs inside a layer pass.
func OldD016SorceryCardsInAllGraveyards(g *game.Game) int {
	n := 0
	for _, p := range g.Seats {
		if p == nil || p.Graveyard == nil {
			continue
		}
		for _, c := range p.Graveyard.Cards {
			if c.IsSorcery() {
				n++
			}
		}
	}
	return n
}

// OldD016MadDogCondition is the intervening "if" of Mad Dog's end-step trigger
// (CR 603.4): "if this creature didn't attack or come under your control this
// turn". Card.SummonedThisTurn is stamped whenever a permanent enters or changes
// controllers and cleared at its controller's untap step, so on its controller's
// own turn it is exactly "came under your control this turn"; the entry tally
// says the same of a creature that entered, and the attack tally of an attack.
func OldD016MadDogCondition(g *game.Game, dog game.Card) bool {
	return !dog.SummonedThisTurn && !g.EnteredThisTurn(dog.InstanceID) && !g.AttackedThisTurn(dog.InstanceID)
}

// OldD016AtYourEndStepIfDidntAttackOrArrive is Mad Dog's whole trigger: at the
// beginning of its controller's end step, if it didn't attack or come under that
// player's control this turn, sacrifice it. The condition is checked as the end
// step begins and again as the trigger resolves (CR 603.4); a Dog that has left,
// or left and come back as a new object, is not sacrificed (CR 400.7).
func OldD016AtYourEndStepIfDidntAttackOrArrive(label string) game.TriggeredAbility {
	return On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return ev.Actor == source.Controller && OldD016MadDogCondition(g, *source)
	}, label, func(g *game.Game, item *game.StackItem) error {
		c, ok := g.LookupCardForEffect(item.SourceCardID)
		if !ok || !OnBattlefield(g, item.SourceCardID) || SourceIsNewObject(g, item) || !OldD016MadDogCondition(g, c) {
			return nil
		}
		return SacrificeThisIfStillHere(NewContext(g, item))
	})
}

// OldD016MineCounter is the counter Mine Layer puts on lands.
const OldD016MineCounter = "mine"

// OldD016LandBecameTappedWithAMineCounter is the watch of Mine Layer's second
// ability: "Whenever a land with a mine counter on it becomes tapped". It reads
// the land as it is now (it carries the counter the moment it is tapped), for a
// tap by any means (EventTapCard) or by attacking (EventAttack, CR 701.26a).
func OldD016LandBecameTappedWithAMineCounter(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
	c, ok := g.LookupCardForEffect(ev.CardID)
	if !ok || !c.IsLand() || c.Counters[OldD016MineCounter] < 1 || !OnBattlefield(g, ev.CardID) {
		return false
	}
	return ev.Kind == game.EventTapCard || (ev.Kind == game.EventAttack && c.Tapped)
}

// OldD016RemoveAllMineCounters is "remove all mine counters from all lands"
// (Mine Layer's leaves-the-battlefield trigger).
func OldD016RemoveAllMineCounters(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, c := range g.BattlefieldCardsForEffect() {
		n := c.Counters[OldD016MineCounter]
		if !c.IsLand() || n < 1 {
			continue
		}
		if err := (AddCounter{Target: c.InstanceID, Kind: OldD016MineCounter, N: -n}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// OldD016LifeBurst is "Target player gains 4 life, then gains 4 life for each
// card named Life Burst in each graveyard." The count is read as the spell
// resolves, after the first gain, with the spell itself still on the stack. Two
// gains, as printed, so a lifegain trigger sees both.
func OldD016LifeBurst(item *game.StackItem, ctx *Context) error {
	player, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	if err := (GainLife{Player: player, Amount: 4}).Apply(ctx); err != nil {
		return err
	}
	return GainLife{Player: player, Amount: 4 * OldB560CardsNamedInEachGraveyard(ctx.Game, "Life Burst")}.Apply(ctx)
}

// OldD016MindBurst is "Target player discards X cards, where X is one plus the
// number of cards named Mind Burst in all graveyards." The player picks the
// cards (CR 701.9a); X is read as the spell resolves.
func OldD016MindBurst(item *game.StackItem, ctx *Context) error {
	player, ok := FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	ctx.Game.QueueDiscardChoiceForEffect(game.DiscardPrompt{
		Player: player,
		Source: item.SourceCardID,
		N:      1 + OldB560CardsNamedInEachGraveyard(ctx.Game, "Mind Burst"),
	})
	return nil
}
