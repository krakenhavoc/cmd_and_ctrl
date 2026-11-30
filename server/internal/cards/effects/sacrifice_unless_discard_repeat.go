package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// sacrifice_unless_discard_repeat.go — "for each 1 life you lost, sacrifice
// a permanent other than this enchantment unless you discard a card" (Oath
// of Lim-Dûl, S82 #5458): one two-way question, asked again for every point,
// each repetition queued by the answer to the one before. It is the
// punisher chain (punisher_repeat.go) without the life branch, asked of the
// effect's own controller. Append-only.
//
// CR 118.12a: "sacrifice ... unless you discard a card" means "you may
// discard a card; if you don't, sacrifice"; declining means the sacrifice
// happens. The sacrifice
// is FIRST in the option list, which is the option-pick kind's contract
// (the first answer is always legal): with nothing left to sacrifice it
// does nothing, so it never fails (CR 701.21a). The discard is offered only
// while the hand has a card; a player with an empty hand is not asked and
// the sacrifice happens. A player with neither is skipped.
//
// The run is strictly sequential, one point at a time, so a player who
// discarded their last card in one repetition is not offered the discard in
// the next, and a repetition with nothing to sacrifice and no card to
// discard does nothing (CR 609.3: only as much as possible).

// SacrificeUnlessDiscardRepeat is one card's repeated question: the name
// its prompts carry, and whether the asking permanent itself is left out
// of the sacrifice ("other than this enchantment"). A value of scalars, so
// every continuation below captures nothing an undo could not replay.
type SacrificeUnlessDiscardRepeat struct {
	Name string
	// OtherThanSource leaves the source permanent out of the candidates.
	OtherThanSource bool
}

// The two branch labels.
const (
	sacrificeUnlessDiscardSacrificeLabel = "Sacrifice a permanent"
	sacrificeUnlessDiscardDiscardLabel   = "Discard a card"
)

// sacrificeUnlessDiscardKeys are one card's registered continuations.
type sacrificeUnlessDiscardKeys struct {
	answer    game.OptionPickThen
	discard   game.DiscardThen
	sacrifice game.TailRef
}

// sacrificeUnlessDiscardKeysOf is each card's keys by its name.
var sacrificeUnlessDiscardKeysOf = map[string]sacrificeUnlessDiscardKeys{}

// Start asks `times` repetitions of the controller.
//
// Caller holds g.mu.
func (r SacrificeUnlessDiscardRepeat) Start(ctx *Context, times int) error {
	if times <= 0 {
		return nil
	}
	queue := make([]uuid.UUID, 0, times)
	for i := 0; i < times; i++ {
		queue = append(queue, ctx.Controller())
	}
	return r.step(ctx, queue)
}

// candidates are the permanents `player` controls that the sacrifice may
// take: all of them, less the source when OtherThanSource.
func (r SacrificeUnlessDiscardRepeat) candidates(ctx *Context, player uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range PermanentsControlledBy(ctx.Game, player) {
		if r.OtherThanSource && id == ctx.Source() {
			continue
		}
		if ctx.Game.CantBeSacrificedForEffect(id) {
			continue
		}
		out = append(out, id)
	}
	return out
}

// sacrifice is the sacrifice branch: the player picks one candidate, then
// the rest of the run.
func (r SacrificeUnlessDiscardRepeat) sacrifice(ctx *Context, keys sacrificeUnlessDiscardKeys, player uuid.UUID, rest []uuid.UUID) error {
	return SacrificeChoice{
		Player:     player,
		Candidates: r.candidates(ctx, player),
		Question:   r.Name + " — sacrifice a permanent",
		ThenTail:   WithCarry(ctx.Tail(keys.sacrifice), rest...),
	}.Apply(ctx)
}

// step asks the first repetition still owed and hands the rest to its
// answer.
//
// Caller holds g.mu.
func (r SacrificeUnlessDiscardRepeat) step(ctx *Context, remaining []uuid.UUID) error {
	keys, ok := sacrificeUnlessDiscardKeysOf[r.Name]
	if !ok {
		return fmt.Errorf("%w: SacrificeUnlessDiscardRepeat %q has no registered answers", game.ErrInvalidParam, r.Name)
	}
	for len(remaining) > 0 {
		player, rest := remaining[0], remaining[1:]
		pl := ctx.Game.PlayerByIDForEffect(player)
		if pl == nil || pl.Eliminated {
			remaining = rest
			continue
		}
		canDiscard := pl.Hand != nil && pl.Hand.Size() > 0
		canSacrifice := len(r.candidates(ctx, player)) > 0
		switch {
		case !canDiscard && !canSacrifice:
			// Nothing this repetition can do (CR 701.21a, CR 701.9a).
			remaining = rest
			continue
		case !canDiscard:
			// Nothing to pay the "unless" with: the sacrifice happens.
			return r.sacrifice(ctx, keys, player, rest)
		}
		return PickOption{
			Player:   player,
			Question: r.Name + " — sacrifice a permanent unless you discard a card",
			Options: []game.ChoiceOption{
				{Label: sacrificeUnlessDiscardSacrificeLabel},
				{Label: sacrificeUnlessDiscardDiscardLabel},
			},
			ThenKey: keys.answer,
			Carry:   rest,
		}.Apply(ctx)
	}
	return nil
}

// RegisterSacrificeUnlessDiscard registers a card's continuations under keys
// that name it ("option-pick/<slug>-sacrifice-unless-discard",
// "choose-cards/<slug>-sacrifice-unless-discard-discarded",
// "then/<slug>-sacrifice-unless-discard-sacrificed"): on-disk identities,
// never renamed, never reused. The rest of the run is the carry of each.
func RegisterSacrificeUnlessDiscard(r SacrificeUnlessDiscardRepeat, slug string) {
	keys := sacrificeUnlessDiscardKeys{}
	keys.discard = game.RegisterDiscardThen("choose-cards/"+slug+"-sacrifice-unless-discard-discarded", func(g *game.Game, d game.DiscardsDone) error {
		return r.step(KeyedContext(g, d.Carry[0], d.Source), d.Carry[1:])
	})
	keys.sacrifice = CardTail("then/"+slug+"-sacrifice-unless-discard-sacrificed", func(ctx *Context, o game.TailOutcome) error {
		return r.step(ctx, o.Tail.Carry)
	})
	keys.answer = OptionPickThen("option-pick/"+slug+"-sacrifice-unless-discard", func(ctx *Context, p game.OptionPicked) error {
		player, rest := p.Chooser, p.Carry
		if p.Option == nil {
			return r.step(ctx, rest)
		}
		if p.Option.Label == sacrificeUnlessDiscardDiscardLabel {
			return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
				Player:   player,
				Source:   ctx.Source(),
				N:        1,
				Question: r.Name + " — discard a card",
			}, keys.discard, append([]uuid.UUID{ctx.Controller()}, rest...))
		}
		return r.sacrifice(ctx, keys, player, rest)
	})
	sacrificeUnlessDiscardKeysOf[r.Name] = keys
}
