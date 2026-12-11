package cardsp

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pair o' Dice Lost — Instant {3}{G}{G} (Unfinity, S82 gap7 batch f024):
//
//	"Roll two six-sided dice. Return any number of cards with total mana
//	 value X or less from your graveyard to your hand, where X is the total
//	 of those results. Exile Pair o' Dice Lost."
//
// The total is known only after the roll, so the pick is a keyed
// choose-cards prompt whose set rule is "total mana value N or less" for the
// N the two dice made (2 to 12), one registered continuation per N (a rule
// captures nothing, so each N has its own, "choose-cards/pair-o-dice-lost-N").
// The spell exiles itself as the prompt is asked, so it is never among the
// cards that can come back, and it is exiled when nothing is returned, too.
//
// No simplification.
func init() {
	for n := 2; n <= 12; n++ {
		limit := n
		pairODiceLostPicks[n] = effects.AskedPickRule(fmt.Sprintf("choose-cards/pair-o-dice-lost-%d", n),
			func(picked []game.Card) bool {
				total := 0
				for _, c := range picked {
					total += c.ManaValue()
				}
				return total <= limit
			},
			func(ctx *effects.Context, r game.CardsChosen) error {
				for _, id := range r.Picked {
					if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneHand}).Apply(ctx); err != nil {
						return err
					}
				}
				return nil
			})
	}
	effects.Register(effects.Spec{
		OracleID:     "6562ab6b-6f18-42fd-9365-f058a71465cc",
		Name:         "Pair o' Dice Lost",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RollDice{Sides: 6, N: 2, Then: pairODiceLostRolled}.Apply(ctx)
		},
	})
}

// pairODiceLostPicks is the continuation for each possible total.
var pairODiceLostPicks = map[int]game.ChooseCardsThen{}

var pairODiceLostRolled = effects.CardTail("dice/pair-o-dice-lost", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	x := 0
	for _, r := range o.Rolls {
		x += r
	}
	// "Exile Pair o' Dice Lost" as it finishes: out of the stack, so it
	// is not a graveyard card to come back.
	if z := ctx.Game.FindCardZoneForEffect(ctx.Source()); z != nil && z.Kind == game.ZoneStack {
		if err := (effects.ExileTarget{Target: ctx.Source()}).Apply(ctx); err != nil {
			return err
		}
	}
	var cands []uuid.UUID
	if p := ctx.PlayerByID(ctx.Controller()); p != nil && p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			if c.ManaValue() <= x && c.InstanceID != ctx.Source() {
				cands = append(cands, c.InstanceID)
			}
		}
	}
	pick, ok := pairODiceLostPicks[x]
	if len(cands) == 0 || !ok {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: fmt.Sprintf("Pair o' Dice Lost — return any number of cards with total mana value %d or less from your graveyard to your hand", x),
		Cards:    cands,
		Min:      0,
		Max:      len(cands),
		ThenKey:  pick,
		LiveZone: game.ZoneGraveyard,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})
