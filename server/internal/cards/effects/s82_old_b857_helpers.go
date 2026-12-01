package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b857_helpers.go — S82 OLD batch 857 (The Dark, damage, #5638).

// OldB857TargetAndYou is "<this> deals <a> damage to <its target> and <b>
// damage to you" as one damage instance (CR 120.2): `target` and `you` are
// read as the effect resolves, each amount of zero or less deals nothing
// (CR 107.1b), and a target that is no longer legal is not dealt damage
// (CR 608.2b) while the controller's half still happens.
func OldB857TargetAndYou(target, you func(ctx *Context) int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		t, y := target(ctx), you(ctx)
		return g.DamageInstanceForEffect(func() error {
			for _, tr := range ctx.LegalTargets() {
				if err := (DealDamage{Source: item.SourceCardID, Target: tr.ID, Amount: t}).Apply(ctx); err != nil {
					return err
				}
			}
			return DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: y}.Apply(ctx)
		})
	}
}

// OldB857Fixed is a constant amount for OldB857TargetAndYou.
func OldB857Fixed(n int) func(*Context) int { return func(*Context) int { return n } }

// OldB857HalfXDown and OldB857HalfXUp are "half X, rounded down" and "half X,
// rounded up" (CR 107.1a) for the announced X.
func OldB857HalfXDown(ctx *Context) int { return ctx.X() / 2 }
func OldB857HalfXUp(ctx *Context) int   { return (ctx.X() + 1) / 2 }

// OldB857SubtypesYouControl counts the permanents with the subtype `st` the
// ability's controller has as it resolves.
func OldB857SubtypesYouControl(st string) func(*Context) int {
	return func(ctx *Context) int {
		return len(PermanentsControlledByMatching(ctx.Game, ctx.Controller(), Subtype(st)))
	}
}

// OldB857ThisGainsKeywordAndYouTakeDamage is "<this> gains <keyword> until
// end of turn and deals <n> damage to you" (Wormwood Treefolk).
func OldB857ThisGainsKeywordAndYouTakeDamage(keyword, label string, n int) Effect {
	gain := ThisGainsKeywordUntilEndOfTurn(keyword, label)
	return func(g *game.Game, item *game.StackItem) error {
		if err := gain(g, item); err != nil {
			return err
		}
		return DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: n}.Apply(NewContext(g, item))
	}
}

// OldB857ThisPumpedAndYouTakeDamage is "<this> gets +p/+t until end of turn and
// deals <n> damage to you" (Electric Eel).
func OldB857ThisPumpedAndYouTakeDamage(power, toughness int, label string, n int) Effect {
	pump := ThisGetsUntilEndOfTurn(power, toughness, label)
	return func(g *game.Game, item *game.StackItem) error {
		if err := pump(g, item); err != nil {
			return err
		}
		return DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: n}.Apply(NewContext(g, item))
	}
}

// OldB857PlayerAttackedThisTurn is "target player who attacked this turn": a
// player who declared at least one attacker this turn (Fire and Brimstone).
func OldB857PlayerAttackedThisTurn(g *game.Game, _ uuid.UUID, p *game.Player) bool {
	return g.DistinctAttackersThisTurn(p.ID) > 0
}

// OldB857RevealHandThenDamagePerWhiteCard is Inquisition: the target player
// reveals their hand, then takes damage from the spell equal to the white cards
// in it. A target that is no longer legal is neither revealed nor damaged
// (CR 608.2b).
func OldB857RevealHandThenDamagePerWhiteCard(ctx *Context) error {
	var victim uuid.UUID
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			victim = t.ID
		}
	}
	p := ctx.Game.PlayerByIDForEffect(victim)
	if p == nil {
		return nil
	}
	ctx.Game.RevealHandForEffect(victim)
	n := 0
	if p.Hand != nil {
		for _, c := range p.Hand.Cards {
			if c.HasColorWord("W") {
				n++
			}
		}
	}
	return DealDamage{Source: ctx.Source(), Target: victim, Amount: n}.Apply(ctx)
}

// OldB857EachPlayerMayDiscardThreeThenTakesTheRest is Mind Bomb's first sentence:
// every player may discard up to three cards, and `then` runs a leg for each.
func OldB857EachPlayerMayDiscardThreeThenTakesTheRest(ctx *Context, then game.PromptRunThen) error {
	return ctx.Game.EachPlayerDiscardsThenKeyedForEffect(uuid.Nil, game.DiscardPrompt{
		Source:   ctx.Source(),
		N:        3,
		UpTo:     true,
		Question: "Mind Bomb — discard up to three cards",
	}, then, nil)
}

// OldB857MindBombLeg is the per-seat tail: 3 minus the cards that seat
// discarded, as damage from Mind Bomb (CR 107.1b: none below zero).
func OldB857MindBombLeg(g *game.Game, leg game.RunLeg) error {
	n := 3 - len(leg.Landed)
	if n <= 0 {
		return nil
	}
	return g.DealDamageToPlayerForEffect(leg.Source, leg.Seat, n)
}
