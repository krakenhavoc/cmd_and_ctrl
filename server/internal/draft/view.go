package draft

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// View is a draft as one seat may see it: the JSON payload of a `draft`
// frame (docs/protocol.md) and of the HTTP answers that return a draft.
//
// # Hidden information
//
// CR 905.1c: "During the draft, a player can look only at cards in the
// booster pack they are currently drafting from, cards they have
// already drafted, ..." A View therefore holds cards in three fields
// only (Pack, Picks, Pool), and all three are the viewer's own. Every
// other seat appears as a PlayerView, which has no card field at all: a
// name, whether it is still picking, and how many cards it has drafted.
// There is no unfiltered view to redact, so nothing can leak by a
// filter being forgotten. TestNoSeatSeesAnotherSeatsCards walks every
// view of a whole draft to hold this.
//
// The rules make two kinds of card public, and the view shows them to
// every seat: a card revealed as it is drafted (Reveals, CR 905.2b) and
// a card drafted face up while it stays face up (PlayerView.FaceUp, CR
// 905.2c). Both are the draft-time text of a Conspiracy card (#6102).
type View struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Set     string    `json:"set"`
	SetName string    `json:"set_name"`
	Booster string    `json:"booster,omitempty"`
	// Cube is true for a draft of a saved card list (ADR 0222 §8): Set
	// is then empty and SetName is the cube's name.
	Cube  bool   `json:"cube,omitempty"`
	Mode  Mode   `json:"mode"`
	Seats int    `json:"seats"`
	Solo  bool   `json:"solo"`
	State State  `json:"state"`
	Seq   uint64 `json:"seq"`

	Round        int `json:"round"`
	Rounds       int `json:"rounds"`
	Pick         int `json:"pick"`
	PicksInRound int `json:"picks_in_round"`
	// Take is how many cards the viewer must take from the pack it
	// holds now, 0 when it holds none.
	Take    int       `json:"take"`
	Passing Direction `json:"passing,omitempty"`

	PickSeconds int        `json:"pick_seconds"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	Now         *time.Time `json:"now,omitempty"`

	// You is the viewer's seat number.
	You     int          `json:"you"`
	Players []PlayerView `json:"players"`

	// SetAvgWinRate is the mean 17Lands games-in-hand win rate of the
	// set's rated cards, in percent, one decimal (54.1): what a card's
	// own `rating.value` is read against (#5848). It is a fact about the
	// set, the same for every seat. Absent for a cube draft and for a
	// set with no 17Lands data.
	SetAvgWinRate float64 `json:"set_avg_win_rate,omitempty"`

	// Pack is the pack the viewer holds, absent once it has picked. A
	// card of Pack, Picks and Pool carries a `rating` (ratings.go).
	Pack []Card `json:"pack,omitempty"`
	// Picks is the viewer's own picks in the order taken.
	Picks []Card `json:"picks"`
	// Selected is the cards of Pack the viewer has chosen and not
	// confirmed (a draft_select frame), so a reload or a reconnect finds
	// them. PickedFor is the IDs of those Picks that were taken for the
	// viewer, when the timer ran out or while they were away. Both are
	// the viewer's own: no other seat's view says either (#8792).
	Selected  []string `json:"selected,omitempty"`
	PickedFor []string `json:"picked_for,omitempty"`
	// Pool is the viewer's card pool, present once the draft is done.
	Pool []Card `json:"pool,omitempty"`

	// Actions is the viewer's face-up cards that it may use as it drafts
	// its next card (CR 905.2c, #6102): a pick's `use` names them. Absent
	// when it has none.
	Actions []ActionView `json:"actions,omitempty"`
	// Random says the viewer must draft at random and can't look at the
	// pack it holds (Archdemon of Paliano, #6102): Pack is absent and
	// PackSize is how many cards it holds. A pick then sends `random`.
	Random   bool `json:"random,omitempty"`
	PackSize int  `json:"pack_size,omitempty"`
	// AddPack offers Lore Seeker's "you may add a booster pack to the
	// draft" on this pick: the pack holds a Lore Seeker (or, drafting at
	// random, might). A pick that drafts one adds a pack with `add_pack`.
	AddPack bool `json:"add_pack,omitempty"`
	// Looking is the pack the viewer passed this step without drafting
	// from it (Leovold's Operative, Agent of Acquisitions): it may look
	// at it. Queued is how many packs wait behind the one it holds.
	Looking []Card `json:"looking,omitempty"`
	// Prompts is the colours the viewer is asked to choose (Regicide,
	// Paliano, the High City, #6102), answered with a draft_choice frame.
	Prompts []PromptView `json:"prompts,omitempty"`
	// Seen is what the viewer has looked at with Cogwork Spy, Illusionary
	// Informant or Whispergear Sneak (#6102): its own, oldest first.
	Seen []Seen `json:"seen,omitempty"`
	// LookActions is the viewer's face-up cards it may turn face down to
	// look (a draft_action frame), and PackTargets the packs Whispergear
	// Sneak may look at. Guess offers Spire Phantasm's guess on this
	// pick: the pack holds one.
	LookActions []ActionView `json:"look_actions,omitempty"`
	PackTargets []PackTarget `json:"pack_targets,omitempty"`
	Guess       bool         `json:"guess,omitempty"`
	// Trade is Deal Broker's open trade, during the build (#6102): the
	// revealed card is public, an offer is shown to the drafter and to
	// the seat that made it. Answered with a draft_trade frame.
	Trade  *TradeView `json:"trade,omitempty"`
	Queued int        `json:"queued,omitempty"`

	// Reveals is every card a seat revealed as it drafted it, with what
	// it noted (CR 905.2b, #6102), oldest first. Every seat sees the
	// same list: these are the cards the rules show to everyone.
	Reveals []Reveal `json:"reveals,omitempty"`

	// What follows the picks (limited.go, #5440). None of it holds a
	// card of another seat: Deck names the viewer's own pool cards by
	// ID, and a match names seats by number.
	//
	// Phase is where the draft is once State is done: building, rounds
	// or finished.
	Phase Phase `json:"phase,omitempty"`
	// BestOf is the length of the draft's matches, 1 or 3.
	BestOf int `json:"best_of"`
	// Build is the deckbuilding step, present while it is open.
	Build *BuildView `json:"build,omitempty"`
	// Deck is the viewer's own deck, once it has one.
	Deck *LimitedDeck `json:"deck,omitempty"`
	// DeckAuto says, once the rounds have begun, that the server built
	// that deck because the viewer had not submitted one.
	DeckAuto bool `json:"deck_auto,omitempty"`
	// Play is the rounds, present once they have begun.
	Play *PlayView `json:"play,omitempty"`

	// Invite is the invite code, set by the lobby for the host of a
	// draft still in its lobby. The draft itself never fills it.
	Invite string `json:"invite,omitempty"`
}

// BuildView is the deckbuilding step.
type BuildView struct {
	// Deadline is when the timer runs out. It is absent when the build
	// is untimed (#5700): the rounds begin when the last person has
	// submitted.
	Deadline *time.Time `json:"deadline,omitempty"`
	Now      time.Time  `json:"now"`
	// Seconds is the whole build timer, 0 when the build is untimed.
	Seconds int `json:"seconds"`
	// Untimed says the build has no timer.
	Untimed bool `json:"untimed,omitempty"`
	// DeckMin is the smallest legal deck (CR 100.2b).
	DeckMin int `json:"deck_min"`
	// Submitted says the viewer has submitted a deck. They may submit
	// again until the rounds begin.
	Submitted bool `json:"submitted"`
}

// PlayView is the rounds: the round in play, every round's matches and
// the win-loss table.
type PlayView struct {
	// Round is the round in play from 1, and Rounds how many a draft
	// plays.
	Round  int `json:"round"`
	Rounds int `json:"rounds"`
	// Matches is every round's matches so far, oldest first.
	Matches [][]MatchView `json:"matches"`
	// Standings is every seat's record, by seat number.
	Standings []Standing `json:"standings"`
	// Yours is the viewer's match in the round in play, absent when it
	// has none (the draft is finished).
	Yours *MatchView `json:"yours,omitempty"`
	// Table is the table the viewer's match is played at, sent to the
	// two seats of that match only and absent until it is open.
	Table *uuid.UUID `json:"table,omitempty"`
}

// MatchView is one match of a round, as every seat may see it.
type MatchView struct {
	// A and B are seat numbers. B is absent for a bye.
	A   int  `json:"a"`
	B   *int `json:"b,omitempty"`
	Bye bool `json:"bye,omitempty"`
	// Done says the match has a result; Winner is the seat that won it,
	// absent for a draw.
	Done   bool `json:"done"`
	Winner *int `json:"winner,omitempty"`
	WinsA  int  `json:"wins_a"`
	WinsB  int  `json:"wins_b"`
	// Coin says two bots did not play the match out: the result was a
	// coin toss.
	Coin bool `json:"coin,omitempty"`
}

func matchView(p *Pairing) MatchView {
	m := MatchView{A: p.A, Bye: p.Bye(), Done: p.Done, WinsA: p.WinsA, WinsB: p.WinsB, Coin: p.Coin}
	if !p.Bye() {
		b := p.B
		m.B = &b
	}
	if p.Done && p.Winner != NoSeat {
		w := p.Winner
		m.Winner = &w
	}
	return m
}

// PlayerView is one seat as every seat may see it. It has no card field
// on purpose (see View), but for the cards the rules make public: those
// drafted face up (CR 905.2c).
type PlayerView struct {
	Seat      int    `json:"seat"`
	Name      string `json:"name"`
	Bot       bool   `json:"bot,omitempty"`
	Host      bool   `json:"host,omitempty"`
	Connected bool   `json:"connected"`
	// Picking is true while the seat has not yet picked from the pack
	// it holds.
	Picking bool `json:"picking"`
	// Picked is how many cards the seat has drafted.
	Picked int `json:"picked"`
	// Built says the seat has a deck for the rounds. A bot always has.
	Built bool `json:"built,omitempty"`
	// FaceUp is the cards the seat drafted face up that are still face
	// up (CR 905.2c, #6102): all players may look at them, so they are
	// the one exception to "no card field". Notes is what the seat has
	// noted (CR 905.2b: "Any player can look at this information at any
	// time during the draft or game").
	FaceUp []Card           `json:"face_up,omitempty"`
	Notes  []game.DraftNote `json:"notes,omitempty"`
}

// ViewFor builds the view of one seat. connected reports whether a seat
// has a live socket; a bot is always connected. ok is false for a seat
// the draft does not have.
func (d *Draft) ViewFor(seatID uuid.UUID, now time.Time, connected func(uuid.UUID) bool) (View, bool) {
	you, me := d.seat(seatID)
	if me == nil {
		return View{}, false
	}
	v := View{
		ID:           d.ID,
		Name:         d.cfg.Name,
		Set:          d.cfg.Set,
		SetName:      d.cfg.SetName,
		Booster:      d.cfg.Booster,
		Cube:         d.cfg.Cube,
		Mode:         d.cfg.Mode,
		Seats:        d.cfg.Seats,
		Solo:         d.cfg.Solo,
		State:        d.state,
		Seq:          d.seq,
		Round:        d.round,
		Rounds:       Rounds,
		Pick:         d.pick,
		PicksInRound: d.picksInRound,
		PickSeconds:  int(d.cfg.PickTimeout / time.Second),
		You:          you,
		Players:      make([]PlayerView, 0, len(d.seats)),
		Picks:        withRatings(append([]Card{}, me.picks...)),
		Phase:        d.Phase(),
		BestOf:       d.BestOf(),
	}
	if !d.cfg.Cube {
		if avg, ok := ratingBook.Load().MeanPercent(d.cfg.Set); ok {
			v.SetAvgWinRate = avg
		}
	}
	for i, s := range d.seats {
		v.Players = append(v.Players, PlayerView{
			Seat:      i,
			Name:      s.Name,
			Bot:       s.Bot,
			Host:      s.ID == d.host,
			Connected: s.Bot || (connected != nil && connected(s.ID)),
			Picking:   d.state == StatePicking && !s.picked,
			Picked:    len(s.picks),
			Built:     d.play != nil && d.play.built[i],
			FaceUp:    d.FaceUp(i),
			Notes:     d.Notes(i),
		})
	}
	v.Reveals = d.Reveals()
	v.Prompts = d.promptsFor(you)
	v.Seen = d.SeenBy(you)
	v.Trade = d.tradeViewFor(you)
	v.PickedFor = slices.Clone(me.pickedFor)
	if d.state == StatePicking {
		v.LookActions = d.lookActionsOf(me)
		for _, a := range v.LookActions {
			if a.Name == "Whispergear Sneak" {
				v.PackTargets = d.packTargets()
			}
		}
		for _, c := range me.pack {
			if t, ok := textOf(c); ok && t.look == guessNextFromPack {
				v.Guess = true
			}
		}
	}
	switch d.state {
	case StatePicking:
		v.Passing = DirectionOf(d.round)
		deadline, at := d.deadline, now
		v.Deadline, v.Now = &deadline, &at
		if !me.picked {
			if mustDraftAtRandom(me) {
				v.Random, v.PackSize = true, len(me.pack)
			} else {
				v.Pack = withRatings(append([]Card(nil), me.pack...))
				v.Selected = slices.Clone(d.selected(me))
			}
			v.Take = d.take(len(me.pack))
			v.Actions = d.actionsOf(me)
			for _, c := range me.pack {
				if t, ok := textOf(c); ok && t.addsPack {
					v.AddPack = true
				}
			}
		}
		v.Looking = withRatings(append([]Card(nil), me.looking...))
		if len(v.Looking) == 0 {
			v.Looking = nil
		}
		v.Queued = len(me.queue)
	case StateDone:
		v.Pool = withRatings(append([]Card{}, me.picks...))
		d.playView(&v, you, now)
	}
	return v, true
}

// Preview is what someone holding the invite sees before taking a seat.
type Preview struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Set     string    `json:"set"`
	SetName string    `json:"set_name"`
	Cube    bool      `json:"cube,omitempty"`
	Mode    Mode      `json:"mode"`
	Seats   int       `json:"seats"`
	Taken   int       `json:"taken"`
	State   State     `json:"state"`
	Host    string    `json:"host,omitempty"`
}

// Preview builds the invite page's summary.
func (d *Draft) Preview() Preview {
	p := Preview{
		ID: d.ID, Name: d.cfg.Name, Set: d.cfg.Set, SetName: d.cfg.SetName,
		Cube: d.cfg.Cube, Mode: d.cfg.Mode, Seats: d.cfg.Seats, State: d.state,
	}
	for _, s := range d.seats {
		if !s.Bot {
			p.Taken++
		}
		if s.ID == d.host {
			p.Host = s.Name
		}
	}
	return p
}

// playView fills in what follows the picks for one seat.
func (d *Draft) playView(v *View, you int, now time.Time) {
	p := d.play
	if p == nil {
		return
	}
	if p.built[you] {
		own := p.decks[you].clone()
		v.Deck = &own
	}
	if p.phase == PhaseBuilding {
		b := &BuildView{
			Now:       now,
			DeckMin:   limitedDeckMin,
			Submitted: p.built[you] && !p.auto[you],
		}
		if d.cfg.BuildUntimed {
			b.Untimed = true
		} else {
			deadline := p.buildDeadline
			b.Deadline = &deadline
			b.Seconds = int(d.buildTimeout() / time.Second)
		}
		v.Build = b
		return
	}
	v.DeckAuto = p.auto[you]
	if len(p.rounds) == 0 {
		return
	}
	pv := &PlayView{
		Round:     len(p.rounds),
		Rounds:    MatchRounds,
		Matches:   make([][]MatchView, 0, len(p.rounds)),
		Standings: d.Standings(),
	}
	for _, round := range p.rounds {
		row := make([]MatchView, 0, len(round))
		for _, m := range round {
			row = append(row, matchView(m))
		}
		pv.Matches = append(pv.Matches, row)
	}
	if p.phase == PhaseRounds {
		for _, m := range p.rounds[len(p.rounds)-1] {
			if !m.has(you) {
				continue
			}
			mine := matchView(m)
			pv.Yours = &mine
			if m.Table != uuid.Nil && !m.Done {
				table := m.Table
				pv.Table = &table
			}
		}
	}
	v.Play = pv
}

// limitedDeckMin is the smallest limited deck (CR 100.2b), read from
// the format's row.
var limitedDeckMin = game.FormatLimited.Spec().Deck.MinCards
