package game

import (
	"bytes"
	"sort"
	"strings"

	"github.com/google/uuid"
)

// trigger_order_why.go — the sentence under "Order your triggers"
// (#3015, ADR 0018's #3015 amendment).
//
// triggerOrderAskLocked already knows WHY it asks: the first conflict
// the independence check found, counted by TriggerOrderReason. This
// file carries the detail the sentence needs beyond that label (the
// card, the event, the player) and turns it into one line in the
// player's terms, stored on the prompt (PendingChoice.TriggerOrderWhy)
// and sent to the client as trigger_order_why.
//
// The text is for a person. Nothing reads it back: not the enumerator,
// not a bot, not a rule. It never changes whether the seat is asked.

// triggerOrderWhy is a TriggerOrderReason with the facts its sentence
// names. The zero value (no reason) means "no conflict found".
type triggerOrderWhy struct {
	reason TriggerOrderReason
	// card is the name of the card the sentence is about ("" when the
	// cause has no card: a player static, a delayed trigger).
	card string
	// event is the event kind a reactor watches (named as a family,
	// never a direction), and life the way the item that changes a
	// characteristic moves life totals.
	event EventKind
	life  lifeDirection
	// player is the player a sentence about leaving the game names.
	player uuid.UUID
	// both is set when two items both write the object an object tie
	// names; identical when the batch is copies of one trigger; token
	// when the reactor is a token the batch creates, or the size of one
	// is what the order changes (#8617).
	both, identical, token bool
	// counts is what an item with no "if" counts as it resolves, for a
	// condition reason: "a life total" (#8742).
	counts string
	// pick is set when a decision is a card picked as the item resolves
	// rather than a "you may" (#8742).
	pick bool
	// counter is, for a reactor reason, the counter whose rule is what
	// reacts (CounterFinality, CounterShield), with card the permanent
	// it is on; delayed marks a reactor that is a delayed trigger, with
	// card its source (#10120).
	counter string
	delayed bool
}

// reactorName is what reactorLocked says reacts to a batch: the card
// it is, or is on, and for a counter's rule or a delayed trigger which
// of those it is (#10120). The zero value names nothing.
type reactorName struct {
	card    string
	counter string
	delayed bool
}

// why is the reactor reason for an event kind the reactor watches.
func (r reactorName) why(kind EventKind) triggerOrderWhy {
	return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: r.card, event: kind, counter: r.counter, delayed: r.delayed}
}

// sentenceStart capitalizes a name that opens a sentence: whyCardName's
// "a face-down permanent" (CR 708.2) begins in lower case.
func sentenceStart(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// possessive is "Riders'" for a name ending in s and "Marwyn's" for
// any other.
func possessive(name string) string {
	if strings.HasSuffix(name, "s") {
		return name + "'"
	}
	return name + "'s"
}

// lifeWords names what the batch does to life totals.
func lifeWords(d lifeDirection) string {
	switch d {
	case lifeUp:
		return "life gain"
	case lifeDown:
		return "life loss"
	}
	return "life changes"
}

// eventFamily names what a watcher of the event kind watches, as the
// family of event and never a direction in it. A card's declared watch
// is an event KIND (change_life), which does not say whether it cares
// about a gain or a loss, so a sentence that said "reacts to life gain"
// could be false for a card that watches loss. The family is true of
// every watcher of the kind.
func eventFamily(kind EventKind) string {
	switch kind {
	case EventChangeLife:
		return "life totals"
	case EventDealDamage:
		return "damage"
	case EventCounterPlaced:
		return "counters being put on permanents"
	case EventPlayerCounterPlaced:
		return "players getting counters"
	case EventZoneMove:
		return "cards changing zones"
	case EventLTB:
		return "permanents leaving the battlefield"
	case EventUnattach:
		return "permanents coming unattached"
	case EventDrawCard:
		return "cards being drawn"
	case EventMill:
		return "cards being milled"
	case EventScry:
		return "scrying"
	case EventSurveil:
		return "surveilling"
	case EventProliferate:
		return "proliferating"
	case EventTokenCreated:
		return "tokens being created"
	case EventETB:
		return "permanents entering the battlefield"
	case EventMonarchChanged:
		return "the monarch changing"
	case EventCounterSpell:
		return "spells being countered"
	case EventTapCard:
		return "permanents becoming tapped"
	case EventSacrifice:
		return "permanents being sacrificed"
	case EventManaAdded, EventManaSpent, EventManaAbilityActivated, EventManaAbilityResolved:
		return "mana"
	}
	return "what these triggers do"
}

// triggerOrderSentenceLocked is the line under the heading. It is empty
// for a batch that was not asked about; every reason has a sentence,
// and an unknown one falls back to a generic line rather than none.
//
// Caller must hold g.mu.
func (g *Game) triggerOrderSentenceLocked(w triggerOrderWhy, chooser uuid.UUID) string {
	switch w.reason {
	case "":
		return ""
	case TriggerOrderReasonAlways:
		return "You've set your triggers to ask every time."
	case TriggerOrderReasonUndescribed:
		if w.card != "" {
			return "The game can't yet compare " + possessive(w.card) + " trigger with the others, so it can't tell whether the order matters."
		}
		return "The game can't tell whether the order of these triggers matters."
	case TriggerOrderReasonBoardOpaque:
		if w.card != "" {
			return sentenceStart(w.card) + " could change how these triggers resolve."
		}
		return "Something in play could change how these triggers resolve."
	case TriggerOrderReasonReactor:
		what := eventFamily(w.event)
		switch {
		case w.counter == CounterFinality && w.card != "":
			// #10120: CR 122.1h's replacement, named by the permanent
			// it is on, not as a watcher of zone changes.
			return sentenceStart(w.card) + " has a finality counter, and the game can't rule out that one of these triggers puts it into a graveyard."
		case w.counter == CounterShield && w.card != "":
			// #10120: CR 122.1c's replacement.
			return sentenceStart(w.card) + " has a shield counter, which changes what happens if one of these triggers damages or destroys it."
		case w.delayed && w.card != "":
			return "A delayed trigger from " + w.card + " watches " + what + "."
		case w.token:
			return "A token these triggers create watches " + what + "."
		case w.card != "":
			return w.card + " watches " + what + "."
		}
		return "Something in play watches " + what + "."
	case TriggerOrderReasonRipple:
		if w.card != "" {
			return "Something else in play is keeping track of " + w.card + "."
		}
		return "Something else in play is keeping track of what these triggers change."
	case TriggerOrderReasonElimination:
		who := "A player"
		if w.player == chooser {
			who = "You"
		} else if p := g.playerByIDLocked(w.player); p != nil && p.Name != "" {
			who = p.Name
		}
		return who + " could leave the game partway through these triggers, which changes what the rest do."
	case TriggerOrderReasonObjectTie:
		name := w.card
		if name == "" {
			name = "the same permanent"
		}
		if w.both {
			return "These triggers both change " + name + "."
		}
		return "One of these triggers changes " + name + ", which another looks at."
	case TriggerOrderReasonRules:
		if w.card != "" {
			return possessive(w.card) + " trigger changes the rules the other triggers resolve under."
		}
		return "One of these triggers changes the rules the others resolve under."
	case TriggerOrderReasonLibrary:
		return "These triggers both work on the same library or graveyard."
	case TriggerOrderReasonMonarch:
		return "These triggers both make you the monarch."
	case TriggerOrderReasonMana:
		who, they := "a player", "they"
		if w.player == chooser {
			who, they = "you", "you"
		} else if p := g.playerByIDLocked(w.player); p != nil && p.Name != "" {
			who = p.Name
		}
		if w.both {
			return "These triggers both ask " + who + " to pay mana."
		}
		return "One of these triggers asks " + who + " to pay mana, and another changes what " + they + " can pay with."
	case TriggerOrderReasonEnergy:
		who, they := "a player", "they have"
		if w.player == chooser {
			who, they = "you", "you have"
		} else if p := g.playerByIDLocked(w.player); p != nil && p.Name != "" {
			who = p.Name
		}
		if w.both {
			return "These triggers both ask " + who + " to pay {E}."
		}
		return "One of these triggers asks " + who + " to pay {E}, and another changes how much {E} " + they + "."
	case TriggerOrderReasonDecision:
		// #8342: the item is described; what can differ is what its
		// chooser has seen when they answer its "you may".
		who, knows := "its player", "knows"
		if w.player == chooser {
			who, knows = "you", "know"
		} else if p := g.playerByIDLocked(w.player); p != nil && p.Name != "" {
			who = p.Name
		}
		if w.pick {
			// #8742: a pick with no "you may" (Dragonlord Ojutai's one card).
			pick := "The pick one of these triggers asks for"
			if w.card != "" {
				pick = possessive(w.card) + " pick"
			}
			return pick + " is made as it resolves, and another of these triggers could change what " + who + " " + knows + " by then."
		}
		may := "One of these triggers' \"you may\""
		if w.card != "" {
			may = possessive(w.card) + " \"you may\""
		}
		return may + " is decided as it resolves, and another of these triggers could change what " + who + " " + knows + " by then."
	case TriggerOrderReasonCharacteristic:
		if w.token {
			// #8617: a token sized by the graveyards, beside something
			// that could lower its toughness.
			return "One of these triggers can change the size of a token another creates, and " + w.card + " can decide whether it survives."
		}
		what := "What one of these triggers does"
		if w.life != 0 {
			what = "The " + lifeWords(w.life)
			if w.identical {
				what = "The first " + lifeWords(w.life)
			} else {
				what += " from one trigger"
			}
		}
		if w.card == "" {
			return what + " can change a bonus that another trigger counts."
		}
		return what + " can change " + possessive(w.card) + " bonus, which another trigger counts."
	case TriggerOrderReasonCondition:
		if w.counts != "" && w.card != "" {
			return possessive(w.card) + " trigger counts " + w.counts + " as it resolves, and another of these triggers can change it."
		}
		if w.card != "" {
			return possessive(w.card) + " trigger checks its \"if\" again as it resolves, and another of these triggers can change the answer."
		}
		return "One of these triggers checks its \"if\" again as it resolves, and another can change the answer."
	}
	return "The order of these triggers can change how they resolve."
}

// whyCardNameLocked is the name of any card the game knows, or "". A
// face-up plane or phenomenon is in the command zone outside the card
// index, so it is looked up there (#8089): its rows trigger as a
// permanent's do (CR 901.7), and the sentence names it the same way.
//
// Caller must hold g.mu.
func (g *Game) whyCardNameLocked(id uuid.UUID) string {
	if id == (uuid.UUID{}) {
		return ""
	}
	if c, ok := g.LookupCardForEffect(id); ok {
		return whyCardName(c)
	}
	if c, ok := g.faceUpPlanarCardLocked(id); ok {
		return whyCardName(*c)
	}
	return ""
}

// sortedIDs lists a set of IDs in a fixed order, so a sentence that
// names "the first" of a set names the same one every time.
func sortedIDs(set map[uuid.UUID]bool) []uuid.UUID {
	out := make([]uuid.UUID, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return lessID(out[i], out[j]) })
	return out
}

// lessID orders two IDs as their String forms do: the String form is
// the sixteen bytes in order as lowercase hex, with its dashes in the
// same places in every ID, so comparing the bytes gives the same order
// without formatting either ID (trig119: a batch of 200 triggers spent
// 1.7 s formatting the IDs it sorted).
func lessID(a, b uuid.UUID) bool {
	return bytes.Compare(a[:], b[:]) < 0
}

// firstIDWhere is the first ID of sortedIDs(set) that keep accepts,
// found in one pass without sorting (trig119). A loop over sortedIDs
// that stops at its first match can use it when keep has no side
// effects: the first match in sorted order is the least matching ID.
func firstIDWhere(set map[uuid.UUID]bool, keep func(uuid.UUID) bool) (uuid.UUID, bool) {
	var first uuid.UUID
	found := false
	for id := range set {
		if (!found || lessID(id, first)) && keep(id) {
			first, found = id, true
		}
	}
	return first, found
}

// whyCardName is how a sentence names a card: a legend by the part of
// its name before the comma ("Marwyn" for "Marwyn, the Nurturer"), and
// a face-down permanent by nothing but what the table can see, because
// a sentence the whole table reads must not give its name away
// (CR 708.2).
func whyCardName(c Card) string {
	if c.FaceDownIsPermanent() {
		return "a face-down permanent"
	}
	if i := strings.Index(c.Name, ", "); i > 0 && c.HasSupertype("legendary") {
		return c.Name[:i]
	}
	return c.Name
}
