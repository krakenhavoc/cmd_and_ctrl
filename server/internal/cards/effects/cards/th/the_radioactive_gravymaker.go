package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Radioactive Gravymaker — Legendary Creature — Human Bard {2}{B}{G}, 3/2
// (Unknown Event, S82 gap7 f077, #6479):
//
//	"Whenever The Radioactive Gravymaker enters or attacks, for each player, put
//	 a gravy counter on up to one target nonland permanent that player controls.
//	 Then proliferate.
//	 Whenever a permanent with a gravy counter on it dies, its controller gets a
//	 rad counter for each gravy counter it had on it. (Yeah, we have to double
//	 check how rad works too.)"
//
// The first trigger has one "up to one" clause per seat (Battle at the Helvault's
// per-player clauses), each bound to its own player so the CR 608.2b re-check
// asks "does THAT player still control it?"; every still-legal pick gets a gravy
// counter, then the controller proliferates (the gravy counters just placed
// included). The second reads the dead permanent's counters as it last existed
// (CR 603.10a) and gives its controller as it left (a stolen permanent's thief,
// not its owner) a rad counter per gravy counter, tokens included. A permanent
// that dies together with the Gravymaker is still seen, since the trigger looks
// back.
//
// No simplification.
const gravymakerRadLabel = "The Radioactive Gravymaker — its controller gets a rad counter for each gravy counter it had"

func init() {
	const gravy = "gravy"
	enters := effects.Targeting(
		effects.WhenThisEntersOrAttacks("The Radioactive Gravymaker — for each player, put a gravy counter on up to one target nonland permanent that player controls, then proliferate",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					if err := (effects.AddCounter{Target: t.ID, Kind: gravy, N: 1}).Apply(ctx); err != nil {
						return err
					}
				}
				return effects.Proliferate{}.Apply(ctx)
			}),
		effects.Gap110PerPlayerClauses("nonland permanent", effects.Nonland()))
	effects.Register(effects.Spec{
		OracleID:     "95a3b0ec-02b8-4615-ac2f-54f967043474",
		Name:         "The Radioactive Gravymaker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			enters,
			{
				Key:     gravymakerRadLabel,
				Watches: []game.EventKind{game.EventLTB},
				AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
					return ev.NewZone == game.ZoneGraveyard && ev.CardID != uuid.Nil && g.LastKnownCountersForEffect(ev.CardID)[gravy] > 0
				},
				// The gravy counters are gone from the record by the time the trigger
				// resolves (CR 603.10a), so the count and the controller as it left
				// ride the item, read as it goes on the stack.
				Build: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) *game.StackItem {
					item := game.NewTriggeredItem(source, gravymakerRadLabel)
					item.Params.Amount = g.LastKnownCountersForEffect(ev.CardID)[gravy]
					if c, ok := g.LookupCardForEffect(ev.CardID); ok {
						item.Params.Player = effects.LeftUnderControlOf(ev, c)
					}
					return item
				},
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.PlayerGetsRadCounters(g, item.Controller, item.Params.Player, item.Params.Amount)
				},
			},
		},
	})
}
