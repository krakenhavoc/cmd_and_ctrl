package game

import (
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// archenemy.go is the Archenemy table option (CR 314, 701.32, 701.33,
// 904; ADR 0231, GAP7 seam S7-19, #6479). The rules, quoted from the
// September 25, 2026 edition AGENTS.md §6 pins:
//
//	314.2. Scheme cards remain in the command zone throughout the game,
//	       both while they're part of a scheme deck and while they're
//	       face up. They're not permanents. They can't be cast. If a
//	       scheme card would leave the command zone, it remains in the
//	       command zone.
//	314.4. A scheme card may have any number of static, triggered,
//	       and/or activated abilities. As long as a scheme card is face
//	       up in the command zone, its static abilities affect the game,
//	       its triggered abilities may trigger, and its activated
//	       abilities may be activated.
//	314.5. The owner of a scheme card is the player who started the
//	       game with it in the command zone. The controller of a face-up
//	       scheme card is its owner.
//	314.7. If an ability of a scheme card includes the text "this
//	       scheme," it means the scheme card in the command zone that's
//	       the source of that ability. This is an exception to rule
//	       109.2.
//	701.32b To set a scheme in motion, move it off the top of your
//	       scheme deck if it's on top of your scheme deck and turn it
//	       face up if it isn't face up. That scheme is considered to
//	       have been set in motion even if neither of these actions was
//	       performed on it.
//	701.33b To abandon a scheme, turn it face down and put it on the
//	       bottom of its owner's scheme deck.
//	704.6e In an Archenemy game, if a non-ongoing scheme card is face
//	       up in the command zone, and no triggered abilities of any
//	       scheme are on the stack or waiting to be put on the stack,
//	       that scheme card is turned face down and put on the bottom of
//	       its owner's scheme deck.
//	904.6. Rather than a randomly determined player, the archenemy
//	       takes the first turn of the game.
//	904.9. Immediately after the archenemy's precombat main phase
//	       begins during each of their turns, that player moves the top
//	       card of their scheme deck off that scheme deck and turns it
//	       face up. This is called "setting that scheme in motion." (See
//	       rule 701.32.) This turn-based action doesn't use the stack.
//	       Abilities of that scheme card that trigger "When you set this
//	       scheme in motion" trigger.
//	904.11. Once an ongoing scheme card is set in motion, it remains
//	       face up in the command zone until an ability causes it to be
//	       abandoned (see rule 701.33).
//	904.13b The archenemy starts with 60 life. [...]
//	904.13d The archenemy's scheme deck must contain at least ten
//	       cards, and each card must have a different English name.
//
// Where the cards are (ADR 0231 §4):
//
//   - The scheme deck is Player.SchemeDeck, face down in the command
//     zone, outside the card index like Player.AttractionDeck: no ZoneRef
//     resolves to it, so nothing but this file moves a scheme (CR 314.2
//     enforced by the container). It is the one new route from Game to
//     cards, census:IntrinsicAbilityCards +1 (owner answer Q4(e)).
//   - A face-up scheme is in Player.Emblems, the container ADR 0227 put
//     face-up conspiracies in: the command zone, outside the card index,
//     its statics already in the layer pass, its triggers in the
//     harvester and its cost modifiers in the CR 601.2f pass. Its owner
//     and controller are the archenemy (CR 314.5), so "you" on a scheme
//     needs no special case. IsScheme tells it apart; EmblemsForPlayer
//     skips it and SchemesOf reads it.
//
// The team map (ADR 0231 §6, owner answer Q4(b)) is slice 2b (#10028):
// assignTeamsLocked seats the archenemy as team 1 and everyone else as
// team 2 (team.go), so IsOpponent, the attack targets and the game's end
// read it. Every scheme is the archenemy's, and the archenemy's opponents
// are every other player under either reading, so no scheme card needs it.

// ArchenemyRandom is TableSettings.Archenemy's "the archenemy is chosen
// at random as the game starts". 0 is the option off; 1..MaxPlayers names
// the seat (1-based) the host chose.
const ArchenemyRandom = -1

// ArchenemyStartingLife is the archenemy's starting life total in an
// Archenemy Commander game (CR 904.13b; owner answer Q4(c)).
const ArchenemyStartingLife = 60

// SchemeDeckSize is how many schemes C2 deals into a scheme deck: twenty,
// CR 904.3's minimum, from every catalogued scheme, one per oracle ID.
const SchemeDeckSize = 20

// MinSchemeDeck is CR 904.13d's minimum for the Archenemy Commander
// option: at least ten cards, each with a different English name.
const MinSchemeDeck = 10

// SettingArchenemy is the settings key for TableSettings.Archenemy.
const SettingArchenemy = "archenemy"

// The events an Archenemy game emits.
const (
	// EventSetInMotion — a player set a scheme in motion (CR 701.32):
	// Actor is that player, CardID the scheme, now face up.
	EventSetInMotion EventKind = "set_in_motion"
	// EventAbandonScheme — a face-up ongoing scheme was abandoned (CR
	// 701.33): Actor is its owner, CardID the scheme. It is face down at
	// the bottom of the scheme deck by now.
	EventAbandonScheme EventKind = "abandon_scheme"
)

// The errors an Archenemy table can be refused with.
var (
	// ErrArchenemyLocked refuses a change to the option once the game
	// has left the lobby: the scheme deck is dealt at Start.
	ErrArchenemyLocked = errors.New("game: archenemy cannot change once the game has started")
	// ErrNoSchemeCards refuses Start for an Archenemy table when the
	// server has no scheme card source (no card index).
	ErrNoSchemeCards = errors.New("game: archenemy needs the card database, and this server has none loaded")
	// ErrSchemeDeckTooSmall refuses Start when fewer than CR 904.13d's
	// ten schemes are catalogued.
	ErrSchemeDeckTooSmall = errors.New("game: the scheme deck is too small (CR 904.13d)")
	// ErrArchenemySeat refuses Start when the chosen archenemy seat is
	// not a seat at the table.
	ErrArchenemySeat = errors.New("game: the chosen archenemy seat is not at this table")
	// ErrArchenemyNotOffered is the lobby's refusal to turn the option
	// on while ADR 0231's team map and client slices are not built. The
	// engine never returns it.
	ErrArchenemyNotOffered = errors.New("game: archenemy is not offered on this server yet")
)

// SchemeCardSource is the card database's scheme cards (ADR 0231 §3).
// main.go installs it from deck.NewCollection(cardIdx), as it does
// PlanarCards.
type SchemeCardSource interface {
	// SchemeCards returns one game card per scheme oracle ID, built by
	// deck.toGameCard, in oracle-ID order. Each is a TEMPLATE with no
	// owner; the game mints from it.
	SchemeCards() []Card
}

// SchemeCards is the installed scheme card source, or nil when the
// server runs with no card index.
var SchemeCards SchemeCardSource

// TurnsOnArchenemy reports whether the patch asks for the option on.
func (p SettingsPatch) TurnsOnArchenemy() bool {
	return p.Archenemy != nil && *p.Archenemy != 0
}

// validateArchenemySetting range-checks the setting's value.
func validateArchenemySetting(v int) error {
	if v < ArchenemyRandom || v > MaxPlayers {
		return fmt.Errorf("%w: %s %d (want 0 for off, %d for random, or a seat 1..%d)",
			ErrInvalidSetting, SettingArchenemy, v, ArchenemyRandom, MaxPlayers)
	}
	return nil
}

// IsScheme reports whether c is a scheme card (CR 314): its printed type
// line is "Scheme" or "Ongoing Scheme" (CR 314.3: no subtypes).
func IsScheme(c Card) bool {
	f := strings.Fields(c.TypeLine)
	return len(f) > 0 && (f[0] == "Scheme" || (f[0] == "Ongoing" && len(f) > 1 && f[1] == "Scheme"))
}

// IsOngoingScheme reports whether c is an ongoing scheme (CR 904.11).
func IsOngoingScheme(c Card) bool {
	return IsScheme(c) && strings.HasPrefix(c.TypeLine, "Ongoing")
}

// playableSchemeTemplates keeps the schemes the catalog gives at least one
// ability, in order: a scheme with no row would do nothing when set in
// motion, so a table never meets one.
func playableSchemeTemplates(templates []Card) []Card {
	out := templates[:0:0]
	for i := range templates {
		c := &templates[i]
		if !IsScheme(*c) || (len(triggersOf(c)) == 0 && len(staticAbilitiesOf(c)) == 0) {
			continue
		}
		out = append(out, *c)
	}
	return out
}

// schemeTemplates fetches and checks the schemes a scheme deck is dealt
// from, without changing the game. Start calls it before anything moves.
func schemeTemplates() ([]Card, error) {
	if SchemeCards == nil {
		return nil, ErrNoSchemeCards
	}
	templates := playableSchemeTemplates(SchemeCards.SchemeCards())
	if len(templates) < MinSchemeDeck {
		return nil, fmt.Errorf("%w: %d schemes, at least %d needed", ErrSchemeDeckTooSmall, len(templates), MinSchemeDeck)
	}
	return templates, nil
}

// archenemySeatIndexLocked is the 0-based seat the setting names, picking
// one on the archenemy stream for ArchenemyRandom. False when the setting
// names no seat at this table.
//
// Caller must hold g.mu (write).
func (g *Game) archenemySeatIndexLocked() (int, bool) {
	v := g.Settings.Archenemy
	switch {
	case v == ArchenemyRandom:
		if len(g.Seats) == 0 {
			return 0, false
		}
		return g.randForLocked(rngStream{kind: rngStreamArchenemy, player: uuid.Nil}).IntN(len(g.Seats)), true
	case v >= 1 && v <= len(g.Seats) && g.Seats[v-1] != nil:
		return v - 1, true
	}
	return 0, false
}

// installSchemeDeckLocked makes `p` the archenemy with a scheme deck dealt
// from `templates`: shuffled on the archenemy's own scheme stream (so no
// library's shuffle moves), the first SchemeDeckSize kept, each minted
// fresh, face down, owned and controlled by p (CR 314.5). One card per
// oracle ID makes every name different (CR 904.13d).
//
// Caller must hold g.mu (write).
func (g *Game) installSchemeDeckLocked(p *Player, templates []Card) {
	pool := newZone(ZoneCommand, p.ID)
	for _, t := range templates {
		c := t
		c.InstanceID = uuid.New()
		g.noteCreatedSourceLocked(c.InstanceID)
		c.Owner, c.Controller = p.ID, p.ID
		c.IsSideboard, c.IsCommander, c.IsCompanion = false, false, false
		c.Counters = nil
		c.Stickers = nil
		c.CounterStampedAt = nil
		c.LostLastCounter = false
		c.Tapped = false
		c.ClearKnown()
		pool.PushTop(c)
	}
	if len(pool.Cards) > 1 {
		pool.Shuffle(g.randForLocked(rngStream{kind: rngStreamSchemeShuffle, player: p.ID}))
	}
	// The twenty nearest the top stay (the deck is bottom first).
	for len(pool.Cards) > SchemeDeckSize {
		_, _ = pool.Remove(pool.Cards[0].InstanceID)
	}
	p.Archenemy = true
	p.SchemeDeck = pool
}

// setUpArchenemyLocked deals the archenemy's scheme deck for a table whose
// settings ask for the option. Start checks the templates first so a
// refusal changes nothing; a restart (CR 727) calls it for the new game.
//
// Caller must hold g.mu (write).
func (g *Game) setUpArchenemyLocked(templates []Card) error {
	if templates == nil {
		var err error
		if templates, err = schemeTemplates(); err != nil {
			return err
		}
	}
	seat := -1
	for i, p := range g.Seats {
		if p != nil && p.Archenemy {
			seat = i
		}
		if p != nil {
			p.Archenemy = false
			p.SchemeDeck = nil
			p.SchemesInMotionInstead = nil
		}
	}
	if seat < 0 {
		var ok bool
		if seat, ok = g.archenemySeatIndexLocked(); !ok {
			return ErrArchenemySeat
		}
	}
	g.installSchemeDeckLocked(g.Seats[seat], templates)
	return nil
}

// ArchenemyLocked is the archenemy's player ID, or uuid.Nil at a table
// not playing Archenemy.
//
// Caller must hold g.mu.
func (g *Game) ArchenemyLocked() uuid.UUID {
	for _, p := range g.Seats {
		if p != nil && p.Archenemy {
			return p.ID
		}
	}
	return uuid.Nil
}

// IsArchenemy reports whether `player` is an archenemy.
//
// Caller must hold g.mu.
func (g *Game) IsArchenemy(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	return p != nil && p.Archenemy
}

// archenemyStartingSeatLocked is CR 904.6: the archenemy takes the first
// turn. Any other table keeps `seat`.
//
// Caller must hold g.mu.
func (g *Game) archenemyStartingSeatLocked(seat int) int {
	for i, p := range g.Seats {
		if p != nil && p.Archenemy && !p.Eliminated {
			return i
		}
	}
	return seat
}

// SchemeDeckCards is the player's scheme deck, bottom first, top last, or
// nil. Face down: the wire carries only its size.
func (p *Player) SchemeDeckCards() []Card {
	if p == nil || p.SchemeDeck == nil {
		return nil
	}
	return p.SchemeDeck.Cards
}

// SchemesOf is every face-up scheme in the player's command zone, in the
// order they were set in motion. Copies.
//
// Caller must hold g.mu (read or write).
func (g *Game) SchemesOf(playerID uuid.UUID) []Card {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Emblems == nil {
		return nil
	}
	var out []Card
	for _, c := range p.Emblems.Cards {
		if IsScheme(c) {
			out = append(out, c)
		}
	}
	return out
}

// faceUpSchemeLocked is the face-up scheme with instance ID id and its
// owner, or nil.
//
// Caller must hold g.mu.
func (g *Game) faceUpSchemeLocked(id uuid.UUID) (*Card, *Player) {
	if id == uuid.Nil {
		return nil, nil
	}
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for i := range p.Emblems.Cards {
			if c := &p.Emblems.Cards[i]; c.InstanceID == id && IsScheme(*c) {
				return c, p
			}
		}
	}
	return nil, nil
}

// FaceUpSchemeForEffect is a copy of the face-up scheme with instance ID
// id, or false once it is face down (abandoned, or back at the bottom).
//
// Caller must hold g.mu.
func (g *Game) FaceUpSchemeForEffect(id uuid.UUID) (Card, bool) {
	c, _ := g.faceUpSchemeLocked(id)
	if c == nil {
		return Card{}, false
	}
	return *c, true
}

// SetSchemeInMotionForEffect is CR 701.32 for `player`: the top card of
// their scheme deck is moved off it and turned face up in their command
// zone, and EventSetInMotion announces it, which "When you set this scheme
// in motion" watches. Only an archenemy may (CR 701.32a); anyone else, or
// an empty scheme deck, does nothing. A pending "set N schemes in motion
// instead" replacement (archenemy_cross_mode.go) replaces it. Reports
// whether a scheme was set in motion.
//
// Caller must hold g.mu (write).
func (g *Game) SetSchemeInMotionForEffect(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil || !p.Archenemy || p.Eliminated || p.SchemeDeck == nil || len(p.SchemeDeck.Cards) == 0 {
		return false
	}
	// "Schemes can't be set in motion this turn" (All in Good Time).
	if g.schemesCantBeSetInMotionLocked() {
		return false
	}
	if replaced, set := g.replaceSetInMotionLocked(p); replaced {
		return set
	}
	c, err := p.SchemeDeck.PopTop()
	if err != nil {
		return false
	}
	g.turnSchemeFaceUpLocked(p, c)
	return true
}

// turnSchemeFaceUpLocked puts c, just taken out of p's scheme deck, face
// up in p's command zone and announces it set in motion (CR 701.32b).
//
// Caller must hold g.mu (write).
func (g *Game) turnSchemeFaceUpLocked(p *Player, c Card) {
	viewers := make([]uuid.UUID, 0, len(g.Seats))
	for _, s := range g.Seats {
		if s != nil {
			viewers = append(viewers, s.ID)
		}
	}
	c.Owner, c.Controller = p.ID, p.ID
	c.Counters = nil
	c.CounterStampedAt = nil
	// A scheme set in motion again is a new object: nothing chosen for
	// it the last time it was face up carries over (CR 400.7).
	c.ChosenPlayer = uuid.Nil
	// Face up in the command zone, which is public (CR 400.2).
	c.AddKnowersAll(viewers)
	// CR 613.7: its statics take their timestamp as it is turned face up.
	c.EnteredBattlefieldAt = timeNowUnixNano()
	if p.Emblems == nil {
		p.Emblems = newZone(ZoneCommand, p.ID)
	}
	p.Emblems.PushTop(c)
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	g.queueSetInMotionOpponentChoiceLocked(p, c)
	g.EmitEvent(Event{Kind: EventSetInMotion, Actor: p.ID, CardID: c.InstanceID, PublicNames: map[uuid.UUID]string{c.InstanceID: c.Name}})
}

// setSchemeInMotionForActiveSeatLocked is CR 904.9's turn-based action,
// run immediately after the precombat main phase begins: an active
// archenemy sets the top scheme of their scheme deck in motion.
//
// Caller must hold g.mu (write).
func (g *Game) setSchemeInMotionForActiveSeatLocked() {
	if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
		return
	}
	if p := g.Seats[g.Turn.ActiveSeat]; p != nil && p.Archenemy {
		g.SetSchemeInMotionForEffect(p.ID)
	}
}

// schemeToBottomLocked turns the face-up scheme c of p face down and puts
// it on the bottom of p's scheme deck (CR 701.33b, 704.6e).
//
// Caller must hold g.mu (write).
func (g *Game) schemeToBottomLocked(p *Player, id uuid.UUID) (Card, bool) {
	c, err := p.Emblems.Remove(id)
	if err != nil {
		return Card{}, false
	}
	// A scheme set in motion from outside the game (The Archenemy's
	// Charm, archenemy_outside_scheme.go) has no scheme deck to return
	// to: it leaves the game.
	if c.NotFromStartingDeck {
		g.layerVersion.Add(1)
		g.recomputeLayersLocked()
		return c, true
	}
	c.ClearKnown()
	c.Counters = nil
	c.CounterStampedAt = nil
	if p.SchemeDeck == nil {
		p.SchemeDeck = newZone(ZoneCommand, p.ID)
	}
	p.SchemeDeck.PushBottom(c)
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return c, true
}

// AbandonSchemeForEffect is CR 701.33 for the scheme with instance ID id:
// a face-up ONGOING scheme is turned face down and put on the bottom of
// its owner's scheme deck (701.33a: nothing else can be abandoned).
// Reports whether it was.
//
// Caller must hold g.mu (write).
func (g *Game) AbandonSchemeForEffect(id uuid.UUID) bool {
	c, p := g.faceUpSchemeLocked(id)
	if c == nil || !IsOngoingScheme(*c) {
		return false
	}
	moved, ok := g.schemeToBottomLocked(p, id)
	if !ok {
		return false
	}
	g.EmitEvent(Event{Kind: EventAbandonScheme, Actor: p.ID, CardID: moved.InstanceID, PublicNames: map[uuid.UUID]string{moved.InstanceID: moved.Name}})
	return true
}

// schemeAbilityOutstandingLocked reports whether a triggered ability of
// any scheme (face up, or one already back in a scheme deck) is waiting
// to be put on the stack, on it, or paused mid-resolution on a question
// (CR 704.6e).
//
// Caller must hold g.mu.
func (g *Game) schemeAbilityOutstandingLocked() bool {
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		for _, z := range []*Zone{p.Emblems, p.SchemeDeck} {
			if z == nil {
				continue
			}
			for _, c := range z.Cards {
				if IsScheme(c) && g.roomAbilityOutstandingLocked(c.InstanceID) {
					return true
				}
			}
		}
	}
	return false
}

// nonOngoingSchemeSBALocked is CR 704.6e: with no triggered ability of any
// scheme still to leave the stack, every face-up non-ongoing scheme goes
// face down to the bottom of its owner's scheme deck. It also waits while
// a question is open, as the phenomenon's does (no player would receive
// priority then). Reports whether a scheme moved.
//
// Caller must hold g.mu (write).
func (g *Game) nonOngoingSchemeSBALocked() bool {
	if len(g.PendingChoices) > 0 {
		return false
	}
	// At a table that is not playing Archenemy the only scheme there can
	// be is one set in motion from outside the game (The Archenemy's
	// Charm, archenemy_outside_scheme.go), and it is swept the same way.
	archenemy := g.Settings.Archenemy != 0
	var moves []struct {
		p  *Player
		id uuid.UUID
	}
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for _, c := range p.Emblems.Cards {
			if IsScheme(c) && !IsOngoingScheme(c) && (archenemy || c.NotFromStartingDeck) {
				moves = append(moves, struct {
					p  *Player
					id uuid.UUID
				}{p, c.InstanceID})
			}
		}
	}
	if len(moves) == 0 || g.schemeAbilityOutstandingLocked() {
		return false
	}
	for _, m := range moves {
		g.schemeToBottomLocked(m.p, m.id)
	}
	return true
}

// AddCounterToSchemeForEffect puts n counters of kind on the face-up
// scheme id ("put a doom counter on this scheme"). False once it is face
// down.
//
// Caller must hold g.mu (write).
func (g *Game) AddCounterToSchemeForEffect(id uuid.UUID, kind string, n int) bool {
	c, _ := g.faceUpSchemeLocked(id)
	if c == nil || n <= 0 {
		return false
	}
	if c.Counters == nil {
		c.Counters = map[string]int{}
	}
	c.Counters[kind] += n
	return true
}

// InstallSchemeDeckForTest makes `player` the archenemy of a started game
// with a scheme deck of these templates, the first on top, unshuffled and
// unfiltered (the card tests' harness, effectstest.NewSchemeGame). The
// table's option is set to that seat so the CR 704.6e check runs, and the
// teams are seated as Start seats them (ADR 0231 slice 2b).
func (g *Game) InstallSchemeDeckForTest(player uuid.UUID, templates []Card) {
	g.mu.Lock()
	defer g.mu.Unlock()
	p := g.playerByIDLocked(player)
	if p == nil {
		return
	}
	g.Settings.Archenemy = p.Seat + 1
	deck := newZone(ZoneCommand, p.ID)
	for i := len(templates) - 1; i >= 0; i-- {
		c := templates[i]
		c.InstanceID = uuid.New()
		g.noteCreatedSourceLocked(c.InstanceID)
		c.Owner, c.Controller = p.ID, p.ID
		c.ClearKnown()
		deck.PushTop(c)
	}
	p.Archenemy = true
	p.SchemeDeck = deck
	// ADR 0231 slice 2b: and the teams, as Start seats them.
	g.assignTeamsLocked()
}
