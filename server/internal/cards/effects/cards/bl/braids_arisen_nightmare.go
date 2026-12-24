package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Braids, Arisen Nightmare — Legendary Creature — Nightmare {1}{B}{B}, 3/3
// (EDHREC rank ~360):
//
//	"At the beginning of your end step, you may sacrifice an artifact,
//	 creature, enchantment, land, or planeswalker. If you do, each
//	 opponent may sacrifice a permanent of their choice that shares a
//	 card type with it. For each opponent who doesn't, that player
//	 loses 2 life and you draw a card."
//
// # The card #568's option_pick seam was waiting on
//
// Roadmap batch 02 (#295) filed Braids under "an opponent-choice
// sacrifice with a continuation" before #568 built
// game.PendingChoiceOptionPick, and the option_pick file comment names
// this card by name as one of the three it unblocks. This is that
// card, written now that the seam is closed.
//
// Three prompts chained in sequence, none of them new:
//
//  1. MayChoice — "you may sacrifice a permanent?" to the controller.
//     A decline ends the ability here, matching "you may ... If you
//     do, ..." (CR 603.3d has already confirmed the trigger itself;
//     this is the ability's own internal "if you do").
//  2. A plain battlefield ChooseCardsPrompt picks WHICH permanent, so
//     the rest of the ability knows what type to match against. Its
//     candidate set is filtered to the five printed types — nothing
//     lets Braids sacrifice a battle, the one permanent type the card
//     predates and does not name.
//  3. Once the sacrifice has actually happened (SacrificeAllKeyedForEffect's
//     `sacrificed` list, not the pick itself — CR 701.21a's own
//     "sacrifice is not replaceable" still opens a CR 903.9 window on
//     the MOVE for a sacrificed commander), each opponent in turn
//     order gets a PickOption: sacrifice a permanent that shares a
//     card type with what left, or take the printed consequence. The
//     consequence option is first and always legal, exactly as
//     Torment of Hailfire's "lose life" branch is, and an opponent
//     with no matching permanent is never asked at all — CR 608.2's
//     "as much as possible" enforced at build time, not at answer
//     time.
//
// # Card-type sharing
//
// The chosen permanent's types are read ONCE, via LookupCardForEffect
// before the sacrifice, and frozen into a small type-flag set —
// exactly the LKI discipline The Ozolith documents, needed here for
// the same reason: by the time an opponent answers, the permanent
// that left is gone and its type line cannot be re-read off the
// battlefield. An opponent's own answering permanent is checked with
// no restriction to the five printed types, because CR 608.2 asks
// only that it "share a card type with it" — which in practice is
// always one of those five, since that's the only kind Braids' own
// half can ever have been.
//
// # Sequencing
//
// Opponents are asked one at a time, in Context.Opponents() order,
// each queued by the previous one's answer — the same reason Torment
// of Hailfire's repetitions are a chain rather than one prompt fired
// per seat: a player who sacrifices their last matching permanent to
// an earlier question has a different (empty) option list by the time
// their own turn in the chain arrives, and only a strictly sequential
// ask observes that correctly.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0445c80-fa53-4c3e-881e-940e9fce7f57",
		Name:         "Braids, Arisen Nightmare",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Braids, Arisen Nightmare — you may sacrifice a permanent", braidsArisenNightmareResolve),
		},
	})
	braidsConsequence = effects.RegisterThenSteps("then-steps/braids-arisen-nightmare-consequence", braidsConsequenceSteps()...)
}

// braidsCardTypeFlags is a snapshot of which of the six card types a
// permanent had, frozen at the moment it was chosen — before it
// leaves the battlefield and its own type line stops being
// answerable. Battle is tracked even though Braids can never offer it
// as ITS OWN half, because CR 608.2's "shares a card type" is
// evaluated on the departed permanent's actual types, not on the
// printed five-type list that only restricts the initial pick.
type braidsCardTypeFlags struct {
	artifact, creature, enchantment, land, planeswalker, battle bool
}

func braidsTypesOf(c game.Card) braidsCardTypeFlags {
	return braidsCardTypeFlags{
		artifact:     c.IsArtifact(),
		creature:     c.IsCreature(),
		enchantment:  c.IsEnchantment(),
		land:         c.IsLand(),
		planeswalker: c.IsPlaneswalker(),
		battle:       c.IsBattle(),
	}
}

// shares reports whether c has at least one card type in common with
// the frozen set.
func (t braidsCardTypeFlags) shares(c game.Card) bool {
	return (t.artifact && c.IsArtifact()) ||
		(t.creature && c.IsCreature()) ||
		(t.enchantment && c.IsEnchantment()) ||
		(t.land && c.IsLand()) ||
		(t.planeswalker && c.IsPlaneswalker()) ||
		(t.battle && c.IsBattle())
}

// braidsSacrificeCandidates lists the permanents `controller` may
// offer up: an artifact, creature, enchantment, land, or planeswalker
// — every permanent type Braids predates and does not name (battle)
// is excluded, which PermanentsControlledBy's "any permanent" would
// not do.
//
// Caller must hold g.mu.
func braidsSacrificeCandidates(g *game.Game, controller uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller != controller {
			continue
		}
		if c.IsArtifact() || c.IsCreature() || c.IsEnchantment() || c.IsLand() || c.IsPlaneswalker() {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// braidsMatchingPermanents lists the permanents `opponent` controls
// that share a card type with the frozen flag set.
//
// Caller must hold g.mu.
func braidsMatchingPermanents(g *game.Game, opponent uuid.UUID, types braidsCardTypeFlags) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller != opponent {
			continue
		}
		if types.shares(c) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// braidsArisenNightmareResolve is the whole ability's Effect: the
// "you may sacrifice" offer, gated on there being anything legal to
// offer at all.
func braidsArisenNightmareResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	controller := ctx.Controller()
	candidates := braidsSacrificeCandidates(g, controller)
	if len(candidates) == 0 {
		return nil
	}
	return effects.MayChoice{
		Question: "Braids, Arisen Nightmare — sacrifice an artifact, creature, enchantment, land, or planeswalker?",
		Then:     braidsAnswer,
	}.Apply(ctx)
}

// braidsChoosePermanentToSacrifice is the second prompt: WHICH
// permanent, from the candidate set built at trigger time (safe to
// reuse — nothing else can act on the battlefield while this
// resolution's own prompts are open).
func braidsChoosePermanentToSacrifice(ctx *effects.Context, controller uuid.UUID, candidates []uuid.UUID) error {
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    controller,
		FromPlayer: controller,
		Source:     ctx.Source(),
		Question:   "Braids, Arisen Nightmare — sacrifice which permanent?",
		Cards:      candidates,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneBattlefield,
		ThenKey:    braidsSacrificePick,
		Asked:      game.NewAskedItem(ctx.Item),
	})
	return nil
}

// braidsSacrificePick is the permanent chosen to sacrifice, keyed (#4253):
// the asking item rides the prompt as data. Its card types are frozen
// before it leaves, then each opponent is asked once it has gone.
var braidsSacrificePick = effects.AskedPick("choose-cards/braids-arisen-nightmare-sacrifice", func(ctx *effects.Context, r game.CardsChosen) error {
	g := ctx.Game
	if len(r.Picked) == 0 {
		// The chooser left the game between the offer and the
		// pick (CR 800.4a) — nothing to sacrifice, so the "if
		// you do" clause never fires.
		return nil
	}
	var types braidsCardTypeFlags
	if c, ok := g.LookupCardForEffect(r.Picked[0]); ok {
		types = braidsTypesOf(c)
	}
	return g.SacrificeAllKeyedForEffect(uuid.Nil, r.Picked, effects.WithN(ctx.ItemTail(braidsSacrificedAskOpponents), types.bits()))
})

// braidsSacrificedAskOpponents is "if you do", once the sacrifice has
// settled, keyed (#4253): the tail is told what really left and N is the
// frozen card types. An on-disk key: never renamed, never reused.
var braidsSacrificedAskOpponents = effects.CardTail("then/braids-arisen-nightmare-ask-opponents", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		// The sacrifice did not land (a departed chooser mid-CR-903.9
		// window would be the only real way); "if you do" was not
		// satisfied.
		return nil
	}
	return braidsOpponentsStep(ctx, braidsFlagsFromBits(o.Tail.N), ctx.Opponents())
})

// braidsOpponentsStep asks the next opponent still owed a question,
// one at a time, in the order Context.Opponents() returns — the same
// strictly-sequential chain Torment of Hailfire's repetitions use and
// for the same reason (#552): each opponent gets ONE prompt built out
// of an option_pick, and a card written as a chain of single-seat
// questions has no other shape to be than a sequence of them, asked
// and answered one at a time rather than batched.
//
// An opponent with no permanent sharing a card type is never asked —
// CR 608.2's "as much as possible" applied at build time — and simply
// takes the consequence.
func braidsOpponentsStep(ctx *effects.Context, types braidsCardTypeFlags, remaining []uuid.UUID) error {
	for len(remaining) > 0 {
		victim := remaining[0]
		rest := remaining[1:]
		p := ctx.Game.PlayerByIDForEffect(victim)
		if p == nil || p.Eliminated {
			remaining = rest
			continue
		}
		matching := braidsMatchingPermanents(ctx.Game, victim, types)
		if len(matching) == 0 {
			return braidsConsequenceThenNext(ctx, types, victim, rest)
		}
		return effects.PickOption{
			Player:   victim,
			Question: "Braids, Arisen Nightmare — sacrifice a permanent that shares a card type with it, or lose 2 life and let its controller draw a card?",
			Options: []game.ChoiceOption{
				{Label: "Don't sacrifice — lose 2 life; Braids's controller draws a card", LifeCost: 2},
				{Label: "Sacrifice a permanent that shares a card type with it", Harm: effects.SacrificeHarm(ctx.Game, matching, 1)},
			},
			ThenKey:  braidsOpponentAnswered,
			WithItem: true,
			Carry:    effects.PackIDLists(rest, matching),
			Nums:     []int{types.bits()},
		}.Apply(ctx)
	}
	return nil
}

// braidsOpponentAnswered is one opponent's answer, keyed (#4253): the
// asking item rides the prompt, the opponents still to be asked and the
// permanents offered ride its Carry (packIDLists), and the frozen card types
// its Nums. Registered in init: the body asks the next opponent, which names
// the key again.
var braidsOpponentAnswered game.OptionPickThen

func init() {
	braidsOpponentAnswered = effects.OptionPickThen("option-pick/braids-arisen-nightmare-sacrifice-or-lose-life", braidsOpponentAnswer)
}

func braidsOpponentAnswer(ctx *effects.Context, r game.OptionPicked) error {
	victim := r.Chooser
	rest, matching := effects.UnpackIDPair(r.Carry)
	bits := 0
	if len(r.Nums) > 0 {
		bits = r.Nums[0]
	}
	types := braidsFlagsFromBits(bits)
	if r.Index == 1 {
		return effects.SacrificeChoice{
			Player:     victim,
			Candidates: matching,
			Question:   "Braids, Arisen Nightmare — sacrifice a permanent that shares a card type with it",
			ThenTail:   effects.WithN(effects.WithCarry(ctx.ItemTail(braidsSacrificedNext), rest...), bits),
		}.Apply(ctx)
	}
	return braidsConsequenceThenNext(ctx, types, victim, rest)
}

// braidsSacrificedNext asks the next opponent once the sacrifice has gone,
// keyed (#4253): Carry is the opponents still to be asked and N the frozen
// card types. An on-disk key: never renamed, never reused.
var braidsSacrificedNext = effects.CardTail("then/braids-arisen-nightmare-next-opponent", func(ctx *effects.Context, o game.TailOutcome) error {
	return braidsOpponentsStep(ctx, braidsFlagsFromBits(o.Tail.N), append([]uuid.UUID(nil), o.Tail.Carry...))
})

// braidsConsequenceThenNext is "that player loses 2 life and you draw a
// card" for one opponent who didn't sacrifice, then the next opponent's
// question, as continuation steps (#4162, CR 608.2c): the draw waits for
// a prompt the life loss asks (a CR 616 order), and the next question
// for one the draw asks (a dredge offer). What the steps need is
// recorded first: the victim, the opponents still owed a question, and
// the frozen card types.
func braidsConsequenceThenNext(ctx *effects.Context, types braidsCardTypeFlags, victim uuid.UUID, rest []uuid.UUID) error {
	ctx.RecordStep(braidsRecord, append([]uuid.UUID{victim}, rest...), types.bits())
	return braidsConsequence.Run(ctx)
}

// braidsRecord is the victim, then the opponents still to ask; and the
// card types as bits.
const braidsRecord = "braids-arisen-nightmare/consequence"

// braidsConsequence is registered in init, because its last step asks
// the next opponent, whose answer runs it again.
var braidsConsequence effects.ThenSteps

func braidsConsequenceSteps() []effects.Applier {
	return []effects.Applier{
		effects.Instruction(func(ctx *effects.Context) error {
			r := ctx.StepRecord(braidsRecord)
			if len(r.IDs) == 0 {
				return nil
			}
			return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), r.IDs[0], -2)
		}),
		effects.DrawCards{N: 1},
		effects.Instruction(func(ctx *effects.Context) error {
			r := ctx.StepRecord(braidsRecord)
			if len(r.IDs) == 0 {
				return nil
			}
			return braidsOpponentsStep(ctx, braidsFlagsFromBits(r.N()), r.IDs[1:])
		}),
	}
}

// bits packs the flags into a number for a step record.
func (t braidsCardTypeFlags) bits() int {
	n := 0
	for i, on := range []bool{t.artifact, t.creature, t.enchantment, t.land, t.planeswalker, t.battle} {
		if on {
			n |= 1 << i
		}
	}
	return n
}

// braidsFlagsFromBits is bits read back.
func braidsFlagsFromBits(n int) braidsCardTypeFlags {
	return braidsCardTypeFlags{
		artifact:     n&(1<<0) != 0,
		creature:     n&(1<<1) != 0,
		enchantment:  n&(1<<2) != 0,
		land:         n&(1<<3) != 0,
		planeswalker: n&(1<<4) != 0,
		battle:       n&(1<<5) != 0,
	}
}

// braidsAnswer is the "yes": pick the permanent to sacrifice among the ones
// still legal. Keyed (#4291).
var braidsAnswer = effects.MayYes("confirm/braids-sacrifice", func(ctx *effects.Context, _ game.ConfirmAnswer) error {
	controller := ctx.Controller()
	return braidsChoosePermanentToSacrifice(ctx, controller, braidsSacrificeCandidates(ctx.Game, controller))
})
