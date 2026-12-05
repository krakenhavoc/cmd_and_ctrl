package cardsd

import (
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Desert Cenote — Land — Desert (Alchemy: Tarkir, S82 GAP7 f100, #6479):
//
//	"If you were the starting player, this land enters tapped.
//	 As this land enters, choose up to two colors from among cards in your
//	 hand.
//	 {T}: Add {C}.
//	 {T}: Add one mana of a chosen color."
//
// The enters-tapped clause is a self replacement judged for the player entering
// it (g.StartingSeat took the first turn). As it enters its controller is asked
// for up to two colors among the cards in their hand: first any color a card
// in hand has, or none, then, for the second, any other such color or none. The
// chosen colors are stored on the permanent (Tablet of the Guilds' seam) and the
// second mana ability offers exactly those; with none chosen it adds nothing,
// and the land still taps for {C}. A hand with no colored card offers nothing.
//
// No simplification.
func init() {
	desertCenotePicked = effects.OptionPickThen("option-pick/desert-cenote-color", desertCenotePickedBody)
	effects.Register(effects.Spec{
		OracleID:     "2aad700b-12d4-4935-b455-2b6857c4cdca",
		Name:         "Desert Cenote",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.SelfEntersTappedUnless(func(g *game.Game, controller uuid.UUID) bool {
				return g.StartingSeat < 0 || g.StartingSeat >= len(g.Seats) || g.Seats[g.StartingSeat].ID != controller
			}),
		},
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			desertCenoteAsk(ctx.Game, card.Controller, card.InstanceID, "")
			return nil
		},
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "Add {C}"},
			{
				Cost: effects.ManaAbilityCost{Tap: true},
				ProducedFunc: func(g *game.Game, _, source uuid.UUID) string {
					chosen := g.ChosenColorOf(source)
					if chosen == "" {
						return ""
					}
					return "{" + strings.Join(strings.Split(chosen, ""), "|") + "}"
				},
				Label: "Add one mana of a chosen color",
			},
		},
	})
}

// desertCenoteColors is the colors, in WUBRG order, among the cards in
// `player`'s hand other than those already `taken`.
func desertCenoteColors(g *game.Game, player uuid.UUID, taken string) []string {
	p := g.PlayerByIDForEffect(player)
	if p == nil {
		return nil
	}
	var out []string
	for _, col := range []string{"W", "U", "B", "R", "G"} {
		if strings.Contains(taken, col) {
			continue
		}
		for _, c := range p.Hand.Cards {
			if c.HasColor(col) {
				out = append(out, col)
				break
			}
		}
	}
	return out
}

// desertCenoteAsk offers the colors left among the hand (and "none") for the
// next of the two choices; `taken` is the one already stored.
func desertCenoteAsk(g *game.Game, player, source uuid.UUID, taken string) {
	colors := desertCenoteColors(g, player, taken)
	if len(colors) == 0 {
		return
	}
	names := map[string]string{"W": "White", "U": "Blue", "B": "Black", "R": "Red", "G": "Green"}
	words := append(append([]string(nil), colors...), "none")
	options := make([]game.ChoiceOption, len(words))
	for i, w := range words {
		if w == "none" {
			options[i] = game.ChoiceOption{Label: "No color"}
		} else {
			options[i] = game.ChoiceOption{Label: names[w]}
		}
	}
	question := "Desert Cenote — choose up to two colors from among cards in your hand"
	if taken != "" {
		question = "Desert Cenote — choose a second color from among cards in your hand, or none"
	}
	g.QueueOptionPickForEffect(game.OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: question,
		Options:  options,
		ThenKey:  desertCenotePicked,
		Carry:    []uuid.UUID{player, source},
		Words:    words,
	})
}

// desertCenotePicked stores the color and asks for the second. Registered from
// init (the continuation reaches desertCenoteAsk, which names the key): an
// on-disk key, never renamed, never reused.
var desertCenotePicked game.OptionPickThen

func desertCenotePickedBody(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) == 0 || r.Index < 0 || r.Index >= len(r.Words) || r.Words[r.Index] == "none" {
		return nil
	}
	source := r.Carry[0]
	ctx.Game.AppendChosenColorForEffect(source, r.Words[r.Index])
	if taken := ctx.Game.ChosenColorOf(source); len(taken) < 2 {
		desertCenoteAsk(ctx.Game, r.Chooser, source, taken)
	}
	return nil
}
