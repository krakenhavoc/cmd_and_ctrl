package cardsh

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// High and Dry Black Market — Phenomenon (Unknown Event playtest, GAP7
// seam S7-01, #6479):
//
//	"Whenever you planeswalk here, starting with you, each player chooses
//	 up to 5 ♦ worth of modes and may choose the same mode more than once.
//	 (Then Planeswalk away from this phenomenon.)
//	 ♦ — Create a Treasure Token.
//	 ♦ ♦ — Draw a card.
//	 ♦ ♦ ♦ — Create a 3/2 colorless Shapeshifter creature token with
//	 Changeling."
//
// A phenomenon (CR 312, ADR 0216 slice 5) whose one ability prints
// "whenever you planeswalk here", which is planeswalking to it (CR
// 701.31d), the moment it is encountered. Each player, starting with the
// planar controller and then in turn order, chooses one of the sixteen
// ways to spend up to five ♦ on the three modes (any number of each, five
// ♦ at most, none at all included); the choices ride the prompts as data,
// so a table waiting on any seat is a restore point. Once everyone has
// chosen, each player in that order gets their modes, in the order they
// are printed (CR 700.2): their Treasures, their cards, then their
// Shapeshifters (Black Market Connections' row). The phenomenon stays face
// up until the last mode is done (CR 704.6f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4b0e9c83-867a-4dc1-ac15-3b00952f75c7",
		Name:         "High and Dry Black Market",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThis("High and Dry Black Market — starting with you, each player chooses up to five ♦ worth of modes",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return highAndDryAskNext(ctx, effects.PlayersInTurnOrderFrom(g, item.Controller), nil, nil)
				}),
		},
	})
}

// highAndDryChoice is one way to spend up to five ♦: Treasures (♦ each),
// cards (♦♦ each) and Shapeshifters (♦♦♦ each).
type highAndDryChoice struct{ treasures, cards, shapeshifters int }

// highAndDryChoices is every way, the most ♦ first so the first option
// is a full spend; the index is the answer's on-disk meaning.
var highAndDryChoices = func() []highAndDryChoice {
	var out []highAndDryChoice
	for spend := 5; spend >= 0; spend-- {
		for s := spend / 3; s >= 0; s-- {
			for d := (spend - 3*s) / 2; d >= 0; d-- {
				if t := spend - 3*s - 2*d; t >= 0 {
					out = append(out, highAndDryChoice{treasures: t, cards: d, shapeshifters: s})
				}
			}
		}
	}
	return out
}()

func (c highAndDryChoice) label() string {
	var parts []string
	plural := func(n int, one, many string) {
		if n == 1 {
			parts = append(parts, "1 "+one)
		} else if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", n, many))
		}
	}
	plural(c.treasures, "Treasure", "Treasures")
	plural(c.cards, "card drawn", "cards drawn")
	plural(c.shapeshifters, "Shapeshifter", "Shapeshifters")
	if len(parts) == 0 {
		return "Nothing"
	}
	return strings.Join(parts, ", ")
}

// highAndDryAskNext asks the next player; once nobody is left, each asked
// player gets their modes. `asked` and `picks` are parallel.
func highAndDryAskNext(ctx *effects.Context, order, asked []uuid.UUID, picks []int) error {
	g, item := ctx.Game, ctx.Item
	if len(order) > 0 {
		options := make([]game.ChoiceOption, len(highAndDryChoices))
		for i, c := range highAndDryChoices {
			options[i] = game.ChoiceOption{Label: c.label()}
		}
		g.QueueOptionPickForEffect(game.OptionPickPrompt{
			Chooser:  order[0],
			Source:   item.SourceCardID,
			Question: "High and Dry Black Market — choose up to five ♦ worth of modes: ♦ a Treasure, ♦♦ draw a card, ♦♦♦ a 3/2 Shapeshifter with changeling (the same mode more than once is fine)",
			Options:  options,
			ThenKey:  highAndDryPicked,
			Carry:    append([]uuid.UUID{item.Controller}, effects.PackIDLists(order, asked)...),
			Nums:     picks,
			Asked:    game.NewAskedItem(item),
		})
		return nil
	}
	for i, p := range asked {
		if i >= len(picks) || picks[i] < 0 || picks[i] >= len(highAndDryChoices) {
			continue
		}
		c := highAndDryChoices[picks[i]]
		gctx := ctx.AsGroupMember()
		if c.treasures > 0 {
			if err := (effects.CreateToken{Controller: p, Template: effects.TreasureToken(), N: c.treasures}).Apply(gctx); err != nil {
				return err
			}
		}
		if c.cards > 0 {
			if err := (effects.DrawCards{Player: p, N: c.cards}).Apply(ctx); err != nil {
				return err
			}
		}
		if c.shapeshifters > 0 {
			if err := (effects.CreateToken{Controller: p, Template: effects.TokenCard("3/2 colorless Shapeshifter with changeling"), N: c.shapeshifters}).Apply(gctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// highAndDryPicked is one player's answer. Registered in init because it
// asks the next player, which names the key again.
var highAndDryPicked game.OptionPickThen

func init() {
	highAndDryPicked = effects.OptionPickThen("option-pick/high-and-dry-black-market-modes", func(ctx *effects.Context, r game.OptionPicked) error {
		lists := effects.UnpackIDLists(r.Carry)
		for len(lists) < 2 {
			lists = append(lists, nil)
		}
		order, asked := lists[0], lists[1]
		if len(order) == 0 {
			return nil
		}
		pick := r.Index
		if r.Option == nil {
			// Unanswered (the chooser left): nothing for them.
			pick = -1
		}
		asked = append(append([]uuid.UUID(nil), asked...), order[0])
		return highAndDryAskNext(ctx, order[1:], asked, append(append([]int(nil), r.Nums...), pick))
	})
}
