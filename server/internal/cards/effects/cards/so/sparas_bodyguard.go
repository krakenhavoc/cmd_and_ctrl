package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spara's Bodyguard — Creature — Rhino Warrior {G}{W}{U}, 3/3 (Alchemy:
// Streets of New Capenna, S82 GAP7 f130, #6479):
//
//	"When Spara's Bodyguard enters the battlefield, you may choose a creature
//	 card in your hand. If you do, it perpetually gains 'This creature enters
//	 the battlefield with an additional shield counter on it.' Otherwise, put
//	 a shield counter on Spara's Bodyguard. (If it would be dealt damage or
//	 destroyed, remove a shield counter from it instead.)
//	 At the beginning of each combat, Spara's Bodyguard gets +1/+1 until end of
//	 turn for each shield counter among other creatures you control."
//
// The pick is a choice, hidden from the table, asked only when the hand holds a
// creature card; declining it or having none is the "otherwise" branch. The
// gained clause is an entry replacement in a bundle this card registers
// (ADR 0093), granted perpetually (S7-04) and read by the entry pipeline as the
// card's own (game/perpetual_entry.go). The combat boost counts the shield
// counters on the other creatures its controller controls as the trigger
// resolves.
//
// No simplification.
func init() {
	const (
		name = "Spara's Bodyguard"
		key  = "sparas-bodyguard/enters-with-shield"
	)
	picked := game.RegisterChooseCardsThen("choose-cards/sparas-bodyguard-shield", func(g *game.Game, r game.CardsChosen) error {
		if r.Asked == nil {
			return nil
		}
		ctx := effects.NewContext(g, r.Asked)
		if len(r.Picked) > 0 {
			return effects.PerpetuallyModifyCard(ctx, r.Picked[0], game.GrantAbilitiesMod(key))
		}
		return sparasBodyguardShieldSelf(ctx)
	})
	effects.Register(effects.Spec{
		OracleID:     "c3ea054e-018a-4870-bb87-d8dd08834bfd",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:          key,
			Replacements: []game.ReplacementEffect{effects.B10EntersWithCounters(game.CounterShield, 1, "This creature enters the battlefield with an additional shield counter on it.")},
			Text:         "This creature enters the battlefield with an additional shield counter on it.",
		}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(name+" — you may choose a creature card in your hand; if you do, it perpetually gains an additional shield counter on entering, otherwise put a shield counter on this creature",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return c.IsCreature() }, true, false, false)
					if len(ids) == 0 {
						return sparasBodyguardShieldSelf(ctx)
					}
					g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
						Chooser:    item.Controller,
						FromPlayer: item.Controller,
						Source:     item.SourceCardID,
						Question:   name + " — you may choose a creature card in your hand to perpetually gain an additional shield counter on entering",
						Cards:      ids,
						Min:        0,
						Max:        1,
						LiveZone:   game.ZoneHand,
						ThenKey:    picked,
						Asked:      game.NewAskedItem(item),
					})
					return nil
				}),
			effects.AtBeginningOfEachCombat(name+" — +1/+1 until end of turn for each shield counter among other creatures you control",
				func(g *game.Game, item *game.StackItem) error {
					n := 0
					for _, c := range g.BattlefieldCardsForEffect() {
						if c.Controller == item.Controller && c.IsCreature() && c.InstanceID != item.SourceCardID {
							n += c.Counters[game.CounterShield]
						}
					}
					if n == 0 {
						return nil
					}
					return effects.BoostUntilEOT{Target: item.SourceCardID, Power: n, Toughness: n, Label: name + " — +1/+1 for each shield counter"}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// sparasBodyguardShieldSelf is the "otherwise": a shield counter on the Bodyguard,
// if it is still the object that triggered.
func sparasBodyguardShieldSelf(ctx *effects.Context) error {
	if ctx.Item == nil || effects.SourceIsNewObject(ctx.Game, ctx.Item) {
		return nil
	}
	return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterShield, N: 1}.Apply(ctx)
}
