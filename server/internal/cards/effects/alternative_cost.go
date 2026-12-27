package effects

import (
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// alternative_cost.go — S22: constructors for Spec.AlternativeCosts,
// the "you may cast this spell for its <keyword> cost rather than its
// mana cost" clause (CR 118.9).
//
// One constructor per keyword rather than a generic builder, because
// each keyword bundles a rewrite with its price and the bundling is
// the part a card file should not have to remember: overload also
// deletes the target clause, evoke also attaches a sacrifice trigger,
// cleave also swaps the clause for a wider one. A card that wrote
// `game.AlternativeCost{ManaCost: "{4}{R}"}` by hand would compile,
// cast for four, and still demand a target — a strictly worse
// Vandalblast that looks right.
//
// The Key strings are the wire contract: they ride cast_spell as
// `alternative_cost` and land on StackItem.AltCost, where a card's
// OnResolve reads them back through ctx.PaidAltCost.

// Overload is "Overload {cost} (You may cast this spell for its
// overload cost. If you do, change 'target' in its text to 'each.')"
// — CR 702.96.
//
// The cost is only half of it. Overload deletes the target clause, so
// an overloaded spell announces with no targets at all: nothing to
// pick, nothing for hexproof or protection to stop, and no fizzle if
// the board empties in response. The card's OnResolve branches on
// ctx.PaidAltCost("overload") and sweeps instead of targeting.
func Overload(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:           "overload",
		Label:         "Overload " + cost,
		ManaCost:      cost,
		ClearsTargets: true,
	}
}

// Evoke is "Evoke {cost} (You may cast this spell for its evoke cost.
// If you do, it's sacrificed when it enters.)" — CR 702.74.
//
// The sacrifice is a triggered ability, not part of the resolution,
// which is what makes evoke worth having: the creature really does
// enter, so its enters-the-battlefield trigger fires, and the
// sacrifice goes on the stack where opponents can respond to it. For
// Slithermuse — whose payoff is a LEAVES-the-battlefield trigger —
// the ordering is the entire card.
func Evoke(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:              "evoke",
		Label:            "Evoke " + cost,
		ManaCost:         cost,
		SacrificeOnEntry: true,
	}
}

// Cleave is "Cleave {cost} (You may cast this spell for its cleave
// cost. If you do, remove the words in square brackets.)" — CR
// 702.148.
//
// `targets` is the clause the spell has WITH the bracketed words
// removed, which is almost always wider than the printed one (Wash
// Away goes from "counter target spell that wasn't cast from its
// owner's hand" to "counter target spell"). Pass nil for a cleave
// whose brackets don't touch the targeting clause; the printed clause
// then stands.
func Cleave(cost string, targets *game.TargetSpec) game.AlternativeCost {
	return game.AlternativeCost{
		Key:      "cleave",
		Label:    "Cleave " + cost,
		ManaCost: cost,
		Targets:  targets,
	}
}

// Flashback is "Flashback {cost} (You may cast this card from your
// graveyard for its flashback cost. Then exile it.)" — CR 702.34.
//
// The first alternative cost that is also a cast PATH. It carries
// two things a card file must not be trusted to remember separately:
//
//   - FromZone. The offer is claimable only out of the graveyard,
//     and a card that declares it must also list ZoneGraveyard in
//     Spec.CastableZones (Register panics otherwise). Without the
//     binding the cost would be claimable from hand, which on Deep
//     Analysis or a Past-in-Flames-fuelled Past in Flames is a real
//     discount rather than a cosmetic one.
//   - ExileOnLeavingStack. This is what keeps flashback from being
//     infinite, and it is a REPLACEMENT (CR 702.34a says "any time
//     it would leave the stack"), not an exile appended to the
//     resolution — so a flashed-back spell that fizzles is exiled,
//     and one answered by Hinder is exiled rather than shuffled
//     away. A card file that wrote the cost by hand would get a
//     spell that flashes back, lands in the graveyard, and flashes
//     back again every turn forever.
//
// The card file still has to open the zone; the constructor cannot
// do it, because CastableZones and AlternativeCosts are separate
// fields on the Spec:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{Flashback("{2}{R}")},
func Flashback(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:                 "flashback",
		Label:               "Flashback " + cost,
		ManaCost:            cost,
		FromZone:            game.ZoneGraveyard,
		ExileOnLeavingStack: true,
	}
}

// Disturb is "Disturb {cost} (You may cast this card from your
// graveyard transformed for its disturb cost.)" — CR 702.146a, ADR
// 0107 §4.
//
// Flashback's cast path with one more clause: CastsFace 1, so the
// spell is the card's BACK face (CR 712.11a, 712.8c) and the permanent
// it resolves into enters back face up (CR 702.146b). It has no
// exile-on-leaving-the-stack clause, because disturb prints none: the
// exile is the back face's own "If [this] would be put into a
// graveyard from anywhere, exile it instead", which the back face's
// entry declares with DisturbedExile().
//
// Declared on the FRONT face's entry (the bare oracle ID), which is
// where the keyword is printed; Register refuses it on a back face.
// The card file opens the zone as for flashback:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{Disturb("{1}{U}")},
func Disturb(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:       "disturb",
		Label:     "Disturb " + cost,
		ManaCost:  cost,
		FromZone:  game.ZoneGraveyard,
		CastsFace: 1,
	}
}

// FlashbackSacrifice is "Flashback—Sacrifice N <permanents>" — a
// flashback cost with no mana in it at all: Dread Return's "Flashback—
// Sacrifice three creatures" is
//
//	FlashbackSacrifice(3, "three creatures", Creature())
//
// and Lava Dart's "Flashback—Sacrifice a Mountain" is
// FlashbackSacrifice(1, "a Mountain", HasSubtype("Mountain")). #1727.
//
// Flashback("") with the sacrifice bolted on would compile and be
// wrong twice: free (the empty string is "without paying its mana
// cost") and labelled "Flashback ". So the constructor keeps
// everything Flashback bundles — the graveyard binding and CR
// 702.34a's exile-on-leaving-the-stack replacement, the half that
// keeps a sacrifice-for-value loop from recurring forever — and swaps
// the price for game.AlternativeCost.Sacrifice: the additional cost's
// clause shape (sacrificeSpec, count on Min == Max), validated and
// paid by the engine's one sacrifice-cost validator and payer.
//
// The caster names the permanents in alt_cost_ids. They are
// sacrificed with the spell already on the stack, so every dies
// trigger resolves first, and a countered Dread Return leaves them
// dead. The card file still opens the graveyard:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{FlashbackSacrifice(3, "three creatures", Creature())},
func FlashbackSacrifice(n int, label string, preds ...CardPredicate) game.AlternativeCost {
	ac := Flashback("")
	ac.Label = "Flashback—Sacrifice " + label
	ac.Sacrifice = SacrificeSpec(label, preds...).WithCount(n, n)
	ac.PayLabel = label
	return ac
}

// FlashbackRemoveXCounters is "Flashback—<mana>, Remove X <kind> counters
// from among <permanents> you control. If you cast this spell this way, X
// can't be 0." (CR 702.34a, CR 107.3a, #5679): Light Up the Night's
//
//	FlashbackRemoveXCounters("{3}{R}", game.CounterLoyalty, "planeswalkers you control", Planeswalker())
//
// Flashback's cast from the graveyard and its exile on leaving the stack,
// with a counter removal beside the mana whose size is the spell's X. The
// offer is an alternative cost that includes X, so CR 107.3b does not
// lock X at 0: the caster announces X, at least 1, and removes exactly
// that many counters of the kind, split across the matching permanents
// they control however they choose (chosen, not targeted). A caster whose
// permanents hold no such counter can't claim it (CR 118.3). The payment
// rides cast_spell's counter_source_ids / counter_counts and its total is
// the x_value. The card file still lists ZoneGraveyard in CastableZones,
// as for Flashback, and reads the X with ctx.X() like any {X} spell.
func FlashbackRemoveXCounters(mana, kind, label string, preds ...CardPredicate) game.AlternativeCost {
	ac := Flashback(mana)
	ac.Label = "Flashback—" + mana + ", Remove X " + kind + " counters from among " + label
	ac.RemoveCounters = &game.CounterRemovalCost{
		Counter:  kind,
		N:        1,
		From:     TargetPermanent(label, preds...),
		Among:    true,
		Variable: true,
	}
	return ac
}

// SacrificeInstead is the Fireblast clause: "You may sacrifice two
// Mountains rather than pay this spell's mana cost" (#1727), paid from
// hand:
//
//	SacrificeInstead(2, "two Mountains", 0, HasSubtype("Mountain"))
//
// `life` is the "pay N life and" half some of these print — Demon of
// Death's Gate's "You may pay 6 life and sacrifice three black
// creatures rather than pay this spell's mana cost" is
// SacrificeInstead(3, "three black creatures", 6, OfColor("B"), Creature()).
// Both halves are COSTS, validated before either is paid (Pitch's
// discipline), so a player at 5 life is refused the Demon outright
// rather than left with three dead creatures and a spell still in hand.
//
// The sacrifice is the same component FlashbackSacrifice carries, so
// the permanents ride alt_cost_ids, die with the spell already on the
// stack, and stay dead when it is countered.
func SacrificeInstead(n int, label string, life int, preds ...CardPredicate) game.AlternativeCost {
	clause := "Sacrifice " + label
	if life > 0 {
		clause = "Pay " + strconv.Itoa(life) + " life and sacrifice " + label
	}
	return game.AlternativeCost{
		Key:       "sacrifice",
		Label:     clause + " rather than pay this spell's mana cost",
		ManaCost:  "",
		Life:      life,
		Sacrifice: SacrificeSpec(label, preds...).WithCount(n, n),
		PayLabel:  label,
	}
}

// Miracle is "Miracle {cost} (You may cast this card for its miracle
// cost when you draw it if it's the first card you drew this turn.)"
// — CR 702.94, #1665.
//
// The PRICE half of the keyword, bundled with the one flag that makes
// it miracle's rather than evoke's: RequiresGrant. The offer is
// claimable only while the miracle trigger's permission names this
// card object, so a Terminus in a hand is never castable for {W}
// until it has been revealed as the first card drawn in a turn.
//
// The TRIGGER half is grown by buildDef from this declaration (the
// same arrangement madness and suspend use), so a card file writes
// one line and cannot forget the other half:
//
//	AlternativeCosts: []game.AlternativeCost{Miracle("{W}")},
//
// Bound to the hand — the only zone a card is drawn into — so a
// commander in the command zone cannot claim it either.
func Miracle(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:           game.AltCostKeyMiracle,
		Label:         "Miracle " + cost,
		ManaCost:      cost,
		FromZone:      game.ZoneHand,
		RequiresGrant: true,
	}
}

// Escape is "Escape—{cost}, Exile N other cards from your graveyard.
// (You may cast this card from your graveyard for its escape cost.)"
// — CR 702.138.
//
// Flashback's sibling and its opposite in the one place that
// matters. Both are alternative costs bound to the graveyard, but
// flashback carries ExileOnLeavingStack and escape does NOT: an
// escaped permanent goes to the battlefield and its card goes to the
// graveyard the next time it dies, ready to escape again. That is
// not an oversight in the card, it is the card — escape is a
// recursion engine whose brake is the yard it eats, which is why the
// exile clause is a COST rather than a rider.
//
// The count lives on the spec (Min == Max == n), so the engine's
// count check, the client's picker and the payment all read one
// number. "Other" is enforced by the cast path rather than by the
// spec: CR 601.2a moves the spell to the stack before costs are
// paid, so the card exiling its own graveyard cannot reach itself.
//
// The card file still opens the zone — the constructor cannot,
// because CastableZones and AlternativeCosts are separate fields:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{Escape("{2}{B}", 4)},
func Escape(cost string, n int) game.AlternativeCost {
	clause := "Exile " + NumberWord(n) + " other cards from your graveyard"
	return game.AlternativeCost{
		Key:                "escape",
		Label:              "Escape—" + cost + ", " + clause,
		ManaCost:           cost,
		FromZone:           game.ZoneGraveyard,
		ExileFromGraveyard: CardsInYourGraveyard(n, clause),
		PayLabel:           NumberWord(n) + " other cards from your graveyard",
	}
}

// EscapeExilingAPermanent is "Escape—{cost}, Exile <a permanent> you
// control, Exile N other cards from your graveyard" (Lunar Hatchling's
// "Exile a land you control", S9-12): Escape with a second, battlefield
// component (game.AlternativeCost.ExilePermanents). The permanent rides
// cast_spell's exile_permanent_ids, the mandatory exile cost's list;
// `label` is the clause without the verb ("a land you control") and
// `cardType` the card type it must have, read off the permanent's current
// characteristics.
func EscapeExilingAPermanent(cost, label, cardType string, n int) game.AlternativeCost {
	a := Escape(cost, n)
	a.ExilePermanents = &game.ExilePermanentsCost{Count: 1, CardType: cardType, Label: label}
	a.Label = "Escape—" + cost + ", Exile " + label + ", Exile " + NumberWord(n) + " other cards from your graveyard"
	return a
}

// EscapeWithCardTypes is "Escape—{cost}, Exile any number of other cards
// from your graveyard with N or more card types among them" (Nethergoyf,
// #6084; CR 702.138a). Escape's sibling with no printed count: the caster
// names any number of their graveyard cards on alt_cost_ids, and the
// distinct card types among them must reach N (game.ExileCost
// CardTypesAtLeast, judged by the one FloorMet the validator, the payable
// check, the view and the bot read). "Other" is the cast path's, as for
// Escape: the spell is on the stack before the cost is paid (CR 601.2a).
//
// The card file opens the zone as for Escape:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{EscapeWithCardTypes("{2}{B}", 4)},
func EscapeWithCardTypes(cost string, n int) game.AlternativeCost {
	clause := "Exile any number of other cards from your graveyard with " + NumberWord(n) + " or more card types among them"
	return game.AlternativeCost{
		Key:      "escape",
		Label:    "Escape—" + cost + ", " + clause,
		ManaCost: cost,
		FromZone: game.ZoneGraveyard,
		ExileAnyFromGraveyard: &game.ExileCost{
			AnyNumber:        true,
			Label:            "any number of other cards from your graveyard with " + NumberWord(n) + " or more card types among them",
			From:             game.ZoneGraveyard,
			CardTypesAtLeast: n,
		},
		PayLabel: "other cards from your graveyard with " + NumberWord(n) + " or more card types among them",
	}
}

// Retrace is "Retrace (You may cast this card from your graveyard by
// discarding a land card in addition to paying its other costs.)" —
// CR 702.81, #2528.
//
// Unlike flashback and escape, the mana is NOT replaced: retrace casts the
// card for its printed mana cost and adds the discard. So the one
// parameter is that printed cost, spelled exactly as the card prints it
// (hybrid symbols included), and the price is a land card from hand
// discarded as a cost — so a discard payoff sees it, and a countered
// retrace spell does not give the land back. Like escape it carries NO
// exile-on-leaving-the-stack clause: a retraced spell goes to the
// graveyard when it resolves, ready to be retraced again, which is the
// keyword.
//
// The model bends here and the bend is stated (ADR 0066, 2026-10-07
// amendment): retrace is an additional cost, carried on a graveyard-bound
// priced offer so the claim is what opens the zone, and the offer is
// claimed alone — retrace cannot be combined with another alternative cost
// on one cast.
//
// The card file still opens the zone, as flashback's does:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{Retrace("{R}")},
func Retrace(printedCost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:             game.AltCostKeyRetrace,
		Label:           "Retrace — discard a land card",
		ManaCost:        printedCost,
		FromZone:        game.ZoneGraveyard,
		DiscardFromHand: game.RetraceDiscardSpec(),
		PayLabel:        "a land card",
	}
}

// CastFromGraveyardByRemovingCounters is "You may cast this card from
// your graveyard by removing N counters from among <permanents> you
// control in addition to paying its other costs" (#5390): Quilled
// Greatwurm's
//
//	CastFromGraveyardByRemovingCounters("{4}{G}{G}", 6, "creatures you control", Creature())
//
// Retrace's model (ADR 0066's 2026-10-07 amendment): the printed mana
// cost, an additional cost carried on a graveyard-bound offer so the
// claim is what opens the zone, and no exile clause, so a countered or
// dead Greatwurm is back in the graveyard ready to be cast again. The
// additional cost is the activated ability's "remove N counters from
// among …" (#789, #943): counters of ANY kinds, split across the
// matching permanents however the caster chooses (CR 601.2b, 601.2h),
// chosen, not targeted, and the caster's own permanents. A caster whose
// creatures hold fewer than N counters in all can't claim it (CR 118.3).
// The payment rides cast_spell's counter_source_ids / counter_counts /
// counter_kind(s).
//
// The card file still opens the zone:
//
//	CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
//	AlternativeCosts: []game.AlternativeCost{CastFromGraveyardByRemovingCounters(...)},
func CastFromGraveyardByRemovingCounters(printedCost string, n int, label string, preds ...CardPredicate) game.AlternativeCost {
	what := NumberWord(n) + " counters"
	if n == 1 {
		what = "a counter"
	}
	return game.AlternativeCost{
		Key:      "remove_counters_from_graveyard",
		Label:    "Remove " + what + " from among " + label + " to cast this card from your graveyard",
		ManaCost: printedCost,
		FromZone: game.ZoneGraveyard,
		RemoveCounters: &game.CounterRemovalCost{
			N:     n,
			From:  TargetPermanent(label, preds...),
			Among: true,
		},
	}
}

// DiscardInstead is "You may discard <label> rather than pay this
// spell's mana cost" (CR 118.9, ADR 0135 §2, #2412): Snag's
//
//	DiscardInstead("a Forest card", HasSubtype("Forest"))
//
// One card from the caster's own hand, DISCARDED as a cost (CR 701.9a)
// through the discard helper's cost path, so madness and "whenever you
// discard" payoffs see it, and paid with the spell already on the stack
// (CR 601.2a before 601.2h), so a countered Snag does not give the Forest
// back. The subtype is read from the card in hand, so a nonbasic Forest
// (Tropical Island) or Dryad Arbor pays it, as Snag's ruling says.
//
// The empty ManaCost is "rather than pay this spell's mana cost": an
// additional cost (commander tax, CR 903.8) is still added to it (CR
// 118.9d).
func DiscardInstead(label string, preds ...CardPredicate) game.AlternativeCost {
	return game.AlternativeCost{
		Key:             "discard",
		Label:           "Discard " + label + " rather than pay this spell's mana cost",
		ManaCost:        "",
		DiscardFromHand: CardInYourHand(label, preds...),
		PayLabel:        label,
	}
}

// DiscardEachInstead is DiscardInstead for a discard of DIFFERENT kinds
// (ADR 0135 §2, owner decision 2): Foil's "You may discard an Island card
// and another card rather than pay this spell's mana cost" is
//
//	DiscardEachInstead("an Island card and another card",
//	    SacrificeSubtype("an Island card", "Island"), AnyCard("another card"))
//
// The picks must fill the kinds one-to-one (TargetSpec.EachOf, #2526's
// matching read from the hand), so two Islands pay it and one Island
// beside nothing else does not. The count is the number of kinds; the
// head predicate is their union, so the per-card walks (the offer's
// payability, the picker, the enumerator's pool) list every card that
// could fill any kind.
func DiscardEachInstead(label string, kinds ...game.SacrificeKind) game.AlternativeCost {
	spec := CardInYourHand(label, func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		return anyKindMatches(kinds, c)
	}).WithCount(len(kinds), len(kinds))
	spec.EachOf = append([]game.SacrificeKind(nil), kinds...)
	return game.AlternativeCost{
		Key:             "discard",
		Label:           "Discard " + label + " rather than pay this spell's mana cost",
		ManaCost:        "",
		DiscardFromHand: spec,
		PayLabel:        label,
	}
}

// AnyCard is the "another card" kind of a set rule (ADR 0135 §2): every
// card is of it, so only the one-to-one matching keeps it from counting a
// card twice.
func AnyCard(label string) game.SacrificeKind {
	return game.SacrificeKind{Label: label, Any: true}
}

// TapInstead is "[If <condition>,] you may tap <label> rather than pay
// this spell's mana cost" (CR 118.9, ADR 0135 §1, #2030): Orim's Cure's
//
//	TapInstead(1, "an untapped creature you control", ControlsA("Plains"), Creature())
//
// The permanents are named in alt_cost_ids and tapped as a cost through
// the activated abilities' tap-others payer (#758), with the spell
// already on the stack. They must be untapped and yours (CR 118.3, CR
// 701.26a); they are not targeted, so a hexproof creature pays; and a
// creature that arrived this turn pays, because this is not the {T}
// symbol (CR 302.6). `label` is the clause without the verb, as the
// picker reads it: "Tap <label> to cast <card>". A nil condition is an
// unconditional offer (The Lady of Otaria).
//
// The empty ManaCost is "rather than pay this spell's mana cost": an
// additional cost (commander tax, CR 903.8) is still added to it (CR
// 118.9d).
func TapInstead(n int, label string, condition func(g *game.Game, controller uuid.UUID) bool, preds ...CardPredicate) game.AlternativeCost {
	return game.AlternativeCost{
		Key:       "tap",
		Label:     "Tap " + label + " rather than pay this spell's mana cost",
		ManaCost:  "",
		Condition: condition,
		TapOthers: TapOthersPrice(n, label, preds...),
		PayLabel:  label,
	}
}

// TapInsteadPaying is TapInstead with a mana half (ADR 0135 §1): "You may
// pay {W} and tap four untapped creatures you control with flying rather
// than pay this spell's mana cost" (Sephara, Sky's Blade) is
//
//	TapInsteadPaying("{W}", 4, "four untapped creatures you control with flying", Creature(), HasKeyword("flying"))
//
// The mana is paid like any spell's cost (the auto-tapper, or the pool);
// the permanents named to the tap are kept away from the auto-tapper
// (CastAutoTapExclusions), so one creature can't pay both halves.
func TapInsteadPaying(mana string, n int, label string, preds ...CardPredicate) game.AlternativeCost {
	return game.AlternativeCost{
		Key:       "tap",
		Label:     "Pay " + mana + " and tap " + label + " rather than pay this spell's mana cost",
		ManaCost:  mana,
		TapOthers: TapOthersPrice(n, label, preds...),
		PayLabel:  label,
	}
}

// FlashbackTap is "Flashback—Tap <label>" (CR 702.34a, ADR 0135 §1):
// Prismatic Strands'
//
//	FlashbackTap(1, "an untapped white creature you control", OfColor("W"), Creature())
//
// Flashback's cast from the graveyard and its exile on leaving the stack,
// with no mana and the tap as the whole price. The card file still lists
// ZoneGraveyard in CastableZones, as for Flashback.
func FlashbackTap(n int, label string, preds ...CardPredicate) game.AlternativeCost {
	ac := Flashback("")
	ac.Label = "Flashback—Tap " + label
	ac.TapOthers = TapOthersPrice(n, label, preds...)
	ac.PayLabel = label
	return ac
}

// FlashbackBehold is "Flashback—<mana>, Behold <n> <plural>" (CR 702.34a,
// CR 701.4a, #4689): Kindle the Inner Flame's
//
//	FlashbackBehold("{1}{R}", 3, "Elemental", "Elementals")
//
// Flashback's cast from the graveyard and its exile on leaving the stack,
// with a behold of n distinct objects beside the mana: each a <subtype>
// permanent the caster controls or a <subtype> card in their hand (a
// changeling counts). The picks ride alt_cost_ids; the hand cards are
// revealed with the spell on the stack, and nothing moves or taps. The
// card file still lists ZoneGraveyard in CastableZones, as for Flashback.
func FlashbackBehold(mana string, n int, subtype, plural string) game.AlternativeCost {
	what := NumberWord(n) + " " + plural
	ac := Flashback(mana)
	ac.Label = "Flashback—" + mana + ", Behold " + what
	ac.Behold = &game.RevealCost{Subtype: subtype, Behold: true}
	ac.BeholdCount = n
	ac.PayLabel = what
	return ac
}

// tapOthersPrice is the TapOthers component of a tap alternative cost: n
// permanents matching the predicates, never the spell itself (it is not on
// the battlefield, so there is no "another" to say).
func TapOthersPrice(n int, label string, preds ...CardPredicate) *game.TapOthersCost {
	return &game.TapOthersCost{
		Count:  n,
		Filter: TargetPermanent(label, preds...),
		Label:  label,
	}
}

// AltCostKeyEmerge is emerge's offer key: on the wire as
// `alternative_cost`, on StackItem.AltCost, and on the permanent's
// CastProvenance.AltCost, where "if this creature's emerge cost was
// paid" (Adipose Offspring) reads it.
const AltCostKeyEmerge = "emerge"

// Emerge is "Emerge [cost] (You may cast this spell by sacrificing a
// creature and paying the emerge cost reduced by that creature's mana
// value.)" — CR 702.119a, ADR 0135 §4 (#2416):
//
//	AlternativeCosts: []game.AlternativeCost{Emerge("{5}{U}{U}")},
//
// A sacrifice offer (the component Dread Return's flashback and
// Fireblast pay with, #1727) of exactly one creature, flagged
// ReducedBySacrificedManaValue: the pricer takes the named creature's
// mana value off the emerge cost's generic part, after any increase and
// never below {0} (CR 601.2f, 118.7a). The creature is chosen with the
// cost (CR 702.119c), may tap for mana before it is sacrificed (owner
// decision 3), and is sacrificed with the spell already on the stack, so
// its dies trigger resolves first.
func Emerge(cost string) game.AlternativeCost {
	return EmergeFrom("creature", cost, Creature())
}

// EmergeFrom is "Emerge from [quality] [cost]" (CR 702.119b): the
// sacrificed permanent is "a [quality] permanent" rather than a creature.
// Crabomination's "Emerge from artifact {5}{B}{B}" is
// EmergeFrom("artifact", "{5}{B}{B}", Artifact()). `quality` is the
// printed word, used in the label and the picker prompt; the predicates
// are what the permanent must match.
func EmergeFrom(quality, cost string, preds ...CardPredicate) game.AlternativeCost {
	label := "Emerge " + cost
	if quality != "creature" {
		label = "Emerge from " + quality + " " + cost
	}
	what := "a " + quality
	if strings.ContainsRune("aeiou", rune(quality[0])) {
		what = "an " + quality
	}
	return game.AlternativeCost{
		Key:                          AltCostKeyEmerge,
		Label:                        label,
		ManaCost:                     cost,
		Sacrifice:                    SacrificeSpec(what, preds...).WithCount(1, 1),
		ReducedBySacrificedManaValue: true,
		PayLabel:                     what,
	}
}

// EscapeWithCounters is Escape plus "this creature escapes with N
// +1/+1 counters on it" (CR 702.138c) — the rider most escape
// creatures print, and the reason an escaped Voracious Typhon is a
// 7/7 rather than the 4/4 in the corner.
//
// A separate constructor rather than a variadic on Escape, because
// the counters are the half a card file forgets: a Typhon written
// with plain Escape compiles, casts, and enters as a vanilla 4/4 for
// seven mana and four cards — strictly worse than printed, which is
// the one direction the catalog is allowed to err in but a silent
// wrong answer all the same.
//
// The counters land only when the escape cost was paid. The same
// creature reanimated, blinked or hard-cast enters with none,
// because the clause hangs off the cost rather than off the card.
func EscapeWithCounters(cost string, n, counters int) game.AlternativeCost {
	ac := Escape(cost, n)
	ac.EntersWithCounterName = "+1/+1"
	ac.EntersWithCounterCount = counters
	return ac
}

// SacrificeThisUnlessItEscaped is the Titan cycle's entry clause:
// "When ~ enters, sacrifice it unless it escaped." Phlage, Uro and
// Kroxa all print it word for word, and it is the clause #653 exists
// for — the permanent has to remember how the spell that became it
// was cast (CR 400.7d), and "escaped" is CR 702.138b.
//
// A constructor rather than three copies, because the body is subtle
// in two places that are easy to get wrong separately:
//
//   - it asks the SOURCE PERMANENT (ctx.Escaped), not the item being
//     resolved. By the time this trigger resolves the item on the
//     stack IS this trigger, and the spell that paid escape finished
//     two steps ago — so ctx.PaidAltCost, the reader an overloaded
//     Cyclonic Rift uses, answers the wrong question here.
//   - it checks the battlefield first. The trigger sat on the stack
//     and anybody could answer it; a Titan already bounced or exiled
//     is not there to sacrifice, and CR 608.2c says the ability does
//     as much as it can.
//
// It pairs with Escape on the same card but is deliberately separate
// from it: the sacrifice is a printed TRIGGERED ABILITY, not part of
// the cost, and a Titan put onto the battlefield without being cast
// at all is sacrificed too.
func SacrificeThisUnlessItEscaped(cardName string) game.TriggeredAbility {
	return WhenThisEnters(cardName+" — sacrifice it unless it escaped", Do(SacrificeThisUnlessItEscapedStep{}))
}

// numberWord spells a small count the way an oracle line does —
// "five other cards", not "5 other cards". Falls back to digits past
// the range any printed escape cost uses.
func NumberWord(n int) string {
	words := []string{"zero", "one", "two", "three", "four", "five",
		"six", "seven", "eight", "nine", "ten"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return strconv.Itoa(n)
}

// Warp is "Warp {cost} (You may cast this card from your hand for
// its warp cost. Exile this creature at the beginning of the next
// end step, then you may cast it from exile on a later turn.)" —
// CR 702.185, and the fix for #324.
//
// Bound to the hand, as the text says: a commander with warp (Haliya,
// Guided by Light) can't be warped from the command zone.
//
// Unlike flashback, warp is paid from HAND: it is a discount now in
// exchange for the real card later, which is why it needs no
// CastableZones declaration. The later cast is an ordinary cast from
// exile for the printed mana cost, riding the same
// CastPermission impulse exile and airbend already use — so
// the client's existing exile button renders it with no new code.
//
// The constructor bundles the exile clause for the same reason
// Evoke bundles its sacrifice: a card file that wrote
// `game.AlternativeCost{ManaCost: "{R}"}` by hand would ship a
// creature that costs one mana and stays on the battlefield forever,
// which is not a discount but a strictly better card.
func Warp(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:       "warp",
		Label:     "Warp " + cost,
		ManaCost:  cost,
		FromZone:  game.ZoneHand,
		WarpExile: true,
	}
}

// Spectacle is "Spectacle {cost} (You may cast this spell for its
// spectacle cost rather than its mana cost if an opponent lost life
// this turn.)" — CR 702.137a. Drill Bit (ADR 0116 pool B, #2078).
//
// The condition reads the turn tally Rakdos, Lord of Riots reads
// (opponentLifeLostThisTurn): life LOST this turn, not a lower life
// total, so an opponent who lost 1 and gained 2 still counts, and so
// does one who lost life and then left the game (the rulings). Checked
// at announce and in the view, like every conditional offer, and never
// again once the spell is on the stack.
func Spectacle(cost string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:      "spectacle",
		Label:    "Spectacle " + cost,
		ManaCost: cost,
		Condition: func(g *game.Game, controller uuid.UUID) bool {
			return OpponentLifeLostThisTurn(g, controller) > 0
		},
	}
}

// --- S28: the free-spell family ----------------------------------
//
// Four more shapes of "rather than pay this spell's mana cost", all
// on the same AlternativeCost the S22 keywords ride. What they add is
// a CONDITION ("if you control a commander") and NON-MANA components
// (pitch a card, pay life, bounce a land) — which is why they are
// constructors here rather than a parallel mechanism: the announce
// gate, the target rewrite, the wire key and the view projection all
// already exist, and none of them needed to learn a new word.

// FreeIfYouControlCommander is the Commander Legends free-spell
// cycle's clause: "If you control a commander, you may cast this
// spell without paying its mana cost." Fierce Guardianship, Deadly
// Rollick, Deflecting Swat and their three siblings.
//
// The condition is checked in the view as well as at announce, so a
// player with no commander on the battlefield is never shown the
// offer rather than being shown one the server would reject.
//
// "You control a commander" means a commander PERMANENT you control,
// which is not the same as owning one: a commander in the command
// zone does not count, and a commander you have stolen does.
func FreeIfYouControlCommander(label string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:       "free",
		Label:     label,
		ManaCost:  "",
		Condition: ControlsACommander,
	}
}

// controlsACommander is the cycle's condition: the caster controls at
// least one permanent that is somebody's commander.
func ControlsACommander(g *game.Game, controller uuid.UUID) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.CommanderForEffect() && c.Controller == controller {
			return true
		}
	}
	return false
}

// Pitch is the Force of Will clause: "You may pay N life and exile a
// <spec> card from your hand rather than pay this spell's mana cost."
//
// Both halves are COSTS and both are validated before either is paid,
// so a player at 1 life with no blue card gets a rejected cast rather
// than a dead player and a spell still in hand. The exile happens with
// the spell already on the stack (CR 601.2a before 601.2h), which is
// why a countered Force of Will still costs you the pitched card —
// the part a resolution-time implementation would get backwards.
func Pitch(label string, life int, from *game.TargetSpec, payLabel string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:           "pitch",
		Label:         label,
		ManaCost:      "",
		Life:          life,
		ExileFromHand: from,
		PayLabel:      payLabel,
	}
}

// EvokePitch is evoke with a card, not mana: "Evoke—Exile a white
// card from your hand" (Solitude and the rest of the Modern Horizons
// 2 incarnation cycle).
//
// Evoke() with a mana cost and this share a key, and deliberately: it
// is the same keyword, and a card offers one or the other, never
// both. What it keeps from Evoke() is the half a card file would
// forget — SacrificeOnEntry, the triggered ability that makes the
// creature enter, fire its ETB and only then die (CR 702.74a). Without
// it Solitude would be a five-mana Swords to Plowshares that stays on
// the battlefield.
func EvokePitch(from *game.TargetSpec, payLabel string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:              "evoke",
		Label:            "Evoke—Exile " + payLabel,
		ManaCost:         "",
		ExileFromHand:    from,
		PayLabel:         payLabel,
		SacrificeOnEntry: true,
	}
}

// PayLifeInstead is Snuff Out's clause: "If you control a Swamp, you
// may pay 4 life rather than pay this spell's mana cost."
//
// `condition` may be nil for an unconditional version; Snuff Out's is
// the Swamp check.
func PayLifeInstead(label string, life int, condition func(g *game.Game, controller uuid.UUID) bool) game.AlternativeCost {
	return game.AlternativeCost{
		Key:       "pay_life",
		Label:     label,
		ManaCost:  "",
		Life:      life,
		Condition: condition,
	}
}

// ReturnInstead is Daze's clause: "You may return an Island you
// control to its owner's hand rather than pay this spell's mana
// cost."
//
// The bounce is a cost, so it happens at announce with the Daze
// already on the stack — the Island is back in hand before the spell
// Daze is answering has resolved, and before its controller decides
// whether to pay the {1}.
//
// The count is `from`'s Min == Max (#5837), one for Daze. Gush's
// "return two Islands you control to their owner's hand" is
//
//	ReturnInstead(label, PermanentYouControl("two Islands you control",
//		HasSubtype("Island")).WithCount(2, 2), "two Islands you control")
//
// and the caster names exactly two; Register refuses any other range.
func ReturnInstead(label string, from *game.TargetSpec, payLabel string) game.AlternativeCost {
	return game.AlternativeCost{
		Key:          "return",
		Label:        label,
		ManaCost:     "",
		ReturnToHand: from,
		PayLabel:     payLabel,
	}
}

// ControlsA builds a "if you control a <subtype>" condition — Snuff
// Out's Swamp. Reads effective subtypes, so a land animated or
// type-changed into a Swamp counts.
func ControlsA(subtype string) func(g *game.Game, controller uuid.UUID) bool {
	return func(g *game.Game, controller uuid.UUID) bool {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == controller && CardHasSubtype(c, subtype) {
				return true
			}
		}
		return false
	}
}

// AnOpponentControlsAAndYouControlA builds the Nemesis free-spell
// cycle's condition: "If an opponent controls a <theirs> and you
// control a <yours>" (Sivvi's Ruse's Mountain and Plains). An
// OPPONENT, not any player, so your own <theirs> does not count; both
// halves read effective subtypes.
func AnOpponentControlsAAndYouControlA(theirs, yours string) func(g *game.Game, controller uuid.UUID) bool {
	return func(g *game.Game, controller uuid.UUID) bool {
		opponents, you := false, false
		for _, c := range g.BattlefieldCardsForEffect() {
			mine := c.Controller == controller
			you = you || (mine && CardHasSubtype(c, yours))
			opponents = opponents || (c.Controller != uuid.Nil && g.IsOpponent(controller, c.Controller) && CardHasSubtype(c, theirs))
		}
		return opponents && you
	}
}

// FreeIfAnOpponentControlsAAndYouControlA is the whole clause the
// Mercadian Masques Legates print (#5619): "If an opponent controls a
// <theirs> and you control a <yours>, you may cast this spell without
// paying its mana cost." Sivvi's Ruse's and Submerge's alternative cost
// as a constructor, with AnOpponentControlsAAndYouControlA as the
// condition, judged as the spell is cast and in the view. The words are
// judged as given, so a caller passes printed land types.
func FreeIfAnOpponentControlsAAndYouControlA(theirs, yours string) game.AlternativeCost {
	return game.AlternativeCost{
		Key: "free",
		Label: "Cast without paying its mana cost (an opponent controls " +
			landTypeArticle(theirs) + " and you control " + landTypeArticle(yours) + ")",
		ManaCost:  "",
		Condition: AnOpponentControlsAAndYouControlA(theirs, yours),
	}
}
