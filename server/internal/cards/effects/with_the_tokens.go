package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// with_the_tokens.go — what a card says next about the tokens it has just
// made (#9428): "It gains haste. Sacrifice it at the beginning of the next end
// step."
//
// The tokens may not exist on the line after the creation. A copy of a riot
// creature asks its question as it enters (CR 707.5), and "you may instead
// create a copy" (Esix, Fractal Bloom) asks before anything is made. The rest
// of the sentence still happens (CR 608.2c), so it is the creation's keyed
// tail, run once the tokens have entered and told every one that did, a token
// doubler's extra ones included. Reading them back off the event log or off
// CreateTokensForEffect's result finds none while a question is open.

// WithTheTokens is that rest, for the sentences many cards share. Pass
// Then(ctx, controller) as CreateToken.Then, CreateTokenCopy.Then or
// CreateTokenCopiesThen's tail. A card that says anything else registers its
// own CardTail and reads o.IDs.
type WithTheTokens struct {
	// Card is the card's name, for the labels.
	Card string

	// Gain is "it gains <keywords>", an effect on the tokens and not part of
	// a copy (CR 707.2). It has no duration unless UntilEOT says "until end
	// of turn". "Except it has haste" is TokenCopyGainsHaste instead.
	Gain     []string
	UntilEOT bool
	// AttacksIfAble is "attacks this combat if able": it ends with the combat
	// phase it was made in (CR 511.3), so it does not bind the token again in an
	// additional combat this turn (#9646). Made outside a combat phase it is
	// nothing (CR 611.2b).
	AttacksIfAble bool

	// Counters is "put N +1/+1 counters on it".
	Counters int

	// Exile and Sacrifice are "exile / sacrifice it at the beginning of the
	// next end step" (CR 603.7), one delayed trigger over all the tokens;
	// AtEndOfCombat makes it "at end of combat".
	Exile, Sacrifice bool
	AtEndOfCombat    bool
}

// The tail's N, bit by bit. On disk: never renumbered.
const (
	withTokensUntilEOT      = 1
	withTokensAttacksIfAble = 2
	withTokensExile         = 4
	withTokensSacrifice     = 8
	withTokensAtEndOfCombat = 16
)

// Then is the rest as data: Word names the card, Words are the keywords, N the
// bits and Nums the counters. `controller` controls the delayed trigger
// (CR 603.7d); uuid.Nil is the effect's controller.
func (w WithTheTokens) Then(ctx *Context, controller uuid.UUID) game.KeyedTail {
	t := WithWord(ctx.ItemTail(thenWithTheTokens), w.Card)
	if controller != uuid.Nil {
		t.Player = controller
	}
	t.Words = append([]string(nil), w.Gain...)
	if w.Counters > 0 {
		t.Nums = []int{w.Counters}
	}
	for bit, on := range map[int]bool{
		withTokensUntilEOT:      w.UntilEOT,
		withTokensAttacksIfAble: w.AttacksIfAble,
		withTokensExile:         w.Exile,
		withTokensSacrifice:     w.Sacrifice,
		withTokensAtEndOfCombat: w.AtEndOfCombat,
	} {
		if on {
			t.N |= bit
		}
	}
	return t
}

// thenWithTheTokens is WithTheTokens over the tokens that entered. An on-disk
// key: never renamed, never reused.
var thenWithTheTokens = CardTail("then/with-the-created-tokens", func(ctx *Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	has := func(bit int) bool { return o.Tail.N&bit != 0 }
	card, them := o.Tail.Word, "the token"
	if len(o.IDs) > 1 {
		them = "the tokens"
	}
	gain := func(mods []game.Mod, until func(uuid.UUID) game.Duration, label string) error {
		for _, id := range o.IDs {
			if err := (ScopedEffectFor{Target: id, Mods: mods, Duration: until(id), Label: label}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	}
	if len(o.Tail.Words) > 0 {
		until := func(id uuid.UUID) game.Duration {
			if has(withTokensUntilEOT) {
				return DurationUntilEndOfTurn(ctx)
			}
			return ctx.Game.PinnedTo(game.IndefiniteDuration(), id)
		}
		if err := gain([]game.Mod{game.AddKeywordsMod(o.Tail.Words...)}, until,
			card+" — gains "+joinWords(o.Tail.Words)); err != nil {
			return err
		}
	}
	if d, inCombat := DurationUntilEndOfCombat(ctx); inCombat && has(withTokensAttacksIfAble) {
		if err := gain([]game.Mod{game.AddAttackRequirementMod(uuid.Nil)}, func(uuid.UUID) game.Duration { return d },
			card+" — attacks this combat if able"); err != nil {
			return err
		}
	}
	if len(o.Tail.Nums) > 0 {
		for _, id := range o.IDs {
			if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: o.Tail.Nums[0]}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
	}
	var (
		verb string
		body game.BodyRef
	)
	switch {
	case has(withTokensExile):
		verb, body = "exile", ExileListedCardsBody
	case has(withTokensSacrifice):
		verb, body = "sacrifice", SacrificeListedCardsBody
	default:
		return nil
	}
	at := game.StepEnd
	if has(withTokensAtEndOfCombat) {
		at = game.StepEndCombat
	}
	return ScheduleDelayedTrigger{
		At:         at,
		Controller: o.Tail.Player,
		Label:      card + " — " + verb + " " + them,
		Cards:      append([]uuid.UUID(nil), o.IDs...),
		Body:       body,
	}.Apply(ctx)
})

// CountersOnTheTokens registers "put a +1/+1 counter on it for each <count>"
// over the tokens that entered, the count read once they are there. For a
// number known before the creation use WithTheTokens.Counters. The key is an
// on-disk identity ("tail <key>"): never renamed, never reused. Call it once,
// from a package-level var.
func CountersOnTheTokens(key string, count func(ctx *Context) int) game.TailRef {
	return CardTail(key, func(ctx *Context, o game.TailOutcome) error {
		if len(o.IDs) == 0 {
			return nil
		}
		n := count(ctx)
		if n <= 0 {
			return nil
		}
		for _, id := range o.IDs {
			if err := (AddCounter{Target: id, Kind: game.CounterPlusOne, N: n}).Apply(ctx.AsGroupMember()); err != nil {
				return err
			}
		}
		return nil
	})
}
