package game

import (
	"strings"

	"github.com/google/uuid"
)

// clash.go — the CR 701.30 keyword action "clash" (#5424).
//
//	701.30a To clash, a player reveals the top card of their library.
//	That player may then put that card on the bottom of their library.
//	701.30b "Clash with an opponent" means "Choose an opponent. You and
//	that opponent each clash."
//	701.30c Each clashing player reveals the top card of their library
//	at the same time. Then those players decide in APNAP order (see
//	rule 101.4) where to put those cards, then those cards move at the
//	same time.
//	701.30d A player wins a clash if that player revealed a card with a
//	higher mana value than all other cards revealed in that clash.
//
// One verb, built from parts that already exist: the reveal is
// RevealTopOfLibraryForEffect, and each "top or bottom" question is a
// keyed option pick, so a table waiting on one is a restore point and a
// clasher who leaves the game with the question open is read as "leave it
// on top" (the option pick's drop default) and the clash still finishes,
// unless the one who left controlled the effect, which ends with them
// (CR 800.4a).
// The whole clash rides the prompt as plain data: the two players, the two
// revealed cards, who won, what has been decided so far and the tail the
// card handed in.
//
// The winner is settled by the reveal (CR 701.30d reads the cards
// "revealed", not where they went), so it is worked out once, then, and
// carried. A player whose library was empty revealed no card and so cannot
// win; the other clasher's card is then higher than "all other cards
// revealed" because there are none, and that player wins. Equal mana
// values, or two empty libraries, have no winner.
//
// A card moved to the bottom of its own library has not changed zones, so
// it is lifted out and pushed under, as a scry's bottom lane is: no
// replacement window opens and no zone-move event fires. It was revealed
// and is one card, so everyone still knows it and knows where it is.
//
// Not built: a CR 614 window on the action. No printed card has one.

// EventClashed records that a player clashed (CR 701.30a), once the cards
// of the clash have moved (CR 701.30c). Actor is that player, Target the
// player they clashed with, Source the card whose effect told them to, and
// Label where their revealed card went: ClashPutOnBottom, ClashKeptOnTop,
// or "" when their library was empty and they revealed nothing. Amount is 1
// when Actor won the clash (CR 701.30d), 0 otherwise, so "whenever you
// clash ... if you won" reads it. One per clashing player, the effect's
// controller first.
const EventClashed EventKind = "clashed"

// EventClashWon records that a player won a clash (CR 701.30d): Actor is
// the winner, Target the player they clashed with, Source the card whose
// effect told them to clash. It follows the clash's EventClashed pair, and
// is not emitted for a clash nobody won. "Whenever you win a clash"
// watches it (Marvo, Deep Operative).
const EventClashWon EventKind = "clash_won"

// The Label of an EventClashed.
const (
	ClashPutOnBottom = "bottom"
	ClashKeptOnTop   = "top"
)

// The two answers to a clash's question, in the order they are offered.
// The first is the one that can always be taken.
const (
	clashTopLabel    = "Leave it on top of your library"
	clashBottomLabel = "Put it on the bottom of your library"
)

// clashRun is one clash in flight. Index 0 is the player whose effect
// said to clash, the others are the players they clash with: one for
// "clash with an opponent" (CR 701.30b), every opponent for "clash with
// each opponent" (S9-17, Clash Me Outside).
type clashRun struct {
	source  uuid.UUID
	players []uuid.UUID
	// cards are the revealed cards, uuid.Nil for a player who revealed
	// none, in the order of players.
	cards []uuid.UUID
	// winner is the index of the player who won, or -1.
	winner int
	// asked and bottom are what has been asked and answered so far, as
	// masks over the indexes of players.
	asked, bottom int
	// each marks "clash with each opponent": the rest of the card is told
	// the winner and the card they revealed, not the one opponent.
	each bool
	// then is the rest of the card.
	then KeyedTail
}

// carry and nums are the run as a prompt's plain data; clashRunFrom reads
// it back. carry is the players then their cards; nums is the winner, the
// two masks, the index being asked and, for a clash with each opponent
// only, a fifth entry 1. A two-player clash's data is laid out as it
// always was.
func (r clashRun) carry() []uuid.UUID {
	out := make([]uuid.UUID, 0, 2*len(r.players))
	out = append(out, r.players...)
	return append(out, r.cards...)
}

func (r clashRun) nums(asking int) []int {
	n := []int{r.winner, r.asked, r.bottom, asking}
	if r.each {
		n = append(n, 1)
	}
	return n
}

func clashBit(m, i int) bool { return m&(1<<i) != 0 }

// clashRunFrom rebuilds the run a clash question carried, and the index
// of the player it was asked of. False for a prompt that carries no run.
func clashRunFrom(r OptionPicked) (clashRun, int, bool) {
	n := len(r.Carry) / 2
	if n < 2 || len(r.Carry) != 2*n || len(r.Nums) < 4 || r.Nums[3] < 0 || r.Nums[3] >= n {
		return clashRun{}, 0, false
	}
	return clashRun{
		source:  r.Source,
		players: append([]uuid.UUID(nil), r.Carry[:n]...),
		cards:   append([]uuid.UUID(nil), r.Carry[n:]...),
		winner:  r.Nums[0],
		asked:   r.Nums[1],
		bottom:  r.Nums[2],
		each:    len(r.Nums) > 4 && r.Nums[4] == 1,
		then:    r.Tail,
	}, r.Nums[3], true
}

// ClashForEffect has `player` clash with `opponent` on behalf of `source`
// (CR 701.30): each reveals the top card of their library at the same
// time, each then decides in APNAP order whether that card goes to the
// bottom, and the cards move together. Choosing the opponent ("clash with
// an opponent", CR 701.30b) is the caller's.
//
// `then` is the rest of the card, run once the clash is over: its
// TailOutcome.Amount is 1 when `player` won the clash and 0 otherwise, and
// its TailOutcome.IDs is the one player clashed with ("that player",
// Captivating Glance); empty when no opponent was chosen.
// Pass the zero tail when nothing follows. The questions are prompts, so a
// statement after this call would run before they are answered.
//
// Caller must hold g.mu.
func (g *Game) ClashForEffect(source, player, opponent uuid.UUID, then KeyedTail) error {
	return g.clashAmongLocked(source, []uuid.UUID{player, opponent}, false, then)
}

// ClashWithEachOpponentForEffect is "clash with each opponent" (S9-17,
// Clash Me Outside): `player` and every opponent still in the game clash
// in ONE clash. Each reveals the top card of their library at the same
// time, each then decides in APNAP order whether that card goes to the
// bottom, and the cards move together (CR 701.30c). A player wins if
// their card had a higher mana value than all other cards revealed in
// that clash (CR 701.30d), so at most one player wins.
//
// `then` runs once the clash is over: its TailOutcome.Amount is 1 when
// `player` won and 0 otherwise, and its TailOutcome.IDs is the winner and
// the card they revealed, in that order, or empty when nobody won. With
// no opponent there is no clash and `then` is told nobody won.
//
// Caller must hold g.mu.
func (g *Game) ClashWithEachOpponentForEffect(source, player uuid.UUID, then KeyedTail) error {
	players := []uuid.UUID{player}
	for _, id := range g.apnapSeatsExceptLocked(player) {
		if g.playerInGameLocked(id) {
			players = append(players, id)
		}
	}
	if len(players) < 2 || !g.playerInGameLocked(player) {
		return then.RunTold(g, nil, 0)
	}
	return g.clashAmongLocked(source, players, true, then)
}

// clashAmongLocked reveals for every clasher (CR 701.30c: at the same
// time, before anyone decides), settles the winner (CR 701.30d) and asks
// the first question.
//
// Caller must hold g.mu.
func (g *Game) clashAmongLocked(source uuid.UUID, players []uuid.UUID, each bool, then KeyedTail) error {
	run := clashRun{source: source, players: players, cards: make([]uuid.UUID, len(players)), winner: -1, each: each, then: then}
	values := make([]int, len(players))
	for i, id := range run.players {
		p := g.playerByIDLocked(id)
		if p == nil || p.Eliminated {
			continue
		}
		revealed := g.RevealTopOfLibraryForEffect(id, source, 1, "Clash")
		if len(revealed) == 0 {
			continue
		}
		top, ok := g.cardInZoneLocked(p.Library, revealed[0])
		if !ok {
			continue
		}
		run.cards[i] = top.InstanceID
		// A card with no mana cost has mana value 0 (CR 202.3a).
		values[i] = top.ManaValue()
	}
	// CR 701.30d: higher than ALL other cards revealed. A player who
	// revealed nothing cannot win.
	for i := range run.players {
		if run.cards[i] == uuid.Nil {
			continue
		}
		higher := true
		for j := range run.players {
			if j != i && run.cards[j] != uuid.Nil && values[j] >= values[i] {
				higher = false
				break
			}
		}
		if higher {
			run.winner = i
			break
		}
	}
	return g.clashAskNextLocked(run)
}

// ClashWithAnOpponentForEffect is "clash with an opponent" (CR 701.30b):
// `player` chooses an opponent, then the two clash (ClashForEffect, which
// documents `then`). The choice is part of the action, made as the effect
// resolves, so it is a question and not a target. When no opponent can be
// chosen there is no clash and `then` is told `player` did not win.
//
// Caller must hold g.mu.
func (g *Game) ClashWithAnOpponentForEffect(source, player uuid.UUID, then KeyedTail) error {
	opponents := g.eligibleChosenPlayersLocked(g.apnapSeatsExceptLocked(player))
	if len(opponents) > 0 && g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: "Clash — choose an opponent to clash with",
		Options:  g.seatChoiceOptionsLocked(opponents),
		ThenKey:  clashOpponentChosen,
		Tail:     then,
	}) != uuid.Nil {
		return nil
	}
	return then.RunTold(g, nil, 0)
}

// clashOpponentChosen is the answer to "clash with an opponent": the clash
// with the opponent chosen, or the rest of the card with no clash when the
// question ended unanswered. An on-disk key: never renamed, never reused.
var clashOpponentChosen = RegisterOptionPickThen("option-pick/engine-clash-opponent", func(g *Game, r OptionPicked) error {
	if r.Option == nil || r.Option.Player == uuid.Nil {
		return r.Tail.RunTold(g, nil, 0)
	}
	return clashWith(g, r.Source, r.Chooser, r.Option.Player, r.Tail)
})

// clashAskNextLocked asks the next clasher, in APNAP order, where their
// revealed card goes, or finishes the clash when nobody is left to ask.
//
// Caller must hold g.mu.
func (g *Game) clashAskNextLocked(run clashRun) error {
	for _, seat := range g.apnapSeatsExceptLocked(uuid.Nil) {
		for i, id := range run.players {
			if id != seat || clashBit(run.asked, i) || run.cards[i] == uuid.Nil {
				continue
			}
			run.asked |= 1 << i
			if g.QueueOptionPickForEffect(OptionPickPrompt{
				Chooser:  id,
				Source:   run.source,
				Question: g.clashQuestionLocked(run, i),
				Options:  []ChoiceOption{{Label: clashTopLabel}, {Label: clashBottomLabel}},
				ThenKey:  clashDecided,
				Carry:    run.carry(),
				Nums:     run.nums(i),
				Tail:     run.then,
			}) != uuid.Nil {
				return nil
			}
		}
	}
	return g.clashFinishLocked(run)
}

// clashQuestionLocked is the question clasher i is asked: their own card,
// and what a clasher who decided before them did (CR 701.30c: the
// decisions are made in order, so the later one is made knowing the
// earlier).
//
// Caller must hold g.mu.
func (g *Game) clashQuestionLocked(run clashRun, i int) string {
	q := "Clash — you revealed " + g.clashCardNameLocked(run, i) + ". Where do you put it?"
	var told []string
	for other := range run.players {
		if other == i || !clashBit(run.asked, other) || run.cards[other] == uuid.Nil {
			continue
		}
		where := "left " + g.clashCardNameLocked(run, other) + " on top of their library"
		if clashBit(run.bottom, other) {
			where = "is putting " + g.clashCardNameLocked(run, other) + " on the bottom of their library"
		}
		told = append(told, g.seatLabelLocked(run.players[other])+" "+where)
	}
	if len(told) == 0 {
		return q
	}
	return q + " (" + strings.Join(told, "; ") + ".)"
}

// clashCardNameLocked is the name of clasher i's revealed card.
//
// Caller must hold g.mu.
func (g *Game) clashCardNameLocked(run clashRun, i int) string {
	if p := g.playerByIDLocked(run.players[i]); p != nil {
		if c, ok := g.cardInZoneLocked(p.Library, run.cards[i]); ok {
			return nameOr(c.Name, "the revealed card")
		}
	}
	return "the revealed card"
}

// clashDecided is the answer to a clash's question: record it, then ask
// the next clasher or finish. A question that ended unanswered (its player
// left the game) leaves the card where it is. An on-disk key: never
// renamed, never reused.
var clashDecided = RegisterOptionPickThen("option-pick/engine-clash", func(g *Game, r OptionPicked) error {
	run, i, ok := clashRunFrom(r)
	if !ok {
		return nil
	}
	if r.Option != nil && r.Option.Label == clashBottomLabel {
		run.bottom |= 1 << i
	}
	return clashAskNext(g, run)
})

// clashAskNext is clashAskNextLocked, reached through a variable so the
// package's initialisation order has no cycle (a clash's answer asks the
// next question).
var clashAskNext func(g *Game, run clashRun) error

// clashWith is ClashForEffect, reached the same way.
var clashWith func(g *Game, source, player, opponent uuid.UUID, then KeyedTail) error

func init() {
	clashAskNext = func(g *Game, run clashRun) error { return g.clashAskNextLocked(run) }
	clashWith = func(g *Game, source, player, opponent uuid.UUID, then KeyedTail) error {
		return g.ClashForEffect(source, player, opponent, then)
	}
}

// clashFinishLocked moves the cards (CR 701.30c: at the same time, once
// every decision is in), says who clashed and who won, and runs the rest
// of the card. A card that is no longer on top of its library when the
// answers are in stays where it is.
//
// Caller must hold g.mu.
func (g *Game) clashFinishLocked(run clashRun) error {
	where := make([]string, len(run.players))
	for i, id := range run.players {
		if run.cards[i] == uuid.Nil {
			continue
		}
		where[i] = ClashKeptOnTop
		p := g.playerByIDLocked(id)
		if !clashBit(run.bottom, i) || p == nil || p.Eliminated || p.Library == nil {
			continue
		}
		if n := p.Library.Size(); n == 0 || p.Library.Cards[n-1].InstanceID != run.cards[i] {
			continue
		}
		c, err := p.Library.Remove(run.cards[i])
		if err != nil {
			continue
		}
		p.Library.PushBottom(c)
		where[i] = ClashPutOnBottom
	}
	for i, id := range run.players {
		if !g.playerInGameLocked(id) {
			continue
		}
		won := 0
		if run.winner == i {
			won = 1
		}
		g.EmitEvent(Event{Kind: EventClashed, Actor: id, Target: run.clashedWith(i), Source: run.source, Label: where[i], Amount: won})
	}
	if w := run.winner; w >= 0 && g.playerInGameLocked(run.players[w]) {
		g.EmitEvent(Event{Kind: EventClashWon, Actor: run.players[w], Target: run.clashedWith(w), Source: run.source})
	}
	won := 0
	if run.winner == 0 {
		won = 1
	}
	if run.each {
		var ids []uuid.UUID
		if w := run.winner; w >= 0 {
			ids = []uuid.UUID{run.players[w], run.cards[w]}
		}
		return run.then.RunTold(g, ids, won)
	}
	return run.then.RunTold(g, []uuid.UUID{run.players[1]}, won)
}

// clashedWith is the player clasher i clashed with, an event's Target: the
// other clasher of a two-player clash. In a clash with each opponent an
// opponent clashed with the player whose effect it was, and that player
// clashed with everyone, so their events name no one.
func (r clashRun) clashedWith(i int) uuid.UUID {
	switch {
	case len(r.players) == 2:
		return r.players[1-i]
	case i == 0:
		return uuid.Nil
	default:
		return r.players[0]
	}
}
