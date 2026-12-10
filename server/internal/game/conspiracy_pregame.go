package game

import (
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// conspiracy_pregame.go — conspiracies that change the start of the game
// (S82 seam, #5458; ADR 0227's 2026-11-30 amendment).
//
//	315.5a Abilities of conspiracy cards may affect the start-of-game
//	       procedure.
//	103.5  Each player draws a number of cards equal to their starting
//	       hand size, which is normally seven. (Some effects can modify a
//	       player's starting hand size.) … To take a mulligan, a player
//	       shuffles the cards in their hand back into their library, draws
//	       a new hand of cards equal to their starting hand size, …
//
// The owner's decision (2026-11-30): these conspiracies are built for the
// C2 table. A deck-construction clause is read against the deck the player
// submitted (the lobby's checker, internal/deck), and so is "your card
// pool" (Worldknit). The basic lands Sovereign's Realm plays "from outside
// the game" are the player's sideboard (ADR 0191).
//
// Three of them act as the deal begins, once the conspiracies are in the
// command zone and face up (CR 315.5), and are declared on the card's
// catalog entry as data (CardDef.Pregame):
//
//   - StartingHandSize: "your starting hand size is five" (Sovereign's
//     Realm). The opening hand and every mulligan's new hand.
//   - ExtraHands: "Draw an additional hand of seven cards as the game
//     begins. Before taking mulligans, shuffle all but one of your hands
//     into your library." (Backup Plan). The hands are dealt into the hand
//     and the owner keeps one through an option pick whose options carry
//     the cards; no keep or mulligan is taken until it is answered.
//   - ChooseNumber: "Before drawing your opening hand, choose 1, 2, or 3."
//     (Emissary's Ploy). An option pick queued as the conspiracy goes in;
//     the deal waits for it as it waits for a hidden agenda's name, and the
//     answer is the conspiracy's Card.ChosenNumber.

// ConspiracyPregame is a conspiracy's start-of-game rules. Catalog data.
type ConspiracyPregame struct {
	// StartingHandSize replaces the starting hand size of seven
	// (CR 103.5). Zero changes nothing.
	StartingHandSize int
	// ExtraHands is how many additional hands of seven its owner draws as
	// the game begins.
	ExtraHands int
	// ChooseNumber is the numbers its owner chooses among before the
	// opening hand is drawn. Empty asks nothing.
	ChooseNumber []int
	// SecretMission is a Secret Mission's conditions (Marchesa's Surprise
	// Party, Mystery Booster 2 playtest): "Before the game, secretly choose
	// one of the following." Its owner picks one before the opening hand
	// is drawn; the answer is stored as the conspiracy's Card.SecretChoice,
	// which no view projects and no event names (secret_choice.go), until
	// CompleteSecretMissionForEffect reveals it. Empty asks nothing.
	SecretMission []string
	// ChooseCreatureType is a vanguard's "at the beginning of the game,
	// choose a creature type" (Seshiro the Anointed Avatar, vanguard_pregame.go):
	// its owner names one before the opening hand is drawn, and the answer is the
	// vanguard's Card.NamedTribe. Read for a vanguard only.
	ChooseCreatureType bool
	// CommanderMonoColor makes this a COMMANDER's start-of-game rule rather
	// than a conspiracy's (S7-22, #6479, the Mono Eminence commanders): "As the
	// game begins, if Lorthos is your commander and your deck's color identity
	// is mono-blue, your starting hand size becomes 8. (You draw 8 cards and
	// your maximum hand size is 8.)" It applies when a card of this entry is a
	// commander its owner has in the command zone as the game begins and the
	// combined colour identity of that owner's commanders is this one colour
	// (CR 903.4). StartingHandSize is then also the owner's maximum hand size
	// from then on, a player-level grant that outlives the commander.
	CommanderMonoColor string
	// StartingLifeAdd is a commander's "your starting life total is
	// increased by N" (S8-14, #6479: Theopholos, Order Acolyte's Mono
	// Eminence), read only with CommanderMonoColor: it is added to the
	// owner's starting life total as the game begins (CR 103.4), on top of
	// the table's total and any rank or vanguard change.
	StartingLifeAdd int
	// MinDeckSizeReduction is a face-up conspiracy's "Your minimum deck
	// size is reduced by N" (Advantageous Proclamation). The deck checker
	// reads the same clause off the oracle text (internal/deck); the game
	// reads this for "cards over the minimum" (MinimumDeckSizeOf, S8-14).
	MinDeckSizeReduction int
	// CommanderStartingLife and CommanderMinDeckSize are a commander's
	// "If <this> is your commander, your minimum deck size is N and your
	// starting life total is M" (The Zonian Brawler, S82 seam S10-20, owner
	// answer Q27 (a)): M in place of the table's starting life total (CR
	// 103.4; a rank or vanguard change still applies on top), and N in
	// place of the format's minimum deck size for MinimumDeckSizeOf. The
	// deck checker reads the deck half off the oracle text
	// (deck/commander_deck_rules.go). Read for a card that is a commander
	// of the player's (commander_rule_numbers.go); zero changes nothing.
	CommanderStartingLife int
	CommanderMinDeckSize  int
	// BeginWithTokens is a vanguard's "You begin the game with <a token> on
	// the battlefield" (Elvish Champion Avatar, S82 seam S9-01, #6479): each
	// template is created under the vanguard's owner's control as the game
	// begins, once the hands are kept and before the first turn, with no
	// stack, the way a CR 103.6 opening-hand action puts a card there. A
	// template's abilities are under its TokenKey (data, not a func). Read
	// for a vanguard only (vanguard_pregame.go).
	BeginWithTokens []Card
	// CommanderTypeEquivalence is a commander's "As the game begins, if
	// this creature is your commander, choose two creature types. For the
	// rest of the game, treat those two types like they're the same among
	// your creatures and creature cards everywhere." (The Convincing
	// General, S82 seam S10-02): its owner chooses the two before the
	// opening hand is drawn, and the record is the player's
	// (type_equivalence.go).
	CommanderTypeEquivalence bool
	// CommanderNoLandCards is the other condition a commander's
	// start-of-game rule can print (The Snapstone Wielder, S82 GAP12,
	// #6479): "If <this> is your commander and your deck contains no land
	// cards, …". It applies when a card of this entry is a commander its
	// owner has in the command zone as the game begins and no card of that
	// owner's deck (the library and the hand while the game begins, CR
	// 103.2a) is a land card. StartingHandSize is then the owner's starting
	// hand size (CR 103.5) and nothing more: unlike CommanderMonoColor's it
	// sets no maximum hand size.
	CommanderNoLandCards bool
	// ManaCounterUpkeep is the rest of that rule (mana_counter_pool.go):
	// "for the rest of the game, at the beginning of your upkeep, you get a
	// mana counter. During each of your turns, you can spend mana of any
	// color equal to the number of mana counters you have." Installed on the
	// owner as the opening hand is dealt; read only with CommanderNoLandCards.
	ManaCounterUpkeep bool
}

// conspiracyHandSize is the "additional hand of seven cards" Backup Plan
// prints: seven whatever the starting hand size is.
const conspiracyHandSize = 7

// pregameOf is c's start-of-game rules: a face-up conspiracy's catalog
// entry, nil for anything else (a face-down one has no abilities, CR
// 315.5b).
func pregameOf(c Card) *ConspiracyPregame {
	if !IsConspiracy(c) || c.FaceDown {
		return nil
	}
	if d := catalogDef(CatalogKey(c)); d != nil {
		return d.Pregame
	}
	return nil
}

// startingHandSizeLocked is p's starting hand size (CR 103.5): seven, as
// modified by the hand modifier of p's vanguard (CR 103.5a, 902.5, ADR
// 0232), or the smallest a face-up conspiracy of theirs sets.
//
// Caller must hold g.mu.
func (g *Game) startingHandSizeLocked(p *Player) int {
	size := vanguardHandSize(p)
	// S10-04: a rank's "Your starting hand size is eight" sets the seven
	// the vanguard's modifier is applied to.
	if rp := rankPregameOf(p); rp != nil && rp.StartingHandSize > 0 {
		size += rp.StartingHandSize - OpeningHandSize
	}
	if n, ok := g.commanderPregameHandSizeLocked(p); ok {
		size = n
	}
	if p == nil || p.Emblems == nil {
		return size
	}
	for _, c := range p.Emblems.Cards {
		if pg := pregameOf(c); pg != nil && pg.StartingHandSize > 0 && pg.StartingHandSize < size {
			size = pg.StartingHandSize
		}
	}
	return size
}

// StartingHandSizeForEffect is startingHandSizeLocked for the view and
// the enumerator. Caller must hold g.mu.
func (g *Game) StartingHandSizeForEffect(p *Player) int {
	return g.startingHandSizeLocked(p)
}

// extraOpeningHandsLocked is how many additional hands p draws as the game
// begins: one for each face-up Backup Plan.
func extraOpeningHandsLocked(p *Player) int {
	n := 0
	if p == nil || p.Emblems == nil {
		return 0
	}
	for _, c := range p.Emblems.Cards {
		if pg := pregameOf(c); pg != nil {
			n += pg.ExtraHands
		}
	}
	return n
}

// pregameNumberChosen stores an Emissary's Ploy answer on the conspiracy
// (Carry[0]) and lets the waiting deal go on. Dropped unanswered (its
// owner left), it stores nothing. An on-disk key.
var pregameNumberChosen OptionPickThen

func init() {
	pregameNumberChosen = RegisterOptionPickThen("conspiracy/pre-deal-number", pregameNumberAnswered)
}

func pregameNumberAnswered(g *Game, r OptionPicked) error {
	if r.Option != nil && len(r.Carry) > 0 && r.Index >= 0 && r.Index < len(r.Nums) {
		if c := g.conspiracyByIDLocked(r.Carry[0]); c != nil {
			c.ChosenNumber = r.Nums[r.Index]
		}
	}
	g.dealIfAgendasChosenLocked()
	return nil
}

// queuePregameNumberLocked asks the owner of the conspiracy c to choose
// one of its numbers before the opening hand is drawn.
func (g *Game) queuePregameNumberLocked(c Card, nums []int) {
	opts := make([]ChoiceOption, len(nums))
	for i, n := range nums {
		opts[i] = ChoiceOption{Label: strconv.Itoa(n)}
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  c.Owner,
		Source:   c.InstanceID,
		Question: c.Name + ": before drawing your opening hand, choose a number",
		Options:  opts,
		ThenKey:  pregameNumberChosen,
		Carry:    []uuid.UUID{c.InstanceID},
		Nums:     slices.Clone(nums),
	})
}

// openPromptKeyedLocked reports whether a prompt continued by `key` is
// still waiting for its answer.
func (g *Game) openPromptKeyedLocked(key string) bool {
	for _, c := range g.PendingChoices {
		if c != nil && c.PickThen == key {
			return true
		}
	}
	return false
}

// dealWaitsLocked reports whether the deal is waiting on a choice made
// before the opening hands: a hidden agenda's name, a drafted
// card's pregame exile (#6102) or an Emissary's
// Ploy number.
func (g *Game) dealWaitsLocked() bool {
	return g.agendaPromptsOpenLocked() || g.draftExilePromptsOpenLocked() || g.openPromptKeyedLocked(pregameNumberChosen.key) ||
		g.openPromptKeyedLocked(openingHandStartChosen.key) || g.openPromptKeyedLocked(secretMissionChosen.key) || g.beginInGraveyardPromptsOpenLocked() ||
		g.vanguardTypePromptsOpenLocked() || g.typeEquivalencePromptOpenLocked(uuid.Nil)
}

// handKept is a Backup Plan owner's answer: the chosen hand stays, and
// every other hand (the cards on the options not chosen) is shuffled into
// the library. Dropped unanswered, the first hand stays. An on-disk key.
var handKept = RegisterOptionPickThen("conspiracy/keep-one-hand", func(g *Game, r OptionPicked) error {
	p := g.playerByIDLocked(r.Chooser)
	if p == nil {
		return nil
	}
	// Carry is every hand's cards in order, and Nums[0] the first hand's
	// size, which is the hand kept when nobody chose.
	var keep []uuid.UUID
	switch {
	case r.Option != nil:
		keep = r.Option.Cards
	case len(r.Nums) > 0 && r.Nums[0] <= len(r.Carry):
		keep = r.Carry[:r.Nums[0]]
	}
	moved := false
	for _, id := range r.Carry {
		if slices.Contains(keep, id) {
			continue
		}
		card, err := p.Hand.Remove(id)
		if err != nil {
			continue
		}
		card.ClearKnown()
		p.Library.PushTop(card)
		moved = true
	}
	if moved {
		p.Library.Shuffle(g.randForLocked(rngStream{kind: rngStreamShuffle, player: p.ID}))
		clearKnownInZoneLocked(p.Library)
	}
	return nil
})

// dealExtraHandsLocked draws p's additional hands of seven after its
// opening hand, and asks it which one to keep. firstHand is the opening
// hand's cards. Reports whether it asked.
func (g *Game) dealExtraHandsLocked(p *Player, firstHand []uuid.UUID) bool {
	extra := extraOpeningHandsLocked(p)
	if extra == 0 {
		return false
	}
	var source uuid.UUID
	for _, c := range p.Emblems.Cards {
		if pg := pregameOf(c); pg != nil && pg.ExtraHands > 0 {
			source = c.InstanceID
			break
		}
	}
	hands := [][]uuid.UUID{firstHand}
	for range extra {
		var hand []uuid.UUID
		for range conspiracyHandSize {
			c, err := p.Library.PopTop()
			if err != nil {
				break
			}
			c.AddKnower(p.ID)
			p.Hand.PushTop(c)
			hand = append(hand, c.InstanceID)
		}
		if len(hand) == 0 {
			break
		}
		hands = append(hands, hand)
	}
	if len(hands) < 2 {
		return false
	}
	opts := make([]ChoiceOption, len(hands))
	var all []uuid.UUID
	for i, h := range hands {
		opts[i] = ChoiceOption{Label: "Keep hand " + strconv.Itoa(i+1), Cards: h}
		all = append(all, h...)
	}
	return g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  p.ID,
		Source:   source,
		Question: "Backup Plan: keep one hand; the others are shuffled into your library",
		Options:  opts,
		ThenKey:  handKept,
		Carry:    all,
		Nums:     []int{len(firstHand)},
	}) != uuid.Nil
}

// BackupHandsOpenLocked reports whether a player still has more than one
// hand to choose from: no keep or mulligan is taken until they have
// chosen ("Before taking mulligans", Backup Plan). Caller must hold g.mu.
func (g *Game) BackupHandsOpenLocked() bool {
	return g.openPromptKeyedLocked(handKept.key)
}

// noteCardPoolAtStartLocked records, for each seat, whether a card of its
// card pool started the game outside its library and the command zone
// (Worldknit). On a C2 table the pool is the submitted deck (the owner's
// decision, ADR 0227's 2026-11-30 amendment): its commanders start in the
// command zone, its main deck in the library and its conspiracies in the
// command zone (CR 315.2); a companion, any other sideboard card, an
// Attraction or a sticker sheet starts outside the game (CR 400.11a) or
// in another zone. Idempotent: the deal that waited for a hidden agenda
// asks it again with the conspiracies already moved, and the answer is the
// same.
func (g *Game) noteCardPoolAtStartLocked() {
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		outside := (p.Companion != nil && len(p.Companion.Cards) > 0) ||
			(p.AttractionDeck != nil && len(p.AttractionDeck.Cards) > 0) ||
			(p.ContraptionDeck != nil && len(p.ContraptionDeck.Cards) > 0) ||
			len(p.StickerSheetPool) > 0
		if p.Sideboard != nil && slices.ContainsFunc(p.Sideboard.Cards, func(c Card) bool { return !IsConspiracy(c) }) {
			outside = true
		}
		p.CardPoolOutsideAtStart = outside
	}
}

// CardPoolStartedInLibraryOrCommandZoneForEffect is Worldknit's condition:
// "every card in your card pool started the game in your library or in the
// command zone". Caller must hold g.mu.
func (g *Game) CardPoolStartedInLibraryOrCommandZoneForEffect(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	return p != nil && !p.CardPoolOutsideAtStart
}

// OutsideBasicLandPlaysPermission is Sovereign's Realm's "This turn, you
// may play basic lands from outside the game": a standing permission over
// the holder's sideboard (ADR 0191), until end of turn, for basic land
// cards only, with no count (each play is still one of the turn's land
// drops, CR 305.2).
//
// Caller must hold g.mu.
func (g *Game) OutsideBasicLandPlaysPermission(player, source uuid.UUID, sourceName string) CastPermission {
	return CastPermission{
		Player:     player,
		Zone:       ZoneOutside,
		Scope:      ScopeStanding,
		Duration:   g.UntilEndOfTurnDuration(),
		Timing:     TimingNormal,
		Filter:     PermissionFilter{LandsOnly: true, BasicOnly: true},
		Source:     source,
		SourceName: sourceName,
		Label:      sourceName + " — play basic lands from outside the game",
	}
}

// GrantOutsideBasicLandPlaysForEffect stores Sovereign's Realm's right for
// `player`. Reports whether it was stored: nothing is granted to a player
// whose outside pool is closed (ADR 0167 §5).
//
// Caller must hold g.mu (write).
func (g *Game) GrantOutsideBasicLandPlaysForEffect(player, source uuid.UUID, sourceName string) bool {
	if !g.outsidePoolOpenLocked(player) {
		return false
	}
	g.GrantCastPermissionForEffect(g.OutsideBasicLandPlaysPermission(player, source, sourceName))
	return true
}

// commanderPregamesLocked is the start-of-game rules (Pregame) of the
// commanders p owns in the command zone whose condition holds: a rule with a
// CommanderMonoColor applies only when the combined colour identity of p's
// commanders (CR 903.4) is that one colour, and one with CommanderNoLandCards
// only when p's deck has no land card. A card with no such rule, or one that
// is not p's commander, gives nothing.
//
// Caller must hold g.mu.
func (g *Game) commanderPregamesLocked(p *Player) []*ConspiracyPregame {
	var out []*ConspiracyPregame
	for _, cp := range g.commanderPregameCardsLocked(p) {
		out = append(out, cp.pregame)
	}
	return out
}

// commanderPregame is one commander's start-of-game rule whose condition
// holds, with the commander that has it.
type commanderPregame struct {
	card    *Card
	pregame *ConspiracyPregame
}

// commanderPregameCardsLocked is commanderPregamesLocked with each rule's
// commander. Caller must hold g.mu.
func (g *Game) commanderPregameCardsLocked(p *Player) []commanderPregame {
	if p == nil || p.Command == nil {
		return nil
	}
	var out []commanderPregame
	for i := range p.Command.Cards {
		c := &p.Command.Cards[i]
		if !c.IsCommander || c.CommanderPlayer() != p.ID {
			continue
		}
		d := catalogDef(CatalogKey(*c))
		if d == nil || d.Pregame == nil {
			continue
		}
		switch {
		case d.Pregame.CommanderMonoColor != "":
			id := commanderIdentityFor(g, p)
			if id.State != identityKnown || len(id.Colors) != 1 || id.Colors[0] != d.Pregame.CommanderMonoColor {
				continue
			}
		case d.Pregame.CommanderNoLandCards:
			if deckHasLandCard(p) {
				continue
			}
		default:
			continue
		}
		out = append(out, commanderPregame{card: c, pregame: d.Pregame})
	}
	return out
}

// deckHasLandCard reports whether p's deck holds a land card while the game
// begins: its library, and its hand once the opening hand is drawn (a
// mulligan asks again). Read off each card's front face, the one a card in
// a library or hand has (CR 712.8a).
func deckHasLandCard(p *Player) bool {
	for _, z := range []*Zone{p.Library, p.Hand} {
		if z == nil {
			continue
		}
		for _, c := range z.Cards {
			if typeLineHas(c.TypeLine, "land") {
				return true
			}
		}
	}
	return false
}

// commanderPregameHandSizeLocked is the starting hand size a commander of p's
// sets as the game begins (Pregame.CommanderMonoColor), and whether any does:
// the smallest such size among the commanders p owns in the command zone
// whose deck-identity condition holds.
//
// Caller must hold g.mu.
func (g *Game) commanderPregameHandSizeLocked(p *Player) (int, bool) {
	size, found := 0, false
	for _, pg := range g.commanderPregamesLocked(p) {
		if pg.StartingHandSize <= 0 {
			continue
		}
		if !found || pg.StartingHandSize < size {
			size, found = pg.StartingHandSize, true
		}
	}
	return size, found
}

// commanderPregameLifeLocked is what p's commanders add to p's starting life
// total as the game begins (Pregame.StartingLifeAdd, S8-14): "As the game
// begins, if Theopholos is your commander and your deck's color identity is
// mono-white, your starting life total is increased by 10." Zero for none.
//
// Caller must hold g.mu.
func (g *Game) commanderPregameLifeLocked(p *Player) int {
	n := 0
	for _, pg := range g.commanderPregamesLocked(p) {
		n += pg.StartingLifeAdd
	}
	return n
}

// applyCommanderPregameLocked writes the maximum-hand-size half of a commander's
// start-of-game rule as the opening hand is dealt: the hand size the card sets is
// also p's maximum hand size, for the rest of the game.
//
// Caller must hold g.mu in write mode.
func (g *Game) applyCommanderPregameLocked(p *Player) {
	size, found := 0, false
	for _, cp := range g.commanderPregameCardsLocked(p) {
		pg := cp.pregame
		if pg.CommanderNoLandCards {
			// The Snapstone Wielder: a starting hand size only, and the
			// rest-of-game mana counters (mana_counter_pool.go).
			if pg.ManaCounterUpkeep {
				g.installManaCounterPoolLocked(p, cp.card)
			}
			continue
		}
		if pg.StartingHandSize > 0 && (!found || pg.StartingHandSize < size) {
			size, found = pg.StartingHandSize, true
		}
	}
	if found {
		_ = g.SetMaxHandSizeForEffect(p.ID, size)
	}
}

// ApplyCommanderPregameForTest runs the start-of-game half of a commander's
// rule for `playerID`, as the opening hand's deal would. Tests only.
func (g *Game) ApplyCommanderPregameForTest(playerID uuid.UUID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.applyCommanderPregameLocked(g.playerByIDLocked(playerID))
}
