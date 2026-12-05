package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Human—Time Lord Meta-Crisis — Phenomenon (Doctor Who, GAP7 batch f264,
// #6479):
//
//	"When you encounter Human—Time Lord Meta-Crisis, each player chooses
//	 one or two creatures they control. Each player creates a token that's
//	 a copy of the first creature they chose, except it isn't legendary.
//	 Then each player who chose a second creature puts a number of +1/+1
//	 counters on the token they created equal to the power of the second
//	 creature they chose. (Then planeswalk away from this phenomenon.)"
//
// A phenomenon (CR 312, ADR 0216 slice 5). The plan filed it under S7-27
// (wall-clock time) for "a second"; that is "a second creature", so the
// card needs no clock. Each player with a creature, in APNAP order (CR
// 101.4), chooses a first creature, then (if they control another) a
// second one or none; the choices are not targeting. Once everyone has
// chosen, each chooser in the same order creates a token copy of their
// first creature with Legendary taken off (CR 707.9b, Quantum
// Misalignment's exception). Then each player who chose a second creature
// puts +1/+1 counters equal to its power, read then (its last-known power
// if it has left), on each token their copy created. The choices and the
// tokens ride the prompts and tails as data, so a table waiting on any
// seat is a restore point.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "96e26369-ae5d-4a77-adaa-d34b25af076f",
		Name:         "Human—Time Lord Meta-Crisis",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouEncounterThis("Human—Time Lord Meta-Crisis — each player copies a creature they control, with counters from a second",
				func(g *game.Game, item *game.StackItem) error {
					return metaCrisisAskNext(effects.NewContext(g, item), metaCrisisState{order: effects.ApnapPlayers(g)})
				}),
		},
	})
}

// metaCrisisState is the whole resolution as ID lists: the players still
// to choose, each chooser with their first creature (parallel), each
// player who chose a second creature with it (parallel), and each token a
// copy created with its creator (parallel).
type metaCrisisState struct {
	order                []uuid.UUID
	choosers, firsts     []uuid.UUID
	secondOwners, second []uuid.UUID
	tokenOwners, tokens  []uuid.UUID
}

func (s metaCrisisState) pack() []uuid.UUID {
	return effects.PackIDLists(s.order, s.choosers, s.firsts, s.secondOwners, s.second, s.tokenOwners, s.tokens)
}

func unpackMetaCrisis(carry []uuid.UUID) metaCrisisState {
	l := effects.UnpackIDLists(carry)
	for len(l) < 7 {
		l = append(l, nil)
	}
	return metaCrisisState{order: l[0], choosers: l[1], firsts: l[2], secondOwners: l[3], second: l[4], tokenOwners: l[5], tokens: l[6]}
}

// metaCrisisCreatures is the creatures player controls, but except.
func metaCrisisCreatures(g *game.Game, player, except uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == player && c.IsCreature() && c.InstanceID != except {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// metaCrisisAskNext asks the next player with a creature for their first
// creature; once nobody is left the copies are made.
func metaCrisisAskNext(ctx *effects.Context, s metaCrisisState) error {
	g, item := ctx.Game, ctx.Item
	for len(s.order) > 0 {
		player := s.order[0]
		s.order = s.order[1:]
		candidates := metaCrisisCreatures(g, player, uuid.Nil)
		if len(candidates) == 0 {
			continue
		}
		g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   item.SourceCardID,
			Question: "Human—Time Lord Meta-Crisis — choose the first creature you control. You create a token that's a copy of it, except it isn't legendary.",
			Cards:    candidates,
			Min:      1,
			Max:      1,
			ThenKey:  metaCrisisFirstPick,
			LiveZone: game.ZoneBattlefield,
			Carry:    effects.PackIDLists([]uuid.UUID{player}, s.pack()),
			Asked:    game.NewAskedItem(item),
		})
		return nil
	}
	return metaCrisisCopyNext(ctx, s)
}

// metaCrisisCopyNext creates the next chooser's token copy; the tail
// records the tokens and goes on. Once every copy is made the counters go
// on.
func metaCrisisCopyNext(ctx *effects.Context, s metaCrisisState) error {
	if len(s.choosers) == 0 {
		return metaCrisisCounters(ctx, s)
	}
	chooser, first := s.choosers[0], s.firsts[0]
	s.choosers, s.firsts = s.choosers[1:], s.firsts[1:]
	tail := ctx.ItemTail(metaCrisisCopied)
	tail.Carry = effects.PackIDLists([]uuid.UUID{chooser}, s.pack())
	return effects.CreateTokenCopiesTogether{
		Controller: chooser,
		Copies:     []uuid.UUID{first},
		Except:     func(tok *game.Card) { tok.TypeLine = effects.RemoveLegendaryFromTypeLine(tok.TypeLine) },
		Then:       tail,
	}.Apply(ctx)
}

// metaCrisisCounters puts, for each player who chose a second creature,
// +1/+1 counters equal to its power on each token their copy created.
func metaCrisisCounters(ctx *effects.Context, s metaCrisisState) error {
	g := ctx.Game
	for i, owner := range s.secondOwners {
		if i >= len(s.second) {
			break
		}
		n := metaCrisisPowerOf(g, s.second[i])
		if n <= 0 {
			continue
		}
		for j, tok := range s.tokens {
			if j >= len(s.tokenOwners) || s.tokenOwners[j] != owner {
				continue
			}
			if err := effects.NothingIfGone((effects.AddCounter{Target: tok, Kind: game.CounterPlusOne, N: n}).Apply(ctx)); err != nil {
				return err
			}
		}
	}
	return nil
}

// metaCrisisPowerOf is the second creature's power now, or as it last
// existed on the battlefield (CR 608.2h).
func metaCrisisPowerOf(g *game.Game, id uuid.UUID) int {
	if effects.OnBattlefield(g, id) {
		return effects.B31CurrentPowerOf(g, id)
	}
	if info, ok := g.LastKnownPermanentForEffect(id); ok {
		return info.Power
	}
	return 0
}

// metaCrisisSplit reads a carry made of a one-player list and a packed
// state.
func metaCrisisSplit(carry []uuid.UUID) (uuid.UUID, metaCrisisState) {
	player := uuid.Nil
	for i, id := range carry {
		if id == uuid.Nil {
			if i > 0 {
				player = carry[0]
			}
			return player, unpackMetaCrisis(carry[i+1:])
		}
	}
	return player, metaCrisisState{}
}

// The keys below are on-disk identities: never renamed, never reused.
// Registered in init because each continues the walk, which names the
// keys again.
var (
	metaCrisisFirstPick  game.ChooseCardsThen
	metaCrisisSecondPick game.ChooseCardsThen
	metaCrisisCopied     game.TailRef
)

func init() {
	metaCrisisFirstPick = effects.AskedPick("choose-cards/human-time-lord-meta-crisis-first", func(ctx *effects.Context, r game.CardsChosen) error {
		player, s := metaCrisisSplit(r.Carry)
		if len(r.Picked) == 0 || player == uuid.Nil {
			// Not answered (the chooser left): no copy for them.
			return metaCrisisAskNext(ctx, s)
		}
		first := r.Picked[0]
		s.choosers = append(append([]uuid.UUID(nil), s.choosers...), player)
		s.firsts = append(append([]uuid.UUID(nil), s.firsts...), first)
		others := metaCrisisCreatures(ctx.Game, player, first)
		if len(others) == 0 {
			return metaCrisisAskNext(ctx, s)
		}
		ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:  player,
			Source:   ctx.Item.SourceCardID,
			Question: "Human—Time Lord Meta-Crisis — you may choose a second creature you control. Your token gets +1/+1 counters equal to its power.",
			Cards:    others,
			Min:      0,
			Max:      1,
			ThenKey:  metaCrisisSecondPick,
			LiveZone: game.ZoneBattlefield,
			Carry:    effects.PackIDLists([]uuid.UUID{player}, s.pack()),
			Asked:    game.NewAskedItem(ctx.Item),
		})
		return nil
	})
	metaCrisisSecondPick = effects.AskedPick("choose-cards/human-time-lord-meta-crisis-second", func(ctx *effects.Context, r game.CardsChosen) error {
		player, s := metaCrisisSplit(r.Carry)
		if len(r.Picked) > 0 && player != uuid.Nil {
			s.secondOwners = append(append([]uuid.UUID(nil), s.secondOwners...), player)
			s.second = append(append([]uuid.UUID(nil), s.second...), r.Picked[0])
		}
		return metaCrisisAskNext(ctx, s)
	})
	metaCrisisCopied = effects.CardTail("human-time-lord-meta-crisis/copied", func(ctx *effects.Context, o game.TailOutcome) error {
		player, s := metaCrisisSplit(o.Tail.Carry)
		for _, id := range o.IDs {
			s.tokenOwners = append(append([]uuid.UUID(nil), s.tokenOwners...), player)
			s.tokens = append(append([]uuid.UUID(nil), s.tokens...), id)
		}
		return metaCrisisCopyNext(ctx, s)
	})
}
