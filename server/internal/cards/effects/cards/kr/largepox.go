package cardskr

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Largepox — Sorcery {B}{B}{B}{B} (Mystery Booster 2 playtest, GAP9 seam
// S9-19, #6479):
//
//	"Each player discards a card, then loses 1 life, then sacrifices an
//	 artifact, a creature, an enchantment, a land, a planeswalker, and a
//	 tribal permanent, then exiles a card from their graveyard, then puts
//	 the top card of their library into their graveyard, then removes a
//	 counter from a permanent they control, then gets a poison counter."
//
// Smallpox's chain, eight steps long, each step done by every player
// before the next begins and each choice made in APNAP order (CR 101.4):
//
//  1. each player discards a card;
//  2. each player loses 1 life;
//  3. each player sacrifices an artifact, then a creature, then an
//     enchantment, then a land, then a planeswalker, then a tribal
//     (Kindred) permanent: one permanent stands for one type, so an
//     artifact creature sacrificed as the artifact is gone before the
//     creature is chosen (Tomb of Annihilation's Oubliette reads its list
//     the same way);
//  4. each player chooses a card in their graveyard, and those cards are
//     exiled together;
//  5. each player's top card is put into their graveyard, together (not a
//     mill: the card doesn't say so);
//  6. each player chooses a permanent they control with a counter on it,
//     and then, if it has counters of more than one kind, which kind; one
//     of those counters is removed;
//  7. each player gets a poison counter.
//
// A player who has nothing for a step (no card in hand, no permanent of
// the type, an empty graveyard, no counters) does as much as they can
// (CR 608.2c) and the chain goes on. Every step is keyed, so a table
// waiting on any player's choice is a restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5eee53e8-dd44-4b75-a8eb-18f8721bd6ac",
		Name:         "Largepox",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return ctx.Game.EachPlayerDiscardsThenKeyedForEffect(uuid.Nil,
				game.DiscardPrompt{Source: ctx.Source(), N: 1, Question: "Largepox — discard a card"},
				largepoxDiscarded, []uuid.UUID{ctx.Controller()})
		},
	})
}

// largepoxSacrifices is step 3's six edicts, in printed order.
var largepoxSacrifices = []struct {
	label string
	match effects.CardPredicate
}{
	{"an artifact", effects.Artifact()},
	{"a creature", effects.Creature()},
	{"an enchantment", effects.Enchantment()},
	{"a land", effects.Land()},
	{"a planeswalker", effects.Planeswalker()},
	{"a tribal permanent", effects.Kindred()},
}

// largepoxSacrificed[i] runs once the i-th edict is done: the next edict,
// or step 4 after the last. Registered in init because each names the
// next. On-disk keys.
var largepoxSacrificed [6]effects.EdictThen

func init() {
	for i := range largepoxSacrificed {
		largepoxSacrificed[i] = effects.RegisterEdictThen("prompt-run/largepox-sacrificed-"+[]string{"artifact", "creature", "enchantment", "land", "planeswalker", "tribal"}[i],
			func(ctx *effects.Context, _ game.PromptedSacrifices) error {
				if i+1 < len(largepoxSacrifices) {
					return largepoxSacrifice(ctx, i+1)
				}
				return largepoxExileFromGraveyards(ctx)
			})
	}
}

// largepoxDiscarded is steps 2 and 3, once every discard has landed.
var largepoxDiscarded = effects.RunThen("prompt-run/largepox-discarded", func(ctx *effects.Context, _ game.RunDone) error {
	if err := effects.EachPlayerLifeChanges(ctx, -1); err != nil {
		return err
	}
	return largepoxSacrifice(ctx, 0)
})

func largepoxSacrifice(ctx *effects.Context, i int) error {
	return effects.EachPlayerSacrifices{
		Match: largepoxSacrifices[i].match,
		Label: largepoxSacrifices[i].label,
		Keyed: largepoxSacrificed[i],
	}.Apply(ctx)
}

// largepoxExileFromGraveyards is step 4: one keyed choose_cards run, a leg
// per player with a card in their graveyard.
func largepoxExileFromGraveyards(ctx *effects.Context) error {
	g := ctx.Game
	players := effects.ApnapOrder(g, effects.TablePlayers(ctx))
	var legs []game.ChooseCardsPrompt
	for _, id := range players {
		cards := effects.GraveyardCardIDs(ctx, id, func(game.Card) bool { return true })
		if len(cards) == 0 {
			continue
		}
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser: id, FromPlayer: id, Source: ctx.Source(),
			Question: "Largepox — exile a card from your graveyard",
			Cards:    cards, Zone: game.ZoneGraveyard, Min: 1, Max: 1,
		})
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, largepoxExiled, ctx.Source(), ctx.RunData(players))
	return err
}

// largepoxExiled exiles the chosen cards together, then step 5.
var largepoxExiled = effects.RunThen("prompt-run/largepox-exiled", func(ctx *effects.Context, r game.RunDone) error {
	picks := r.Picks()
	var all []uuid.UUID
	for _, id := range r.Carry {
		all = append(all, picks.By(id)...)
	}
	then := ctx.ItemTail(largepoxMill)
	if len(all) == 0 {
		return then.Run(ctx.Game, nil)
	}
	return ctx.Game.ExileCardsKeyedForEffect(all, then)
})

// largepoxMill is step 5: the top card of each library is put into its
// owner's graveyard, then step 6. The key is on disk and keeps its name.
var largepoxMill = effects.CardTail("then/largepox-mill", func(ctx *effects.Context, _ game.TailOutcome) error {
	players := effects.ApnapOrder(ctx.Game, effects.TablePlayers(ctx))
	var tops []uuid.UUID
	for _, id := range players {
		if top, err := ctx.PlayerByID(id).Library.Top(); err == nil {
			tops = append(tops, top.InstanceID)
		}
	}
	return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(tops, ctx.ItemTail(largepoxChooseCounters))
})

// largepoxChooseCounters is step 6's first half: each player with a
// permanent that has a counter on it chooses one.
var largepoxChooseCounters = effects.CardTail("then/largepox-choose-counters", func(ctx *effects.Context, _ game.TailOutcome) error {
	g := ctx.Game
	players := effects.ApnapOrder(g, effects.TablePlayers(ctx))
	var legs []game.ChooseCardsPrompt
	for _, id := range players {
		cards := effects.PermanentsControlledByMatching(g, id, func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return len(largepoxKinds(c)) > 0
		})
		if len(cards) == 0 {
			continue
		}
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser: id, FromPlayer: id, Source: ctx.Source(),
			Question: "Largepox — remove a counter from a permanent you control: choose the permanent",
			Cards:    cards, Zone: game.ZoneBattlefield, Min: 1, Max: 1,
		})
	}
	_, err := g.ChooseCardsRunThenKeyedForEffect(legs, largepoxCountersChosen, ctx.Source(), ctx.RunData(players))
	return err
})

// largepoxCountersChosen is step 6's second half: the chosen permanents'
// counters come off, player by player in APNAP order, each player asked
// which kind when there is more than one.
var largepoxCountersChosen = effects.RunThen("prompt-run/largepox-counters-chosen", func(ctx *effects.Context, r game.RunDone) error {
	picks := r.Picks()
	var pairs []uuid.UUID
	for _, id := range r.Carry {
		if p := picks.By(id); len(p) > 0 {
			pairs = append(pairs, id, p[0])
		}
	}
	return largepoxRemoveNext(ctx, pairs)
})

// largepoxRemoveNext removes a counter for the head of `pairs` (player,
// permanent), asking which kind when there are several, and goes on;
// with nobody left, step 7.
func largepoxRemoveNext(ctx *effects.Context, pairs []uuid.UUID) error {
	g := ctx.Game
	for len(pairs) >= 2 {
		player, perm, rest := pairs[0], pairs[1], pairs[2:]
		c, ok := g.LookupCardForEffect(perm)
		kinds := []string(nil)
		if ok && c.Controller == player {
			kinds = largepoxKinds(c)
		}
		switch len(kinds) {
		case 0:
		case 1:
			if err := g.AddCounterByForEffect(player, perm, kinds[0], -1); err != nil {
				return err
			}
		default:
			opts := make([]game.ChoiceOption, len(kinds))
			for i, k := range kinds {
				opts[i] = game.ChoiceOption{Label: k}
			}
			return effects.PickOption{
				Player:   player,
				Question: "Largepox — which counter do you remove from " + c.PublicName() + "?",
				Options:  opts,
				ThenKey:  largepoxKindChosen,
				Carry:    append([]uuid.UUID{player, perm}, rest...),
				WithItem: true,
			}.Apply(ctx)
		}
		pairs = rest
	}
	return largepoxPoison(ctx)
}

// largepoxKindChosen removes one counter of the kind chosen (the first
// kind when the question went unanswered), then goes on. An on-disk key,
// registered in init because the answer may ask the next player.
var largepoxKindChosen game.OptionPickThen

func init() {
	largepoxKindChosen = effects.OptionPickThen("option-pick/largepox-counter-kind", largepoxKindAnswered)
}

func largepoxKindAnswered(ctx *effects.Context, r game.OptionPicked) error {
	if len(r.Carry) < 2 {
		return nil
	}
	player, perm, rest := r.Carry[0], r.Carry[1], r.Carry[2:]
	g := ctx.Game
	if c, ok := g.LookupCardForEffect(perm); ok && c.Controller == player {
		kinds := largepoxKinds(c)
		kind := ""
		if r.Option != nil {
			kind = r.Option.Label
		}
		if kind == "" || c.Counters[kind] <= 0 {
			if len(kinds) > 0 {
				kind = kinds[0]
			}
		}
		if kind != "" {
			if err := g.AddCounterByForEffect(player, perm, kind, -1); err != nil {
				return err
			}
		}
	}
	return largepoxRemoveNext(ctx, rest)
}

// largepoxPoison is step 7: each player gets a poison counter.
func largepoxPoison(ctx *effects.Context) error {
	for _, id := range effects.ApnapOrder(ctx.Game, effects.TablePlayers(ctx)) {
		if err := ctx.Game.AddPlayerCounterByForEffect(ctx.Controller(), id, game.CounterPoison, 1); err != nil {
			return err
		}
	}
	return nil
}

// largepoxKinds is the kinds of counter on c, sorted.
func largepoxKinds(c game.Card) []string {
	var out []string
	for k, n := range c.Counters {
		if n > 0 {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
