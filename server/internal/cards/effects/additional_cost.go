package effects

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// additional_cost.go — S21 sub-PR 5: constructors for Spec.
// AdditionalCost, the "As an additional cost to cast this spell, …"
// clause (CR 601.2f).
//
// Two shapes so far. Exile-from-graveyard still has no card in the
// current decklists, and a constructor with no caller is a guess about
// an API rather than an API.

// DiscardCost is "As an additional cost to cast this spell, discard
// N cards." The engine validates the caster's picks at announce and
// pays them with the spell already on the stack, so a discard
// payoff triggers above the spell and resolves first.
func DiscardCost(n int) *game.AdditionalCost {
	return &game.AdditionalCost{DiscardCards: n, Label: discardLabel(n)}
}

// DiscardLandCost is "As an additional cost to cast this spell, discard
// a land card." (Magmatic Insight, #5457): DiscardCost(1) whose one
// card must be a land card.
func DiscardLandCost() *game.AdditionalCost {
	return &game.AdditionalCost{DiscardCards: 1, DiscardLand: true, Label: "Discard a land card"}
}

// DiscardColorCost is "As an additional cost to cast this spell, discard
// a red or green card" (Surge of Strength): DiscardCost(1) whose one card
// must be of one of the colours (letters W U B R G). label is the clause
// as printed after "discard", e.g. "a red or green card".
func DiscardColorCost(label string, colors ...string) *game.AdditionalCost {
	return &game.AdditionalCost{DiscardCards: 1, DiscardColors: colors, Label: "Discard " + label}
}

// DiscardXCost is "As an additional cost to cast this spell, discard X
// cards" (Channeled Force, Firestorm, #6145); DiscardXLandCost and
// DiscardXCreatureCost are the "X land cards" (Scorched Earth) and "X
// creature cards" (Aether Tide) spellings. The count is the X announced
// with the cast (CR 107.3a), the same X the spell's text reads back with
// ctx.X(), so "Destroy X target lands" is the existing CountFromX target
// clause. The discarded cards are read back with ctx.Discarded(). The
// mandatory slot only; Register refuses it beside another claimant on X.
// See game.AdditionalCost.DiscardX.
func DiscardXCost() *game.AdditionalCost {
	return &game.AdditionalCost{DiscardX: true, Label: "Discard X cards"}
}

// DiscardXLandCost is "discard X land cards"; see DiscardXCost.
func DiscardXLandCost() *game.AdditionalCost {
	return &game.AdditionalCost{DiscardX: true, DiscardLand: true, Label: "Discard X land cards"}
}

// DiscardXCreatureCost is "discard X creature cards"; see DiscardXCost.
func DiscardXCreatureCost() *game.AdditionalCost {
	return &game.AdditionalCost{DiscardX: true, DiscardCreature: true, Label: "Discard X creature cards"}
}

// discardLabel spells the clause the way the card prints it, since
// the client shows it verbatim above the picker.
func discardLabel(n int) string {
	switch n {
	case 1:
		return "Discard a card"
	case 2:
		return "Discard two cards"
	case 3:
		return "Discard three cards"
	}
	return "Discard " + strconv.Itoa(n) + " cards"
}

// SacrificeCost is "As an additional cost to cast this spell,
// sacrifice a creature" (Village Rites, Altar's Reap) — or any wider
// clause, via the predicates. Build the spec with the same
// sacrificeSpec helper the activated and mana abilities use, so
// "you may only sacrifice what you control" is enforced in one place.
//
// Paid with the spell already on the stack, so an aristocrats payoff
// watching the death triggers above the spell and drains first.
func SacrificeCost(label string, preds ...CardPredicate) *game.AdditionalCost {
	return &game.AdditionalCost{
		Sacrifice: SacrificeSpec(label, preds...),
		Label:     "Sacrifice " + label,
	}
}

// SacrificeNCost is "As an additional cost to cast this spell,
// sacrifice N <permanents>": SacrificeNCost(2, "two creatures",
// Creature()). SacrificeCost is the n = 1 case and stays the way to
// write it. The count rides on the clause exactly as SacrificeN's
// does (#747, ADR 0021 addendum), so the caster names exactly n
// permanents and they leave as one simultaneous exit while the spell
// is on the stack.
func SacrificeNCost(n int, label string, preds ...CardPredicate) *game.AdditionalCost {
	return &game.AdditionalCost{
		Sacrifice: SacrificeSpec(label, preds...).WithCount(n, n),
		Label:     "Sacrifice " + label,
	}
}

// SacrificeXCost is "As an additional cost to cast this spell,
// sacrifice X <permanents>" — Devastating Summons' "sacrifice X
// lands", Eliminate the Competition's "sacrifice X creatures" (ADR 0100
// §3). The count is the X announced with the cast (CR 107.3a,
// CastSpellParams.XValue), the same X the spell's text reads back with
// ctx.X(): CR 107.3i makes every X on the object one number, so "destroy
// X target creatures" is the existing CountFromX target clause.
//
// Register refuses it beside a "pay X life" clause: no card prints the
// pair, and one announced X paying two printed costs is a price nobody
// chose.
func SacrificeXCost(label string, preds ...CardPredicate) *game.AdditionalCost {
	spec := SacrificeSpec(label, preds...)
	spec.CountFromX = true
	return &game.AdditionalCost{
		Sacrifice: spec,
		Label:     "Sacrifice " + label,
	}
}

// SacrificeAnyNumberCost is "As an additional cost to cast this spell,
// sacrifice any number of <permanents>" (Vicious Betrayal) and its
// "you may" spellings — "you may sacrifice any number of creatures"
// (Torgaar, Famine Incarnate), "you may sacrifice one or more
// creatures" (Plumb the Forbidden). ADR 0100 §3: for these cards the
// printed "you may" and "any number" mean the same thing, because
// sacrificing none is not paying, so all three are one mandatory clause
// whose count runs from zero with no printed ceiling.
//
// The caster names the permanents on cast_spell's sacrifice_ids, and
// the list's length IS the count — there is no separate announcement
// to disagree with it. The count is recorded on PaidCost.Sacrificed and
// read back with ctx.Sacrificed(); a per-sacrifice discount reads it at
// CR 601.2f through CostsLessPerSacrificed.
//
// Only the mandatory slot may carry it: Register refuses it in an
// optional cost, in an either/or branch and on any ability.
func SacrificeAnyNumberCost(label string, preds ...CardPredicate) *game.AdditionalCost {
	return &game.AdditionalCost{
		Sacrifice: SacrificeSpec(label, preds...).WithCount(0, 0),
		Label:     "Sacrifice " + label,
	}
}

// PayXLifeCost is "As an additional cost to cast this spell, pay X
// life" — Toxic Deluge, and the third shape the clause takes.
//
// The X is announced with the cast and is the SAME number the spell's
// text reads back with ctx.X(): Toxic Deluge pays X life and gives
// every creature -X/-X, and a card that could announce those
// separately would be a different card. Paid with the spell already
// on the stack, like the other two components, so anything watching
// the life loss triggers above it.
func PayXLifeCost() *game.AdditionalCost {
	return &game.AdditionalCost{PayLifeX: true, Label: "Pay X life"}
}

// BlightXCost is "As an additional cost to cast this spell, blight X.
// X can't be greater than the greatest toughness among creatures you
// control" — Soul Immolation (#2174), and the fourth shape the clause
// takes after discard, sacrifice and pay-X-life.
//
// X is announced with the cast (CR 107.3a) and is the SAME number the
// spell's text reads back with ctx.X(); the caster names the one
// creature that takes the X -1/-1 counters on cast_spell's blight_ids.
// The counters are placed at CR 601.2h with the spell already on the
// stack, so a creature that dies of them dies before the spell
// resolves, and the cost stays paid. See game.AdditionalCost.BlightX.
func BlightXCost() *game.AdditionalCost {
	return &game.AdditionalCost{BlightX: true, Label: "Blight X"}
}

// --- either/or additional costs (ADR 0100 §2, #1732) ---------------
//
// "As an additional cost to cast this spell, sacrifice an artifact or
// discard a card" is ONE mandatory cost with branches: the caster
// announces which branch (cast_spell's cost_branch, CR 601.2b) and the
// engine pays that branch as the mandatory entry of the plan. Each
// branch is an ordinary cost with a Key, which is what the card's
// resolution asks for (ctx.PaidCostBranch), built with the usual
// constructors and .Keyed:
//
//	AdditionalCost: EitherCost(
//	    SacrificeCost("an artifact", Artifact()).Keyed("sacrifice"),
//	    DiscardCost(1).Keyed("discard"),
//	), // Demand Answers
//	AdditionalCost: EitherCost(DiscardCost(1).Keyed("discard"), ManaAdditionalCost("{5}").Keyed("mana")), // Lightning Axe
//
// A branch may carry mana (ManaAdditionalCost), a discard, a
// fixed-count sacrifice, a fixed life payment (PayLifeCost) or a blight
// (BlightCost). Register refuses the rest: see checkEitherCost.

// EitherCost is an either/or additional cost over two or more branches,
// in printed order. Its Label spells the whole clause ("Discard a card
// or pay {5}") for the prompt heading.
func EitherCost(branches ...*game.AdditionalCost) *game.AdditionalCost {
	out := &game.AdditionalCost{}
	labels := make([]string, 0, len(branches))
	for _, b := range branches {
		if b == nil {
			panic("effects.EitherCost: a nil branch")
		}
		out.Either = append(out.Either, *b)
		labels = append(labels, b.Label)
	}
	out.Label = joinBranchLabels(labels)
	return out
}

// ChoiceBranch is one option of an additional cost that is a named
// choice and pays nothing (S9-12): Main Event Horizon's "choose A through
// M or N through Z" is EitherCost(ChoiceBranch("a-m", "A through M"),
// ChoiceBranch("n-z", "N through Z")). The spell reads the choice back
// with ctx.PaidCostBranch(key).
func ChoiceBranch(key, label string) *game.AdditionalCost {
	return &game.AdditionalCost{Choice: true, Key: key, Label: label}
}

// joinBranchLabels reads "Sacrifice a creature", "Discard a card" as
// "Sacrifice a creature or discard a card", and three branches as
// "A, b, or c" — the way the card prints the clause.
func joinBranchLabels(labels []string) string {
	for i := 1; i < len(labels); i++ {
		labels[i] = lowerFirst(labels[i])
	}
	switch len(labels) {
	case 0:
		return ""
	case 1:
		return labels[0]
	case 2:
		return labels[0] + " or " + labels[1]
	}
	out := ""
	for i, l := range labels {
		switch {
		case i == 0:
			out = l
		case i == len(labels)-1:
			out += ", or " + l
		default:
			out += ", " + l
		}
	}
	return out
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// ManaAdditionalCost is a branch that pays mana — Lightning Axe's "pay
// {5}". It joins the total at CR 601.2f like a kicker's mana does, so a
// cost modifier sees it (ADR 0100 §2). Only meaningful as a branch of
// EitherCost; Register refuses it anywhere else.
func ManaAdditionalCost(mana string) *game.AdditionalCost {
	return &game.AdditionalCost{ManaCost: mana, Label: "Pay " + mana}
}

// PayLifeCost is a branch that pays a fixed amount of life — Bitter
// Triumph's "pay 3 life" (CR 119.4). Refused at announce when the
// caster's life total is below it.
func PayLifeCost(n int) *game.AdditionalCost {
	return &game.AdditionalCost{PayLife: n, Label: fmt.Sprintf("Pay %d life", n)}
}

// BlightCost is a branch that blights (CR 701.68a) — Wild Unraveling's
// "blight 2 or pay {1}": put N -1/-1 counters on a creature you
// control. The caster names the creature on cast_spell as blight_ids,
// exactly as for an optional blight (OptionalBlight).
func BlightCost(n int) *game.AdditionalCost {
	return &game.AdditionalCost{Blight: n, Label: fmt.Sprintf("Blight %d", n)}
}

// MinusOneCounterOnACreatureYouControlCost is Lethal Sting's mandatory
// "As an additional cost to cast this spell, put a -1/-1 counter on a
// creature you control" (#5948). It is the action CR 701.68a calls blight
// 1, paid by the same component and named on cast_spell as blight_ids; the
// label is the printed clause, since the card does not say "blight".
func MinusOneCounterOnACreatureYouControlCost() *game.AdditionalCost {
	return &game.AdditionalCost{Blight: 1, Label: "Put a -1/-1 counter on a creature you control"}
}

// RevealCardCost is a branch that reveals a card — Wren's Run
// Vanquisher's "reveal an Elf card from your hand" (CR 701.20). The
// caster names the card on cast_spell as reveal_ids; paying shows it to
// the table and moves nothing. `article` is the printed "a" or "an".
func RevealCardCost(article, subtype string) *game.AdditionalCost {
	return &game.AdditionalCost{
		Reveal: &game.RevealCost{Subtype: subtype},
		Label:  "Reveal " + article + " " + subtype + " card from your hand",
	}
}

// BeholdCost is a branch that beholds — Silvergill Mentor's "behold a
// Merfolk": choose a Merfolk you control or reveal a Merfolk card from
// your hand. The same reveal_ids pick as RevealCardCost, widened to the
// caster's permanents; a permanent chosen is not revealed.
func BeholdCost(article, subtype string) *game.AdditionalCost {
	return &game.AdditionalCost{
		Reveal: &game.RevealCost{Subtype: subtype, Behold: true},
		Label:  "Behold " + article + " " + subtype,
	}
}

// BeholdAndExileCost is the Lorwyn Eclipsed Champions' "As an additional
// cost to cast this spell, behold a Kithkin and exile it. (Exile a Kithkin
// you control or a Kithkin card from your hand.)" (#4687, ADR 0100's
// 2026-11-05 amendment, CR 701.4a): the mandatory slot's one component.
// The caster names one card on cast_spell as reveal_ids — a permanent of
// that creature type they control, or a card of it in their hand, a
// changeling included — and it is exiled with the spell on the stack. The
// permanent the spell becomes is linked to it (CR 607.2q), so its leave
// trigger returns it with ReturnTheExiledCardToHand. `article` is the
// printed "a" or "an".
func BeholdAndExileCost(article, subtype string) *game.AdditionalCost {
	return &game.AdditionalCost{
		Reveal: &game.RevealCost{Subtype: subtype, Behold: true, Exile: true},
		Label:  "Behold " + article + " " + subtype + " and exile it",
	}
}

// ReturnTheExiledCardToHand is the Champions' "When this creature leaves
// the battlefield, return the exiled card to its owner's hand" (#4687):
// the card BeholdAndExileCost exiled to pay for the spell that became this
// permanent (CR 607.2q), read through the leave trigger's own source
// object, so a Champion that left and came back is a new object with no
// claim on it (CR 400.7), and a card that has since left exile is not
// pulled out of anywhere. A countered Champion never became a permanent,
// so its card stays in exile. `name` is the card's name.
func ReturnTheExiledCardToHand(name string) game.TriggeredAbility {
	return On(game.EventLTB, Self, name+" — return the exiled card to its owner's hand", B36ReturnCardsExiledWithToOwnersHands)
}

// ExilePermanentCost is "As an additional cost to cast this spell, exile
// a creature you control" (Soul Exchange, #3402): the activated ability's
// ExilePermanentsCost on a cast's mandatory slot. The type is read off
// the permanent's current characteristics. The caster names the creature
// on cast_spell as exile_permanent_ids; it is exiled with the spell on
// the stack (nothing dies, nothing is sacrificed) and read back at
// resolution as last-known information through ctx.ExiledPermanents().
func ExilePermanentCost(label, cardType string) *game.AdditionalCost {
	return &game.AdditionalCost{
		ExilePermanents: &game.ExilePermanentsCost{Count: 1, CardType: cardType, Label: label},
		Label:           "Exile " + label,
	}
}

// ReturnPermanentToHandCost is "As an additional cost to cast this spell,
// return a <permanent> you control to its owner's hand" (Fear of
// Isolation, #5247): the activated ability's return-to-hand component
// (ReturnAPermanentToHand) on a cast's mandatory slot, so the candidate
// walk, the clause check and the payer are the activation's own.
//
//	AdditionalCost: ReturnPermanentToHandCost("a permanent you control"),
//
// The label is the clause without the verb, as the activated form's is;
// the predicates narrow it ("a creature you control" is Creature()), and
// "you control" is the engine's rule, not a predicate. The caster names
// the permanent on cast_spell as return_ids; it is returned with the
// spell on the stack, to its owner's hand. It does not target, so a
// hexproof permanent pays. Nothing to return makes the spell uncastable.
func ReturnPermanentToHandCost(label string, preds ...CardPredicate) *game.AdditionalCost {
	return &game.AdditionalCost{
		ReturnToHand: ReturnAPermanentToHand(label, preds...).ReturnToHand,
		Label:        "Return " + label + " to its owner's hand",
	}
}

// KickerReturnToHand is a NON-MANA kicker that returns a permanent —
// "Kicker—Return a land you control to its owner's hand" (Chocobo Kick,
// #5358). ReturnPermanentToHandCost on the optional slot, as
// KickerSacrifice is the sacrifice clause there: the same candidate walk,
// payability, validator and payer, and the pick rides cast_spell's
// return_ids. It is chosen as the spell is announced (CR 601.2b) and paid
// with the spell on the stack (CR 601.2h), so a land tapped for this
// spell's mana may still pay it (CR 601.2g comes first). Paid at most
// once: only a spell with two kicker costs or multikicker may be kicked
// more than once (CR 702.33d).
//
//	OptionalCosts: []game.AdditionalCost{KickerReturnToHand("a land you control", Land())},
func KickerReturnToHand(label string, preds ...CardPredicate) game.AdditionalCost {
	return game.AdditionalCost{
		Optional:     true,
		Key:          game.KickerKey,
		ReturnToHand: ReturnAPermanentToHand(label, preds...).ReturnToHand,
		Label:        "Kicker—Return " + label + " to its owner's hand",
	}
}

// checkOneCastReturn refuses a card whose casts could name two
// return-to-hand components (#5358): the mandatory slot and an optional
// cost, or two optional costs. A cast names every returned permanent on
// one return_ids list and game.planReturnToHand reads one component, so
// a second would be paid from the first's list.
func checkOneCastReturn(spec Spec) {
	n := 0
	if ac := spec.AdditionalCost; ac != nil && ac.ReturnToHand != nil {
		n++
	}
	for _, oc := range spec.OptionalCosts {
		if oc.ReturnToHand != nil {
			n++
		}
	}
	if n > 1 {
		panic(fmt.Sprintf("effects.Register: %q declares %d return-to-hand cost components — a cast names its returns on one return_ids list, so at most one (#5358)", spec.Name, n))
	}
}

// ExileCreatureYouControlCost is ExilePermanentCost for "a creature you
// control".
func ExileCreatureYouControlCost() *game.AdditionalCost {
	return ExilePermanentCost("a creature you control", "creature")
}

// ExileAnyNumberFromHandCost is "As an additional cost to cast this
// spell, you may exile any number of <colour> cards from your hand" — the
// Marches (March of Swirling Mist's blue cards, #3175). `label` is the
// cards as printed ("blue cards") and `color` the one-letter colour they
// must have, read off the card in hand. Any number may be named on
// cast_spell's exile_from_hand_ids, none included; they are exiled with
// the spell on the stack. Pair it with CostsLessPerExiledFromHand for the
// clause's "costs {2} less for each card exiled this way".
func ExileAnyNumberFromHandCost(label, color string) *game.AdditionalCost {
	if color == "" {
		panic(fmt.Sprintf("effects.ExileAnyNumberFromHandCost: %q names no colour", label))
	}
	return &game.AdditionalCost{
		ExileFromHand: &game.HandExileCost{
			Label: "any number of " + label + " from your hand",
			Match: func(c game.Card) bool { return c.HasColor(color) },
		},
		Label: "Exile any number of " + label + " from your hand",
	}
}

// ExileFromGraveyardCost is "As an additional cost to cast this spell,
// exile six cards from your graveyard" (Abhorrent Oculus, #3536): the
// activated ability's ExileCost on a cast's mandatory slot, so the
// candidate walk, validator and payer are the ability's own. `label` is
// the clause without the verb ("six cards"), `match` is nil for any card.
// The caster names the cards on cast_spell as exile_ids; they are exiled
// with the spell on the stack (a countered spell does not give them back)
// and read at resolution through ctx.Exiled(). The cost is charged under
// every alternative cost and every "without paying its mana cost" — it is
// an additional cost, which neither replaces (the Oculus ruling,
// 2024-09-20).
func ExileFromGraveyardCost(n int, label string, match func(game.Card) bool) *game.AdditionalCost {
	return &game.AdditionalCost{
		ExileCards: ExileCardsFromGraveyard(n, label, match),
		Label:      "Exile " + label + " from your graveyard",
	}
}

// ForageOrPay is "As an additional cost to cast this spell, forage or pay
// <mana>" (CR 701.61a, #5184) — Feed the Cycle's "forage or pay {B}".
// Forage is itself an either/or, so the cost is three branches in
// printed order, keyed "forage-exile" (exile three cards from your
// graveyard), "forage-food" (sacrifice a Food) and "mana", the first two
// marked Forage: paying either records PaidCost.Foraged (ctx.Foraged) and
// emits game.EventForage. Each forage branch is the plain clause's
// (ExileFromGraveyardCost, SacrificeCost), so its candidates, `payable`
// and payment are theirs, and with fewer than three cards in the
// graveyard and no Food only the mana is offered (CR 118.3).
func ForageOrPay(mana string) *game.AdditionalCost {
	exile := ExileFromGraveyardCost(game.ForageExileCount, "three cards", nil).Keyed(ForageExileKey)
	exile.Forage = true
	food := SacrificeCost("a Food", HasSubtype("Food")).Keyed(ForageFoodKey)
	food.Forage = true
	out := EitherCost(exile, food, ManaAdditionalCost(mana).Keyed("mana"))
	out.Label = "Forage or pay " + mana
	return out
}

// KickerForage is "Kicker—Forage" (Traverse Valley, S9-12; CR 702.33a,
// 701.61a): one kicker paid by foraging, declared as two kicker costs in
// the exclusive group "forage" — exile three cards from your graveyard,
// or sacrifice a Food — so an announcement pays at most one. Either makes
// the spell kicked (ctx.Kicked) and records the forage (ctx.Foraged,
// game.EventForage). Each half is the plain clause's, so its candidates
// and payment are theirs, and a half the caster can't pay is not offered.
func KickerForage() []game.AdditionalCost {
	exile := *ExileFromGraveyardCost(game.ForageExileCount, "three cards", nil)
	exile.Optional, exile.Key, exile.Forage, exile.ExclusiveGroup = true, game.KickerKey, true, kickerForageGroup
	exile.Label = "Kicker—Forage: exile three cards from your graveyard"
	food := *SacrificeCost("a Food", HasSubtype("Food"))
	food.Optional, food.Key, food.Forage, food.ExclusiveGroup = true, game.KickerKey, true, kickerForageGroup
	food.Label = "Kicker—Forage: sacrifice a Food"
	return []game.AdditionalCost{exile, food}
}

const kickerForageGroup = "forage"

// isKickerForage reports whether oc is one half of KickerForage: a kicker
// marked Forage in its group, paying only forage's exile or its Food.
func isKickerForage(oc game.AdditionalCost) bool {
	if !oc.Forage || oc.Key != game.KickerKey || oc.ExclusiveGroup != kickerForageGroup || oc.ManaCost != "" {
		return false
	}
	exile := oc.ExileCards != nil && oc.ExileCards.N == game.ForageExileCount && oc.ExileCards.Match == nil && oc.Sacrifice == nil
	food := oc.Sacrifice != nil && oc.Sacrifice.Label == "a Food" && oc.ExileCards == nil
	return exile || food
}

// ForageExileKey and ForageFoodKey are the branch keys of ForageOrPay's
// two ways to forage, read back through ctx.PaidCostBranch.
const (
	ForageExileKey = "forage-exile"
	ForageFoodKey  = "forage-food"
)

// ExileXFromGraveyardCost is "As an additional cost to cast this spell,
// exile X cards from your graveyard" (Skeletal Scrying, Harvest Pyre;
// "X creature cards", Chill Haunting, Haunting Misery — #1948, ADR 0189's
// 2026-10-16 amendment). X is the one number announced with the cast
// (cast_spell's x_value, CR 601.2b), so a card whose mana cost has no
// {X} still asks for it, and the caster names exactly X cards on
// exile_ids. The largest X is what the graveyard can pay
// (game.ExileCardsXCeilingForEffect). The spell reads X through ctx.X(),
// which is the number exiled. `label` is the clause without the verb
// ("X cards", "X creature cards"); `match` is nil for any card.
func ExileXFromGraveyardCost(label string, match func(game.Card) bool) *game.AdditionalCost {
	return &game.AdditionalCost{
		ExileCards: &game.ExileCost{Label: label, From: game.ZoneGraveyard, Match: match, CountFromX: true},
		Label:      "Exile " + label + " from your graveyard",
	}
}

// dealXToTarget is "<this spell> deals X damage to target …", X being the
// announced X: Harvest Pyre and Haunting Misery, whose X is the number of
// cards their additional cost exiled (#1948). A target that left in
// response gets nothing (CR 608.2b), and X = 0 deals nothing.
func DealXToTarget(_ *game.StackItem, ctx *Context) error {
	x := ctx.X()
	targets := ctx.LegalTargets()
	if x <= 0 || len(targets) == 0 {
		return nil
	}
	return DealDamage{Source: ctx.Source(), Target: targets[0].ID, Amount: x}.Apply(ctx)
}

// TapUntappedCost is "As an additional cost to cast this spell, tap N
// untapped <permanents> you control" (New Blood's "an untapped Vampire
// you control", Shared Discovery's "four untapped creatures you
// control", #3868; CR 601.2h): the ability's and the alternative cost's
// TapOthersCost on a cast's mandatory slot. `label` is the clause
// without the verb, as printed, and `preds` say what may pay (the
// "untapped" and "you control" halves are the validator's, never the
// filter's). The caster names the permanents on cast_spell as
// teamwork_ids; they are tapped with the spell on the stack, and a
// creature that came under their control this turn may pay — this is
// not the {T} symbol (CR 302.6). Read back at resolution through
// ctx.TappedToPay(). Charged under every alternative cost and flashback,
// as every additional cost is.
func TapUntappedCost(n int, label string, preds ...CardPredicate) *game.AdditionalCost {
	return &game.AdditionalCost{
		TapOthers: TapOthersPrice(n, label, preds...),
		Label:     "Tap " + label,
	}
}

// TapAnyNumberUntappedCost is "As an additional cost to cast this spell,
// [you may] tap any number of untapped <permanents> you control" (#3961;
// CR 601.2b / 601.2h): Burn at the Stake reads the count at resolution
// (len(ctx.TappedToPay())), Explosive Singularity as a per-creature
// discount (CostsLessPerTappedToPay). TapUntappedCost's shape with the
// count the caster's, from none up to every option; the "you may" adds
// nothing, since none is always a legal payment. `label` is the clause
// without the verb ("any number of untapped creatures you control").
// The mandatory slot only.
func TapAnyNumberUntappedCost(label string, preds ...CardPredicate) *game.AdditionalCost {
	tc := TapOthersPrice(0, label, preds...)
	tc.AnyNumber = true
	return &game.AdditionalCost{TapOthers: tc, Label: "Tap " + label}
}

// checkTapOthersCost is Register's guard for a tap-permanents additional
// cost (#3868). It lives on the mandatory slot or on one of its either/or
// branches (Disruption Protocol), with a fixed count, and never beside
// teamwork or escalate's taps, which ride the same teamwork_ids list:
// each refused shape would compile and then pay something no card prints.
// The "any number" form (#3961) is the mandatory slot's alone, with no
// fixed count beside it. The one optional cost that may tap is a
// replicate cost (#4092, checkReplicateTapCost), and never beside a
// mandatory one.
func checkTapOthersCost(spec Spec) {
	if checkReplicateTapCost(spec) {
		if ac := spec.AdditionalCost; ac != nil {
			for _, b := range append([]game.AdditionalCost{*ac}, ac.Either...) {
				if b.TapOthers != nil {
					panic(fmt.Sprintf("effects.Register: %q pairs a mandatory tap cost with a replicate tap cost — they share teamwork_ids (#4092)", spec.Name))
				}
			}
		}
		checkTapListAlone(spec)
	}
	ac := spec.AdditionalCost
	if ac == nil {
		return
	}
	taps := false
	for i, b := range append([]game.AdditionalCost{*ac}, ac.Either...) {
		tc := b.TapOthers
		if tc == nil {
			continue
		}
		taps = true
		where := "additional cost"
		if i > 0 {
			where = fmt.Sprintf("either/or branch %d", i-1)
		}
		switch {
		case tc.UpTo:
			panic(fmt.Sprintf("effects.Register: %q %s taps up to a count of permanents — only harmonize's alternative cost may (#3931)", spec.Name, where))
		case tc.AnyNumber && i > 0:
			panic(fmt.Sprintf("effects.Register: %q %s taps any number of permanents — only the mandatory slot may (#3961)", spec.Name, where))
		case tc.AnyNumber && (tc.Filter == nil || tc.Count != 0 || game.TapOthersCountFromX(tc)):
			panic(fmt.Sprintf("effects.Register: %q %s taps any number of permanents beside a count — build it with TapAnyNumberUntappedCost (#3961)", spec.Name, where))
		case !tc.AnyNumber && (tc.Filter == nil || tc.Count < 1 || game.TapOthersCountFromX(tc)):
			panic(fmt.Sprintf("effects.Register: %q %s taps no fixed number of permanents — build it with TapUntappedCost (#3868)", spec.Name, where))
		case tc.ExcludeSource:
			panic(fmt.Sprintf("effects.Register: %q %s taps \"another\" permanent — a spell is not on the battlefield (#3868)", spec.Name, where))
		case tc.Label == "":
			panic(fmt.Sprintf("effects.Register: %q %s taps permanents with no label — the picker shows it", spec.Name, where))
		}
	}
	if !taps {
		return
	}
	for _, oc := range spec.OptionalCosts {
		if oc.Teamwork != 0 {
			panic(fmt.Sprintf("effects.Register: %q pairs a mandatory tap cost with teamwork — they share teamwork_ids (#3868)", spec.Name))
		}
	}
	if spec.Modes != nil && spec.Modes.Escalate != nil && spec.Modes.Escalate.TapCreatures != 0 {
		panic(fmt.Sprintf("effects.Register: %q pairs a mandatory tap cost with escalate's taps — they share teamwork_ids (#3868)", spec.Name))
	}
}

// checkReplicateTapCost is the optional-cost half of checkTapOthersCost
// (#4092): a tap-permanents component on an optional cost is a replicate
// cost's (ReplicateTapping), one per card, a fixed count of at least one
// per payment, labelled for the picker. Reports whether the card has one.
func checkReplicateTapCost(spec Spec) bool {
	taps := false
	for _, oc := range spec.OptionalCosts {
		tc := oc.TapOthers
		if tc == nil {
			continue
		}
		switch {
		case oc.Key != game.ReplicateKey && oc.Key != game.ConspireKey && oc.Key != game.KickerKey && oc.Key != cmdr2B11FlashByTappingKey:
			panic(fmt.Sprintf("effects.Register: %q optional cost %q taps permanents — only the mandatory slot, a replicate cost, conspire, a kicker (KickerTapUntapped) and a flash-by-tapping cost may (#3868, #4092, #4690, #5368)", spec.Name, oc.Key))
		case tc.UpTo || tc.AnyNumber || tc.ExcludeSource || tc.Filter == nil || tc.Count < 1 || game.TapOthersCountFromX(tc):
			panic(fmt.Sprintf("effects.Register: %q replicate cost taps no fixed number of permanents — build it with ReplicateTapping (#4092)", spec.Name))
		case tc.Label == "":
			panic(fmt.Sprintf("effects.Register: %q replicate cost taps permanents with no label — the picker shows it (#4092)", spec.Name))
		case taps:
			panic(fmt.Sprintf("effects.Register: %q declares two optional costs that tap permanents — they share teamwork_ids (#4092)", spec.Name))
		}
		taps = true
	}
	return taps
}

// checkTapListAlone refuses teamwork and escalate's taps beside a
// replicate tap cost (#4092): all three ride the one teamwork_ids list.
func checkTapListAlone(spec Spec) {
	for _, oc := range spec.OptionalCosts {
		if oc.Teamwork != 0 {
			panic(fmt.Sprintf("effects.Register: %q pairs a replicate tap cost with teamwork — they share teamwork_ids (#4092)", spec.Name))
		}
	}
	if spec.Modes != nil && spec.Modes.Escalate != nil && spec.Modes.Escalate.TapCreatures != 0 {
		panic(fmt.Sprintf("effects.Register: %q pairs a replicate tap cost with escalate's taps — they share teamwork_ids (#4092)", spec.Name))
	}
}

// checkEitherCost is Register's guard for an either/or cost (ADR 0100
// §2). Each refused shape compiles and then pays something the card
// does not print:
//
//   - a branched cost that also has components of its own;
//   - fewer than two branches;
//   - a branch that is empty, Optional, repeating or itself branched;
//   - a missing or duplicate branch Key;
//   - a variable sacrifice clause in a branch (no printed card has
//     one, and it would reopen the flat sacrifice_ids width question);
//   - a branch component the cast path has no shape for — teamwork, a
//     gift's opponent, "pay X life";
//   - an unparseable branch mana cost.
//
// And, outside a branch, the components that exist only for one: an
// optional cost's own branches and a mandatory mana cost. A fixed
// PayLife is a branch's or an optional cost's (KickerPayLife,
// BuybackPayLife; ADR 0100's 2026-11-20 amendment).
func CheckEitherCost(spec Spec) {
	// S11-02 (ADR 0238): "it becomes a copy of <card>" rides a branch of
	// the mandatory either/or cost, the one the caster picks.
	if ac := spec.AdditionalCost; ac != nil && ac.BecomesForRestOfGame != "" {
		panic(fmt.Sprintf("effects.Register: %q names a card to become outside a branch of its EitherCost (ADR 0238)", spec.Name))
	}
	for _, oc := range spec.OptionalCosts {
		if oc.BecomesForRestOfGame != "" {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q names a card to become — only a branch of the mandatory EitherCost may (ADR 0238)", spec.Name, oc.Key))
		}
	}
	if ac := spec.AdditionalCost; ac != nil && ac.DiscardFiltered() && ac.DiscardCards <= 0 && !ac.DiscardX {
		panic(fmt.Sprintf("effects.Register: %q narrows a discard to land or creature cards but discards nothing (DiscardLandCost)", spec.Name))
	}
	checkDiscardX(spec)
	checkChooseNumber(spec)
	for _, oc := range spec.OptionalCosts {
		// #5615: "Kicker—{2}{B}, Discard a creature card" (Dralnu's Pet)
		// is the one narrowed discard an optional cost prints: one
		// creature card, no other narrowing.
		creatureKicker := oc.DiscardCreature && oc.DiscardCards == 1 && !oc.DiscardLand && len(oc.DiscardColors) == 0 && !oc.DiscardAtRandom
		if (oc.DiscardFiltered() && !creatureKicker) || oc.DiscardX {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q discards a land card — only the mandatory slot may (#5457)", spec.Name, oc.Key))
		}
		if oc.ExileFromHand != nil {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q exiles cards from hand — only the mandatory slot may (#3175); the count is the caster's choice, zero included", spec.Name, oc.Key))
		}
		if !oc.ExilePermanents.Empty() {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q exiles a permanent — only the mandatory slot may (#3402)", spec.Name, oc.Key))
		}
		// #5358: an optional return (Chocobo Kick's "Kicker—Return a land
		// you control to its owner's hand") is the mandatory slot's
		// component, held to the same clause. The cast names it on the one
		// return_ids list, so at most one component of a cast's plan
		// returns (checkOneCastReturn).
		checkReturnClause(spec.Name, fmt.Sprintf("optional cost %q", oc.Key), oc.ReturnToHand)
		// #5193: the one optional graveyard exile is "you may collect
		// evidence N" (checkOptionalCollectEvidence holds its shape).
		// #6084: or a squad cost's "Exile four cards from your graveyard"
		// (checkSquadCardCost holds its shape).
		// #6092: or "you may exile a creature card from your graveyard",
		// linked to the permanent (checkOptionalGraveyardExile holds its
		// shape).
		if oc.ExileCards != nil && oc.Key != game.CollectEvidenceKey && oc.Key != SquadKey && oc.Key != OptionalGraveyardExileKey && !isKickerForage(oc) {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q exiles cards from a graveyard — only the mandatory slot may (#3536), an optional collect evidence (OptionalCollectEvidence), a squad cost (SquadExileFromGraveyard) or a linked optional exile (OptionalExileFromGraveyardLinked)", spec.Name, oc.Key))
		}
		if len(oc.Either) > 0 || (oc.Forage && !isKickerForage(oc)) {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q has branches — they exist only on the mandatory EitherCost (ADR 0100)", spec.Name, oc.Key))
		}
		// ADR 0100's 2026-11-20 amendment (#5782): a kicker or buyback may
		// pay a fixed amount of life ("Buyback—Pay 4 life", Slaughter),
		// offered only while the caster's life total is at least that much
		// (CR 119.4). A negative amount is a typo, and a repeated life
		// payment is refused with the other non-mana repeats above.
		if oc.PayLife < 0 {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q pays a negative amount of life", spec.Name, oc.Key))
		}
		// An optional reveal is only the behold cost (#4642); checkOptionalBehold
		// holds its shape.
		if oc.Reveal != nil && oc.Key != game.BeholdKey {
			panic(fmt.Sprintf("effects.Register: %q optional cost %q reveals a card — only an optional behold (OptionalBehold) may; a mandatory reveal is a branch of EitherCost (ADR 0100)", spec.Name, oc.Key))
		}
	}
	checkOneCastReturn(spec)
	ac := spec.AdditionalCost
	if ac == nil {
		return
	}
	checkForageBranches(spec.Name, ac)
	if ec := ac.ExilePermanents; ec != nil {
		checkExilePermanentsClause(spec.Name, "additional cost", ec)
		if ec.FromGraveyard || ec.GraveyardOnly || ec.OrMore || ec.ShareCardType || len(ec.EachSubtype) > 0 || ec.Count < 1 {
			panic(fmt.Sprintf("effects.Register: %q additional cost exiles craft materials or has no count — a cast exiles a fixed number of permanents (#3402)", spec.Name))
		}
	}
	// #5247: the activated form's clause check — a count of at least one
	// over a clause that matches permanents. #6122: or the X form, which
	// shares one announced X with nothing else (CR 107.3a).
	if game.ReturnToHandCountFromX(ac.ReturnToHand) {
		checkReturnXClause(spec, ac)
	} else {
		checkReturnClause(spec.Name, "additional cost", ac.ReturnToHand)
	}
	if ec := ac.ExileCards; ec != nil {
		checkCastExileCardsClause(spec.Name, "additional cost", ec)
		// #1948: "exile X cards" shares ONE announced X with every other
		// component that prices it (CR 107.3i), so it may not sit beside
		// pay X life, blight X or a tap cost's own {X}.
		if ec.CountFromX && (ac.PayLifeX || ac.BlightX) {
			panic(fmt.Sprintf("effects.Register: %q exiles X cards and pays X life or blights X — one announced X cannot pay both (#1948)", spec.Name))
		}
		if ec.CountFromX && spec.TapCost != nil && spec.TapCost.DemandsX() {
			panic(fmt.Sprintf("effects.Register: %q exiles X cards beside a waterbend {X} — one announced X cannot pay both (#1948)", spec.Name))
		}
	}
	if !ac.Branched() {
		if ac.Reveal != nil {
			// #4687: the one mandatory form is the Champions' "behold a
			// Kithkin and exile it", alone on the slot (BeholdAndExileCost).
			rest := *ac
			rest.Reveal, rest.Label = nil, ""
			rc := ac.Reveal
			if rc.ChooseCreatureOrWarped {
				// Close Encounter: alone on the mandatory slot, built with
				// ChooseCreatureOrWarpedCardCost.
				if rc.Subtype != "" || rc.Color != "" || rc.Behold || rc.Exile || rc.Chosen || !rest.Empty() || rest.Key != "" || rest.Optional || rest.Targets != nil || rest.Repeat > 1 || rest.MinX != 0 {
					panic(fmt.Sprintf("effects.Register: %q declares a malformed choose-a-creature-or-warped-card cost — build it with ChooseCreatureOrWarpedCardCost, alone on the mandatory slot", spec.Name))
				}
			} else if rc.Chosen {
				// Monstrous Emergence's "choose a creature you control or reveal a
				// creature card from your hand" (ChooseOrRevealCost): a behold of a
				// card type that records its pick, alone on the slot. Without
				// Behold it is a plain reveal from the hand (Charge of the
				// Forever-Beast, S82OldB116RevealACreatureCardCost).
				if rc.Exile || rc.CardType == "" || rc.Subtype != "" || rc.Color != "" || !rest.Empty() || rest.Key != "" || rest.Optional || rest.Targets != nil || rest.Repeat > 1 || rest.MinX != 0 {
					panic(fmt.Sprintf("effects.Register: %q declares a malformed choose-or-reveal cost — build it with ChooseOrRevealCost, alone on the mandatory slot", spec.Name))
				}
			} else if !rc.Exile {
				panic(fmt.Sprintf("effects.Register: %q declares a reveal / behold cost outside an either/or branch — every printed one is a branch beside mana (ADR 0100 amendment 2026-10-07), or the exiling behold (BeholdAndExileCost)", spec.Name))
			}
			if !rc.ChooseCreatureOrWarped && !rc.Chosen && (!rc.Behold || rc.Subtype == "" || rc.Color != "" || !rest.Empty() || rest.Key != "" || rest.Optional || rest.Targets != nil || rest.Repeat > 1 || rest.MinX != 0) {
				panic(fmt.Sprintf("effects.Register: %q declares a malformed behold-and-exile cost — build it with BeholdAndExileCost, alone on the mandatory slot (#4687)", spec.Name))
			}
		}
		if ac.ManaCost != "" {
			panic(fmt.Sprintf("effects.Register: %q declares a mandatory additional MANA cost — mana on the mandatory slot is a branch of EitherCost (ADR 0100); a single mana cost is part of the mana cost", spec.Name))
		}
		return
	}
	own := *ac
	own.Either = nil
	own.Label = ""
	if !own.Empty() || own.Key != "" || own.Targets != nil {
		panic(fmt.Sprintf("effects.Register: %q declares an either/or cost with components of its own — every component belongs to a branch (ADR 0100)", spec.Name))
	}
	if len(ac.Either) < 2 {
		panic(fmt.Sprintf("effects.Register: %q declares an either/or cost with %d branch(es) — build it with EitherCost over two or more", spec.Name, len(ac.Either)))
	}
	seen := make(map[string]bool, len(ac.Either))
	choices := 0
	for _, b := range ac.Either {
		if b.Choice {
			choices++
			rest := b
			rest.Choice, rest.Key, rest.Label = false, "", ""
			if !rest.Empty() {
				panic(fmt.Sprintf("effects.Register: %q choice branch %q also pays something — a named choice pays nothing (ChoiceBranch)", spec.Name, b.Key))
			}
		}
	}
	if choices != 0 && choices != len(ac.Either) {
		panic(fmt.Sprintf("effects.Register: %q mixes named-choice branches with paid ones — build every branch with ChoiceBranch (S9-12)", spec.Name))
	}
	for i, b := range ac.Either {
		where := fmt.Sprintf("either/or branch %d (%q)", i, b.Key)
		switch {
		case b.Empty():
			panic(fmt.Sprintf("effects.Register: %q %s demands nothing", spec.Name, where))
		case b.Optional:
			panic(fmt.Sprintf("effects.Register: %q %s is Optional — a branch is paid when it is announced", spec.Name, where))
		case b.MaxPayments() > 1:
			panic(fmt.Sprintf("effects.Register: %q %s repeats — a branch is paid once", spec.Name, where))
		case len(b.Either) > 0:
			panic(fmt.Sprintf("effects.Register: %q %s is itself branched", spec.Name, where))
		case b.Key == "":
			panic(fmt.Sprintf("effects.Register: %q either/or branch %d has no Key — build it with .Keyed(\"…\")", spec.Name, i))
		case seen[b.Key]:
			panic(fmt.Sprintf("effects.Register: %q declares two either/or branches keyed %q", spec.Name, b.Key))
		case b.ExileCards != nil && b.ExileCards.CountFromX:
			panic(fmt.Sprintf("effects.Register: %q %s exiles X cards from a graveyard — the X form is the mandatory slot's only, not a branch (#1948)", spec.Name, where))
		case !b.ExilePermanents.Empty():
			panic(fmt.Sprintf("effects.Register: %q %s exiles a permanent — only the mandatory slot may, not a branch (#3402)", spec.Name, where))
		case b.ReturnToHand != nil:
			panic(fmt.Sprintf("effects.Register: %q %s returns a permanent to hand — only the mandatory slot may, not a branch (#5247)", spec.Name, where))
		case b.ExileFromHand != nil:
			panic(fmt.Sprintf("effects.Register: %q %s exiles cards from hand — only the mandatory slot may, not a branch (#3175)", spec.Name, where))
		case b.Teamwork != 0 || b.ChoosesOpponent || b.PayLifeX || b.BlightX || b.Targets != nil:
			panic(fmt.Sprintf("effects.Register: %q %s carries a component a branch has no shape for (teamwork, gift, pay X life, a target rewrite)", spec.Name, where))
		case b.Reveal != nil && b.Reveal.ChooseCreatureOrWarped:
			panic(fmt.Sprintf("effects.Register: %q %s chooses a creature or a warped card — only the mandatory slot may (ChooseCreatureOrWarpedCardCost)", spec.Name, where))
		case b.Reveal != nil && b.Reveal.Exile:
			panic(fmt.Sprintf("effects.Register: %q %s beholds and exiles — only the mandatory slot may (BeholdAndExileCost, #4687)", spec.Name, where))
		case b.Reveal != nil && (b.Reveal.Subtype == "" || b.Reveal.Color != ""):
			panic(fmt.Sprintf("effects.Register: %q %s reveals a card of no creature type, or one narrowed by colour — a cast's reveal branch names a creature type only", spec.Name, where))
		case b.DiscardFiltered() || b.DiscardX:
			panic(fmt.Sprintf("effects.Register: %q %s discards a land card — only the mandatory slot may (#5457)", spec.Name, where))
		case b.Blight < 0 || b.PayLife < 0 || b.DiscardCards < 0:
			panic(fmt.Sprintf("effects.Register: %q %s has a negative component", spec.Name, where))
		}
		seen[b.Key] = true
		if b.ManaCost != "" {
			if _, err := game.ParseCost(b.ManaCost); err != nil {
				panic(fmt.Sprintf("effects.Register: %q %s declares an unparseable mana cost %q: %v", spec.Name, where, b.ManaCost, err))
			}
		}
		CheckSacrificeClause(spec.Name, where, b.Sacrifice, false, false, false)
		RefuseSacrificeDifferent(spec.Name, where, b.Sacrifice)
		// #1948: a fixed "exile two cards from your graveyard" branch
		// (Soaring Stoneglider) is the mandatory slot's clause, paid the
		// same way once the branch is chosen.
		if b.ExileCards != nil {
			checkCastExileCardsClause(spec.Name, where, b.ExileCards)
		}
	}
}

// checkForageBranches holds the Forage mark (#5184) to a branch of the
// mandatory either/or cost that is one of forage's two ways: exile three
// cards from your graveyard, or sacrifice a Food. Build them with
// ForageOrPay.
func checkForageBranches(name string, ac *game.AdditionalCost) {
	if ac.Forage {
		panic(fmt.Sprintf("effects.Register: %q marks its additional cost Forage — the mark is a branch's (ForageOrPay)", name))
	}
	forages := 0
	for i, b := range ac.Either {
		if !b.Forage {
			continue
		}
		forages++
		exile := b.ExileCards != nil && b.ExileCards.N == game.ForageExileCount && b.ExileCards.Match == nil && b.Sacrifice == nil
		food := b.Sacrifice != nil && b.Sacrifice.Label == "a Food" && b.ExileCards == nil
		if (!exile && !food) || b.ManaCost != "" || b.DiscardCards != 0 || b.PayLife != 0 || b.Blight != 0 || b.Reveal != nil {
			panic(fmt.Sprintf("effects.Register: %q either/or branch %d (%q) is marked Forage but is not one of forage's two ways (ForageOrPay)", name, i, b.Key))
		}
	}
	if forages != 0 && forages != 2 {
		panic(fmt.Sprintf("effects.Register: %q has %d forage branch(es) — forage is both ways or neither (ForageOrPay)", name, forages))
	}
}

// checkCastExileCardsClause is checkExileCardsClause for a CAST's
// exile-cards cost (#3536, #1948): graveyard only, and either a printed
// count or the X form ("exile X cards"), which has no printed count of
// its own (ExileCost.CountFromX, N zero); or a processing clause (#5457).
func checkCastExileCardsClause(name, where string, ec *game.ExileCost) {
	// #5240: collect evidence X sized by the targets is the one any-number
	// clause a cast may print (checkCollectEvidenceFromTargets holds where).
	if ec.ManaValueFromTargets {
		if !ec.IsCollectEvidenceFromTargets() {
			panic(fmt.Sprintf("effects.Register: %q %s is a malformed target-sized collect evidence clause — build it with CollectEvidenceFromTargetsCost (#5240)", name, where))
		}
		return
	}
	if ec.SingleGraveyard {
		panic(fmt.Sprintf("effects.Register: %q %s exiles from a single graveyard — a CR 602 ability's cost only (#5458)", name, where))
	}
	if ec.CountOpponents {
		panic(fmt.Sprintf("effects.Register: %q %s exiles cards equal to the number of opponents — a CR 602 ability's cost only", name, where))
	}
	if ec.AnyNumber {
		panic(fmt.Sprintf("effects.Register: %q %s exiles any number of cards — a CR 602 ability's cost only", name, where))
	}
	// #5457: a processing clause ("put a card an opponent owns from exile into
	// that player's graveyard", Processor Assault) is a cast's cost too: the
	// zone it reads is exile, and what it moves is not exiled at all.
	// S82 GAP12: "exile N cards you own from outside the game" (Greatest
	// Show in the Multiverse) is a cast's mandatory slot with a printed
	// count; checkExileCardsClause refuses it everywhere else.
	if ec.FromOutside() {
		if where != "additional cost" || ec.N <= 0 || ec.CountFromX || ec.TopOnly {
			panic(fmt.Sprintf("effects.Register: %q %s exiles cards from outside the game — a cast's mandatory slot with a printed count only (S82 GAP12)", name, where))
		}
		checkExileCardsClause(name, where, ec)
		return
	}
	if ec.Zone() != game.ZoneGraveyard && !ec.Processes() {
		panic(fmt.Sprintf("effects.Register: %q %s exiles cards from the %s — a cast exiles from the graveyard (#3536)", name, where, ec.Zone()))
	}
	if ec.CountFromX {
		if ec.N != 0 {
			panic(fmt.Sprintf("effects.Register: %q %s exiles X cards and also prints a count of %d — build it with ExileXFromGraveyardCost (#1948)", name, where, ec.N))
		}
		return
	}
	checkExileCardsClause(name, where, ec)
}

// checkVariableSacrificePlan is Register's cross-slot rule for a
// variable sacrifice on a cast (ADR 0100 §3):
//
//	A cast's payment plan may hold at most one variable sacrifice
//	clause, and if it holds one, no other entry in the plan may carry
//	a sacrifice.
//
// The plan is walked against ONE flat sacrifice_ids list, and a
// variable clause has no printed width, so the validator hands it
// whatever is left of the list (game.validateAdditionalCostLocked).
// That is only unambiguous when nothing else in the plan sacrifices.
// checkSacrificeClause already keeps a variable clause out of every
// slot but the mandatory one (an either/or branch and an optional cost
// both refuse it); this refuses the rest — the mandatory variable
// clause beside a sacrificing kicker or buyback — plus "sacrifice X"
// beside "pay X life", which no card prints (the ADR 0073 Decision 9
// posture). Each would compile and then be paid as something the card
// does not print.
//
// "Sacrifice X" beside an {X} in the MANA cost is not refused here,
// because the mana cost is the printing's, not the Spec's; no card in
// the dump prints it (ADR 0100 §3, the variable-sacrifice count), and
// if one did CR 107.3i would make the two the same number, which is
// what CastSpellParams.XValue already is.
func checkVariableSacrificePlan(spec Spec) {
	ac := spec.AdditionalCost
	if ac == nil || !game.SacrificeCostVariable(ac.Sacrifice) {
		return
	}
	for _, oc := range spec.OptionalCosts {
		if oc.Sacrifice != nil {
			panic(fmt.Sprintf("effects.Register: %q pairs a variable sacrifice with optional cost %q's sacrifice — a cast's plan may hold one variable sacrifice clause and no other sacrifice (ADR 0100 §3)", spec.Name, oc.Key))
		}
	}
	if !game.SacrificeCountFromX(ac.Sacrifice) {
		return
	}
	if ac.PayLifeX {
		panic(fmt.Sprintf("effects.Register: %q sacrifices X and pays X life — one announced X cannot pay both, and no card prints the pair (ADR 0100 §3)", spec.Name))
	}
}

// --- optional additional costs (ADR 0073, #664) -------------------
//
// An optional cost is the SAME struct with Optional set: what changes
// is that the caster chooses at CR 601.2b whether to pay it, and the
// choice is recorded so the resolution — or an entering permanent's
// own trigger — can read it back. One constructor per keyword, for
// the reason Overload and Evoke have one: the keyword carries the Key
// the engine reads, and a hand-rolled game.AdditionalCost{Optional:
// true} compiles and then never returns a bought-back card to hand.

// OptionalAdditionalCostKey is the key of a plain optional additional
// cost that is no keyword — "As an additional cost to cast this spell,
// you may pay {2}{R}" (Undergrowth). It is not a kicker, so nothing that
// asks "was it kicked" sees it.
const OptionalAdditionalCostKey = "additional"

// OptionalAdditionalMana is that cost: "As an additional cost to cast
// this spell, you may pay <mana>" (CR 118.8b, 601.2b). The caster
// chooses as the spell is cast; read it back with
// ctx.OptionalCostTimes(OptionalAdditionalCostKey) > 0, which is "if
// this spell's additional cost was paid".
//
//	OptionalCosts: []game.AdditionalCost{OptionalAdditionalMana("{2}{R}")},   // Undergrowth
func OptionalAdditionalMana(mana string) game.AdditionalCost {
	return game.AdditionalCost{
		Optional: true,
		Key:      OptionalAdditionalCostKey,
		ManaCost: mana,
		Label:    "Pay " + mana,
	}
}

// Kicker is CR 702.33's "Kicker [cost]" — "you may pay an additional
// [cost] as you cast this spell". Read back at resolution with
// ctx.WasKicked(), and from an entering permanent's own trigger with
// game.CardKickedTimes(*source).
//
//	OptionalCosts: []game.AdditionalCost{Kicker("{4}")},   // Burst Lightning
func Kicker(mana string) game.AdditionalCost {
	return game.AdditionalCost{
		Optional: true,
		Key:      game.KickerKey,
		ManaCost: mana,
		Label:    "Kicker " + mana,
	}
}

// KickerX is CR 702.33's "Kicker {X}" (Verdeloth the Ancient), or
// "Kicker {X}{2}" with a tail (Kangee, Aerie Keeper): a kicker whose
// mana half carries an {X}, so the caster's one announced X is what the
// kicker charges (CR 107.3a) and, for a permanent, what its enters
// trigger reads back with source.CastX() (CR 107.3m). `mana` must
// contain an {X}; Register refuses one that does not, and a kicker that
// repeats.
//
// `minX` is the floor "X can't be 0" prints (Thieving Skydiver): pass 1.
// It binds only while the kicker is paid — an unkicked cast announces
// no X (#3232, ADR 0073's 2026-10-13 amendment).
//
//	OptionalCosts: []game.AdditionalCost{KickerX("{X}", 1)},   // Thieving Skydiver
//	OptionalCosts: []game.AdditionalCost{KickerX("{X}", 0)},   // Verdeloth the Ancient
func KickerX(mana string, minX int) game.AdditionalCost {
	c := Kicker(mana)
	c.MinX = minX
	return c
}

// Kickers is CR 702.33b's "Kicker [cost 1] and/or [cost 2]", which
// "means the same thing as 'Kicker [cost 1]' and 'Kicker [cost 2]'" —
// so it is exactly two Kicker entries, in printed order, both keyed
// game.KickerKey. Each is a separate once-only toggle: either, both or
// neither may be paid (#2153).
//
//	OptionalCosts: Kickers("{R}", "{W}"),   // Thornscape Battlemage
//
// Every "was it kicked" read counts both (ctx.WasKicked,
// ctx.KickedTimes, game.CardKickedTimes — "kicked twice" is 2), and
// CR 702.33f's "if it was kicked with its {R} kicker" is
// ctx.KickedWith("{R}") on a spell and ThisKickedWith("{R}") on a
// permanent's own trigger. Register refuses a third kicker and two
// with the same mana, which would leave that question unanswerable.
func Kickers(first, second string) []game.AdditionalCost {
	return []game.AdditionalCost{Kicker(first), Kicker(second)}
}

// ThisKickedAtLeast is the intervening if (CR 603.4) "if it was
// kicked" (n = 1) or "if it was kicked twice" (n = 2, Archangel of
// Wrath) on a permanent's own trigger, read off the record the
// resolution carried onto it (CR 400.7d). A permanent that was not
// cast — reanimated, flickered — was not kicked.
func ThisKickedAtLeast(n int) When {
	return func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return game.CardKickedTimes(*source) >= n
	}
}

// ThisKickedWith is CR 702.33f's "if it was kicked with its [cost]
// kicker" on a permanent's own trigger — Thornscape Battlemage's two
// enters abilities, each linked to one of its kicker costs (#2153).
// The cost is spelled as the card's Kickers declaration spells it.
func ThisKickedWith(cost string) When {
	return func(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return game.CardKickedWith(*source, cost)
	}
}

// checkKickers holds a card's kicker costs to the shapes CR 702.33
// prints (#2153): one kicker, or "Kicker [A] and/or [B]" (CR 702.33b)
// — never three. Two kickers must each carry mana and differ in it,
// because CR 702.33f's "kicked with its [A] kicker" is answered by
// the mana (game.KickedWithPaid), and two that matched would make
// one of a card's linked abilities unreachable. No printed card has
// a non-mana kicker beside a second kicker.
func checkKickers(spec Spec) {
	kickers := game.KickerIndices(spec.OptionalCosts)
	switch {
	case len(kickers) <= 1:
		return
	case len(kickers) > 2:
		panic(fmt.Sprintf("effects.Register: %q declares %d kicker costs — CR 702.33b prints at most two (\"Kicker [A] and/or [B]\")", spec.Name, len(kickers)))
	}
	a, b := spec.OptionalCosts[kickers[0]], spec.OptionalCosts[kickers[1]]
	// S9-12: "Kicker—Forage" is one kicker paid one of two ways, its two
	// halves in one exclusive group (KickerForage).
	if isKickerForage(a) && isKickerForage(b) {
		return
	}
	if a.ManaCost == "" || b.ManaCost == "" || a.ManaCost == b.ManaCost {
		panic(fmt.Sprintf("effects.Register: %q declares two kicker costs %q and %q — each must be a different mana cost, which is how \"kicked with its [cost] kicker\" names it (CR 702.33f)", spec.Name, a.Label, b.Label))
	}
}

// KickerSacrifice is a NON-MANA kicker — "Kicker—Sacrifice a
// creature" (Gatekeeper of Malakir). The same Sacrifice component
// every mandatory sacrifice cost uses, so it is validated by the same
// validator and paid with the spell already on the stack: a Blood
// Artist drains before the Gatekeeper resolves.
func KickerSacrifice(label string, preds ...CardPredicate) game.AdditionalCost {
	return game.AdditionalCost{
		Optional:  true,
		Key:       game.KickerKey,
		Sacrifice: SacrificeSpec(label, preds...),
		Label:     "Kicker—Sacrifice " + label,
	}
}

// Multikicker is CR 702.33d's "Multikicker [cost]" — "you may pay an
// additional [cost] any number of times as you cast this spell".
// Read back with ctx.KickedTimes() and game.CardKickedTimes.
//
// `max` is the engine's cap on ONE announcement. It is not printed on
// any card — multikicker is unbounded in paper — but an announcement
// has to be finite, the client's stepper has to stop somewhere, and
// the bot's expansion has to terminate. A cap far above what any
// board can pay for is the honest place to put that; say so in the
// card's own comment.
//
//	OptionalCosts: []game.AdditionalCost{Multikicker("{G}", 20)},  // Wolfbriar Elemental
func Multikicker(mana string, max int) game.AdditionalCost {
	if max < 1 {
		max = 1
	}
	return game.AdditionalCost{
		Optional: true,
		Key:      game.MultikickerKey,
		ManaCost: mana,
		Repeat:   max,
		Label:    "Multikicker " + mana,
	}
}

// Buyback is CR 702.27's "Buyback [cost]" — "you may pay an
// additional [cost] as you cast this spell. If the buyback cost was
// paid, put this card into its owner's hand as it resolves."
//
// The return is the ENGINE's, not the card's: the resolution path
// reads the paid record and routes the spell to its owner's hand
// through the same stack-exit primitive flashback uses. A card file
// declares the cost and nothing else — and must NOT also return
// itself in OnResolve, which would move a card that is still on the
// stack.
//
//	OptionalCosts: []game.AdditionalCost{Buyback("{3}")},   // Capsize
func Buyback(mana string) game.AdditionalCost {
	return game.AdditionalCost{
		Optional: true,
		Key:      game.BuybackKey,
		ManaCost: mana,
		Label:    "Buyback " + mana,
	}
}

// BuybackSacrifice is a NON-MANA buyback — "Buyback—Sacrifice a land"
// (Constant Mists). The reason #664 exists at all: without it
// Constant Mists is a {1}{G} Fog.
func BuybackSacrifice(label string, preds ...CardPredicate) game.AdditionalCost {
	return game.AdditionalCost{
		Optional:  true,
		Key:       game.BuybackKey,
		Sacrifice: SacrificeSpec(label, preds...),
		Label:     "Buyback—Sacrifice " + label,
	}
}

// BuybackPayLife is a NON-MANA buyback that pays life — "Buyback—Pay 4
// life" (Slaughter, #5782). KickerPayLife is the kicker twin, "Kicker—
// Pay 3 life" (Phyrexian Scuta).
//
// The life is the fixed PayLife component the either/or branches use
// (ADR 0100 §2, opened to optional costs by its 2026-11-20 amendment):
// paid with the total cost, with the spell on the stack (CR 601.2h), and
// the offer can be taken only by a caster whose life total is at least n
// and who is allowed to pay life (CR 119.4). The cast path, the view's
// `life_short` and the bot enumerator all ask the same CR 119.4 reader,
// so nobody is offered a payment the server refuses.
//
//	OptionalCosts: []game.AdditionalCost{BuybackPayLife(4)},   // Slaughter
func BuybackPayLife(n int) game.AdditionalCost {
	return game.AdditionalCost{
		Optional: true,
		Key:      game.BuybackKey,
		PayLife:  n,
		Label:    fmt.Sprintf("Buyback—Pay %d life", n),
	}
}

// KickerPayLife is "Kicker—Pay N life" (Phyrexian Scuta): BuybackPayLife
// keyed as a kicker, so ctx.WasKicked() and game.CardKickedTimes read it.
//
//	OptionalCosts: []game.AdditionalCost{KickerPayLife(3)},   // Phyrexian Scuta
func KickerPayLife(n int) game.AdditionalCost {
	return game.AdditionalCost{
		Optional: true,
		Key:      game.KickerKey,
		PayLife:  n,
		Label:    fmt.Sprintf("Kicker—Pay %d life", n),
	}
}

// WhenPaid declares the target clause a paid optional cost gives the
// spell, REPLACING the printed one — the kicker, teamwork and blight
// twin of Gift.Instead (#1716, ADR 0089 §3 amendment 2026-09-28):
//
//	Targets:       TargetCreature("target creature with mana value 3 or less", ManaValueLE(3)),
//	OptionalCosts: []game.AdditionalCost{WhenPaid(Teamwork(2), TargetCreature("target creature"))}, // Cruel Alliance
//
//	Targets:       TargetPermanent("target artifact or enchantment", Or(Artifact(), Enchantment())),
//	OptionalCosts: []game.AdditionalCost{WhenPaid(Kicker("{1}{B}"), TargetPermanent("target nonland permanent", Nonland()))}, // Tear Asunder
//
// "If this spell was kicked, instead destroy target creature" is a
// different clause, not a looser predicate on the same one: the cost
// is announced at CR 601.2b and the targets at 601.2c, so the clause
// the targets are chosen and judged against is the one the
// announcement produced. That is why this rewrites the whole clause
// rather than teaching a TargetSpec predicate to read the stack item:
// the predicate is also asked by the view and the enumerator, which
// have no stack item, and game.TargetSpecUnderOptionalCosts is the one
// function all four readers (announce, the CR 608.2b re-check and
// restore, the view, the enumerator) already share.
//
// A clause the unpaid spell does not have at all is the printed list
// with the extra clause appended, exactly as for gift.
func WhenPaid(cost game.AdditionalCost, clause *game.TargetSpec) game.AdditionalCost {
	if clause == nil {
		panic("effects.WhenPaid: a nil clause rewrites nothing — declare the cost on its own")
	}
	cost.Targets = clause
	return cost
}

// checkDiscardX refuses a "discard X cards" cost (#6145) the cast path
// has no shape for: a fixed count beside it (one clause, one count), or
// another component claiming the same announced X (CR 107.3a makes X one
// number, and no printed card pays two costs with it).
func checkDiscardX(spec Spec) {
	ac := spec.AdditionalCost
	if ac == nil || !ac.DiscardX {
		return
	}
	if ac.DiscardCards != 0 {
		panic(fmt.Sprintf("effects.Register: %q discards X cards AND a fixed count — build it with DiscardXCost alone", spec.Name))
	}
	if ac.PayLifeX || ac.BlightX || (ac.ExileCards != nil && ac.ExileCards.CountFromX) || game.SacrificeCountFromX(ac.Sacrifice) ||
		game.ReturnToHandCountFromX(ac.ReturnToHand) {
		panic(fmt.Sprintf("effects.Register: %q discards X cards beside another cost paid with X — one announced X cannot pay both", spec.Name))
	}
}

// ReturnXToHandCost is "As an additional cost to cast this spell, return
// X <permanents> you control to their owner's hand" (#6122, Infernal
// Harvest's "return X Swamps you control"). X is the one number the cast
// announces (CR 107.3a, 601.2b), so a card with no {X} in its mana cost
// still announces it; the caster names exactly X permanents on
// `return_ids`, and the spell reads X back with ctx.X(), so "deals X
// damage divided as you choose" is the existing DivideX clause. X = 0
// returns nothing. The largest X is the number of permanents the clause
// matches (game.ReturnToHandXCeilingForEffect). `label` is the clause
// without the verb ("X Swamps you control").
func ReturnXToHandCost(label string, preds ...CardPredicate) *game.AdditionalCost {
	return &game.AdditionalCost{
		ReturnToHand: &game.ReturnToHandCost{CountFromX: true, Filter: TargetPermanent(label, preds...), Label: label},
		Label:        "Return " + label + " to their owner's hand",
	}
}

// checkReturnXClause is the boot-time rule for a "return X …" additional
// cost (#6122): no fixed count beside it, a clause over permanents, the
// mandatory slot only (the caller), and no other component paid with the
// same announced X — one X cannot pay two printed costs (CR 107.3a).
func checkReturnXClause(spec Spec, ac *game.AdditionalCost) {
	rc := ac.ReturnToHand
	switch {
	case rc.Count != 0:
		panic(fmt.Sprintf("effects.Register: %q returns X permanents AND a fixed count — build it with ReturnXToHandCost alone", spec.Name))
	case rc.Label == "":
		panic(fmt.Sprintf("effects.Register: %q returns X permanents with no Label — build it with ReturnXToHandCost", spec.Name))
	case rc.Filter.CountFromX || rc.Filter.AllowSame || rc.Filter.Players:
		panic(fmt.Sprintf("effects.Register: %q returns X permanents over a clause that counts by X, repeats or admits players", spec.Name))
	case ac.PayLifeX || ac.BlightX || ac.DiscardX || (ac.ExileCards != nil && ac.ExileCards.CountFromX) || game.SacrificeCountFromX(ac.Sacrifice):
		panic(fmt.Sprintf("effects.Register: %q returns X permanents beside another cost paid with X — one announced X cannot pay both", spec.Name))
	case spec.TapCost != nil && spec.TapCost.DemandsX():
		panic(fmt.Sprintf("effects.Register: %q returns X permanents beside a waterbend {X} — one announced X cannot pay both", spec.Name))
	}
}

// AssistKicker is "Assist kicker [cost] (You and up to one other player
// can spend mana to pay this kicker cost.)" (All-Star Kicker, S82 #5465):
// Kicker whose generic mana an assist helper may pay, and only it
// (game.AdditionalCost.Assist). The card also prints assist
// (PrintedKeywords "assist"), which is what lets the caster choose a
// helper at all (CR 702.132a).
func AssistKicker(mana string) game.AdditionalCost {
	c := Kicker(mana)
	c.Label = "Assist kicker " + mana
	c.Assist = true
	return c
}
