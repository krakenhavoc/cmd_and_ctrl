package game

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// rank.go is S82 seam S7-21: Rank cards (the Unknown Event's playtest
// mode) as a table option on the Vanguard shape (ADR 0232's 2026-12-06
// amendment; owner answer Q6(a): "built on the Vanguard shape, dealt at
// random").
//
// There are no Comprehensive Rules for ranks: the cards' own text is the
// rule. Each player has one Rank card, face up in their command zone for
// the whole game; its static abilities affect the game, its triggered
// abilities trigger and its activated abilities ("Activate only once")
// are activated from there, exactly as a vanguard's are (CR 902.7 by
// analogy). Some change the start of the game ("You start at 50 life",
// "You choose the starting player", "You start the game with a Treasure
// token"); those are catalog data (CardDef.Rank, RankPregame), read as
// the game begins.
//
// The short version:
//
//   - THE OPTION. TableSettings.Ranks, lobby-only, locked at Start
//     (ErrRanksLocked).
//   - WHICH CARD. Each seat is dealt one Rank at random from every Rank
//     card the catalog implements (RankCards, filtered by rankTemplates),
//     on its own keyed stream (rank_deal) so the option moves no
//     library's shuffle and no vanguard deal. Different seats get
//     different ranks while the pool lasts. A restart or a match's next
//     game keeps each seat's rank.
//   - WHERE IT IS. In Player.Emblems beside a vanguard or a conspiracy:
//     no ZoneRef resolves to it, so nothing can move, cast or target it,
//     and every walk that already serves a vanguard (the layer pass, the
//     trigger harvester, replacements, the cost pass, the activation verb
//     with Zones {ZoneCommand}) serves a rank with no new walk and no new
//     route from Game to a func.
//   - THE START OF THE GAME. RankPregame: a starting life total, "you
//     choose the starting player" (the rank's owner is the chooser of the
//     opening-roll window, ADR 0121 §2, with no roll), and tokens its
//     owner starts the game with.

// Ranks' errors.
var (
	// ErrRanksLocked is returned by UpdateSettings when a patch changes
	// Ranks once the game has left the lobby: the ranks are dealt at
	// Start. Nothing in the patch is applied.
	ErrRanksLocked = errors.New("game: rank cards cannot change once the game has started")
	// ErrNoRankCards refuses Start on a Ranks table when the server has
	// no card index or the catalog implements no Rank card.
	ErrNoRankCards = errors.New("game: a rank table needs rank cards, and none is available")
)

// rngStreamRankDeal deals the ranks, apart from every library's stream
// and the vanguard deal's.
const rngStreamRankDeal = "rank_deal"

// RankCardSource is the card database's Rank cards. main.go installs it
// from deck.NewCollection(cardIdx), as it does VanguardCards. Nil means
// no index: a Ranks table then refuses to start (ErrNoRankCards).
type RankCardSource interface {
	// RankCards returns one game card per Rank oracle ID, built by
	// deck.toGameCard, in oracle-ID order. Each is a TEMPLATE with no
	// owner; the game mints from it.
	RankCards() []Card
}

// RankCards is the installed Rank card source, or nil when the server
// runs with no card index.
var RankCards RankCardSource

// RankPregame is a Rank card's start-of-game rules. Catalog data
// (CardDef.Rank), read off the rank in its owner's command zone.
type RankPregame struct {
	// StartingLife is "You start at N life": the owner's starting life
	// total in place of the table's (CR 103.4). Zero changes nothing. A
	// vanguard's life modifier still applies on top of it.
	StartingLife int
	// ChoosesStartingPlayer is "You choose the starting player": the
	// owner is the one who chooses who takes the first turn (CR 103.1),
	// with no opening roll. An Archenemy table ignores it (CR 103.1b: the
	// archenemy takes the first turn), and a restart's starting player is
	// fixed by CR 727.1a.
	ChoosesStartingPlayer bool
	// StartingTokens are "You start the game with a <token>": each is
	// created under the owner's control as the opening hands are dealt,
	// before the first turn begins.
	StartingTokens []Card
	// StartingHandSize is "Your starting hand size is N" (First Officer
	// (Rank), S82 seam S10-04): the owner's starting hand size in place of
	// seven (CR 103.5). A vanguard's hand modifier still applies on top of
	// it. Zero changes nothing. The maximum hand size such a rank also sets
	// is its catalog entry's HandSize static, which works from the command
	// zone.
	StartingHandSize int
}

// IsRank reports whether c is a Rank card: its printed type line's
// first word is Rank.
func IsRank(c Card) bool {
	f := strings.Fields(c.TypeLine)
	return len(f) > 0 && f[0] == "Rank"
}

// rankTemplates is the pool a Ranks table deals from: every Rank card
// the source has whose rules the catalog implements. A rank the catalog
// does not run would be a card whose text does nothing, so it is not
// dealt.
func rankTemplates() ([]Card, error) {
	if RankCards == nil {
		return nil, ErrNoRankCards
	}
	var out []Card
	for _, c := range RankCards.RankCards() {
		if IsRank(c) && catalogDef(CatalogKey(c)) != nil {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil, ErrNoRankCards
	}
	return out, nil
}

// rankOf is p's Rank card, a pointer into p.Emblems.Cards valid under
// the lock the caller holds, or nil when p has none.
func rankOf(p *Player) *Card {
	if p == nil || p.Emblems == nil {
		return nil
	}
	for i := range p.Emblems.Cards {
		if IsRank(p.Emblems.Cards[i]) {
			return &p.Emblems.Cards[i]
		}
	}
	return nil
}

// RankOf is a copy of the Rank card in the player's command zone, for
// the view and the move enumerator. False when the player has none.
//
// Caller must hold g.mu (read or write).
func (g *Game) RankOf(playerID uuid.UUID) (Card, bool) {
	c := rankOf(g.playerByIDLocked(playerID))
	if c == nil {
		return Card{}, false
	}
	return *c, true
}

// rankPregameOf is p's rank's start-of-game rules, or nil.
func rankPregameOf(p *Player) *RankPregame {
	c := rankOf(p)
	if c == nil {
		return nil
	}
	if d := catalogDef(CatalogKey(*c)); d != nil {
		return d.Rank
	}
	return nil
}

// setUpRanksLocked deals each seat its rank, keeping the one a seat
// already had (a restart and a match's next game build the seats afresh,
// so the caller passes what ranksBySeatLocked read off them first). It
// does nothing at a table without the option.
//
// Caller must hold g.mu (write).
func (g *Game) setUpRanksLocked(keep map[int]Card) error {
	if !g.Settings.Ranks {
		return nil
	}
	pool, err := rankTemplates()
	if err != nil && len(keep) == 0 {
		return err
	}
	g.dealRanksLocked(pool, keep)
	return nil
}

// ranksBySeatLocked is each seat's rank, by seat, for a new game at the
// same table to keep.
//
// Caller must hold g.mu.
func (g *Game) ranksBySeatLocked() map[int]Card {
	var out map[int]Card
	for _, p := range g.Seats {
		if c := rankOf(p); c != nil {
			if out == nil {
				out = make(map[int]Card)
			}
			out[p.Seat] = *c
		}
	}
	return out
}

// dealRanksLocked puts one rank face up into each seat's command zone:
// the kept one, or one chosen at random from pool. A seat that already
// has a rank keeps it, so the deal is idempotent.
//
// Caller must hold g.mu (write).
func (g *Game) dealRanksLocked(pool []Card, keep map[int]Card) {
	var all []uuid.UUID
	for _, p := range g.Seats {
		if p != nil {
			all = append(all, p.ID)
		}
	}
	// One shuffled order for the whole deal: seats take the pool's cards
	// in turn, so no two seats share a rank while the pool lasts.
	order := []int(nil)
	if len(pool) > 0 {
		order = g.randForLocked(rngStream{kind: rngStreamRankDeal}).Perm(len(pool))
	}
	next := 0
	placed := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || rankOf(p) != nil {
			continue
		}
		t, ok := keep[p.Seat]
		if !ok {
			if len(order) == 0 {
				continue
			}
			t = pool[order[next%len(order)]]
			next++
		}
		c := t
		c.InstanceID = uuid.New()
		g.noteCreatedSourceLocked(c.InstanceID)
		c.Owner, c.Controller = p.ID, p.ID
		c.IsSideboard, c.IsCommander, c.IsCompanion = false, false, false
		c.Counters = nil
		c.Tapped = false
		c.ClearFaceDown()
		// Its statics take their timestamp as it is put in (CR 613.7).
		c.EnteredBattlefieldAt = timeNowUnixNano()
		c.ClearKnown()
		c.AddKnowersAll(all)
		if p.Emblems == nil {
			p.Emblems = newZone(ZoneCommand, p.ID)
		}
		p.Emblems.PushTop(c)
		placed = true
	}
	if placed {
		g.layerVersion.Add(1)
	}
}

// rankStartingLife is p's starting life before a vanguard's modifier:
// the life a rank sets ("You start at 50 life"), else base.
func rankStartingLife(p *Player, base int) int {
	if pg := rankPregameOf(p); pg != nil && pg.StartingLife > 0 {
		return pg.StartingLife
	}
	return base
}

// openRankChooserLocked is "You choose the starting player": when a seat
// in the game holds such a rank, the opening-roll window (ADR 0121) opens
// with that seat already its chooser and nobody rolling, and the game
// waits for ChooseStartingPlayer as it does after a roll. auto (the
// automatic roll's start) has the chooser take the first turn
// themselves, as the automatic roll's winner does. False, with nothing
// changed, when no seat holds one or the table is an Archenemy table
// (CR 103.1b).
//
// Caller must hold g.mu (write).
func (g *Game) openRankChooserLocked(auto bool) bool {
	if g.Settings.Archenemy != 0 {
		return false
	}
	seat := -1
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if pg := rankPregameOf(p); pg != nil && pg.ChoosesStartingPlayer {
			seat = p.Seat
			break
		}
	}
	if seat < 0 {
		return false
	}
	g.openOpeningRollLocked()
	g.OpeningRoll.Rounds = []OpeningRollRound{{Seats: []int{seat}}}
	g.OpeningRoll.Chooser = seat
	if auto {
		g.chooseStartingSeatLocked(seat)
	}
	return true
}

// createRankStartingTokensLocked creates the tokens each player's rank
// says they start the game with, under that player's control.
//
// Caller must hold g.mu (write).
func (g *Game) createRankStartingTokensLocked() {
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		pg := rankPregameOf(p)
		if pg == nil {
			continue
		}
		for _, t := range pg.StartingTokens {
			if err := g.CreateTokenForEffect(p.ID, t, 1); err != nil {
				g.EmitEvent(Event{Kind: EventEffectError, Actor: p.ID, ErrorMsg: err.Error()})
			}
		}
	}
}

// GiveRankForTest makes c the player's rank, as the Ranks option's deal
// at Start would, so a card test can play a catalog rank without a card
// database. A player who already has one keeps it. Tests only.
func (g *Game) GiveRankForTest(playerID uuid.UUID, c Card) {
	g.mu.Lock()
	defer g.mu.Unlock()
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return
	}
	g.dealRanksLocked(nil, map[int]Card{p.Seat: c})
	g.recomputeLayersLocked()
}
