package game

import (
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"
)

// Mulligans in turn order (CR 103.5, issue #2237).
//
// After the starting player is determined, each player in turn order,
// starting with the starting player, decides whether to keep or
// mulligan. Everyone who mulliganed redraws, and the process repeats
// in turn order for those players only. A player who kept is done.
//
// State: Player.MulliganDecided is true for a seat that has answered in
// the current round. The seat that decides next is derived, never
// stored: the first seat from StartingSeat, in seat order, that is not
// eliminated, has not kept and has not answered this round. When no
// such seat is left the round is over; the seats that mulliganed (the
// ones that have not kept) get a fresh round, and when every live seat
// has kept the window closes.
//
// Engine simplification: a mulligan redraws at once instead of after
// the round. The redraw uses the seat's own shuffle stream and nobody
// else's decision reads it, so only the moment the new hand is dealt
// differs from the paper order, not what anyone can know.

// ErrNotYourMulligan is returned by KeepHand and Mulligan when another
// seat is the one deciding (CR 103.5), or this seat has already
// answered in the current round.
var ErrNotYourMulligan = errors.New("game: it is not your turn to decide on your opening hand")

// ErrNoMoreMulligans is returned by Mulligan inside the window once the
// seat's counted mulligans have reached the starting hand size: its
// opening hand would be zero cards (CR 103.5, ADR 0168 decision 1).
var ErrNoMoreMulligans = errors.New("game: no further mulligans: your opening hand would be zero cards")

// The London mulligan (CR 103.5, ADR 0168).
//
// A mulligan inside the window always draws OpeningHandSize. The cost
// is paid when the seat keeps: it puts N cards from its hand on the
// bottom of its library in an order it chooses, where N is its
// mulligans taken less the free first one of a multiplayer game
// (CR 103.5c, CR 800.6; a game that began with more than two players,
// CR 100.1b). The rule's own order bottoms as part of each mulligan;
// bottoming once at keep leads to the same games (ADR 0168 decision 2).
//
// The keep raises Brainstorm's pair of prompts: pick N of the hand,
// then order them on the bottom. Player.mulliganBottoming is true from
// the keep until the cards are down, and the window does not close
// while any live seat is still bottoming. The other seats go on
// deciding meanwhile: a seat that kept is not the decider any more.

// freeMulligansLocked is how many of a seat's mulligans cost nothing:
// one in a multiplayer game (CR 103.5c), none in a two-player game,
// or the table's FreeMulligans house rule when it gives more (#3387).
// Unlimited is math.MaxInt: no count of mulligans reaches it. Caller
// must hold g.mu.
func (g *Game) freeMulligansLocked() int {
	set := g.Settings.EffectiveFreeMulligans()
	if set == FreeMulligansUnlimited {
		return math.MaxInt
	}
	rules := 0
	if g.startingPlayerCountLocked() > 2 {
		rules = 1
	}
	return max(rules, set)
}

// countedMulligansLocked is p's mulligans that count toward the cards
// it bottoms and the mulligans it may take (CR 103.5c).
func (g *Game) countedMulligansLocked(p *Player) int {
	return max(0, p.MulligansTaken-g.freeMulligansLocked())
}

// MulliganBottomCountLocked is how many cards p puts on the bottom of
// its library if it keeps now: its counted mulligans, at most its hand.
// Caller must hold g.mu (read is enough); exported for the view
// builder and the legal-move enumerator, which already hold it.
func (g *Game) MulliganBottomCountLocked(p *Player) int {
	n := g.countedMulligansLocked(p)
	if p.Hand != nil {
		n = min(n, len(p.Hand.Cards))
	}
	return n
}

// MulliganNextBottomLocked is how many cards p would put on the bottom
// if it took one more mulligan and then kept: what the mulligan costs.
func (g *Game) MulliganNextBottomLocked(p *Player) int {
	return min(g.startingHandSizeLocked(p), max(0, p.MulligansTaken+1-g.freeMulligansLocked()))
}

// MulliganAllowedLocked reports whether p may take another mulligan
// inside the window: its counted mulligans have not yet reached the
// starting hand size (CR 103.5). Caller must hold g.mu.
func (g *Game) MulliganAllowedLocked(p *Player) bool {
	return g.countedMulligansLocked(p) < g.startingHandSizeLocked(p)
}

// queueMulliganBottomLocked asks p, which has just kept, to put n cards
// from its hand on the bottom of its library in any order. A hand of
// exactly n skips the pick and asks only for the order, and one card
// has no order (PutInLibraryInChosenOrderThenForEffect places it).
// When the cards are down, the seat stops gating the window.
//
// Caller must hold g.mu.
func (g *Game) queueMulliganBottomLocked(p *Player, n int) {
	if p.Hand == nil || n <= 0 {
		return
	}
	hand := make([]uuid.UUID, 0, len(p.Hand.Cards))
	for i := range p.Hand.Cards {
		hand = append(hand, p.Hand.Cards[i].InstanceID)
	}
	n = min(n, len(hand))
	if n == 0 {
		return
	}
	seat := p.ID
	p.mulliganBottoming = true
	cards := "1 card"
	if n > 1 {
		cards = fmt.Sprintf("%d cards", n)
	}
	if n == len(hand) {
		_ = g.orderMulliganBottomLocked(seat, hand)
		return
	}
	id := g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:  seat,
		Question: fmt.Sprintf("London mulligan — put %s from your hand on the bottom of your library", cards),
		Cards:    hand,
		Min:      n,
		Max:      n,
		// #4301: keyed, so the pick is a restore point. The seat is the
		// prompt's chooser; the live-zone re-check rides LiveZone.
		ThenKey:  londonMulliganPick,
		LiveZone: ZoneHand,

		Destination: ChooseLibraryBottom,
	})
	// The hand is a hidden zone: only its owner sees what it is asked.
	if _, c := g.findChoiceLocked(id); c != nil {
		c.private = true
	}
}

// londonMulliganPick is the seat's pick of the cards to bottom (#4301), a
// registered continuation: the cards are the answer and the seat the
// prompt's chooser, so nothing is captured. A pick that ended unanswered
// (the seat left, or its cards did) orders nothing and still releases the
// window. An on-disk key.
var londonMulliganPick ChooseCardsThen

// londonMulliganDown is "the cards are down" (#4301), the tail of the
// order prompt: the seat stops gating the window. Tail.Player is the seat.
// An on-disk key.
var londonMulliganDown TailRef

func init() {
	londonMulliganPick = RegisterChooseCardsThen("choose-cards/london-mulligan-bottom", func(g *Game, r CardsChosen) error {
		return g.orderMulliganBottomLocked(r.Chooser, r.Picked)
	})
	londonMulliganDown = RegisterTail("london-mulligan/cards-down", func(g *Game, o TailOutcome) error {
		if q := g.playerByIDLocked(o.Tail.Player); q != nil {
			q.mulliganBottoming = false
		}
		g.settleMulliganLocked()
		return nil
	})
}

// orderMulliganBottomLocked asks `seat` for the order of the cards it is
// putting on the bottom of its library. The prompt is keyed
// (ThenTail, #4301). Caller must hold g.mu.
func (g *Game) orderMulliganBottomLocked(seat uuid.UUID, picked []uuid.UUID) error {
	return g.PutInLibraryInChosenOrderThenForEffect(PutInLibrarySpec{
		Chooser:   seat,
		Cards:     picked,
		From:      ZoneHand,
		Placement: LibraryPlaceBottom,
		Reason:    "London mulligan — in what order do they go on the bottom? (the first is nearest the top)",
		// The cards are down: this seat stops gating the window.
		ThenTail: KeyedTail{Ref: londonMulliganDown, Player: seat},
	})
}

// MulliganDeciderLocked returns the seat that decides next, or -1 when
// no seat has an open decision. Caller must hold g.mu (read is enough); exported for the
// view builder, which already holds it.
func (g *Game) MulliganDeciderLocked() int {
	n := len(g.Seats)
	if !g.MulligansOpen || g.OpeningRoll != nil || n == 0 {
		return -1
	}
	for k := 0; k < n; k++ {
		i := (g.StartingSeat + k) % n
		p := g.Seats[i]
		if p == nil || p.Eliminated || p.HandKept || p.MulliganDecided {
			continue
		}
		return i
	}
	return -1
}

// MulliganDecider is the seat that has to answer keep or mulligan now,
// or -1 when none does (no window, or the opening roll is open). Takes
// the read lock.
func (g *Game) MulliganDecider() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.MulliganDeciderLocked()
}

// settleMulliganLocked advances the mulligan window after any change
// to it: a keep, a mulligan, or a departure. It starts the next round
// for the seats that mulliganed, and closes the window when every live
// seat has kept. Safe to call at any time; it does nothing outside the
// window. Caller must hold g.mu.
func (g *Game) settleMulliganLocked() {
	if g.State != StateActive || !g.MulligansOpen || g.OpeningRoll != nil {
		return
	}
	if g.MulliganDeciderLocked() >= 0 {
		return
	}
	allKept, bottoming := true, false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if !p.HandKept {
			allKept = false
			p.MulliganDecided = false
		}
		if p.mulliganBottoming {
			bottoming = true
		}
	}
	if !allKept {
		// Next round: the seats that mulliganed, in turn order again.
		return
	}
	if bottoming {
		// ADR 0168 decision 4: the hands are not final until every
		// keeper's cards are on the bottom. The last one to finish
		// settles the window again.
		return
	}
	g.MulligansOpen = false
	// CR 903.4b, 103.2c: each CR 903.4b commander's colour is revealed,
	// or asked for, before the opening-hand actions (commander_color.go).
	g.offerCommanderColorChoicesLocked()
	// CR 103.6: the starting hands are final, so the seats holding a
	// card that lets them begin the game with it on the battlefield are
	// asked, in turn order from the starting player (ADR 0133). The
	// prompts hold the table the way any open choice does.
	// S10-20: a "you become the starting player" reveal (Impatient
	// Iguana) holds the first step until it is answered
	// (starting_player_reveal.go).
	holdFirstStep := g.offerOpeningHandActionsLocked()
	// CR 901.5 (ADR 0216 §3): a Planechase table's starting plane is
	// turned face up once the hands are kept. See planechase.go for why
	// this comes as the opening-hand prompts are queued.
	g.turnUpStartingPlaneLocked()
	// "At the beginning of the game" (a vanguard's ability): the hands are
	// final and the opening-hand actions are on their way, before the
	// first turn begins. Only a Vanguard table has such abilities, so only
	// it logs the event; every other game's log is as it always was.
	hasVanguard := false
	for _, p := range g.Seats {
		if p != nil && vanguardOf(p) != nil {
			hasVanguard = true
		}
	}
	if hasVanguard {
		// "You begin the game with … on the battlefield" (a vanguard's
		// ability, Elvish Champion Avatar): there before anything at the
		// beginning of the game triggers.
		if err := g.createVanguardStartingTokensLocked(); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: "vanguard starting tokens: " + err.Error()})
		}
		var starter uuid.UUID
		if sp := g.Seats[g.StartingSeat%len(g.Seats)]; sp != nil {
			starter = sp.ID
		}
		g.EmitEvent(Event{Kind: EventBeginGame, Actor: starter})
	}
	// CR 727.4 (#3856): in a restarted game, the effect that restarted
	// it finishes resolving now, just before the first turn's untap
	// step. Its entry begins that step when it is done (restart.go).
	if g.runRestartTailLocked() {
		return
	}
	if holdFirstStep {
		return
	}
	// First-step entry happens here, not at Start: the cursor has been
	// parked on Untap with NoPriority since Start, waiting for everyone
	// to commit. Run the hook now so the starting seat's auto-untap
	// fires and the cursor advances to Upkeep. (S13.)
	g.runStepEntryHooksLocked()
}
