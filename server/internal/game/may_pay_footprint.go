package game

import (
	"reflect"

	"github.com/google/uuid"
)

// may_pay_footprint.go — "you may pay <mana>. If you do, …" as a declared
// step (#8508, ADR 0018's eighty-seventh amendment): Mentor of the Meek's card
// and Copy Catchers' token copy.
//
// The item's controller is asked as the item resolves, so it is an optional
// item (optionalOrderShows): a card another item shows them first can change
// the answer, and it asks beside one. What the payment itself touches:
//
//   - Their mana. Another item that spends it, adds to it, puts a permanent
//     onto the battlefield under them (a land, a Treasure) or untaps their
//     lands can change whether they can pay (mayPayConflictLocked). So two
//     different "may pay" items of one player always ask.
//   - The permanents with a mana ability they control. Each may be tapped
//     for the cost, so each is written: an item that reads or changes one is
//     tied to it, and one that bears rules, or that a record on the board
//     names, makes the batch ask.
//   - The events of tapping for mana and spending it, for watchers.
//
// The step refuses a board where paying could do more than that.

// FootprintMayPayMana: the controller may pay the fixed mana cost in
// ManaCost as the item resolves. The steps after it are what the item does
// if they do. It is in neither footprintReveals's nor footprintDecides's
// list: a payment is a decision, and a kind they don't list counts.
const FootprintMayPayMana FootprintKind = "may_pay_mana"

// addMayPayManaLocked adds a FootprintMayPayMana step. It refuses:
//
//   - a cost with anything but generic, coloured and colourless mana in it
//     (X, a Phyrexian symbol), and a player with a "pay 2 life rather than
//     pay that mana" grant (K'rrik): those are paid with life too;
//   - a mana ability the player can use that costs more than tapping its
//     source (a Treasure, a filter that costs life);
//   - a mana ability of another player's permanent that any player may
//     activate;
//   - a triggered mana ability on the board (CR 605.1b), whose own effect
//     the check doesn't read.
//
// Like the ward tax (trigger_tax_batch.go), it says nothing about a mana
// ability in a hand: whether the prompt comes up must not tell the table
// what is there.
//
// Caller must hold g.mu.
func (g *Game) addMayPayManaLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	you := t.Controller
	cost, err := ParseCost(s.ManaCost)
	if err != nil || !fixedManaOnly(cost) || a.mayPay != uuid.Nil || g.Battlefield == nil {
		return false
	}
	if p := g.playerByIDLocked(you); p == nil || p.Eliminated {
		return false
	}
	if len(g.paysLifeForColorsLocked(you)) > 0 || g.payerManaCostsMoreThanTappingLocked(you) {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if len(manaTriggersOf(c)) > 0 {
			return false
		}
		abs := manaAbilitiesOf(c)
		if c.Controller == you && len(abs) > 0 {
			a.writes[c.InstanceID] = true
			continue
		}
		for _, ab := range abs {
			if ab.AnyPlayer {
				return false
			}
		}
	}
	// The item is its controller's to decide, whichever kind of body it is.
	a.optional, a.chooser = true, you
	a.mayPay = you
	a.mayPayReadsBoard = g.payerManaReadsTheBoardLocked(you)
	a.emit(manaPaymentEvents...)
	return true
}

// fixedManaOnly reports a cost of generic, coloured, hybrid and colourless
// mana alone. It compares the whole parse, so a part ParsedCost gains later
// is refused until it is read here.
func fixedManaOnly(cost ParsedCost) bool {
	for _, r := range cost.Required {
		if r.PaysWithLife() {
			return false
		}
	}
	generic, required := cost.Generic, len(cost.Required)
	cost.Generic, cost.Required = 0, nil
	return generic+required > 0 && reflect.ValueOf(cost).IsZero()
}

// mayPayConflictLocked reports whether what a does can change whether b's
// controller can make b's optional payment, or a's own payment can change
// what b reads.
//
// Caller must hold g.mu.
func (g *Game) mayPayConflictLocked(a, b *triggerAccess) triggerOrderWhy {
	// A static can give a lifelink or a hexproof "as long as you control no
	// untapped lands". What a static says of power is the characteristic
	// rule's, which sees the permanents a writes.
	if a.mayPay != uuid.Nil && len(a.writes) > 0 && b.traitReads {
		if card, may := g.traitStaticInPlayLocked(); may {
			return triggerOrderWhy{reason: TriggerOrderReasonCharacteristic, card: card}
		}
	}
	p := b.mayPay
	if p == uuid.Nil {
		return triggerOrderWhy{}
	}
	if a.mayPay == p || a.manaOf[p] {
		return triggerOrderWhy{reason: TriggerOrderReasonMana, player: p, both: true}
	}
	changed := a.manaPools[p] || a.entersUnder(p) || (a.landSetReads && a.controller == p) ||
		// A mana ability with a condition, or whose mana is counted off
		// the board, can follow any change (Gaea's Cradle).
		(b.mayPayReadsBoard && a.writesAnything())
	for id := range a.writes {
		// A changed permanent with a mana ability is an object tie, as b
		// writes it. One the check can't find could be one.
		if _, ok := g.LookupCardForEffect(id); !ok {
			changed = true
		}
	}
	if changed {
		return triggerOrderWhy{reason: TriggerOrderReasonMana, player: p}
	}
	return triggerOrderWhy{}
}

// traitStaticInPlayLocked names a permanent or emblem with a static ability
// that can change what a traitReads item reads (a damage source's abilities, a
// target's legality), other than one that declares it only gives keywords no
// such read looks at. Whether it reads tapped permanents isn't declared.
func (g *Game) traitStaticInPlayLocked() (string, bool) {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for _, st := range d.Static {
				if st.OwnAttackPermission || (st.Layer == Layer7PT && !st.RemovesAbilities) || grantsOnlyEvasion(st.GrantsKeywords) {
					continue
				}
				return whyCardName(z.Cards[i]), true
			}
		}
	}
	return "", false
}

// grantsOnlyEvasion reports a declared, non-empty list of keywords that
// neither a damage source's traits nor a target's legality reads.
func grantsOnlyEvasion(keywords []string) bool {
	for _, k := range keywords {
		switch k {
		case "flying", "reach", "vigilance", "haste", "trample", "menace", "first strike", "double strike":
		default:
			return false
		}
	}
	return len(keywords) > 0
}
