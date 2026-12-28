package effects

import (
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Liliana, Dreadhorde General — Legendary Planeswalker — Liliana
// {4}{B}{B}, loyalty 6:
//
//	"Whenever a creature you control dies, draw a card.
//	 +1: Create a 2/2 black Zombie creature token.
//	 −4: Each player sacrifices two creatures of their choice.
//	 −9: Each opponent chooses a permanent they control of each permanent
//	 type and sacrifices the rest."
//
// −4 gathers each living player's choice in APNAP order, then sacrifices
// all chosen creatures together. A player with fewer than two creatures
// chooses all of them.
//
// −9 is a keep-set: each eligible opponent is asked once, over their
// whole board, for the permanents they keep, and when everyone has
// answered, everything else those opponents control is sacrificed at
// once. The set rule is
// lilianaKeepsOneOfEachType: every permanent type the opponent controls
// has a kept permanent of that type, and every kept permanent stands for
// at least one of those types on its own. A permanent with several
// types may be kept for each of them (an artifact creature can be both
// the artifact and the creature), per the War of the Spark release
// notes. An opponent who would keep everything anyway is not asked.
//
// Battle is a permanent type (CR 110.4), so it counts: permanentTypeNames
// includes it, and the card's "each permanent type" is not limited to the
// five the ruling lists. Supertypes (legendary, basic, snow) never count.
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:     "5e958212-6a5b-4288-8d31-f1572619d7dc",
		Name:         "Liliana, Dreadhorde General",
		Completeness: CompletenessFull,
		Triggered: []game.TriggeredAbility{
			WheneverACreatureYouControlDies("Liliana, Dreadhorde General — draw a card", Do(DrawCards{N: 1})),
		},
		Activated: []ActivatedAbility{
			{
				Label:   "+1: Create a 2/2 black Zombie creature token.",
				Cost:    LoyaltyCost(1),
				Purpose: game.Purpose{Tokens: 1},
				Effect:  Do(CreateToken{Template: TokenCard("2/2 black Zombie"), N: 1}),
			},
			{
				Label:  "−4: Each player sacrifices two creatures of their choice.",
				Cost:   LoyaltyCost(-4),
				Effect: lilianaEachPlayerSacrificesTwo,
			},
			{
				Label: "−9: Each opponent chooses a permanent they control of each permanent type and sacrifices the rest.",
				Cost:  LoyaltyCost(-9),
				// judged37: an opponents-only sacrifice of all but one
				// permanent of each type, as Liliana of the Veil's −6
				// declares its pile split.
				Purpose: game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepSacrifice,
					OpponentsOnly: true, Partial: true, KeepsOneOfEachType: true}},
				Effect: lilianaOpponentsKeepOneOfEachType,
			},
		},
	})
}

// apnapLivingSeats lists the players still in the game in APNAP order (CR
// 101.4), starting with the active player.
func ApnapLivingSeats(g *game.Game) []uuid.UUID {
	var out []uuid.UUID
	n := len(g.Seats)
	for i := 0; i < n; i++ {
		p := g.Seats[g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, i)]
		if p != nil && !p.Eliminated {
			out = append(out, p.ID)
		}
	}
	return out
}

// OpponentsInTurnOrder lists the living opponents of `controller` in turn
// order starting with the next player after them (the -9 ruling: "the next
// opponent in turn order makes all of their choices, then each other
// opponent in turn order does the same"). This is the controller's own
// seat, not the active player's, so it stays right if the ability is ever
// activated off-turn.
//
// CR 102.3: at a table with teams a teammate is not an opponent (ADR 0248
// §6, ADR 0250 §2, #8747), so the controller's teammates are left out. At a
// free-for-all table this is every other living player, as it always was.
// Caller must hold g's lock, as every effect does.
func OpponentsInTurnOrder(g *game.Game, controller uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range OtherPlayersInTurnOrder(g, controller) {
		if g.IsOpponent(controller, id) {
			out = append(out, id)
		}
	}
	return out
}

// OtherPlayersInTurnOrder lists every other living player, teammates
// included, in turn order starting with the next player after
// `controller`. It is the walk an "each player" or "each other player"
// effect makes after (or before) its controller: Veteran Explorer's
// searches, Wheel of Misfortune's numbers, Fortunate Few's choices.
func OtherPlayersInTurnOrder(g *game.Game, controller uuid.UUID) []uuid.UUID {
	n := len(g.Seats)
	start := -1
	for i, p := range g.Seats {
		if p != nil && p.ID == controller {
			start = i
		}
	}
	if start < 0 {
		return nil
	}
	var out []uuid.UUID
	for i := 1; i < n; i++ {
		p := g.Seats[g.SeatInTurnOrderForEffect(start, i)]
		if p != nil && !p.Eliminated {
			out = append(out, p.ID)
		}
	}
	return out
}

func lilianaEachPlayerSacrificesTwo(g *game.Game, item *game.StackItem) error {
	var legs []game.ChooseCardsPrompt
	source := item.SourceCardID
	spec := SacrificeSpec("a creature", Creature())
	for _, seat := range ApnapLivingSeats(g) {
		if !g.CanEffectCauseSacrificeForEffect(seat) {
			continue
		}
		candidates := g.EffectSacrificeCandidatesForEffect(seat, spec)
		if len(candidates) == 0 {
			continue
		}
		n := min(2, len(candidates))
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser: seat, FromPlayer: seat, Source: source,
			Question: "Liliana, Dreadhorde General — choose two creatures to sacrifice",
			Cards:    candidates, Min: n, Max: n, Zone: game.ZoneBattlefield,
			Destination: game.ChooseSacrifice,
		})
	}
	// The collection is plain data (#4290, ADR 0175), so a table waiting on
	// a seat's choice is a restore point.
	return g.ChoosePermanentsInOrderSacrificeForEffect(source, legs)
}

func lilianaOpponentsKeepOneOfEachType(g *game.Game, item *game.StackItem) error {
	var legs []game.ChooseCardsPrompt
	var asked []uuid.UUID
	for _, seat := range OpponentsInTurnOrder(g, item.Controller) {
		if !g.CanEffectCauseSacrificeForEffect(seat) {
			continue
		}
		board := g.EffectSacrificeCandidatesForEffect(seat, nil)
		if len(board) == 0 {
			continue
		}
		cards := make([]game.Card, 0, len(board))
		for _, id := range board {
			if c, ok := g.LookupCardForEffect(id); ok {
				cards = append(cards, c)
			}
		}
		present := PermanentTypesAmong(cards)
		valid := LilianaKeepsOneOfEachType(present)
		if valid(cards) {
			continue
		}
		asked = append(asked, seat)
		legs = append(legs, game.ChooseCardsPrompt{
			Chooser:    seat,
			FromPlayer: seat,
			Source:     item.SourceCardID,
			Question:   "Liliana, Dreadhorde General — choose a permanent you control of each permanent type to keep; the rest are sacrificed",
			Cards:      board,
			Min:        1,
			Max:        len(present),
			Zone:       game.ZoneBattlefield,
			ThenKey:    lilianaKeepLegs[permanentTypeMask(present)],
		})
	}
	if len(legs) == 0 {
		return nil
	}
	// Keyed (#4290, ADR 0175): the seats asked ride the run as its carry,
	// and each leg's set rule is registered for the types its board has.
	return g.ChoosePermanentsInOrderKeyedForEffect(legs, lilianaKeepRest, item.SourceCardID, game.RunData{Carry: asked})
}

// lilianaKeepRest is "the rest are sacrificed": everything the asked
// seats control that they did not keep, as one simultaneous exit, keyed
// (#4290). Carry is the seats asked, in turn order.
var lilianaKeepRest = game.RegisterPromptRunThen("prompt-run/liliana-dreadhorde-general-keep", func(g *game.Game, r game.RunDone) error {
	kept := map[uuid.UUID]bool{}
	for _, id := range r.Picks().Cards() {
		kept[id] = true
	}
	var rest []uuid.UUID
	for _, seat := range r.Carry {
		for _, id := range PermanentsControlledByMatching(g, seat, nil) {
			if !kept[id] {
				rest = append(rest, id)
			}
		}
	}
	if len(rest) == 0 {
		return nil
	}
	return g.SacrificeAllKeyedForEffect(r.Source, rest, game.KeyedTail{})
})

// permanentTypeMask is a set of permanent types as a bit set over
// permanentTypeNames.
func permanentTypeMask(types []string) int {
	mask := 0
	for i, name := range permanentTypeNames {
		if slices.Contains(types, name) {
			mask |= 1 << i
		}
	}
	return mask
}

// lilianaKeepLegs are the −9's per-seat set rules, one for each set of
// permanent types a board can have (the rule depends on them, and a
// registered rule is a function of the picked cards alone): every type in
// the set is covered by a kept permanent, each kept for a different type.
// Registered under keys named for the types ("…-keep-artifact-creature"),
// which are on-disk identities: never renamed, never reused.
var lilianaKeepLegs = func() (legs [1 << 6]game.ChooseCardsThen) {
	// permanentTypeNames has the six permanent types (CR 110.4a).
	for mask := 1; mask < 1<<len(permanentTypeNames); mask++ {
		var present []string
		for i, name := range permanentTypeNames {
			if mask&(1<<i) != 0 {
				present = append(present, name)
			}
		}
		legs[mask] = game.RegisterOrderedPickLegRule(
			"choose-cards/liliana-dreadhorde-general-keep-"+strings.Join(present, "-"),
			LilianaKeepsOneOfEachType(present))
	}
	return legs
}()

// permanentTypeNames are the permanent types (CR 110.4a), lowercase.
var permanentTypeNames = []string{"artifact", "battle", "creature", "enchantment", "land", "planeswalker"}

// permanentTypesOf lists the permanent types card c has.
func PermanentTypesOf(c game.Card) []string {
	var out []string
	for _, t := range permanentTypeNames {
		if c.HasCardType(t) {
			out = append(out, t)
		}
	}
	return out
}

// permanentTypesAmong lists the permanent types any of `cards` has.
func PermanentTypesAmong(cards []game.Card) []string {
	seen := map[string]bool{}
	for _, c := range cards {
		for _, t := range PermanentTypesOf(c) {
			seen[t] = true
		}
	}
	var out []string
	for _, t := range permanentTypeNames {
		if seen[t] {
			out = append(out, t)
		}
	}
	return out
}

// lilianaKeepsOneOfEachType is the −9's set rule over `present`, the
// permanent types the choosing opponent controls: every type in it is
// covered by a kept permanent, and the kept permanents can each be
// assigned a different type they have (each was chosen for something).
func LilianaKeepsOneOfEachType(present []string) func(picked []game.Card) bool {
	return func(picked []game.Card) bool {
		if len(picked) == 0 || len(picked) > len(present) {
			return false
		}
		types := make([][]string, len(picked))
		for i, c := range picked {
			types[i] = PermanentTypesOf(c)
		}
		for _, t := range present {
			covered := false
			for _, ts := range types {
				for _, have := range ts {
					if have == t {
						covered = true
					}
				}
			}
			if !covered {
				return false
			}
		}
		used := map[string]bool{}
		var assign func(i int) bool
		assign = func(i int) bool {
			if i == len(types) {
				return true
			}
			for _, t := range types[i] {
				if used[t] {
					continue
				}
				used[t] = true
				if assign(i + 1) {
					return true
				}
				used[t] = false
			}
			return false
		}
		return assign(0)
	}
}
