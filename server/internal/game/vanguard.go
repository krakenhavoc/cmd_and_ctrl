package game

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// vanguard.go is S82 seam S7-20: Vanguard as a table option (ADR 0232,
// CR 313 and CR 902).
//
//	313.2  Vanguard cards remain in the command zone throughout the
//	       game. They're not permanents. They can't be cast. If a
//	       vanguard card would leave the command zone, it remains in the
//	       command zone.
//	313.4  A vanguard card may have any number of static, triggered,
//	       and/or activated abilities. As long as a vanguard card is in
//	       the command zone, its static abilities affect the game, its
//	       triggered abilities may trigger, and its activated abilities
//	       may be activated.
//	313.5  The owner of a vanguard card is the player who started the
//	       game with it in the command zone. The controller of a face-up
//	       vanguard card is its owner.
//	313.6  Each vanguard card has a hand modifier printed in its lower
//	       left corner. [...] This modifier is applied to the starting
//	       hand size and maximum hand size of the vanguard card's owner
//	       (normally seven). The resulting number is both how many cards
//	       that player draws at the beginning of the game and their
//	       maximum hand size. See rule 103.5.
//	313.7  Each vanguard card has a life modifier printed in its lower
//	       right corner. [...] This modifier is applied as the starting
//	       life total of the vanguard card's owner (normally 20) to is
//	       determined. See rule 103.4.
//	902.3  [...] Each vanguard card is placed face up next to its owner's
//	       library before the game begins. All vanguard cards remain in
//	       the command zone throughout the game.
//	902.4  Each player's starting life total is 20 plus or minus the life
//	       modifier of their vanguard card.
//	902.5  Each player's starting hand size is seven cards, as modified
//	       by the hand modifier of their vanguard card.
//	902.5b A player's maximum hand size is seven, as modified by the hand
//	       modifier of their vanguard card.
//	902.7  Any abilities of a face-up vanguard card in the command zone
//	       function from that zone. The card's static abilities affect
//	       the game, its triggered abilities may trigger, and its
//	       activated abilities may be activated.
//
// The short version of ADR 0232:
//
//   - THE OPTION. TableSettings.Vanguard, lobby-only, locked at Start
//     (ErrVanguardLocked).
//   - WHICH CARD. Each seat is dealt one vanguard at random from every
//     vanguard card the catalog implements (VanguardCards, filtered by
//     vanguardTemplates), on its own keyed stream so the option moves no
//     library's shuffle. Different seats get different vanguards while
//     the pool lasts. A restart or a match's next game keeps each seat's
//     vanguard (CR 902.6: the player "started the game with it").
//   - WHERE IT IS. In Player.Emblems, the container that is already "the
//     rest of this player's command zone" (ADR 0064, ADR 0227): no ZoneRef
//     resolves to it, so nothing can move, cast or target a vanguard,
//     which is CR 313.2 enforced by the container. Its statics already
//     join the layer pass, its triggers the harvester, its cost modifiers
//     the CR 601.2f pass and its activated abilities (declared with
//     Zones {ZoneCommand}) the activation verb (#5868), so a vanguard's
//     abilities work from there with no new walk and no new route from
//     Game to a func. CR 800.4a's sweep of a leaving player's emblems
//     takes it with them.
//   - THE MODIFIERS. Card.HandModifier and Card.LifeModifier, stamped by
//     the importer from Scryfall's printed values. Starting life is the
//     table's starting life (Commander's 40, owner answer Q5(b)) plus the
//     life modifier; the starting hand size (the deal and every London
//     mulligan) and the maximum hand size are seven plus the hand
//     modifier.

// SettingVanguard's errors.
var (
	// ErrVanguardLocked is returned by UpdateSettings when a patch
	// changes Vanguard once the game has left the lobby (ADR 0232 §1):
	// the vanguards are dealt at Start. Nothing in the patch is applied.
	ErrVanguardLocked = errors.New("game: vanguard cannot change once the game has started")
	// ErrNoVanguardCards refuses Start on a Vanguard table when the
	// server has no card index or the catalog implements no vanguard.
	ErrNoVanguardCards = errors.New("game: a vanguard table needs vanguard cards, and none is available")
)

// rngStreamVanguardDeal deals the vanguards (ADR 0232 §2), apart from
// every library's stream so the option moves no player's shuffle.
const rngStreamVanguardDeal = "vanguard_deal"

// VanguardCardSource is the card database's vanguard cards (ADR 0232
// §5). main.go installs it from deck.NewCollection(cardIdx), as it
// does PlanarCards. Nil means no index: a Vanguard table then refuses
// to start (ErrNoVanguardCards).
type VanguardCardSource interface {
	// VanguardCards returns one game card per vanguard oracle ID, built
	// by deck.toGameCard, in oracle-ID order. Each is a TEMPLATE with no
	// owner; its instance ID means nothing. The game mints from it.
	VanguardCards() []Card
}

// VanguardCards is the installed vanguard card source, or nil when the
// server runs with no card index.
var VanguardCards VanguardCardSource

// IsVanguard reports whether c is a vanguard card: its printed type
// line's first word is Vanguard (CR 313.3: they have no subtypes).
func IsVanguard(c Card) bool {
	f := strings.Fields(c.TypeLine)
	return len(f) > 0 && f[0] == "Vanguard"
}

// vanguardTemplates is the pool a Vanguard table deals from: every
// vanguard card the source has whose rules the catalog implements. A
// vanguard the catalog does not run would be a card whose text does
// nothing, so it is not dealt.
func vanguardTemplates() ([]Card, error) {
	if VanguardCards == nil {
		return nil, ErrNoVanguardCards
	}
	var out []Card
	for _, c := range VanguardCards.VanguardCards() {
		if IsVanguard(c) && catalogDef(CatalogKey(c)) != nil {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return nil, ErrNoVanguardCards
	}
	return out, nil
}

// vanguardOf is p's vanguard card, a pointer into p.Emblems.Cards valid
// under the lock the caller holds, or nil when p has none.
func vanguardOf(p *Player) *Card {
	if p == nil || p.Emblems == nil {
		return nil
	}
	for i := range p.Emblems.Cards {
		if IsVanguard(p.Emblems.Cards[i]) {
			return &p.Emblems.Cards[i]
		}
	}
	return nil
}

// VanguardOf is a copy of the vanguard card in the player's command
// zone, for the view and the move enumerator. False when the player has
// none.
//
// Caller must hold g.mu (read or write).
func (g *Game) VanguardOf(playerID uuid.UUID) (Card, bool) {
	c := vanguardOf(g.playerByIDLocked(playerID))
	if c == nil {
		return Card{}, false
	}
	return *c, true
}

// setUpVanguardsLocked deals each seat in the game its vanguard (ADR 0232
// §2), keeping the one a seat already had: a restart and a match's next
// game build the seats afresh, so the caller passes what it read off
// them first (vanguardsBySeatLocked). It does nothing at a table without
// the option.
//
// Caller must hold g.mu (write).
func (g *Game) setUpVanguardsLocked(keep map[int]Card) error {
	if !g.Settings.Vanguard {
		return nil
	}
	pool, err := vanguardTemplates()
	if err != nil && len(keep) == 0 {
		return err
	}
	// A creature type chosen at the beginning of the last game is chosen afresh
	// at this one (vanguard_pregame.go).
	for seat, c := range keep {
		c.NamedTribe = ""
		keep[seat] = c
	}
	g.dealVanguardsLocked(pool, keep)
	return nil
}

// vanguardsBySeatLocked is each seat's vanguard card, by seat, for a new
// game at the same table to keep.
//
// Caller must hold g.mu.
func (g *Game) vanguardsBySeatLocked() map[int]Card {
	var out map[int]Card
	for _, p := range g.Seats {
		if c := vanguardOf(p); c != nil {
			if out == nil {
				out = make(map[int]Card)
			}
			out[p.Seat] = *c
		}
	}
	return out
}

// dealVanguardsLocked puts one vanguard face up into each seat's command
// zone (CR 902.3): the kept one, or one chosen at random from pool. A
// seat that already has a vanguard keeps it, so the deal is idempotent.
//
// Caller must hold g.mu (write).
func (g *Game) dealVanguardsLocked(pool []Card, keep map[int]Card) {
	var all []uuid.UUID
	for _, p := range g.Seats {
		if p != nil {
			all = append(all, p.ID)
		}
	}
	// One shuffled order for the whole deal: seats take the pool's cards
	// in turn, so no two seats share a vanguard while the pool lasts.
	order := []int(nil)
	if len(pool) > 0 {
		order = g.randForLocked(rngStream{kind: rngStreamVanguardDeal}).Perm(len(pool))
	}
	next := 0
	placed := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || vanguardOf(p) != nil {
			continue
		}
		t, ok := keep[p.Seat]
		if !ok {
			// The next card in the shuffled order whose printed
			// requirement this seat's starting deck meets
			// (vanguard_requirement.go); none, if none is met.
			found := false
			for k := 0; k < len(order); k++ {
				cand := pool[order[(next+k)%len(order)]]
				if g.vanguardRequirementMetLocked(cand, p) {
					t, found = cand, true
					next += k + 1
					break
				}
			}
			if !found {
				continue
			}
		}
		c := t
		c.InstanceID = uuid.New()
		g.noteCreatedSourceLocked(c.InstanceID)
		// CR 313.5: its owner and controller are the player who starts
		// the game with it.
		c.Owner, c.Controller = p.ID, p.ID
		c.IsSideboard, c.IsCommander, c.IsCompanion = false, false, false
		c.Counters = nil
		c.Tapped = false
		c.ClearFaceDown()
		// CR 613.7: its statics take their timestamp as it is put in.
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

// vanguardStartingLife is p's starting life (CR 103.4b, 902.4):
// the table's starting life plus the life modifier of p's vanguard
// (owner answer Q5(b): on top of Commander's 40).
func vanguardStartingLife(p *Player, base int) int {
	if v := vanguardOf(p); v != nil {
		return base + v.LifeModifier
	}
	return base
}

// vanguardHandSize is seven as modified by the hand modifier of p's
// vanguard (CR 902.5, 902.5b), never below zero; seven without one.
func vanguardHandSize(p *Player) int {
	if v := vanguardOf(p); v != nil {
		return max(0, OpeningHandSize+v.HandModifier)
	}
	return OpeningHandSize
}

// GiveVanguardForTest makes c the player's vanguard, as the Vanguard
// option's deal at Start would (ADR 0232 §2), so a card test can play a
// catalog vanguard without a card database. A player who already has one
// keeps it. Tests only.
func (g *Game) GiveVanguardForTest(playerID uuid.UUID, c Card) {
	g.mu.Lock()
	defer g.mu.Unlock()
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return
	}
	g.dealVanguardsLocked(nil, map[int]Card{p.Seat: c})
	g.recomputeLayersLocked()
}

// AddVanguardCounterForEffect puts delta counters of the named kind on the
// vanguard with this instance ID (a negative delta removes them, down to
// none). A vanguard is in no card index (CR 313.2), so the card index's
// counter door cannot reach it; its own memory ("the amount of life paid
// with Maralen of the Mornsong Avatar", Necropotence Avatar's death
// counters) lives here. False when no seat has that vanguard. Caller must
// hold g.mu.
func (g *Game) AddVanguardCounterForEffect(id uuid.UUID, kind string, delta int) bool {
	for _, p := range g.Seats {
		if v := vanguardOf(p); v != nil && v.InstanceID == id {
			if v.Counters == nil {
				v.Counters = make(map[string]int)
			}
			v.Counters[kind] = max(v.Counters[kind]+delta, 0)
			if v.Counters[kind] == 0 {
				delete(v.Counters, kind)
			}
			g.layerVersion.Add(1)
			return true
		}
	}
	return false
}

// VanguardCountersForEffect is how many counters of the named kind the
// vanguard with this instance ID has. Pure read.
func (g *Game) VanguardCountersForEffect(id uuid.UUID, kind string) int {
	for _, p := range g.Seats {
		if v := vanguardOf(p); v != nil && v.InstanceID == id {
			return v.Counters[kind]
		}
	}
	return 0
}
