package game

import (
	"fmt"

	"github.com/google/uuid"
)

// contraptions.go — Contraptions (Unstable; the 2026-12-02 amendment of
// ADR 0207, seam S7-08 of #6479).
//
// Contraptions are outside the Comprehensive Rules. The pinned edition
// (MagicCompRules 20260925.txt) says so in 701.45a: "Assemble is a
// keyword action in the Unstable set that puts Contraptions onto the
// battlefield. Outside of silver-bordered cards, only one card
// (Steamflogger Boss) refers to assembling a Contraption. Cards and
// mechanics from the Unstable set aren't included in these rules. See
// the Unstable FAQ for more information." It lists Contraption among
// the artifact types (205.3g) and nothing more.
//
// The rules below are the Unstable release notes' (December 2017), as
// the cards' own reminder text states them. The release notes could not
// be fetched from this build's network, so they are paraphrased here,
// not quoted; the owner checks them against the notes before release:
//
//   - A player who plays with Contraptions has a separate Contraption
//     deck, shuffled before the game begins. Contraption cards never
//     begin the game in the library.
//   - A player has three sprockets, 1, 2 and 3. "To assemble a
//     Contraption, put the top card of your Contraption deck face up
//     onto one of your sprockets" (the printed reminder text): the
//     player chooses the sprocket.
//   - As each of their precombat main phases begins, a player's crank
//     counter moves to their next sprocket (3 wraps to 1; it starts on
//     none, so the first move is to 1). Then they may crank any number
//     of the Contraptions they control on that sprocket: cranking is
//     optional, Contraption by Contraption. "Whenever you crank this
//     Contraption" triggers for each one cranked.
//   - The scrapheap: a Contraption card that would go to a graveyard
//     (or a hand or library) goes to its owner's scrapheap instead, a
//     face-up pile beside the Contraption deck. CR 717.6 later wrote the
//     same rule for Attractions (the junkyard), and this file mirrors
//     it: anywhere but the battlefield, exile or the command zone.
//
// The pieces mirror the Attractions' (attractions.go), and where they
// live:
//
//   - THE CARDS. Card.ContraptionBack is the physical back, stamped by
//     the importer from the printed subtype; a token never has it
//     (HasContraptionBack). Card.Sprocket is the sprocket a permanent
//     was assembled onto.
//   - THE CONTAINERS. Player.ContraptionDeck and Player.Scrapheap, two
//     *Zone of kind ZoneCommand outside the card index, like
//     AttractionDeck and Junkyard. Player.CrankSprocket is the crank
//     counter.
//   - SEATING. seatDeckCard puts a Contraption card into the Contraption
//     deck; dealAndBeginLocked shuffles it on a stream of its own.
//   - ASSEMBLE. AssembleContraptionsForEffect asks the player for a
//     sprocket (a keyed option pick), then puts the top card onto the
//     battlefield through the ordinary entry batch, the Attraction
//     open's window (Game.attractionEntering) letting the index see the
//     one card for the span of its entry. Once it has entered it is put
//     on the chosen sprocket and EventContraptionAssembled is announced.
//   - CRANK. crankContraptionsForActiveSeatLocked moves the crank
//     counter as the precombat main phase begins, right after the roll
//     to visit, and asks the player which of the Contraptions on that
//     sprocket to crank (a keyed choose_cards pick, any number). Each
//     one cranked is announced as EventCrankContraption.
//   - THE SCRAPHEAP. contraptionScrapheapReplacement, a built-in
//     replacement shaped like astrotoriumJunkyardReplacement, and
//     commandPileFor, which lands such a card in the scrapheap.

// ContraptionSubtype is the artifact subtype that makes a permanent a
// Contraption (CR 205.3g lists it).
const ContraptionSubtype = "Contraption"

// ContraptionSprockets is how many sprockets a player has.
const ContraptionSprockets = 3

// EventContraptionAssembled — a player assembled a Contraption: the top
// card of their Contraption deck entered the battlefield under their
// control and was put on a sprocket. Actor is the player, CardID the
// permanent, Amount the sprocket, Source the object whose effect
// assembled it. Not emitted when a replacement kept the card off the
// battlefield. Public.
const EventContraptionAssembled EventKind = "contraption_assembled"

// EventCrankContraption — a player cranked a Contraption they control.
// Actor is the player, CardID the Contraption, Amount its sprocket. The
// Contraption's "whenever you crank this Contraption" watches it. Public.
const EventCrankContraption EventKind = "crank_contraption"

// HasContraptionBack reports whether this object is a Contraption card.
// A token is not a card (CR 108.2) and has no back.
func (c Card) HasContraptionBack() bool { return c.ContraptionBack && !c.IsToken() }

// IsContraption reports whether the object is a Contraption now: the
// artifact subtype, read through the layers on the battlefield.
func IsContraption(c Card) bool { return c.HasSubtype(ContraptionSubtype) }

// ContraptionDeckCards is this player's Contraption deck, bottom first,
// or nil. The slice is the zone's own: read it, never write through it.
// Its order is hidden information. Caller must hold the game's lock.
func (p *Player) ContraptionDeckCards() []Card {
	if p == nil || p.ContraptionDeck == nil {
		return nil
	}
	return p.ContraptionDeck.Cards
}

// ScrapheapCards is this player's scrapheap, in the order the cards
// arrived, or nil. The slice is the zone's own. Caller must hold the
// game's lock.
func (p *Player) ScrapheapCards() []Card {
	if p == nil || p.Scrapheap == nil {
		return nil
	}
	return p.Scrapheap.Cards
}

// seatContraptionCard puts a Contraption card of a deck being seated
// into its owner's Contraption deck, face down: nobody knows it.
func seatContraptionCard(p *Player, c Card) {
	if p.ContraptionDeck == nil {
		p.ContraptionDeck = newZone(ZoneCommand, p.ID)
	}
	c.KnownBy = nil
	c.Sprocket = 0
	p.ContraptionDeck.PushTop(c)
}

// scrapheapFor is the scrapheap, made on first use.
func (p *Player) scrapheapFor() *Zone {
	if p.Scrapheap == nil {
		p.Scrapheap = newZone(ZoneCommand, p.ID)
	}
	return p.Scrapheap
}

// shuffleContraptionDeckLocked shuffles a player's Contraption deck
// before the game begins, on a stream of its own.
//
// Caller must hold g.mu.
func (g *Game) shuffleContraptionDeckLocked(p *Player) {
	if p == nil || p.ContraptionDeck == nil || len(p.ContraptionDeck.Cards) < 2 {
		return
	}
	p.ContraptionDeck.Shuffle(g.randForLocked(rngStream{kind: rngStreamContraptionShuffle, player: p.ID}))
	clearKnownInZoneLocked(p.ContraptionDeck)
}

// supplementaryDeckZoneLocked is the Attraction or Contraption deck
// holding cardID, or nil. Only the entry window of an open or an
// assemble asks (locateCardLocked, through Game.attractionEntering).
//
// Caller must hold g.mu.
func (g *Game) supplementaryDeckZoneLocked(cardID uuid.UUID) *Zone {
	if z := g.attractionDeckZoneLocked(cardID); z != nil {
		return z
	}
	for _, p := range g.Seats {
		if p != nil && p.ContraptionDeck != nil && p.ContraptionDeck.Contains(cardID) {
			return p.ContraptionDeck
		}
	}
	return nil
}

// AssembleContraptionsForEffect is "<player> assembles N Contraptions":
// N times, the player chooses one of their sprockets and the top card of
// their Contraption deck is put onto the battlefield under their control
// on it. Each assemble is its own entry, so the second sees the first on
// the battlefield. A player with no Contraption deck, or an empty one,
// assembles nothing; that is not an error. An assemble whose entry a
// replacement redirected or cancelled assembled nothing and ends the
// run.
//
// The sprocket is a keyed option pick and the entry's continuation a
// keyed tail, so a table waiting on either is a restore point.
//
// Caller must hold g.mu.
func (g *Game) AssembleContraptionsForEffect(player, source uuid.UUID, n int) error {
	if n <= 0 {
		return nil
	}
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || p.ContraptionDeck == nil || len(p.ContraptionDeck.Cards) == 0 {
		return nil
	}
	options := make([]ChoiceOption, ContraptionSprockets)
	for i := range options {
		options[i] = ChoiceOption{Label: fmt.Sprintf("Sprocket %d", i+1)}
	}
	g.QueueOptionPickForEffect(OptionPickPrompt{
		Chooser:  player,
		Source:   source,
		Question: "Assemble a Contraption: choose one of your sprockets",
		Options:  options,
		ThenKey:  assembleSprocketChosen,
		Nums:     []int{n},
	})
	return nil
}

var (
	// assembleSprocketChosen is the sprocket's answer: the assemble's
	// entry begins. An on-disk key.
	assembleSprocketChosen OptionPickThen
	// assembleEnteredTail is the entry's continuation: the card is put
	// on its sprocket and the next assemble begins. An on-disk key.
	assembleEnteredTail TailRef
)

// The two are registered in init because each continuation starts the
// next assemble, which names the first: a package-level initializer
// would be a cycle.
func init() {
	assembleSprocketChosen = RegisterOptionPickThen("contraption/assemble-sprocket", assembleSprocketChosenFn)
	assembleEnteredTail = RegisterTail("contraption/assembled", assembleEnteredFn)
}

func assembleSprocketChosenFn(g *Game, r OptionPicked) error {
	if r.Index == NoChoiceIndex || r.Index < 0 || r.Index >= ContraptionSprockets || len(r.Nums) == 0 {
		return nil
	}
	p := g.playerByIDLocked(r.Chooser)
	if p == nil || p.Eliminated || p.ContraptionDeck == nil || len(p.ContraptionDeck.Cards) == 0 {
		return nil
	}
	top := p.ContraptionDeck.Cards[len(p.ContraptionDeck.Cards)-1].InstanceID
	// The card is in no zone the index reaches; open the Attraction
	// open's window for the span of its entry. The tail closes it.
	g.attractionEntering = top
	return g.startPreparedEntryBatchLocked(
		[]BatchEntry{{CardID: top, From: ZoneCommand}},
		&entryBatch{
			opts: ZoneEntryOptions{Controller: r.Chooser},
			keyed: KeyedTail{
				Ref: assembleEnteredTail, Player: r.Chooser, Source: r.Source,
				Carry: []uuid.UUID{top}, N: r.Nums[0], Nums: []int{r.Index + 1},
			},
		})
}

func assembleEnteredFn(g *Game, o TailOutcome) error {
	t := o.Tail
	if len(t.Carry) > 0 && g.attractionEntering == t.Carry[0] {
		g.attractionEntering = uuid.Nil
	}
	if len(o.IDs) == 0 || len(t.Nums) == 0 {
		// Not assembled: a replacement kept it off the battlefield.
		return nil
	}
	sprocket := t.Nums[0]
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == o.IDs[0] {
			g.Battlefield.Cards[i].Sprocket = sprocket
			break
		}
	}
	g.EmitEvent(Event{Kind: EventContraptionAssembled, Actor: t.Player, CardID: o.IDs[0], Source: t.Source, Amount: sprocket})
	return g.AssembleContraptionsForEffect(t.Player, t.Source, t.N-1)
}

// ControlsContraptionLocked reports whether the player controls one or
// more Contraptions.
//
// Caller must hold g.mu.
func (g *Game) ControlsContraptionLocked(player uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == player && IsContraption(c) {
			return true
		}
	}
	return false
}

// contraptionsOnSprocketLocked are the Contraptions the player controls
// on sprocket s, in battlefield order.
//
// Caller must hold g.mu.
func (g *Game) contraptionsOnSprocketLocked(player uuid.UUID, s int) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == player && c.Sprocket == s && IsContraption(c) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// crankContraptionsForActiveSeatLocked is the Contraptions' turn-based
// action: as the active player's precombat main phase begins, a player
// who plays with a Contraption deck or controls a Contraption moves their
// crank counter to their next sprocket, then may crank any number of the
// Contraptions they control on it. Under shared team turns each active
// player does (CR 805.4), and each answers a question of their own. It
// does not use the stack; the crank triggers go on it the next time a
// player would receive priority.
//
// Caller must hold g.mu.
func (g *Game) crankContraptionsForActiveSeatLocked() {
	for _, id := range g.activeTeamPlayersLocked() {
		p := g.playerByIDLocked(id)
		if p == nil || p.Eliminated {
			continue
		}
		if p.ContraptionDeck == nil && p.Scrapheap == nil && !g.ControlsContraptionLocked(id) {
			continue
		}
		g.crankNextSprocketLocked(p, uuid.Nil, crankChosen)
	}
}

// crankNextSprocketLocked moves the player's crank counter to their next
// sprocket and asks which of the Contraptions they control on it to crank
// (any number). A turn-based action has no source object (source is
// uuid.Nil): the prompt then names the first Contraption as its source, a
// pick with one being the shape every seat (the bot's included) knows how
// to answer.
//
// Caller must hold g.mu.
func (g *Game) crankNextSprocketLocked(p *Player, source uuid.UUID, then ChooseCardsThen) {
	p.CrankSprocket = p.CrankSprocket%ContraptionSprockets + 1
	cands := g.contraptionsOnSprocketLocked(p.ID, p.CrankSprocket)
	if len(cands) == 0 {
		return
	}
	if source == uuid.Nil {
		source = cands[0]
	}
	g.QueueChooseCardsForEffect(ChooseCardsPrompt{
		Chooser:  p.ID,
		Source:   source,
		Question: fmt.Sprintf("Crank any number of your Contraptions on sprocket %d", p.CrankSprocket),
		Cards:    cands,
		Min:      0,
		Max:      len(cands),
		ThenKey:  then,
		LiveZone: ZoneBattlefield,
	})
}

// crankChosen is the crank's answer: each Contraption picked that is
// still a Contraption its chooser controls on the crank counter's
// sprocket is cranked. An on-disk key.
var crankChosen = RegisterChooseCardsThen("contraption/crank", crankChosenFn)

func crankChosenFn(g *Game, r CardsChosen) error {
	if !r.Answered {
		return nil
	}
	p := g.playerByIDLocked(r.Chooser)
	if p == nil || p.Eliminated {
		return nil
	}
	for _, id := range r.Picked {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id && c.Controller == r.Chooser && c.Sprocket == p.CrankSprocket && IsContraption(c) {
				g.EmitEvent(Event{Kind: EventCrankContraption, Actor: r.Chooser, CardID: id, Amount: c.Sprocket})
				break
			}
		}
	}
	return nil
}

// contraptionScrapheapReplacement sends a Contraption card that would be
// put into a zone other than the battlefield, exile or the command zone
// to the command zone instead, where the landing (commandPileFor) puts
// it in its owner's scrapheap. Mandatory, owned by the rules (a
// built-in), controlled by the card's owner; the shape of CR 717.6's
// astrotoriumJunkyardReplacement.
var contraptionScrapheapReplacement = ReplacementEffect{
	Watches: []EventKind{EventZoneMove, EventDiscardCard},
	AppliesTo: func(ev *ReplacementEvent, g *Game, _ *Card) bool {
		if !isExitMove(ev.Kind) {
			return false
		}
		switch ev.NewZone {
		case ZoneBattlefield, ZoneExile, ZoneCommand:
			return false
		}
		card, ok := g.LookupCardForEffect(ev.CardID)
		return ok && card.HasContraptionBack()
	},
	Replace: func(ev *ReplacementEvent, g *Game, _ *Card) error {
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return nil
		}
		ev.NewZone = ZoneCommand
		ev.NewZoneOwner = card.Owner
		ev.ShuffleDestinationLibrary = false
		return nil
	},
	Controller: func(ev *ReplacementEvent, g *Game, _ *Card) uuid.UUID {
		card, ok := g.LookupCardForEffect(ev.CardID)
		if !ok {
			return uuid.Nil
		}
		return card.Owner
	},
	Label: "Scrapheap (Unstable)",
}
