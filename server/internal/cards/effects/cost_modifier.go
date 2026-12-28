package effects

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cost_modifier.go — S28: constructors for Spec.CostModifiers, the
// "spells cost {N} more / {N} less to cast" static (CR 601.2f). The
// engine half lives in game/cost_modifier.go; this file is the
// vocabulary a card file writes in.
//
// The shape to copy:
//
//	CostModifiers: []game.CostModifier{
//	    CostsMore(1, "Noncreature spells cost {1} more to cast.", NoncreatureSpell()),
//	    CostsLess(1, "Instant and sorcery spells you cast cost {1} less to cast.",
//	        YourSpell(), InstantOrSorcerySpell()),
//	},
//
// Predicates are ANDed, so a clause reads left to right in the order
// the oracle text says it: "instant and sorcery spells YOU cast" is
// YourSpell() plus InstantOrSorcerySpell(). An empty predicate list
// is "spells", full stop — Sphere of Resistance.
//
// Every constructor takes the printed clause as its label rather
// than generating one. A generated "costs {1} more" is right until
// two modifiers on the board disagree about which spells they touch,
// and then the event log says the same thing twice about different
// cards. Quoting the oracle text costs one string and makes the log
// readable.

// CostPredicate narrows a cost modifier to the spells its card
// actually names. Mirrors CardPredicate in targets.go, one type
// over: the subject is a cast rather than a permanent, so it reads a
// game.CostQuery instead of a game.Card.
//
// READ-ONLY and under the cast path's write lock — the same contract
// every predicate in the catalog has.
type CostPredicate func(q game.CostQuery) bool

// allOf ANDs a predicate list into the single hook the engine wants.
// Nil for an empty list, which the engine reads as "applies to every
// spell" — one fewer closure on the hot path for the commonest case.
func allOf(preds []CostPredicate) func(game.CostQuery) bool {
	if len(preds) == 0 {
		return nil
	}
	return func(q game.CostQuery) bool {
		for _, p := range preds {
			if p == nil || !p(q) {
				return false
			}
		}
		return true
	}
}

// CostsMore is "<matching> spells cost {n} more to cast" — Sphere of
// Resistance, Thalia, Thorn of Amethyst, Aura of Silence.
func CostsMore(n int, label string, when ...CostPredicate) game.CostModifier {
	return CostsMoreEach(func(game.CostQuery) int { return n }, label, when...)
}

// CostsMoreEach is CostsMore with an amount computed per cast —
// Damping Sphere's "{1} more for each other spell that player has
// cast this turn".
func CostsMoreEach(amount func(q game.CostQuery) int, label string, when ...CostPredicate) game.CostModifier {
	return game.CostModifier{
		Kind:      game.CostIncrease,
		Label:     label,
		AppliesTo: allOf(when),
		Amount:    amount,
	}
}

// CostsLess is "<matching> spells cost {n} less to cast" — Goblin
// Electromancer, Heartless Summoning.
//
// The reduction spends against GENERIC mana only and stops at zero;
// that rule lives in the engine (game.reduceGeneric) so no card file
// can get it wrong. A card that reduces a coloured requirement is not
// this: ActivationCostsLessMana is the one that does (Flying Drone's
// "{1}{U} less", #4707), by CR 118.7.
func CostsLess(n int, label string, when ...CostPredicate) game.CostModifier {
	return CostsLessEach(func(game.CostQuery) int { return n }, label, when...)
}

// CostsLessEach is CostsLess with an amount computed per cast —
// Animar's "{1} less for each +1/+1 counter on Animar".
func CostsLessEach(amount func(q game.CostQuery) int, label string, when ...CostPredicate) game.CostModifier {
	return game.CostModifier{
		Kind:      game.CostReduction,
		Label:     label,
		AppliesTo: allOf(when),
		Amount:    amount,
	}
}

// ReadsSpellX marks a modifier whose predicate or amount reads the X
// announced for the spell (CostModifier.ReadsX, #9406): Reidane's "with
// mana value 4 or greater", which an {X} spell can meet through its X (CR
// 202.3e).
func ReadsSpellX(m game.CostModifier) game.CostModifier {
	m.ReadsX = true
	return m
}

// DeclaresDiscount puts d beside a reduction of its controller's spells,
// for a bot that plans its turn around it (#7614, game.SpellDiscount):
//
//	DeclaresDiscount(CostsLess(1, "Artifact spells you cast cost {1} less to cast.",
//	    YourSpell(), ArtifactSpell()), game.SpellDiscount{Amount: 1, TypeWords: "Artifact"})
//
// Declare only a discount d says exactly, that the permanent gives every
// matching spell from the moment it is on the battlefield. One that also
// works from the command zone (Eminence) is already in the price. It
// panics at init on a shape the reader would misread.
func DeclaresDiscount(m game.CostModifier, d game.SpellDiscount) game.CostModifier {
	if m.Kind != game.CostReduction || m.Activations || d.Amount <= 0 || d.MinPower < 0 || len(d.Color) > 1 || (d.Colorless && d.Color != "") {
		panic(fmt.Sprintf("effects.DeclaresDiscount: %q is not a reduction of spells by a positive amount (#7614)", m.Label))
	}
	m.Discounts = d
	return m
}

// BuybackCostsLess is "Buyback costs cost {n} less" (Memory Crystal,
// #6206): a reduction of the BUYBACK component of everybody's spells
// (CR 702.27a, 118.8) and of nothing else.
//
// It leaves the spell's own cost exactly as printed (CR 118.8d: an
// additional cost is not the mana cost), so a spell cast without paying
// buyback is not discounted at all, and the reduction floors at the
// buyback cost's own generic mana — {2} less off a buyback {1} leaves
// {0} and takes nothing off the spell (CR 601.2f, 118.7a). A buyback
// cost that is not mana ("Buyback—Sacrifice a land", Constant Mists;
// "Buyback—Pay 4 life", Slaughter) has nothing for it to take.
//
// No predicates: every printed clause of this family names the keyword
// and nothing else, and which component it names is the key's job rather
// than a card file's.
func BuybackCostsLess(n int, label string) game.CostModifier {
	m := CostsLess(n, label)
	m.PricesOptionalCost = game.BuybackKey
	return m
}

// Eminence marks a cost modifier as working from the command zone as
// well as the battlefield — "Eminence — As long as <this> is in the
// command zone or on the battlefield, other Sphinx spells you cast cost
// {1} less to cast." (ADR 0140, The Ur-Sphinx):
//
//	CostModifiers: []game.CostModifier{
//	    Eminence(CostsLess(1, "Eminence — other Sphinx spells you cast cost {1} less to cast.",
//	        YourSpell(), OtherSpellOfCreatureType("Sphinx"))),
//	},
//
// A modifier without it does nothing from the command zone, which is
// the rule for every other static a commander prints (CR 113.6). With
// it, "you" is the player whose command zone the card is in, and the
// clause applies in no other zone.
func Eminence(m game.CostModifier) game.CostModifier {
	m.Eminence = true
	return m
}

// OtherSpellOfCreatureType passes on a spell of the named creature type
// that is not the modifier's own source — "other Sphinx spells you
// cast". The subtype is read off the spell as it sits on the stack,
// where HasSubtype answers true for every creature type on a changeling
// (CR 702.73a).
//
// The type is a word of the source's text (CR 612.2, #3984), read
// through the cost query's source.
func OtherSpellOfCreatureType(subtype string) CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Card.InstanceID != q.Source.InstanceID && q.Card.HasSubtype(q.Source.TextSubtype(subtype))
	}
}

// CostsAtLeast is a cost-SETTING effect: "each spell that would cost
// less than `n` mana to cast costs `n` mana to cast" (Trinisphere).
// The shortfall is made up in generic mana, so a {1}{B} spell under
// a three-floor costs {2}{B} rather than {3}.
//
// Applied after every increase and every reduction on the board,
// which is the only reading under which "would cost less than three"
// means anything.
func CostsAtLeast(n int, label string, when ...CostPredicate) game.CostModifier {
	return game.CostModifier{
		Kind:      game.CostFloor,
		Label:     label,
		AppliesTo: allOf(when),
		Amount:    func(game.CostQuery) int { return n },
	}
}

// --- abilities, not spells (#1184) -------------------------------

// ActivationCostsLess is "<matching> abilities cost {n} less to
// activate" — Boom Scholar. The activation twin of CostsLess, and
// the ONLY difference is which announcements it is shown: the
// Activations bit partitions the board's modifiers into the ones
// that price casts and the ones that price activations, so a Sphere
// of Resistance written as "spells" never silently starts taxing
// abilities. Everything else — the CR 601.2f order, the generic
// floor, the negative-amount refusal — is the same pass.
//
// Note the predicates below are ability predicates: an activation's
// q.Card is the SOURCE permanent rather than a spell, so a
// spell-shaped predicate (CreatureSpell, SpellManaValueAtLeast) means
// something different here and should not be reached for.
func ActivationCostsLess(n int, label string, when ...CostPredicate) game.CostModifier {
	return ActivationCostsLessEach(func(game.CostQuery) int { return n }, label, when...)
}

// ActivationCostsMore is "<matching> activated abilities cost {n} more
// to activate" — Skyseer's Chariot (#5382). The increase twin of
// ActivationCostsLess: an activation-scoped CostIncrease, added at
// CR 601.2f through CR 602.2b (and CR 605.3 for a mana ability, CR
// 606.4 for a loyalty ability's). Unlike a reduction it reaches a cost
// that prints no mana at all — a {T}-only ability, a sacrifice-only
// one, crew — which then owes the {n}: the engine's activation
// pricers run the pass for such a cost exactly when an increase like
// this one applies (game.AbilityChargesManaForEffect). Several stack,
// each adding its own {n}.
func ActivationCostsMore(n int, label string, when ...CostPredicate) game.CostModifier {
	m := CostsMore(n, label, when...)
	m.Activations = true
	return m
}

// OfASourceWithTheChosenNonlandName — "activated abilities of sources
// with the chosen name", for a permanent that chose "a nonland card
// name" as it entered (Skyseer's Chariot, #5382): the ability's source
// (q.Card) has a non-land face called what the modifier's own permanent
// (q.Source) chose, matched as Phyrexian Revoker matches it
// (nonlandFaceNamed, CR 201.2b). "Sources", so whoever controls the
// source and whatever zone it works from. No name chosen yet — the
// as-enters window, or a copy that entered some other way — names
// nothing and taxes nothing.
func OfASourceWithTheChosenNonlandName() CostPredicate {
	return func(q game.CostQuery) bool {
		named := strings.TrimSpace(q.Source.ChosenName)
		if named == "" || q.Ability == nil {
			return false
		}
		return NonlandFaceNamed(q.Card, named)
	}
}

// KeepsOneMana adds a reduction's one-mana floor: "This effect can't
// reduce the mana in that cost to less than one mana" (Training Grounds,
// S79, #302). Wrap a generic reduction:
//
//	KeepsOneMana(ActivationCostsLess(2, label, OfACreatureYouControl()))
//
// The engine applies it before the other reductions (the order CR
// 601.2f lets the player pick that leaves the least to pay), measures
// the total with increases and the announced {X} in it, and leaves a
// cost of one mana or less alone. Register refuses it on an increase, a
// floor, a reduction with a mana unit and an ability's own cost clause.
func KeepsOneMana(m game.CostModifier) game.CostModifier {
	m.KeepsOneMana = true
	return m
}

// OfACreatureYouControl — "activated abilities of creatures you
// control": the ability's source is a creature on the battlefield under
// the modifier's controller. An ability that works from another zone,
// such as cycling, is not one (the Training Grounds ruling).
func OfACreatureYouControl() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.FromZone == game.ZoneBattlefield &&
			q.Card.Controller == q.Source.Controller &&
			q.Card.IsCreature()
	}
}

// ActivationCostsLessEach is ActivationCostsLess with an amount computed
// per activation — Dragonkin Berserker's "Boast abilities you activate
// cost {1} less to activate for each Dragon you control" (#2697).
func ActivationCostsLessEach(amount func(q game.CostQuery) int, label string, when ...CostPredicate) game.CostModifier {
	m := CostsLessEach(amount, label, when...)
	m.Activations = true
	return m
}

// ActivationCostsLessIfItTargets is "<matching> abilities cost {n} less
// to activate if they target [a card that matches]" (#3779) — Professor
// Hojo's "that targets a creature you control". The activation twin of
// CostsLessIfItTargets: `match` is judged for the ACTIVATOR against the
// announced card targets as they stand when the cost is determined
// (CR 602.2b, 601.2c before 601.2f).
//
// Sets ReadsTargets, so the engine hands it the targets and the
// enumerator and the view price each legal target on its own.
func ActivationCostsLessIfItTargets(n int, label string, match CardPredicate, when ...CostPredicate) game.CostModifier {
	preds := append(append([]CostPredicate(nil), when...), ItTargets(match))
	m := ActivationCostsLess(n, label, preds...)
	m.ReadsTargets = true
	return m
}

// ActivationCostsLessMana is "This ability costs {1}{U} less to activate
// if <when>" (Flying Drone, #4707): ActivationCostsLess for a reduction
// that is not plain generic mana. `unit` is the mana taken off, spent
// by CR 118.7: each coloured symbol removes one mana of its colour from
// the cost, or one generic when the cost has none of it left, and the
// cost never goes below {0} (CR 601.2f). Panics at init on a string the
// parser rejects or one carrying {X}, a hybrid or a Phyrexian symbol,
// which no printed reduction does here.
func ActivationCostsLessMana(unit string, label string, when ...CostPredicate) game.CostModifier {
	u, err := game.ParseCost(unit)
	if err != nil || u.XSlots > 0 || u.ManaValue() == 0 {
		panic(fmt.Sprintf("effects.ActivationCostsLessMana: %q is not a fixed mana amount (%v)", unit, err))
	}
	m := ActivationCostsLess(1, label, when...)
	m.Unit = &u
	return m
}

// AnotherFlierEnteredUnderYourControlThisTurn passes while a creature other
// than the modifier's source entered the battlefield under the activator's
// control this turn having flying as it entered (#4707, Flying Drone's
// "another creature with flying entered the battlefield under your control
// this turn"). Reads TurnTally.EnteredFliers, written at each entry.
func AnotherFlierEnteredUnderYourControlThisTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game != nil && q.Game.EnteredFlierUnderThisTurn(q.Controller, q.Source.InstanceID)
	}
}

// ActivatedDuringYourTurn passes when the activator is the active
// player — "...you activate during your turn".
func ActivatedDuringYourTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game != nil && IsYourTurn(q.Game, q.Controller)
	}
}

// CastDuringAnotherPlayersTurn passes when the spell's controller is not
// the active player — Defense Grid's "except during its controller's
// turn" (#5623). "Its controller" is the caster, not the modifier
// source's controller.
func CastDuringAnotherPlayersTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game != nil && !IsYourTurn(q.Game, q.Controller)
	}
}

// TheFirstOwnCreatureTargetingActivationThisTurn passes while the
// activator has not yet made an activation this turn that targeted a
// creature they control (#3779) — "the FIRST activated ability you
// activate ... that targets a creature you control". Reads
// Game.OwnCreatureTargetedActivationsThisTurn, written when an
// activation is announced, so a refused activation never uses up the
// discount and a countered one does (it was activated).
//
// Pair it with ActivationCostsLessIfItTargets: the record says what the
// turn has already done, the target predicate says whether THIS
// activation is one of those.
func TheFirstOwnCreatureTargetingActivationThisTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game != nil && q.Game.OwnCreatureTargetedActivationsThisTurn(q.Controller) == 0
	}
}

// ChannelDiscountPerLegendaryCreature is the Kamigawa: Neon Dynasty
// channel lands' "This ability costs {1} less to activate for each
// legendary creature you control" (Boseiju, Otawara, Takenuma, …).
// Declared on the channel ability's own CostModifiers (#1296), so it
// prices from the HAND, where the ability functions — the board scan
// a Spec.CostModifiers entry gets would never see a card in hand.
//
// "You" is the activator (q.Controller): a channel land is activated
// by its owner (CR 108.4), who is the player whose legends count.
func ChannelDiscountPerLegendaryCreature() game.CostModifier {
	return CostsLessEach(PermanentsYouControl(And(Creature(), Legendary())),
		"This ability costs {1} less to activate for each legendary creature you control.")
}

// AnEquipAbilityCost — the ability being priced is a CR 702.6 equip
// ability (#3778). Reads the keyword bit, never the label.
//
// AnExhaustAbilityCost is its exhaust twin.
func AnEquipAbilityCost() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Ability != nil && q.Ability.Equip
	}
}

// YouActivate — "abilities YOU activate": the activator is the
// modifier source's controller. An activation's q.Controller is the
// player activating, not the controller of the ability's source.
func YouActivate() CostPredicate {
	return func(q game.CostQuery) bool { return q.Controller == q.Source.Controller }
}

// ThatTargetThisPermanent — "… that target this creature": one of the
// announced targets (CR 601.2c, read at 601.2f) is the modifier's own
// source. Reads q.Targets, so the modifier it is in must set
// ReadsTargets; EquipAbilitiesThatTargetThisCostLess does.
func ThatTargetThisPermanent() CostPredicate {
	return func(q game.CostQuery) bool {
		for _, t := range q.Targets {
			if t.Kind == game.TargetCard && t.ID == q.Source.InstanceID {
				return true
			}
		}
		return false
	}
}

// EquipAbilitiesYouActivateCostLess is "Equip abilities you activate
// cost {n} less to activate" (Bureau Headmaster, #3778).
func EquipAbilitiesYouActivateCostLess(n int, label string) game.CostModifier {
	return ActivationCostsLess(n, label, AnEquipAbilityCost(), YouActivate())
}

// EquipAbilitiesThatTargetThisCostLess is "Equip abilities you
// activate that target this creature cost {n} less to activate"
// (Helitrooper, Dwarven Mauler, Fervent Champion; #3778). Before a
// target is chosen it prices nothing off, which is why it declares
// ReadsTargets: the enumerator and the view then price each target on
// its own.
func EquipAbilitiesThatTargetThisCostLess(n int, label string) game.CostModifier {
	m := ActivationCostsLess(n, label, AnEquipAbilityCost(), YouActivate(), ThatTargetThisPermanent())
	m.ReadsTargets = true
	return m
}

// AnExhaustAbilityCost — the ability being priced prints the exhaust
// keyword (#1181). Reads the bit off the query rather than the
// ability's label, for the same reason the trigger predicate does:
// the bit is the declaration and the label is prose.
func AnExhaustAbilityCost() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Ability != nil && q.Ability.Exhaust
	}
}

// OfAnotherPermanentYouControl — "abilities of OTHER permanents you
// control". Two clauses in one predicate because the card prints them
// as one phrase: the source of the ability is controlled by the
// modifier's controller, and it is not the modifier's own permanent.
//
// The "other" half is the one that matters on the board: Boom Scholar
// prints an exhaust ability of its own, and discounting that too
// would be a cheaper card than the one in the pack.
func OfAnotherPermanentYouControl() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Card.Controller == q.Source.Controller &&
			q.Card.InstanceID != q.Source.InstanceID
	}
}

// --- special actions, not spells or abilities (#1319) -------------

// SpecialActionCostsLess is "<matching> [special action] costs {n}
// less" — Ranar the Ever-Watchful's "The first card you foretell each
// turn costs {0} to foretell." The special-action twin of
// ActivationCostsLess, one door further: the SpecialActions bit
// partitions the board's modifiers a third way, so a card written for
// spells or for activated abilities can never reach a CR 116.2 action,
// and vice versa.
//
// Note the predicates below read q.SpecialAction, not q.Card as a
// spell or q.Ability as an activation: a spell-shaped or
// ability-shaped predicate means nothing here and should not be
// reached for.
func SpecialActionCostsLess(n int, label string, when ...CostPredicate) game.CostModifier {
	m := CostsLessEach(func(game.CostQuery) int { return n }, label, when...)
	m.SpecialActions = true
	return m
}

// SpecialActionCostsMore is "<matching> [special action] costs {n}
// more" — Exiled Doomsayer's "All morph costs cost {2} more" (#5844).
// The increase twin of SpecialActionCostsLess, on the same partition:
// a special-action-scoped CostIncrease, added before any reduction
// comes off (CR 601.2f), so a SpecialActionCostsLess on the same action
// spends against the raised generic. Unlike a reduction it reaches a cost that prints
// no mana, which then owes the {n} (game.SpecialActionChargesManaForEffect).
// Several stack, each adding its own {n}.
func SpecialActionCostsMore(n int, label string, when ...CostPredicate) game.CostModifier {
	m := CostsMore(n, label, when...)
	m.SpecialActions = true
	return m
}

// AMorphCost passes when the special action being priced pays a MORPH
// COST: turning a permanent face up by its morph route (CR 702.37e, and
// CR 701.40c for a manifested card with morph). A megamorph cost is a
// morph cost (CR 702.37b), so it passes too. A disguise cost, and a
// manifested or cloaked card's mana cost, are the same kind of special
// action by another route and do not; nor does the {3} of casting a card
// face down, which is a spell's cost and never reaches a special-action
// modifier at all.
func AMorphCost() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.SpecialAction != nil && q.SpecialAction.Kind == game.SpecialActionTurnFaceUp &&
			q.SpecialAction.Route == game.TurnFaceUpByMorph
	}
}

// ASpecialActionOfKind passes when the special action being priced is
// exactly `kind` — "the first card you foretell" names foretell and
// not suspend or turn_face_up, even from the same permanent.
func ASpecialActionOfKind(kind game.SpecialActionKind) CostPredicate {
	return func(q game.CostQuery) bool {
		return q.SpecialAction != nil && q.SpecialAction.Kind == kind
	}
}

// TheFirstOneThisTurn passes when the controller taking the special
// action hasn't foretold anything yet this turn — Ranar's "the FIRST
// card you foretell each turn". Reads Game.ForetoldThisTurn, which
// SpecialActionManaCostForEffect's caller (PerformSpecialAction) bumps
// only once the card has actually landed in exile, so a refused or
// paused foretell never counts as the one that used up the discount.
func TheFirstOneThisTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game != nil && q.Game.ForetoldCountThisTurn(q.Controller) == 0
	}
}

// --- who cast it -------------------------------------------------

// YourSpell passes on a spell cast by the modifier source's own
// controller — the "you" in "spells YOU cast cost {1} less".
func YourSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Controller == q.Source.Controller }
}

// OpponentsSpell passes on a spell an opponent casts — "artifact
// and enchantment spells your OPPONENTS cast cost {2} more"
// (Aura of Silence).
//
// A teammate's spell is not one (CR 102.3), and a modifier source with
// no controller (a fixture, a token mid-construction) matches nobody
// rather than everybody.
func OpponentsSpell() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Source.Controller != ZeroUUID && q.Game.IsOpponent(q.Source.Controller, q.Controller)
	}
}

// TargetsYouOrYourPermanent passes when one of the spell's announced
// targets is the modifier source's controller, or a permanent that
// controller controls — Monastery Siege's Dragons mode, "Spells your
// opponents cast that target you or a permanent you control cost {2}
// more to cast."
//
// A TARGET-READING predicate: the constructor that pairs it with
// CostsMore must set the resulting modifier's ReadsTargets itself
// (unlike CostsLessIfItTargets in self_cost_modifier.go, plain
// CostsMore has no target-reading variant of its own, because
// "opponents' spells that target you" is the first printed clause of
// its shape).
func TargetsYouOrYourPermanent() CostPredicate {
	return func(q game.CostQuery) bool {
		for _, t := range q.Targets {
			switch t.Kind {
			case game.TargetPlayer:
				if t.ID == q.Source.Controller {
					return true
				}
			case game.TargetCard:
				if _, ok := TargetedPermanentYouControl(q, t); ok {
					return true
				}
			}
		}
		return false
	}
}

// TargetedPermanentYouControl is the permanent the announced target `t`
// names, when the modifier source's controller controls it. A tax's "a
// permanent you control" or "a Merfolk you control" names no zone and
// says neither "card" nor "spell", so it means a permanent on the
// battlefield (CR 109.2): a spell of yours on the stack (a Counterspell's
// target) and a card in your graveyard are not one, though each has you
// as its Controller (#8892). A tax that prints "spell" or "card" must not
// use it.
func TargetedPermanentYouControl(q game.CostQuery, t game.TargetRef) (game.Card, bool) {
	if q.Game == nil || t.Kind != game.TargetCard || !OnBattlefield(q.Game, t.ID) {
		return game.Card{}, false
	}
	c, ok := q.Game.LookupCardForEffect(t.ID)
	if !ok || c.Controller != q.Source.Controller {
		return game.Card{}, false
	}
	return c, true
}

// CastFromGraveyardOrExile passes on a spell being cast from a
// graveyard or from exile — "spells your opponents cast from
// graveyards or from exile cost {2} more" (Aven Interrupter). Reads
// the zone the cast is coming FROM, so flashback, escape, a warped
// card's recast, an airbent card and a plotted card are all taxed, and
// the command zone and the hand are not.
func CastFromGraveyardOrExile() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.FromZone == game.ZoneGraveyard || q.FromZone == game.ZoneExile
	}
}

// CastFromGraveyard passes on a spell being cast from a graveyard —
// "spells you cast from your graveyard cost {2} less to cast"
// (Emet-Selch of the Third Seat). Reads the zone the cast is coming
// FROM, so a flashed-back, escaped, Snapcaster'd or Emet-granted cast is
// matched and a hand or exile cast is not. Pair it with YourSpell() for
// "you cast".
func CastFromGraveyard() CostPredicate {
	return func(q game.CostQuery) bool { return q.FromZone == game.ZoneGraveyard }
}

// --- what kind of spell ------------------------------------------

// CreatureSpell passes on a creature spell.
func CreatureSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.IsCreature() }
}

// NoncreatureSpell passes on anything that is not a creature spell —
// Thalia, Thorn of Amethyst. A land is never a spell and never
// reaches this predicate: playing one is a special action (CR
// 116.2a) and the cast path returns before pricing.
func NoncreatureSpell() CostPredicate {
	return func(q game.CostQuery) bool { return !q.Card.IsCreature() }
}

// SpellOfTheSourcesChosenType passes on a spell whose subtypes carry
// the creature type the MODIFIER'S SOURCE named as it entered (CR
// 614.12) — Herald's Horn's "creature spells you cast of the chosen
// type", Urza's Incubator's, Stoneforge Acolyte's.
//
// It reads q.Source.NamedTribe, not a printed list, so two copies
// naming different types each discount their own. A source with no
// type named yet matches nothing: an empty tribe read as "every
// spell" would make the artifact a Semblance Anvil the moment it
// entered, which is the dangerous direction.
//
// The spell's subtypes are printed characteristics (the layer engine
// does not recompute a card on the stack), and HasSubtype answers
// true for every creature type on a changeling, which is the printed
// ruling.
func SpellOfTheSourcesChosenType() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Source.NamedTribe != "" && q.Card.HasSubtype(q.Source.NamedTribe)
	}
}

// InstantOrSorcerySpell passes on an instant or sorcery — Goblin
// Electromancer.
func InstantOrSorcerySpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.IsInstant() || q.Card.IsSorcery() }
}

// ArtifactOrEnchantmentSpell passes on an artifact or enchantment
// spell — Aura of Silence.
func ArtifactOrEnchantmentSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.IsArtifact() || q.Card.IsEnchantment() }
}

// ArtifactSpell passes on an artifact spell — Foundry Inspector,
// Semblance Anvil.
func ArtifactSpell() CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.IsArtifact() }
}

// ColoredSpell passes on a spell that IS the given colour — "BLUE
// spells you cast cost {1} less to cast" (The Water Crystal). `color`
// is a single-letter code, "W" / "U" / "B" / "R" / "G", the spelling
// game.Card.HasColor takes.
//
// Colour is read off the spell as it stands at announce, through
// EffectiveColors, so a layer-5 colour change is honoured and a
// multicolour spell is every colour it is: a {U}{R} spell is a blue
// spell and a red one, and each discount that names one applies.
//
// The colour is a word of the source's text, so it is read through it
// (CR 612.2): The Water Crystal under a Sleight of Mind that made its
// "blue" "red" discounts red spells.
func ColoredSpell(color string) CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.HasColor(q.Source.TextColor(color)) }
}

// SpellManaValueAtLeast passes when the mana value of the spell
// being cast is at least n. It reads the mana cost, not the price:
// mana value is the total mana in the MANA COST (CR 202.3), and a cost
// modifier changes only the total cost the player pays (CR 601.2f),
// never the mana cost, so a Goblin Electromancer can't drop a spell
// below n. {X} counts as the announced value (CR 202.3e). By the time the
// total cost is locked in, the spell is on the stack with X chosen
// (CR 601.2b, 601.2f). Wrap the modifier that uses it in ReadsSpellX, or
// the engine hides the X and an {X} spell reads as X = 0.
func SpellManaValueAtLeast(n int) CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.ManaValueWithX(q.XValue) >= n }
}

// --- the source's own state --------------------------------------

// SourceUntapped passes while the permanent contributing the
// modifier is untapped — Trinisphere's "as long as this artifact is
// untapped".
//
// An ordinary predicate rather than engine machinery because the
// modifier pass reads the source's live battlefield state on every
// cast; there is nothing to invalidate and nothing to recompute.
func SourceUntapped() CostPredicate {
	return func(q game.CostQuery) bool { return !q.Source.Tapped }
}

// --- counting ----------------------------------------------------

// CountersOnSource counts the named counters on the modifier's own
// source — Animar's "+1/+1 counter on Animar". Use it as the amount
// hook of CostsLessEach.
func CountersOnSource(kind string) func(q game.CostQuery) int {
	return func(q game.CostQuery) int { return q.Source.Counters[kind] }
}

// OtherSpellsCastThisTurn counts the spells the CASTER has already
// cast this turn — Damping Sphere's "for each OTHER spell that
// player has cast this turn".
//
// "Other" comes free: the per-turn tally is bumped after the spell
// reaches the stack, and cost modifiers are priced before that, so
// the count this reads already excludes the spell being priced.
func OtherSpellsCastThisTurn() func(q game.CostQuery) int {
	return func(q game.CostQuery) int {
		if q.Game == nil {
			return 0
		}
		return q.Game.SpellsCastThisTurn[q.Controller].Total
	}
}

// SpellWithKeyword passes on a spell that has `kw` as it sits on the
// stack — "creature spells WITH FLYING you cast cost {1} less"
// (Warden of Evos Isle), and the discount half of every tribal or
// keyword lord that prices rather than pumps.
//
// Reads the keyword off the spell rather than off a battlefield
// permanent, which is the whole point: game.HasKeyword falls back to
// the card's own Keywords and then to CatalogPrintedKeywords for an
// object that is not on the battlefield, and a spell being priced is
// on the stack. A creature that only GAINS the keyword once it
// resolves is not discounted, which is what CR 601.2f says — the cost
// is locked in from the spell as it exists while it is being cast.
func SpellWithKeyword(kw string) CostPredicate {
	return func(q game.CostQuery) bool { return game.HasKeyword(&q.Card, kw) }
}

// NoArtifactSpellCastYetThisTurn passes while the CASTER has cast no
// artifact spell this turn. With ArtifactSpell() it is "the first
// artifact spell you cast each turn" (Artificer Class).
//
// It reads the per-turn tally, so an artifact spell cast before the
// modifier's source arrived still counts: that spell was the first
// one, and nothing later in the turn is. The spell being priced is not
// in the tally yet (OtherSpellsCastThisTurn says why), so "no artifact
// spell so far" means "this one is the first".
func NoArtifactSpellCastYetThisTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Game == nil || q.Game.CastTallyFor(q.Controller).Artifact == 0
	}
}

// NoCreatureSpellCastYetThisTurn passes while the CASTER has cast no
// creature spell this turn. With CreatureSpell() it is "the first
// creature spell you cast each turn" (Shadow in the Warp, Radagast of
// Rhosgobel).
//
// The tally is bumped after a spell is priced (OtherSpellsCastThisTurn
// says why), so no creature spell so far means this one is the first.
func NoCreatureSpellCastYetThisTurn() CostPredicate {
	return func(q game.CostQuery) bool {
		if q.Game == nil {
			return false
		}
		t := q.Game.CastTallyFor(q.Controller)
		return t.Total-t.Noncreature == 0
	}
}

// ArtifactInstantOrSorcerySpell passes on an artifact, instant or
// sorcery spell — Urza, Lord Protector.
func ArtifactInstantOrSorcerySpell() CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Card.IsArtifact() || q.Card.IsInstant() || q.Card.IsSorcery()
	}
}

// SpellOfCreatureType passes on a spell of the named creature type,
// the source's own included — Undead Warchief's "Zombie spells you
// cast". OtherSpellOfCreatureType is the "other" form. The subtype is
// read off the spell as it sits on the stack, so a changeling counts
// (CR 702.73a) and so does a kindred spell of the type (CR 308.3).
//
// The type is a word of the source's text (CR 612.2, #3984), read
// through the cost query's source.
func SpellOfCreatureType(subtype string) CostPredicate {
	return func(q game.CostQuery) bool { return q.Card.HasSubtype(q.Source.TextSubtype(subtype)) }
}

// SpellOfEitherCreatureType is "<A> spells and <B> spells you cast" (Gagh
// Slinger, Ballyrush Banneret): a spell with either creature type. One
// predicate for both, so a spell with both types is one spell and is
// discounted once. Both types are words of the source's text (CR 612.2),
// and a changeling spell has both.
func SpellOfEitherCreatureType(a, b string) CostPredicate {
	return func(q game.CostQuery) bool {
		return q.Card.HasSubtype(q.Source.TextSubtype(a)) || q.Card.HasSubtype(q.Source.TextSubtype(b))
	}
}
