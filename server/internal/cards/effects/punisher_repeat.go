package effects

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// punisher_repeat.go — the repeated three-way punisher: "each opponent
// loses N life unless that player sacrifices a nonland permanent of
// their choice or discards a card", asked some number of times. Torment
// of Hailfire repeats it X times (#568); Rottenmouth Viper once for each
// blight counter on it (ADR 0100 sub-PR 4). Moved out of Torment's file
// unchanged, with the name and the life amount made parameters.
// Append-only.
//
// # The option list is built from what the player can do
//
// CR 608.2 resolves as much as possible: an opponent with no nonland
// permanent is not offered the sacrifice, and one with an empty hand is
// not offered the discard. "Lose N life" is offered always and is
// FIRST, which is the option-pick kind's own contract — the enumerator
// marks the first answer always-legal, so it has to be one that never
// fails. It is also the default the cards print, so the printed order
// and the engine's requirement agree.
//
// # One question at a time
//
// The repetitions are strictly sequential and so are the opponents
// within a repetition (APNAP order): every question is queued by the
// ANSWER to the one before it. That is the whole reason this is a chain
// (#552) rather than repetitions × opponents prompts queued at once,
// and it is observable — a player who sacrificed their last creature to
// repetition one has a different option list in repetition two, and a
// player knocked low by repetition two decides repetition three knowing
// it.

// punisherRepeat is one card's punisher: the name its questions carry
// and the life each refusal costs. A value, so every continuation below
// captures scalars only and an undo that replays an answer resolves it
// against the restored game (the delayed-trigger contract,
// docs/adding-cards.md).
type PunisherRepeat struct {
	Name string
	Life int
	// Creature is "or sacrifice a CREATURE" in place of a nonland
	// permanent (Polygraph Orb, #5193).
	Creature bool
	// AnyPermanent is "sacrifices a permanent of their choice", lands
	// included (Forbidden Ritual, S82 #5458).
	AnyPermanent bool
	// After is what the card prints once the run is over, run when the last
	// question has been answered (or nobody was left to ask): Forbidden
	// Ritual's "you may repeat this process any number of times". A punisher
	// with an After carries the asking item through every answer (its
	// targets, its controller), so After reads the item as the spell did.
	// Nil on the punishers whose run is the end of the effect. Captured only
	// by the continuations RegisterPunisher registers, never by a prompt.
	After func(ctx *Context) error
}

// sacrificeLabel and sacrificeCandidates are the sacrifice branch's words
// and the victim's permanents that can pay it.
func (p PunisherRepeat) sacrificeLabel() string {
	if p.AnyPermanent {
		return punisherSacrificeAnyLabel
	}
	if p.Creature {
		return punisherSacrificeCreatureLabel
	}
	return PunisherSacrificeLabel
}

func (p PunisherRepeat) sacrificeCandidates(g *game.Game, victim uuid.UUID) []uuid.UUID {
	if p.AnyPermanent {
		return PermanentsControlledBy(g, victim)
	}
	if p.Creature {
		return CreaturesControlledByPlayer(g, victim)
	}
	return NonlandPermanentsControlledBy(g, victim)
}

// start builds the whole run of questions — `times` repetitions × the
// opponents, in APNAP order within each repetition — and asks the first
// one. Everything after it is queued by an answer.
//
// Caller holds g.mu.
func (p PunisherRepeat) Start(ctx *Context, times int) error {
	if times <= 0 {
		return nil
	}
	opponents := ctx.Opponents()
	if len(opponents) == 0 {
		return nil
	}
	queue := make([]uuid.UUID, 0, len(opponents))
	for i := 0; i < times; i++ {
		queue = append(queue, opponents...)
	}
	return p.step(ctx, queue)
}

// step asks the first question still owed and hands the rest of the
// queue to its answer.
//
// Caller holds g.mu.
func (p PunisherRepeat) step(ctx *Context, remaining []uuid.UUID) error {
	keys, ok := punisherKeysOf[p.Name]
	if !ok {
		return fmt.Errorf("%w: punisherRepeat %q has no registered answers", game.ErrInvalidParam, p.Name)
	}
	for len(remaining) > 0 {
		victim := remaining[0]
		rest := remaining[1:]
		pl := ctx.Game.PlayerByIDForEffect(victim)
		if pl == nil || pl.Eliminated {
			// A player who has left the game is skipped rather than
			// prompted (CR 800.4a); the rest of the run continues.
			remaining = rest
			continue
		}
		queued := PickOption{
			Player:   victim,
			Question: p.Name + " — lose " + strconv.Itoa(p.Life) + " life, or...",
			Options:  p.options(ctx, victim),
			// The opponents (and repetitions) still to ask are the carry
			// (#4253); the branch is the option chosen, read by its label.
			ThenKey:  keys.answer,
			Carry:    rest,
			WithItem: p.After != nil,
		}
		return queued.Apply(ctx)
	}
	if p.After != nil {
		return p.After(ctx)
	}
	return nil
}

// sacrificeTail is the keyed tail the sacrifice branch hands its rest to:
// with the asking item as data when the run has an After to read it.
func (p PunisherRepeat) sacrificeTail(ctx *Context, ref game.TailRef) game.KeyedTail {
	if p.After != nil {
		return ctx.ItemTail(ref)
	}
	return ctx.Tail(ref)
}

// askedForDiscard is the asking item as data for the discard branch, nil
// when the run has no After to read it.
func (p PunisherRepeat) askedForDiscard(ctx *Context) *game.AskedItem {
	if p.After == nil {
		return nil
	}
	return game.NewAskedItem(ctx.Item)
}

// options builds this player's option list. The branch an answer took is
// read off the option it names (the label), so the list and the branches
// cannot drift.
//
// Caller holds g.mu.
func (p PunisherRepeat) options(ctx *Context, victim uuid.UUID) []game.ChoiceOption {
	options := []game.ChoiceOption{{
		Label:    "Lose " + strconv.Itoa(p.Life) + " life",
		LifeCost: p.Life,
	}}
	if candidates := p.sacrificeCandidates(ctx.Game, victim); len(candidates) > 0 {
		options = append(options, game.ChoiceOption{Label: p.sacrificeLabel(), Harm: SacrificeHarm(ctx.Game, candidates, 1)})
	}
	if pl := ctx.Game.PlayerByIDForEffect(victim); pl != nil && pl.Hand != nil && pl.Hand.Size() > 0 {
		options = append(options, game.ChoiceOption{Label: punisherDiscardLabel, Harm: HarmCard})
	}
	return options
}

// The two branch labels; the first option is the life, always.
const (
	PunisherSacrificeLabel         = "Sacrifice a nonland permanent"
	punisherSacrificeCreatureLabel = "Sacrifice a creature"
	punisherSacrificeAnyLabel      = "Sacrifice a permanent"
	punisherDiscardLabel           = "Discard a card"
)

// punisherKeys are one card's two registered continuations (#4253): the
// answer to the three-way question and the discard. A card has its own
// because the name and the life ride the body, not the prompt.
type punisherKeys struct {
	answer    game.OptionPickThen
	discard   game.DiscardThen
	sacrifice game.TailRef
}

// punisherKeysOf is each punisher's keys by its card name, filled by init.
var punisherKeysOf = map[string]punisherKeys{}

func init() {
	RegisterPunisher(tormentOfHailfire, "torment-of-hailfire")
	RegisterPunisher(RottenmouthViper, "rottenmouth-viper")
	RegisterPunisher(polygraphOrbPunisher, "polygraph-orb")
}

// registerPunisher registers a punisher's continuations under keys that
// name its card ("option-pick/<slug>-punisher" and
// "choose-cards/<slug>-punisher-discarded"): on-disk identities, never
// renamed, never reused. The rest of the queue is the carry of each, and the
// body is run against a Context whose controller is the asking effect's.
func RegisterPunisher(p PunisherRepeat, slug string) {
	next := func(ctx *Context, rest []uuid.UUID) error { return p.step(ctx, rest) }
	keys := punisherKeys{}
	keys.discard = game.RegisterDiscardThen("choose-cards/"+slug+"-punisher-discarded", func(g *game.Game, r game.DiscardsDone) error {
		if r.Item != nil {
			// A run with an After carried the asking item (askedForDiscard).
			return next(NewContext(g, r.Item), r.Carry[1:])
		}
		return next(KeyedContext(g, r.Carry[0], r.Source), r.Carry[1:])
	})
	// The sacrifice's rest is a keyed tail (SacrificeChoice.ThenTail): the
	// rest of the queue is its carry, the asking effect's controller and
	// source the tail's own.
	keys.sacrifice = CardTail("then/"+slug+"-punisher-sacrificed", func(ctx *Context, o game.TailOutcome) error {
		return next(ctx, o.Tail.Carry)
	})
	keys.answer = OptionPickThen("option-pick/"+slug+"-punisher", func(ctx *Context, r game.OptionPicked) error {
		victim, rest := r.Chooser, r.Carry
		if r.Option == nil {
			// Nothing could be asked: the player left between the question
			// being built and it being queued. The rest of the run still
			// happens.
			return next(ctx, rest)
		}
		switch r.Option.Label {
		case PunisherSacrificeLabel, punisherSacrificeCreatureLabel, punisherSacrificeAnyLabel:
			return SacrificeChoice{
				Player:     victim,
				Candidates: p.sacrificeCandidates(ctx.Game, victim),
				Question:   p.Name + " — " + strings.ToLower(p.sacrificeLabel()[:1]) + p.sacrificeLabel()[1:],
				ThenTail:   WithCarry(p.sacrificeTail(ctx, keys.sacrifice), rest...),
			}.Apply(ctx)
		case punisherDiscardLabel:
			return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
				Player:   victim,
				Source:   ctx.Source(),
				N:        1,
				Question: p.Name + " — discard a card",
				Asked:    p.askedForDiscard(ctx),
			}, keys.discard, append([]uuid.UUID{ctx.Controller()}, rest...))
		default:
			if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), victim, -p.Life); err != nil {
				return err
			}
			return next(ctx, rest)
		}
	})
	punisherKeysOf[p.Name] = keys
}

// onTargetPlayer is the punisher asked once, of the player the ability
// targets: "target opponent loses 3 life unless they sacrifice a nonland
// permanent of their choice or discard a card" (Thornplate Intimidator,
// Starseer Mentor). A player who is no longer a legal target by
// resolution is asked nothing (CR 608.2b).
//
// Caller holds g.mu.
func (p PunisherRepeat) OnTargetPlayer(ctx *Context) error {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetPlayer {
			return p.step(ctx, []uuid.UUID{t.ID})
		}
	}
	return nil
}
