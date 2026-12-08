package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Your Turn at the Merch Booth — Phenomenon (Unknown Event playtest; S82
// GAP9 h013, seam S9-06, #6479):
//
//	"When you encounter this phenomenon, each player gets @@@. Starting
//	 with you, each player may spend their @.
//	 @@ — Draw a card.
//	 @ — Create a 1/1 Fblthp Toy artifact creature token.
//	 (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). @ is a counter on the player
// (CounterAt), a resource with no rule but this card's. As the encounter
// trigger resolves each player still in the game gets three; then, in turn
// order starting with the planar controller, each player is asked again
// and again what to spend: "@@ — Draw a card" while they have two or more,
// "@ — Create a 1/1 Fblthp Toy artifact creature token" while they have
// one, or stop. Each answer removes that many @ from them and does the
// thing for them. The questions are keyed option picks carrying the players
// still to ask, so a table waiting on one is a restore point. @ a player
// keeps has nothing more to be spent on. The Fblthp Toy token (no colour
// given: colourless) is defined by this text (SelfDefinedTokens). The
// planar controller planeswalks away once the trigger has resolved
// (CR 704.6f).
//
// No simplification.

const (
	yourTurnMerchOracle = "17678455-850e-4f37-8144-bc311446718f"
	yourTurnMerchName   = "Your Turn at the Merch Booth"
	yourTurnMerchDraw   = "@@ — Draw a card."
	yourTurnMerchToken  = "@ — Create a 1/1 Fblthp Toy artifact creature token."
	yourTurnMerchStop   = "Stop spending @."
)

var yourTurnMerchToy game.Card

func init() {
	yourTurnMerchAnswered = game.RegisterOptionPickThen("option-pick/s82-seam9-06-your-turn-at-the-merch-booth", yourTurnMerchAnswer)
	yourTurnMerchToy = effects.SelfDefinedTokenRow("1/1 colorless Fblthp Toy artifact creature", yourTurnMerchOracle)
	effects.Register(effects.Spec{
		OracleID:     yourTurnMerchOracle,
		Name:         yourTurnMerchName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis(yourTurnMerchName+" — each player gets @@@ and may spend it", yourTurnMerchEncounter),
		},
	})
}

// yourTurnMerchEncounter gives each player three @ and asks the first.
func yourTurnMerchEncounter(g *game.Game, item *game.StackItem) error {
	order := effects.PlayersInTurnOrderFrom(g, item.Controller)
	for _, p := range order {
		if err := g.AddPlayerCounterByForEffect(item.Controller, p, effects.CounterAt, 3); err != nil {
			return err
		}
	}
	return yourTurnMerchAsk(g, item.SourceCardID, game.NewAskedItem(item), order)
}

// yourTurnMerchAsk asks the first player in `players` who still has @ what
// to spend; the rest ride the prompt.
func yourTurnMerchAsk(g *game.Game, source uuid.UUID, asked *game.AskedItem, players []uuid.UUID) error {
	for len(players) > 0 {
		p := g.PlayerByIDForEffect(players[0])
		if p == nil || p.Eliminated || p.Counters[effects.CounterAt] <= 0 {
			players = players[1:]
			continue
		}
		have := p.Counters[effects.CounterAt]
		var options []game.ChoiceOption
		if have >= 2 {
			options = append(options, game.ChoiceOption{Label: yourTurnMerchDraw})
		}
		options = append(options, game.ChoiceOption{Label: yourTurnMerchToken}, game.ChoiceOption{Label: yourTurnMerchStop})
		g.QueueOptionPickForEffect(game.OptionPickPrompt{
			Chooser:  p.ID,
			Source:   source,
			Question: yourTurnMerchName + " — spend your @?",
			Options:  options,
			ThenKey:  yourTurnMerchAnswered,
			Carry:    append([]uuid.UUID(nil), players...),
			Asked:    asked,
		})
		return nil
	}
	return nil
}

// yourTurnMerchAnswered is the keyed continuation of each question,
// registered in init (it asks again through yourTurnMerchAsk, which names
// it). An on-disk key.
var yourTurnMerchAnswered game.OptionPickThen

// yourTurnMerchAnswer spends the answer's @, does its thing, and asks again:
// the same player after a spend, the next one after a stop.
func yourTurnMerchAnswer(g *game.Game, r game.OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	players := r.Carry
	who := players[0]
	var asked *game.AskedItem
	if r.Asked != nil {
		asked = game.NewAskedItem(r.Asked)
	}
	cost := 0
	switch {
	case r.Option == nil || r.Option.Label == yourTurnMerchStop:
		return yourTurnMerchAsk(g, r.Source, asked, players[1:])
	case r.Option.Label == yourTurnMerchDraw:
		cost = 2
	case r.Option.Label == yourTurnMerchToken:
		cost = 1
	default:
		return nil
	}
	p := g.PlayerByIDForEffect(who)
	if p == nil || p.Eliminated || p.Counters[effects.CounterAt] < cost {
		return yourTurnMerchAsk(g, r.Source, asked, players[1:])
	}
	if err := g.AddPlayerCounterByForEffect(who, who, effects.CounterAt, -cost); err != nil {
		return err
	}
	if cost == 2 {
		if err := g.DrawNForEffect(who, 1); err != nil {
			return err
		}
	} else if r.Asked != nil {
		ctx := effects.NewContext(g, r.Asked)
		if err := (effects.CreateToken{Controller: who, Template: yourTurnMerchToy, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return yourTurnMerchAsk(g, r.Source, asked, players)
}
