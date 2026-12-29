package game

import (
	"reflect"

	"github.com/google/uuid"
)

// trigger_tax_batch.go — ADR 0018's amendment of 2026-12-24 for #7755:
// "ask only when the order matters" for a batch made only of fixed mana
// taxes charged to one player (Rhystic Study, Mystic Remora, Esper
// Sentinel, ward {N}).
//
// The pairwise check of trigger_independence.go would call two taxes a
// conflict, and rightly: both are paid with the same mana. Their order
// decides nothing for another reason. One player answers each of them,
// as it resolves, from one mana pool that is not emptied between two
// resolutions (CR 500.5), so whatever sets of taxes that player can pay
// in one order they can pay in any other. What is left to check is that
// nothing else notices: a permanent that reacts to a draw, to a counter
// or to the payment, an object somewhere that keeps track of the spell,
// a library too small for the draws, and a cost that could change
// between the first tax and the last.

// ManaTax declares a row that is, whole, "unless that player pays {N}":
// as it resolves, the player its triggering event names (Event.Actor, who
// cast the spell or controls the ability) may pay a fixed amount of
// generic mana, and if they don't, only what is declared here happens.
// Plain data the trigger-order check reads (#7755). A row that charges
// anything but mana, or whose decline does anything else, declares
// nothing. TestDeclaredManaTaxesDoOnlyWhatTheyDeclare resolves every
// catalog row that declares one, paid and declined.
type ManaTax struct {
	// Mana is the cost, generic mana only ("{2}"). Empty with SourcePower.
	Mana string
	// SourcePower: the cost is {X}, X the source's power as the row
	// resolves (Esper Sentinel). A power of 0 or less asks nothing.
	SourcePower bool
	// Draws is how many cards the row's controller draws on a decline.
	Draws int
	// MayDraw: they may draw them ("you may draw a card").
	MayDraw bool
	// Counters: a decline counters the spell or ability the event names
	// (ward, CR 702.21a).
	Counters bool
	// Treasures is how many Treasure tokens the row's controller creates
	// on a decline (Smothering Tithe, #8736). The registry stamps their
	// step on TriggeredAbility.ManaTaxDecline. Such a row is read item by
	// item (declinedTaxAccessLocked), never as part of a tax batch.
	Treasures int
}

// declared reports a row that declares a tax.
func (m ManaTax) declared() bool { return m != ManaTax{} }

// manaTaxOf is the tax an item charges and who pays it, when the item is
// a trigger of a catalog row that declares one and carries nothing the
// declaration doesn't describe.
func manaTaxOf(t *StackItem) (tax ManaTax, payer uuid.UUID, ok bool) {
	if t == nil || t.Kind != StackItemTriggered || t.Body != CatalogTriggeredBodyKey ||
		t.Params.Ability == nil || t.Trigger == nil {
		return ManaTax{}, uuid.Nil, false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*t.Params.Ability)
	if outcome != abilityRefMatched || !row.ManaTax.declared() {
		return ManaTax{}, uuid.Nil, false
	}
	if row.OptionalPrompt != nil || row.Modes != nil || row.Targets != nil || row.TargetsFrom != nil ||
		len(t.Targets) > 0 || !builtItemIsPlain(t, row) {
		return ManaTax{}, uuid.Nil, false
	}
	params := t.Params
	params.Ability = nil
	if row.ManaTax.SourcePower {
		// The power as the ability triggered, for a source that has left
		// the battlefield. taxBatchWhyLocked asks about one that has.
		params.Amount = 0
	}
	if !reflect.ValueOf(params).IsZero() {
		return ManaTax{}, uuid.Nil, false
	}
	return row.ManaTax, t.Trigger.Event.Actor, true
}

// taxBatchWhyLocked answers for a batch made only of declared mana taxes
// charged to one player. isTaxBatch is false for every other batch, which
// the footprint check answers for. For a tax batch, a zero why means the
// order decides nothing. triggerOrderConflictLocked has already refused a
// board it can't read.
//
// Caller must hold g.mu.
func (g *Game) taxBatchWhyLocked(items []*StackItem) (why triggerOrderWhy, isTaxBatch bool) {
	var payer uuid.UUID
	guarded := map[uuid.UUID]bool{}
	draws := map[uuid.UUID]int{}
	mustDraw := map[uuid.UUID]bool{}
	var power []*StackItem
	for i, t := range items {
		tax, who, ok := manaTaxOf(t)
		if !ok || who == uuid.Nil || (i > 0 && who != payer) {
			return triggerOrderWhy{}, false
		}
		if tax.Treasures > 0 {
			// The Treasure enters under the tax's controller, which the
			// pairwise check reads (declinedTaxAccessLocked).
			return triggerOrderWhy{}, false
		}
		payer = who
		if tax.Counters {
			if t.Trigger.Event.StackItemID == uuid.Nil {
				return triggerOrderWhy{}, false
			}
			guarded[t.Trigger.Event.StackItemID] = true
		}
		if tax.Draws > 0 {
			draws[t.Controller] += tax.Draws
			mustDraw[t.Controller] = mustDraw[t.Controller] || !tax.MayDraw
		}
		if tax.SourcePower {
			power = append(power, t)
		}
	}
	if p := g.playerByIDLocked(payer); p == nil || p.Eliminated {
		return triggerOrderWhy{}, false
	}

	emits := map[EventKind]bool{}
	for _, k := range manaPaymentEvents {
		emits[k] = true
	}
	// A tax's decline counters a spell, which goes to its owner's
	// graveyard from the stack (#8156). A payment can sacrifice a creature
	// for mana (manaCostEvents, #8617).
	entries := batchEntries{graveyard: true, creatureLeaves: true, noncreatureTokenSacrificed: true}
	var lives batchLives
	costsMore := g.payerManaCostsMoreThanTappingLocked(payer)
	if costsMore {
		for _, k := range manaCostEvents {
			emits[k] = true
		}
		entries.unknown, lives.unknown = true, true
	}
	var drawers batchDraws
	if len(draws) > 0 {
		emits[EventDrawCard] = true
		drawers.drawers = map[uuid.UUID]bool{}
		for p := range draws {
			drawers.drawers[p] = true
		}
	}
	if len(guarded) > 0 {
		emits[EventCounterSpell] = true
		emits[EventZoneMove] = true
	}
	if card, kind, reacts := g.reactorLocked(emits, entries, lives, drawers, batchCounters{unknown: true}, batchDealers{unknown: true}, nil); reacts {
		return triggerOrderWhy{reason: TriggerOrderReasonReactor, card: card, event: kind}, true
	}
	if g.writtenObjectsRippleLocked(guarded) {
		return triggerOrderWhy{reason: TriggerOrderReasonRipple}, true
	}
	// A draw from an empty library loses the game (CR 104.3c). Only a
	// batch with a draw nobody can turn down can make a player do it, but
	// every draw before that one brings it closer.
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || !mustDraw[p.ID] {
			continue
		}
		if p.Library == nil || draws[p.ID] > len(p.Library.Cards) {
			return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p.ID}, true
		}
	}
	// Esper Sentinel's X is its power as the tax resolves. A static that
	// changes power could read what an earlier tax did: the controller's
	// hand, the payer's untapped lands, the spell in a graveyard. One
	// that declares it reads only the creatures on the battlefield, or
	// adds a fixed amount to its host (#8540), reads none of that, unless
	// paying can sacrifice something.
	if len(power) > 0 {
		if st := g.layerStaticsLocked(); st.anyCards || st.ptTaxOpen || st.pt && costsMore {
			return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: st.ptCard}, true
		}
		for _, t := range power {
			// A Sentinel off the battlefield, or under the payer's own
			// control, is one the payer or a zone change could still
			// alter.
			c, ok := g.LookupCardForEffect(t.SourceCardID)
			if z := g.findCardZoneLocked(t.SourceCardID); !ok || z == nil || z.Kind != ZoneBattlefield || c.Controller == payer {
				return triggerOrderWhy{reason: TriggerOrderReasonUndescribed}, true
			}
		}
	}
	// A countered spell goes to a graveyard, where it could turn on, or
	// add to, a mana ability that counts one before the next tax is
	// asked. Only a later tax that is still asked could use that: a ward
	// on the same spell is not.
	if (len(draws) > 0 || len(guarded) > 1) && len(guarded) > 0 && g.payerManaReadsTheBoardLocked(payer) {
		return triggerOrderWhy{reason: TriggerOrderReasonUndescribed}, true
	}
	return triggerOrderWhy{}, true
}

// manaPaymentEvents are what paying a tax emits when each mana ability
// used costs no more than tapping its source.
var manaPaymentEvents = []EventKind{
	EventTapCard, EventManaAbilityActivated, EventManaAbilityResolved, EventManaAdded, EventManaSpent,
}

// manaCostEvents are what a mana ability can also emit through its other
// costs and its rider: a Treasure is sacrificed, Mana Confluence costs
// life, a storage land loses a counter.
var manaCostEvents = []EventKind{
	EventSacrifice, EventLTB, EventETB, EventZoneMove, EventUntapCard, EventUnattach,
	EventChangeLife, EventDealDamage, EventDamagePrevented,
	EventCounterPlaced, EventPlayerCounterPlaced,
	EventDrawCard, EventDiscardCard, EventMill, EventRevealCards, EventTokenCreated,
	EventExert, EventForage, EventFlipCoin, EventRollDie, EventPhaseOut,
	EventActivateAbility, EventKeywordAction, EventExploited,
}

// tapOnlyManaFields are the ManaAbilityShape fields a mana ability may set
// and still do nothing but tap its source, take mana and make mana. Any
// other field, and any field added later, counts as more than that.
var tapOnlyManaFields = map[string]bool{
	"Keyword": true, "Answers": true, "TapCost": true, "ManaCost": true,
	"Condition": true, "StationNumber": true, "ProducedFunc": true, "ProducedReadsBoard": true,
	"DerivesFromOtherSources": true, "DerivedMatch": true, "DerivedColorsOnly": true,
	"Restrictions": true, "RestrictionsFunc": true, "SpendRiders": true,
	"Produced": true, "Label": true, "Exhaust": true, "OncePerTurn": true,
	"NarrowToCommanderIdentity": true,
}

// manaAbilityOnlyTaps reports a mana ability that sets only
// tapOnlyManaFields.
func manaAbilityOnlyTaps(ab ManaAbilityShape) bool {
	v := reflect.ValueOf(ab)
	ty := v.Type()
	for i := 0; i < v.NumField(); i++ {
		if !tapOnlyManaFields[ty.Field(i).Name] && !v.Field(i).IsZero() {
			return false
		}
	}
	return true
}

// payerManaAbilitiesLocked calls visit with each mana ability the table
// can see that payer could use: those of the permanents they control and
// the cards in their graveyard, and those any player may activate. It
// never reads their hand: whether the tax's controller is asked must not
// tell them what is in it.
func (g *Game) payerManaAbilitiesLocked(payer uuid.UUID, visit func(ManaAbilityShape)) {
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			for _, ab := range manaAbilitiesOf(c) {
				if c.Controller == payer || ab.AnyPlayer {
					visit(ab)
				}
			}
		}
	}
	if p := g.playerByIDLocked(payer); p != nil && p.Graveyard != nil {
		for i := range p.Graveyard.Cards {
			for _, ab := range manaAbilitiesOf(&p.Graveyard.Cards[i]) {
				if ManaAbilityFunctionsFromZone(ab, ZoneGraveyard) {
					visit(ab)
				}
			}
		}
	}
}

func (g *Game) payerManaCostsMoreThanTappingLocked(payer uuid.UUID) bool {
	more := false
	g.payerManaAbilitiesLocked(payer, func(ab ManaAbilityShape) { more = more || !manaAbilityOnlyTaps(ab) })
	return more
}

func (g *Game) payerManaReadsTheBoardLocked(payer uuid.UUID) bool {
	reads := false
	g.payerManaAbilitiesLocked(payer, func(ab ManaAbilityShape) {
		reads = reads || ab.Condition != nil || ab.ProducedFunc != nil || ab.ProducedForPaid != nil || ab.DerivesFromOtherSources
	})
	return reads
}
