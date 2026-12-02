package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mindblaze — Sorcery {5}{R} (Champions of Kamigawa, S82 OLD gap batch d113,
// #5603):
//
//	"Choose a nonland card name and a number greater than 0. Target player
//	 reveals their library. If that library contains exactly the chosen number
//	 of cards with the chosen name, Mindblaze deals 8 damage to that player.
//	 Then that player shuffles."
//
// Scrying Glass's number prompt, then Thought Hemorrhage's card-name prompt,
// both as the spell resolves and before the library is shown, so the order
// the two are asked in cannot be told apart. The name is free text (CR 201.2)
// and "nonland" is enforced where the engine can: a land named matches
// nothing. A card has the name when any face has it (CR 201.2b). The library is
// revealed to the table (CR 701.20a), counted, and shuffled afterwards whether
// or not the damage was dealt. An illegal target does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "31f3a9f3-881e-4dc9-b71d-5d1fc86477bf",
		Name:         "Mindblaze",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target player"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			legal := ctx.LegalTargets()
			if len(legal) == 0 || legal[0].Kind != game.TargetPlayer {
				return nil
			}
			return effects.ChooseNumber{
				Min:      1,
				NoMax:    true,
				Question: "Mindblaze — choose a number greater than 0",
				Unit:     game.PayAmountOther,
				Goal:     func(*effects.Context) int { return 1 },
				Carry:    []uuid.UUID{legal[0].ID},
				Then:     mindblazeNumber,
			}.Apply(ctx)
		},
	})
}

// mindblazeNumber is the number's answer: the card name is asked next, with
// the target player carried and the number held on the tail. An on-disk key.
var mindblazeNumber = effects.NumberThen("number/s82-gap5-d113-mindblaze", func(ctx *effects.Context, r game.NumberAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	ctx.Game.QueueCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
		"Mindblaze — choose a nonland card name",
		effects.WithCarry(effects.WithN(ctx.ItemTail(mindblazeNamed), r.Number), r.Carry[0]))
	return nil
})

// mindblazeNamed is the name's answer (the tail's Word): the library is
// revealed and its cards of that name counted against the number (the tail's
// N), 8 damage on an exact match, then the shuffle. An on-disk key.
var mindblazeNamed = effects.CardTail("then/s82-gap5-d113-mindblaze-named", func(ctx *effects.Context, o game.TailOutcome) error {
	target, name := effects.TailCarry0(o), o.Tail.Word
	p := ctx.PlayerByID(target)
	if p == nil {
		return nil
	}
	n := 0
	for i := range p.Library.Cards {
		for _, viewer := range ctx.Game.Seats {
			p.Library.Cards[i].AddKnower(viewer.ID)
		}
		if c := p.Library.Cards[i]; name != "" && !c.IsLand() && game.CardNameMatches(c, name) {
			n++
		}
	}
	if n == o.Tail.N {
		if err := (effects.DealDamage{Source: ctx.Source(), Target: target, Amount: 8}).Apply(ctx); err != nil {
			return err
		}
	}
	return ctx.Game.ShuffleLibraryForEffect(target)
})
