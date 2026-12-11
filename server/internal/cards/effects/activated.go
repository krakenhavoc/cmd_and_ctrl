package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// activated.go — S21 sub-PR 2: cost constructors for
// Spec.Activated, so a card file reads like its oracle text:
//
//	Cost: SacrificeACreature(),      // "Sacrifice a creature:"
//	Cost: TapCost(),                 // "{T}:"
//	Cost: SacrificeThis(),           // "Sacrifice this permanent:"
//	Cost: ManaCost("{1}{B}"),        // "{1}{B}:"
//
// Costs compose with Plus for the multi-part case ("{2}, {T}:").

// TapCost is "{T}" — the source must be untapped, and a creature
// source must be free of summoning sickness (CR 302.6).
func TapCost() game.AbilityCost { return game.AbilityCost{Tap: true} }

// SacrificeThis sacrifices the source as the cost.
func SacrificeThis() game.AbilityCost { return game.AbilityCost{SacrificeSelf: true} }

// SacrificeACreature is the sac-outlet cost: "Sacrifice a
// creature". The source itself qualifies when it's a creature —
// Carrion Feeder really can eat itself.
func SacrificeACreature() game.AbilityCost {
	return game.AbilityCost{SacrificeOther: SacrificeSpec("a creature", Creature())}
}

// SacrificeAPermanent is "Sacrifice a permanent" (Altar of
// Dementia's broader cousin).
func SacrificeAPermanent() game.AbilityCost {
	return game.AbilityCost{SacrificeOther: SacrificeSpec("a permanent")}
}

// SacrificeN is "Sacrifice N <permanents>" — "Sacrifice two
// artifacts" (Sai, Master Thopterist) is
//
//	SacrificeN(2, "two artifacts", Artifact())
//
// and "Sacrifice three Foods" (Samwise Gamgee) is
// SacrificeN(3, "three Foods", HasSubtype("Food")). The label is the
// clause as printed, without the verb; the client shows it in the
// picker.
//
// The count lives on the clause (Min == Max == n, #747), not in a
// separate field, so Plus cannot drop it. The activator names exactly
// n distinct permanents they control, and all of them leave as one
// simultaneous exit. "Sacrifice two OTHER creatures" adds a predicate
// that excludes the source (Priest of Forgotten Gods). A mana ability
// takes SacrificeN(...).SacrificeOther, the way it takes
// SacrificeACreature().SacrificeOther.
//
// The VARIABLE counts are SacrificeOneOrMore and SacrificeX below
// (#1213); this constructor is the fixed one and Register refuses a
// count below one here.
func SacrificeN(n int, label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{SacrificeOther: SacrificeSpec(label, preds...).WithCount(n, n)}
}

// SacrificeNDifferent is SacrificeN with a rule over the set: no two of
// the n permanents may share the key d reads (#3940). Transmutation
// Font's "Sacrifice three artifact tokens with different names" is
//
//	SacrificeNDifferent(3, "three artifact tokens with different names",
//	    EachDifferentName(), Artifact(), IsTokenPredicate())
//
// It is the target clause's set rule (TargetSpec.Different) on a
// sacrifice clause. A cost reads it strictly (CR 201.2b): a permanent
// with no name can't pay it at all. Register allows it on an activated
// ability's cost only, at a count of two or more.
func SacrificeNDifferent(n int, label string, d *game.TargetDifference, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{SacrificeOther: SacrificeSpec(label, preds...).WithCount(n, n).EachDifferent(d)}
}

// Another is the printed word "another" / "other" on a clause: the
// object the ability belongs to is not an eligible pick. It compares
// OBJECTS (game.TargetSpec.ExcludeSource, CR 109.1), so a second card
// with the same name or a token copy of the source stays eligible —
// which is exactly what the by-name exclusion it replaces could not say.
//
//	Targets: Another(TargetCreature("another target creature you control", YouControl()))
//
// Wrap the whole clause, and leave "another" out of the predicates.
func Another(spec *game.TargetSpec) *game.TargetSpec {
	spec.ExcludeSource = true
	return spec
}

// SacrificeAnotherN is SacrificeN for "Sacrifice another <permanent>":
// the source itself is not a legal payment (a second permanent with the
// same name is).
func SacrificeAnotherN(n int, label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{SacrificeOther: Another(SacrificeSpec(label, preds...)).WithCount(n, n)}
}

// SacrificeEach is "Sacrifice <one of each kind>" — Jarad, Golgari
// Lich Lord's "Sacrifice a Swamp and a Forest" is
//
//	SacrificeEach("a Swamp and a Forest",
//	    SacrificeSubtype("a Swamp", "Swamp"),
//	    SacrificeSubtype("a Forest", "Forest"))
//
// The activator names one permanent per kind, all distinct, and every
// kind must be filled by its own pick: two Swamps are not a Swamp and a
// Forest, and a Swamp Forest can fill one kind but not both (#2526).
// The count is the number of kinds. The clause's own predicate is the
// union of the kinds, so the per-permanent candidate walks (the
// validator, the legal enumerator, the protocol view) list every
// permanent that could fill any kind, and game.TargetSpec.EachOf is
// what judges the set.
//
// Needs at least two kinds: one kind is SacrificeN(1, …). The label is
// the clause as printed, without the verb. Kinds are data (a subtype or
// a card type), not predicates; a rule over something else about the
// picks ("different names") is not this.
func SacrificeEach(label string, kinds ...game.SacrificeKind) game.AbilityCost {
	return game.AbilityCost{SacrificeOther: sacrificeEachSpec(label, kinds...)}
}

// SacrificeSubtype is a kind of permanent by subtype — "a Swamp",
// "a Treasure". Any of the subtypes qualifies.
func SacrificeSubtype(label string, subtypes ...string) game.SacrificeKind {
	return game.SacrificeKind{Label: label, Subtypes: subtypes}
}

// SacrificeCardType is a kind of permanent by card type — "a creature",
// "a land". Types are lower-case, as Card.HasCardType reads them; any of
// them qualifies.
func SacrificeCardType(label string, cardTypes ...string) game.SacrificeKind {
	return game.SacrificeKind{Label: label, CardTypes: cardTypes}
}

// sacrificeEachSpec builds the clause SacrificeEach and the
// additional-cost form share: a head whose predicate is the union of the
// kinds, with the kinds as EachOf and the count their number.
func sacrificeEachSpec(label string, kinds ...game.SacrificeKind) *game.TargetSpec {
	spec := SacrificeSpec(label)
	spec.CardOK = func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool {
		return anyKindMatches(kinds, c)
	}
	spec.EachOf = append([]game.SacrificeKind(nil), kinds...)
	return spec.WithCount(len(kinds), len(kinds))
}

// anyKindMatches is a set rule's union predicate: whether c is of any of
// the kinds. Shared by the sacrifice clause (sacrificeEachSpec) and the
// discard alternative cost (DiscardEachInstead, ADR 0135 §2).
func anyKindMatches(kinds []game.SacrificeKind, c game.Card) bool {
	for _, k := range kinds {
		if k.Matches(c) {
			return true
		}
	}
	return false
}

// SacrificeOneOrMore is "Sacrifice one or more <permanents>" —
// Radiant Lotus's "{T}, Sacrifice one or more artifacts" is
//
//	SacrificeOneOrMore("one or more artifacts", Artifact())
//
// The activator names how many at announce (CR 602.2b); the floor is
// one and there is no printed ceiling, so the board is the only
// bound. The effect reads how many were paid back with
// ctx.Sacrificed(), never by counting the board — by resolution the
// permanents are in graveyards.
//
// Only an ACTIVATED or MANA ability may carry it. A cast's payment
// lists are walked in plan order and need a fixed width, so
// Register refuses a variable clause in AdditionalCost.
func SacrificeOneOrMore(label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{SacrificeOther: SacrificeSpec(label, preds...).WithCount(1, 0)}
}

// SacrificeX is "Sacrifice X <permanents>" — Grim Hireling's "{B},
// Sacrifice X Treasures" is
//
//	SacrificeX("X Treasures", HasSubtype("Treasure"))
//
// The count is the X announced with the activation (CR 602.2b), which
// the effect reads back with ctx.X() exactly as an {X} mana cost's is.
// The clause's own Min and Max are ignored, the way a CountFromX
// TARGET clause's are.
//
// It makes the ability demand an X even when the mana component has
// none — Grim Hireling prints {B} — so Register refuses a cost that
// ALSO puts {X} in its mana cost: one announced number cannot pay
// both. And it needs a stack item to carry the announcement, so
// Register refuses it on a mana ability (CR 605.3b) and on a cast's
// additional cost.
func SacrificeX(label string, preds ...CardPredicate) game.AbilityCost {
	spec := SacrificeSpec(label, preds...)
	spec.CountFromX = true
	return game.AbilityCost{SacrificeOther: spec}
}

// ManaCost is a printed mana component, "{1}{B}". An {X} in the
// string is a real variable cost — the activator announces a value
// for it at CR 602.2b and the effect reads it back with ctx.X() —
// so "{X}" and "{X}{X}" (Treasure Vault) both go here and nothing
// else needs declaring.
func ManaCost(cost string) game.AbilityCost { return game.AbilityCost{Mana: cost} }

// MinX is the floor the printed text puts on X: "X can't be 0"
// (Helm of Obedience) is MinX(1). Compose it onto the mana
// component — Plus(ManaCost("{X}"), TapCost(), MinX(1)).
//
// A floor is not the same as an unaffordable X. The engine refuses
// an announcement below it outright, and the enumerator never offers
// the ability at all when the activator cannot reach the floor —
// which is the difference between "Helm does nothing for {0}" and
// "Helm is not activatable right now", and only the second is the
// card.
func MinX(n int) game.AbilityCost { return game.AbilityCost{MinX: n} }

// PayLife is a life component (CR 119.4).
func PayLife(n int) game.AbilityCost { return game.AbilityCost{Life: n} }

// PayEnergy is "Pay N {E}" (CR 107.14, ADR 0129 §2): remove N energy
// counters from the activator. Compose it with the rest of the cost —
// Plus(TapCost(), PayEnergy(2)) is "{T}, Pay {E}{E}". Energy is never
// waived; only mana is.
func PayEnergy(n int) game.AbilityCost { return game.AbilityCost{Energy: n} }

// ExertThis is "Exert this creature" as a cost (ADR 0130 §4, CR
// 701.43a): the source won't untap during the activator's next untap
// step. Compose it with the rest — Plus(ManaCost("{W}"), TapCost(),
// ExertThis()) is Pride Sovereign's "{W}, {T}, Exert this creature".
// Always payable, again after an earlier exert this turn (CR 701.43b);
// a "whenever you exert a creature" payoff sees it.
func ExertThis() game.AbilityCost { return game.AbilityCost{Exert: true} }

// PayXEnergy is "Pay X {E}" (CR 107.3a): the activator announces X,
// which may not exceed their energy, and the effect reads it back with
// ctx.X() or item.X.
func PayXEnergy() game.AbilityCost { return game.AbilityCost{EnergyX: true} }

// PayXLife is "Pay X life": the announced X is the amount (AbilityCost.LifeX).
func PayXLife() game.AbilityCost { return game.AbilityCost{LifeX: true} }

// LoyaltyCost is a planeswalker's loyalty cost — the "+1", "[0]" or
// "−3" printed to the left of the ability. Positive adds counters,
// negative removes them, zero does neither and still spends the
// turn's activation (CR 606.3).
//
// Setting it is the whole declaration: the engine derives sorcery
// speed, once-per-turn, "must be a planeswalker you control" and
// CR 606.6 from the presence of the component, so a card file
// writes the cost and nothing else. ADR 0020 kept loyalty out of
// AbilityCost; ADR 0032 §7 reversed that — see the field comment on
// game.AbilityCost.Loyalty.
func LoyaltyCost(n int) game.AbilityCost { return game.AbilityCost{Loyalty: &n} }

// LoyaltyMinusX is the "−X" loyalty cost (#1944, CR 107.3a): the
// activator announces X, and the activation removes X loyalty counters,
// no more than the permanent has (CR 606.6). The effect reads the X
// back through Context.X(). Everything LoyaltyCost derives, this does
// too.
func LoyaltyMinusX() game.AbilityCost {
	zero := 0
	return game.AbilityCost{Loyalty: &zero, LoyaltyX: true}
}

// UnattachAnEquipment is "Unattach an Equipment from <this>" as a cost
// (#4799, game.AbilityCost.UnattachEquipment): the activator names one
// Equipment attached to the source, which stays on the battlefield
// unattached (CR 701.3d). Compose it with Plus. A divided amount reads
// the pick through DivideUnattachedManaValue.
func UnattachAnEquipment() game.AbilityCost {
	return game.AbilityCost{UnattachEquipment: 1}
}

// UnattachThisEquipment is "Unattach this Equipment" as a cost
// (game.AbilityCost.UnattachThis, Sunforger): the Equipment whose ability it
// is moves away from what it equips and stays on the battlefield (CR 701.3d).
// An Equipment attached to nothing can't pay it. Compose it with Plus.
func UnattachThisEquipment() game.AbilityCost {
	return game.AbilityCost{UnattachThis: true}
}

// UnattachTheGrantor is "Unattach <the Equipment that grants this ability>"
// as a cost: Toralf's Hammer's equipped creature has "{1}{R}, {T}, Unattach
// Toralf's Hammer: …". The ability is the creature's; this unattaches the
// Equipment whose grant the row is (game.AbilityCost.UnattachGrantor), which
// stays on the battlefield and must be attached. Only in an AbilityGrant
// bundle given to battlefield permanents, and never beside a component that
// picks permanents: Register refuses anything else. Compose it with Plus.
func UnattachTheGrantor() game.AbilityCost { return game.AbilityCost{UnattachGrantor: true} }

// BlightN is "Blight N" as part of an activated ability's cost (#4684,
// game.AbilityCost.Blight, CR 701.68a): the activator names a creature
// they control, any one of them, and it gets N -1/-1 counters as the
// cost is paid. Gristle Glutton's "{T}, Blight 1:" is
// Plus(TapCost(), BlightN(1)). With no creature that can take the
// counters the ability can't be activated (CR 701.68b). Not
// AddCounterToThis, which puts the counter on the source only.
func BlightN(n int) game.AbilityCost {
	return game.AbilityCost{Blight: n}
}

// Plus merges cost components: Plus(ManaCost("{2}"), TapCost()) is
// "{2}, {T}". Later components win for scalar fields, which only
// matters if a caller passes two mana strings (they shouldn't).
func Plus(costs ...game.AbilityCost) game.AbilityCost {
	var out game.AbilityCost
	for _, c := range costs {
		if c.Tap {
			out.Tap = true
		}
		if c.SacrificeSelf {
			out.SacrificeSelf = true
		}
		if c.SacrificeOther != nil {
			out.SacrificeOther = c.SacrificeOther
		}
		// #6208: "Sacrifice all lands you control" (Tomb of Urami) is
		// SacrificeOther with this flag; dropped, the cost sacrifices
		// nothing and the ability is free of it, stronger than printed.
		if c.SacrificeAll {
			out.SacrificeAll = true
		}
		if c.Mana != "" {
			// #1310, CR 701.67b: a waterbend cost is PART of the
			// total, so composing it with a mana component sums the
			// two strings — "{1}{U}, Waterbend {2}" owes {1}{U}{2}.
			// Everywhere else the later component wins, as it always
			// has.
			if out.Mana != "" && (c.Waterbend != nil || out.Waterbend != nil) {
				out.Mana += c.Mana
			} else {
				out.Mana = c.Mana
			}
		}
		// #1310: without this a composed "Waterbend {X}, …" keeps its
		// mana and silently loses the taps — harder to pay than
		// printed, but a card that says waterbend and never offers it.
		if c.Waterbend != nil {
			out.Waterbend = c.Waterbend
		}
		// #758: the same failure for the tap-another component, which
		// Plus never learned — a composed "{T}, Tap an untapped
		// creature you control" dropped its second half and became a
		// plain {T}, the #259 direction. No card composes one yet;
		// the first would have shipped stronger than printed.
		if c.TapOthers != nil {
			out.TapOthers = c.TapOthers
		}
		if c.Life != 0 {
			out.Life = c.Life
		}
		// #1594: without this a composed "{3}, {T}, Pay life equal to
		// …" drops its life and War Room draws for {3} alone —
		// stronger than printed, the #259 direction.
		if !c.LifeFrom.IsZero() {
			out.LifeFrom = c.LifeFrom
		}
		// "Pay X life" (Krumar Initiate): dropped, the ability would be
		// free of its life — stronger than printed, the #259 direction.
		if c.LifeX {
			out.LifeX = true
		}
		if c.Loyalty != nil {
			out.Loyalty = c.Loyalty
		}
		if c.LoyaltyX {
			out.LoyaltyX = true
		}
		if c.Crew != 0 {
			out.Crew = c.Crew
		}
		if c.Saddle != 0 {
			out.Saddle = c.Saddle
		}
		if c.TapPower != 0 {
			out.TapPower = c.TapPower
		}
		// #625: without this a composed "{T}, Remove a +1/+1 counter"
		// silently loses its counter component and the ability becomes
		// free to repeat — stronger than printed, the #259 direction.
		if c.RemoveCounters != nil {
			out.RemoveCounters = c.RemoveCounters
		}
		// #789: the same reasoning, the other direction — a composed
		// "{T}, Put a -1/-1 counter on this creature" that dropped
		// the counter would untap for free.
		if c.AddCounter != nil {
			out.AddCounter = c.AddCounter
		}
		if c.MinX != 0 {
			out.MinX = c.MinX
		}
		// #660: without these two a composed "{2}, Discard this card"
		// silently loses its discard and cycling becomes a free draw
		// — the same failure mode the counter component above had.
		if c.DiscardSelf {
			out.DiscardSelf = true
		}
		if c.DiscardCards != nil {
			out.DiscardCards = c.DiscardCards
		}
		// #2598: and the reveal component — a composed "{1}, Reveal X
		// black cards, Sacrifice this" that dropped its reveal would
		// exile for free at any X, stronger than printed (#259).
		if c.RevealCards != nil {
			out.RevealCards = c.RevealCards
		}
		// #3250: "Reveal your hand" likewise — dropped, Sasaya would
		// flip for nothing and show nothing.
		if c.RevealHand {
			out.RevealHand = true
		}
		if c.RevealThis {
			out.RevealThis = true
		}
		// "Reveal the creature type you chose" likewise: dropped, A Killer
		// Among Us would show nothing and need no choice.
		if c.RevealSecretChoice {
			out.RevealSecretChoice = true
		}
		// S9-03: "Uninstall a 6 from this creature" likewise.
		if c.UninstallResult != 0 {
			out.UninstallResult = c.UninstallResult
		}
		// #1213: the same reasoning again — a composed "{1}, Return a
		// land you control to its owner's hand" that dropped the
		// return would be a free token every turn, which is Meloku
		// far stronger than printed.
		if c.ReturnToHand != nil {
			out.ReturnToHand = c.ReturnToHand
		}
		// #1221: and the graveyard half, for the same reason — a
		// composed "{5}{W}{W}, Exile this card from your graveyard"
		// that dropped its exile would let an embalm ability mint a
		// token every turn off one card.
		if c.ExileSelf {
			out.ExileSelf = true
		}
		// #759: and the tap-another half (#758). A composed "{T},
		// Tap another untapped creature you control" that dropped it
		// would be the bare {T} ability — the #259 direction again.
		if c.TapOthers != nil {
			out.TapOthers = c.TapOthers
		}
		// #1297: and the exile-N-cards component. A composed "{R},
		// {T}, Exile two cards from your graveyard" that dropped the
		// exile would be a Grim Lavamancer that pings for {R} forever
		// — stronger than printed, the #259 direction.
		if c.ExileCards != nil {
			out.ExileCards = c.ExileCards
		}
		// #1600: and the exile-a-permanent component. A composed
		// "{6}{B}, {T}, Exile a creature you control" that dropped the
		// exile would harness The Soul Stone for mana alone — stronger
		// than printed, the #259 direction.
		if c.ExilePermanents != nil {
			out.ExilePermanents = c.ExilePermanents
		}
		// ADR 0109 §7 (#1902): and the two library components. A
		// composed "{3}, Exile the top four cards of your library"
		// that dropped its exile would be a Seasoned Tactician shield
		// for {3} alone.
		if c.PutFromHandOnLibraryTop != 0 {
			out.PutFromHandOnLibraryTop = c.PutFromHandOnLibraryTop
		}
		if c.ExileFromLibraryTop != 0 {
			out.ExileFromLibraryTop = c.ExileFromLibraryTop
		}
		// #3845: and the mill component. A composed "{T}, Mill a card"
		// that dropped its mill would be a free mana ability every turn
		// that never fills the graveyard — stronger than printed, the
		// #259 direction.
		if c.Mill != 0 {
			out.Mill = c.Mill
		}
		// #1600: and the "spend only <colour> mana" clause. A composed
		// "{3}, {T}, spend only mana of the chosen color" that dropped
		// it would be a Throne of Eldraine that draws off any three
		// mana — stronger than printed, the #259 direction.
		if c.SpendOnly != nil {
			out.SpendOnly = c.SpendOnly
		}
		// ADR 0129 §2: and the energy component. A composed "{T}, Pay
		// {E}{E}" that dropped its energy would be a free activation
		// every turn — stronger than printed, the #259 direction.
		if c.Energy != 0 {
			out.Energy = c.Energy
		}
		if c.EnergyX {
			out.EnergyX = true
		}
		// S9-06: and the player-counter component ("Pay X {A}"); dropped,
		// the pump would be free.
		if c.PlayerCounter != nil {
			pc := *c.PlayerCounter
			out.PlayerCounter = &pc
		}
		// #2028: and the return-this component. A composed "{1}{G},
		// {T}, Return Shigeki to its owner's hand" that dropped it would
		// dig for a land every turn and keep the creature — stronger
		// than printed, the #259 direction.
		if c.ReturnSelf {
			out.ReturnSelf = true
		}
		// #2726: and the put-this-on-the-bottom component; dropped, a
		// composed cost would keep the creature and still take the turn.
		if c.BottomSelf {
			out.BottomSelf = true
		}
		// S82 GAP12: and the put-this-into-the-graveyard component.
		if c.GraveyardSelf {
			out.GraveyardSelf = true
		}
		// #4000: and the exile-the-grantor component; dropped, The
		// Dominion Bracelet would control a turn and stay equipped.
		if c.ExileGrantor {
			out.ExileGrantor = true
		}
		// #5683: and the exile-by-name component; dropped, The Book of
		// Vile Darkness would keep the Eye and the Hand.
		if c.ExileNamed != nil {
			out.ExileNamed = c.ExileNamed
		}
		// Cursecloth Wrappings: and "its mana cost" as the mana component;
		// dropped, the granted embalm would be free.
		if c.ManaFromSource {
			out.ManaFromSource = true
		}
		// Sue, Everlasting Dinosaur: and "minus {2}" off that mana cost;
		// dropped, the granted fossilize would cost the full mana cost.
		if c.ManaFromSourceReducedBy != 0 {
			out.ManaFromSourceReducedBy = c.ManaFromSourceReducedBy
		}
		// Graywater's Fixer: and "its mana value" as the mana component.
		if c.ManaValueFromSource {
			out.ManaValueFromSource = true
		}
		// #6270 (Back from the Brink): and "pay its mana cost" off the
		// exiled card; dropped, the copy would be free.
		if c.ManaFromExiledCard {
			out.ManaFromExiledCard = true
		}
		// Soul Foundry: and "X is the mana value of the exiled card".
		if c.ManaValueOfExiledWith {
			out.ManaValueOfExiledWith = true
		}
		// Skeleton Scavengers: and "pay {1} for each counter on this".
		if c.ManaPerCounter != "" {
			out.ManaPerCounter = c.ManaPerCounter
		}
		// Voodoo Doll: and "{X}{X}" over that count; dropped, it would
		// charge half.
		if c.ManaPerCounterTimes != 0 {
			out.ManaPerCounterTimes = c.ManaPerCounterTimes
		}
		// Reflecting Mirror: and "X is twice the mana value of that
		// spell"; dropped, the retarget would be free.
		if c.ManaFromTargetSpellManaValue != 0 {
			out.ManaFromTargetSpellManaValue = c.ManaFromTargetSpellManaValue
		}
		// #5458 (S82): and "X is the number of cards in an opponent's hand"
		// (Bargaining Table) — dropped, X would be free to announce.
		if c.DefinedX != nil {
			out.DefinedX = c.DefinedX
		}
		// and "Pay enchanted creature's mana cost" (Merseine) — dropped,
		// the ability would be free.
		if c.ManaFromAttachedHost {
			out.ManaFromAttachedHost = true
		}
		// Fishing Pole: and the tap-the-grantor component; dropped, the
		// granted ability would be free of its Equipment tap.
		if c.TapGrantor {
			out.TapGrantor = true
		}
		// and the sacrifice-the-grantor component (Deconstruction Hammer).
		if c.SacrificeGrantor {
			out.SacrificeGrantor = true
		}
		// #4799: and the unattach component; dropped, Captain America's
		// throw would deal damage for {3} and keep the Equipment on him.
		if c.UnattachEquipment != 0 {
			out.UnattachEquipment = c.UnattachEquipment
		}
		// and "Unattach this Equipment"; dropped, Sunforger would cast
		// its instant for {R}{W} and keep the +4/+0 on the creature.
		if c.UnattachThis {
			out.UnattachThis = true
		}
		// and "Unattach <the grantor>" (Toralf's Hammer); dropped, the
		// granted hammer-throw would keep the Equipment attached.
		if c.UnattachGrantor {
			out.UnattachGrantor = true
		}
		// #4684: and the blight component; dropped, Gristle Glutton
		// would loot for a tap alone — stronger than printed, the #259
		// direction.
		// S9-12: "Blight X".
		if c.BlightX {
			out.BlightX = true
		}
		if c.Blight != 0 {
			out.Blight = c.Blight
		}
		// ADR 0130 §4: and the exert component. A composed "{T}, Exert
		// this creature" that dropped it would untap next turn — stronger
		// than printed, the #259 direction.
		if c.Exert {
			out.Exert = true
		}
		// #4566: and the either/or part. A composed "{3}, {T}, Sacrifice
		// an artifact or discard a nonland card" that dropped it would
		// ping for {3} alone — stronger than printed, the #259 direction.
		if len(c.Either) > 0 {
			out.Either = c.Either
		}
		// #5184: and the mark that the either/or part is a forage, or
		// "{2}, Forage:" would pay its branch without foraging.
		if c.Forage {
			out.Forage = true
		}
		// #5682: and the roll. A composed "{6}, Roll a d8" that dropped
		// it would leave the effect an X of nothing.
		if c.RollDie != 0 {
			out.RollDie = c.RollDie
		}
	}
	return out
}

// OrCost is an either/or part of an activated ability's cost (#4566,
// game.AbilityCost.Either): "Sacrifice an artifact or discard a nonland
// card" is
//
//	OrCost(SacrificeBranch(1, "an artifact", game.PermanentQuery{Types: []string{"artifact"}}),
//	    DiscardBranch(1, "a nonland card", true))
//
// composed with the rest by Plus. The activator announces which branch
// they pay (CR 602.2b, 601.2b), and a branch they can't pay can't be
// chosen (CR 118.3). Register refuses fewer than two branches and a rest
// of the cost that has its own sacrifice or discard clause (checkOrCost).
func OrCost(branches ...game.AbilityCostBranch) game.AbilityCost {
	return game.AbilityCost{Either: append([]game.AbilityCostBranch(nil), branches...)}
}

// RemoveCountersBranch is "Remove <n> <kind> counter(s) from this
// permanent" as a branch of an OrCost: `label` is the printed object
// ("a counter from this Equipment").
func RemoveCountersBranch(kind string, n int, label string) game.AbilityCostBranch {
	return game.AbilityCostBranch{Kind: game.AbilityCostBranchRemoveCounters, Counter: kind, Count: n, Label: label}
}

// SacrificeBranch is "Sacrifice <n> <label>" as a branch of an OrCost:
// permanents the activator controls matching `of`.
func SacrificeBranch(n int, label string, of game.PermanentQuery) game.AbilityCostBranch {
	return game.AbilityCostBranch{Kind: game.AbilityCostBranchSacrifice, Count: n, Label: label, Of: of}
}

// ManaBranch is "Pay <cost>" as a branch of an OrCost (Bloodthorn Flail's
// "Equip—Pay {3} or discard a card", Gavel of the Righteous's "Equip—Pay
// {3} or remove a counter from this Equipment"): the branch folds into the ability's
// mana cost, so the cost it is composed with must have none.
func ManaBranch(cost string) game.AbilityCostBranch {
	return game.AbilityCostBranch{Kind: game.AbilityCostBranchMana, Mana: cost}
}

// DiscardBranch is "Discard <n> <label>" as a branch of an OrCost:
// nonland cards only when `nonland`.
func DiscardBranch(n int, label string, nonland bool) game.AbilityCostBranch {
	return game.AbilityCostBranch{Kind: game.AbilityCostBranchDiscard, Count: n, Label: label, Nonland: nonland}
}

// TapAnotherUntapped is "Tap another untapped <permanent> you control"
// as a COST (#758's TapOthersCost, #759) — station's
//
//	TapAnotherUntapped("another untapped creature you control", Creature())
//
// Jaspera Sentinel's creature, and every other clause that prints the
// word "another". The label is the clause as printed, without the
// verb, exactly as ReturnAPermanentToHand's is: the client's picker
// says "Tap <label> to pay for this ability".
//
// It is not the {T} symbol (CR 302.6): a creature that arrived this
// turn may be tapped to pay it, and the engine's validator carries no
// sickness check. It does not target, so a hexproof creature you
// control pays it.
func TapAnotherUntapped(label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Count:         1,
		Filter:        TargetPermanent(label, preds...),
		ExcludeSource: true,
		Label:         label,
	}}
}

// TapAnUntapped is "Tap an untapped <permanent> you control" as a COST
// with no "another": the source pays it with itself when the predicates
// admit it (Zombie Trailblazer's "Tap an untapped Zombie you control").
// Like TapAnotherUntapped it is not the {T} symbol (CR 302.6), so a
// permanent that arrived this turn may pay it, and it does not target.
func TapAnUntapped(label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Count:  1,
		Filter: TargetPermanent(label, preds...),
		Label:  label,
	}}
}

// TapXUntapped is "Tap X untapped <permanents> you control" as a
// cost (#1421). The picked count is the activation's announced X;
// there is no {X} mana symbol and therefore no extra mana demand.
func TapXUntapped(label string, preds ...CardPredicate) game.AbilityCost {
	filter := TargetPermanent(label, preds...)
	filter.Min = 0
	filter.Max = 0
	filter.CountFromX = true
	return game.AbilityCost{TapOthers: &game.TapOthersCost{
		Filter: filter,
		Label:  label,
	}}
}

// TapXUntappedForMana is "Tap X untapped <permanents> you control" as a
// component of a MANA ability's cost (#5447, Hazel of the Rootbloom's
// "{T}, Pay 2 life, Tap X untapped tokens you control: Add X mana in any
// combination of colors"). A mana ability announces no X (CR 605.3b), so
// X is the number of permanents the activator names, from none up to
// every one that could pay, and the ability's ProducedForPaid reads it
// back as len(paid.TappedOthers). Like every tap-others cost it is not
// the {T} symbol (CR 302.6) and does not target; a source that also pays
// its own {T} is never one of the X (CR 118.3).
func TapXUntappedForMana(label string, preds ...CardPredicate) *game.TapOthersCost {
	return &game.TapOthersCost{
		Filter:    TargetPermanent(label, preds...),
		Label:     label,
		AnyNumber: true,
	}
}

// ReturnAPermanentToHand is "Return a <permanent> you control to its
// owner's hand" as a COST (#1213) — Quirion Ranger's
//
//	ReturnAPermanentToHand("a Forest you control", HasSubtype("Forest"))
//
// Master Transmuter's artifact, Meloku the Clouded Mirror's land. The
// label is the clause as printed, without the verb; the client shows
// it in the picker, and the activator names the permanent at announce
// (CR 602.2b).
//
// The source itself is a legal pick when the predicates admit it —
// Master Transmuter is an artifact you control and returning herself
// is a real line — so a clause that means "another" says so with a
// predicate, exactly as a sacrifice clause does.
//
// This is the COST, not the effect. "Return target creature to its
// owner's hand" on the right of the colon is BounceToHand.
func ReturnAPermanentToHand(label string, preds ...CardPredicate) game.AbilityCost {
	return ReturnNToHand(1, label, preds...)
}

// ReturnNToHand is ReturnAPermanentToHand with a count. No printed
// card returns more than one today; the parameter exists because the
// count belongs to the clause rather than to the constructor, which is
// the lesson #747 wrote into SacrificeN.
func ReturnNToHand(n int, label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{ReturnToHand: &game.ReturnToHandCost{
		Count:  n,
		Filter: TargetPermanent(label, preds...),
		Label:  label,
	}}
}

// ExileAPermanentYouControl is "Exile a <card type> you control" as a
// COST (#1600):
//
//	ExileAPermanentYouControl("a land you control", "land")
//
// `cardType` is one permanent card type (game.PermanentCardTypes), read
// off the permanent's current types; empty is "a permanent you
// control". The clause is DATA rather than a predicate — see
// game.ExilePermanentsCost for why — and Register refuses any other
// value. The label is the clause as printed, without the verb; the
// client shows it in the picker, and the activator names the permanent
// at announce (CR 602.2b). It does not target, so a hexproof creature
// you control pays it, and "you control" is the engine's rule rather
// than something the card file has to say.
//
// The source is a legal pick when it has the card type. No catalog
// card prints "another" on this clause yet; the first one sets the
// component's ExcludeSource.
//
// A MANA ability takes the component off the returned cost —
// Food Chain's
//
//	ManaAbilityCost{ExilePermanents: ExileACreatureYouControl().ExilePermanents}
//
// — exactly as SacrificeACreature reaches Ashnod's Altar.
//
// This is NOT a sacrifice (nothing dies, no "whenever you sacrifice"),
// NOT ExileThis (which exiles the source), and NOT ExileFromGraveyard /
// ExileFromHand (which exile cards out of a pile).
func ExileAPermanentYouControl(label, cardType string) game.AbilityCost {
	return game.AbilityCost{ExilePermanents: &game.ExilePermanentsCost{
		Count:    1,
		CardType: cardType,
		Label:    label,
	}}
}

// ExileArtifactsWithTotalManaValueX is "Exile one or more other
// artifacts you control with total mana value X" as a COST (#5401) —
// Fabrication Foundry's. The cost has no {X} symbol: X is announced
// with the activation (CR 601.2b via CR 602.2b), before the targets
// (CR 601.2c), and the artifacts the activator names at announce must
// add up to exactly that X when the cost is paid (CR 601.2h). Pair it
// with a target clause bounded by the same X
// (TargetSpec.WithManaValueAtMostX); the effect may read ctx.X().
//
// "Other" is ExcludeSource: the ability's own source is never a
// material. The client sends the picks' total as x_value and never
// asks for X on its own; the engine refuses any other number.
func ExileArtifactsWithTotalManaValueX(label string) game.AbilityCost {
	return game.AbilityCost{ExilePermanents: &game.ExilePermanentsCost{
		Count:           1,
		OrMore:          true,
		CardType:        "artifact",
		ExcludeSource:   true,
		TotalManaValueX: true,
		Label:           label,
	}}
}

// ExileACreatureYouControl is "Exile a creature you control" — The
// Soul Stone's harness, Altar of Bhaal, City of Shadows, Food Chain.
// The type is read off the permanent's current characteristics, so an
// animated land is a creature you may exile and a creature turned into
// a noncreature artifact is not.
func ExileACreatureYouControl() game.AbilityCost {
	return ExileAPermanentYouControl("a creature you control", "creature")
}

// ExileThis is the "Exile this <permanent/card>" cost component, and
// it exiles the source from the zone the ability functions from:
//
//   - from the BATTLEFIELD (the default, #1404) — Perpetual
//     Timepiece's "{2}, Exile this artifact:", Hanged Executioner's
//     "{3}{W}, Exile this creature:". The permanent leaves the
//     battlefield, so leaves-the-battlefield triggers see it; it does
//     not die and it is not sacrificed. Compose it with Plus like any
//     other component.
//   - from the GRAVEYARD — scavenge's and embalm's "Exile this card
//     from your graveyard" (CR 702.97a, CR 702.128a). Build those with
//     Scavenge / Embalm / Eternalize rather than by hand.
//
// Register refuses it on an ability that functions from any other
// zone (game.ExileSelfZoneSupported).
func ExileThis() game.AbilityCost { return game.AbilityCost{ExileSelf: true} }

// ExileYourPermanentsNamed is the "… and <card type>s you control named
// A and B" cost component (#5683, game.AbilityCost.ExileNamed) — The Book
// of Vile Darkness's "Exile The Book of Vile Darkness and artifacts you
// control named Eye of Vecna and Hand of Vecna", composed with
// ExileThis. Every permanent the activator controls with the card type
// and one of the names is exiled; there is nothing to pick, and an empty
// set still pays. `cardType` is lowercase ("artifact").
func ExileYourPermanentsNamed(cardType string, names ...string) game.AbilityCost {
	return game.AbilityCost{ExileNamed: &game.ExileNamedCost{CardType: cardType, Names: names}}
}

// ReturnThis is the "Return this <permanent> to its owner's hand" cost
// component (#2028) — Gossamer Chains' "Return this enchantment to its
// owner's hand:", Shigeki, Jukai Visionary's "Return Shigeki to its
// owner's hand". It names the SOURCE, which a ReturnAPermanentToHand
// filter cannot: that clause is "a permanent you control", and another
// copy of the same card would match it.
//
// The permanent goes to its OWNER's hand, which is not its
// controller's when it was gained from an opponent. The return is paid
// at announce (CR 602.2b), so the ability resolves with the permanent
// already gone; an effect that reads "this permanent" reads its
// last-known information through the item's source object.
//
// Battlefield only: Register refuses it on an ability that functions
// from any other zone, and beside a sacrifice-this or exile-this cost.
// Compose it with Plus like any other component.
func ReturnThis() game.AbilityCost { return game.AbilityCost{ReturnSelf: true} }

// AbilityBlightXCost is "Blight X" as part of an activated ability's cost, "X
// can't be greater than the greatest toughness among creatures you
// control" (Blighted Nightmare, S9-12; CR 701.68a): X -1/-1 counters on
// one creature the activator controls, X announced with the activation.
// The ceiling is part of the component, as on the cast path's BlightX.
// Pair it with a clause bounded by X (WithManaValueAtMostX) and read X
// with ctx.X().
func AbilityBlightXCost() game.AbilityCost { return game.AbilityCost{BlightX: true} }

// ExileTheGrantor is "Exile <the permanent that grants this ability>"
// as a cost (#4000): The Dominion Bracelet's equipped creature has
// "{15}, Exile The Dominion Bracelet: …". The ability is the creature's,
// so ExileThis would exile the creature; this exiles the Equipment whose
// grant the row is (game.AbilityCost.ExileGrantor).
//
// Only in an AbilityGrant bundle given to battlefield permanents, and
// never beside a component that picks permanents: Register refuses
// anything else. Compose it with Plus like any other component.
func ExileTheGrantor() game.AbilityCost { return game.AbilityCost{ExileGrantor: true} }

// ItsManaCost is "pay a cost equal to its mana cost" as the mana component
// of a granted ability's cost (game.AbilityCost.ManaFromSource): Cursecloth
// Wrappings' embalm. The bundle row names no mana of its own; the card that
// has the row supplies its mana cost as the row is built.
func ItsManaCost() game.AbilityCost { return game.AbilityCost{ManaFromSource: true} }

// ItsManaCostMinus is "its mana cost minus {N}" as a granted row's cost
// (Sue, Everlasting Dinosaur's fossilize, S82 seam S8-09): ItsManaCost
// with N generic mana taken off as the row is built, never below {0} and
// never touching a coloured symbol (game.AbilityCost.ManaFromSourceReducedBy).
func ItsManaCostMinus(n int) game.AbilityCost {
	return game.AbilityCost{ManaFromSource: true, ManaFromSourceReducedBy: n}
}

// TapTheGrantor is "Tap <the permanent that grants this ability>" as a
// cost: Fishing Pole's equipped creature has "{1}, {T}, Tap Fishing Pole:
// …". The ability is the creature's, so {T} taps the creature; this taps
// the Equipment whose grant the row is (game.AbilityCost.TapGrantor), which
// must be untapped.
//
// Only in an AbilityGrant bundle given to battlefield permanents, and never
// beside a component that picks permanents: Register refuses anything else.
// Compose it with Plus like any other component.
func TapTheGrantor() game.AbilityCost { return game.AbilityCost{TapGrantor: true} }

// SacrificeTheGrantor is "Sacrifice <the permanent that grants this
// ability>" as a cost: Deconstruction Hammer's equipped creature has
// "{3}, {T}, Sacrifice Deconstruction Hammer: …". The grantor is
// sacrificed through the ordinary sacrifice payment, so only its
// controller can pay it (game.AbilityCost.SacrificeGrantor). Only in an
// AbilityGrant bundle given to battlefield permanents.
func SacrificeTheGrantor() game.AbilityCost { return game.AbilityCost{SacrificeGrantor: true} }

// PutThisOnTheBottomOfItsOwnersLibrary is "Put this creature on the
// bottom of its owner's library" as a cost (#2726).
func PutThisOnTheBottomOfItsOwnersLibrary() game.AbilityCost {
	return game.AbilityCost{BottomSelf: true}
}

// PutThisCardIntoItsOwnersGraveyard is "put this card into its owner's
// graveyard" as a cost, from the top of a library (S82 GAP12, owner
// answer Q34's reading of Stroopwafel Cafe's "Sacrifice this artifact").
func PutThisCardIntoItsOwnersGraveyard() game.AbilityCost {
	return game.AbilityCost{GraveyardSelf: true}
}

// DiscardThis is cycling's "Discard this card" cost component
// (CR 702.29a). It only means anything on an ability that functions
// from the hand, and Register refuses it anywhere else — build the
// ability with Cycling / Typecycling rather than composing this by
// hand.
func DiscardThis() game.AbilityCost { return game.AbilityCost{DiscardSelf: true} }

// DiscardACard is "Discard a card" as a cost — Cryptbreaker's
// "{1}{B}, {T}, Discard a card:". The activator picks from hand at
// announce (CR 602.2b).
func DiscardACard() game.AbilityCost {
	return DiscardN(1, "a card")
}

// DiscardCardsMatching is "Discard a <kind> card" — Fauna Shaman's
// "{G}, {T}, Discard a creature card:", Survival of the Fittest's
// "{G}, Discard a creature card:", Tortured Existence's "{B},
// Discard a creature card:". The label is the clause as printed,
// without the verb; the client shows it in the picker.
func DiscardCardsMatching(n int, label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{DiscardCards: &game.DiscardCost{N: n, Label: label, Match: match}}
}

// DiscardLegendaryNamedLikeYourPermanent is "Discard a legendary card
// with the same name as a legendary permanent you control" — Key to the
// Side-Door's cost (#4487). The "legendary card" half is the predicate;
// the "same name as a legendary permanent you control" half is the
// engine's board read (game.DiscardCost.SameNameAsLegendaryPermanent),
// so the clause costs no new func on the game.
func DiscardLegendaryNamedLikeYourPermanent() game.AbilityCost {
	return game.AbilityCost{DiscardCards: &game.DiscardCost{
		N:                            1,
		Label:                        "a legendary card with the same name as a legendary permanent you control",
		Match:                        func(c game.Card) bool { return c.IsLegendary() },
		SameNameAsLegendaryPermanent: true,
	}}
}

// DiscardN is "Discard N cards" with no restriction on which —
// DiscardN(2, "two cards").
func DiscardN(n int, label string) game.AbilityCost {
	return DiscardCardsMatching(n, label, nil)
}

// DiscardNDifferentNames is "Discard N cards with different names" —
// Ormos, Archive Keeper's "{1}{U}{U}, Discard three cards with different
// names" (#4896):
//
//	Plus(ManaCost("{1}{U}{U}"), DiscardNDifferentNames(3, "three cards with different names"))
//
// The set rule is the engine's (game.DiscardCost.DifferentNames, read
// strictly per CR 201.2b), so the activation refuses two cards sharing a
// name, the enumerator pays N distinct names, and the client's picker
// greys a card whose name is already picked. Pass a predicate for "N
// creature cards with different names". Register allows it on an
// activated ability's fixed count of two or more only.
func DiscardNDifferentNames(n int, label string, match ...func(game.Card) bool) game.AbilityCost {
	dc := &game.DiscardCost{N: n, Label: label, DifferentNames: true}
	if len(match) > 0 {
		dc.Match = match[0]
	}
	return game.AbilityCost{DiscardCards: dc}
}

// DiscardNWithTheSameName is "Discard N cards with the same name" —
// Sphinx of the Chimes' "Discard two nonland cards with the same name:
// Draw four cards." (#6264):
//
//	DiscardNWithTheSameName(2, "two nonland cards with the same name", func(c game.Card) bool { return !c.IsLand() })
//
// The set rule is the engine's (game.DiscardCost.SameName, CR 201.2a), so
// the activation refuses two cards with different names, the enumerator
// pays N cards sharing a name, and the client's picker greys a card that
// shares no name with those already picked. Register allows it on an
// activated ability's fixed count of two or more only.
func DiscardNWithTheSameName(n int, label string, match ...func(game.Card) bool) game.AbilityCost {
	dc := &game.DiscardCost{N: n, Label: label, SameName: true}
	if len(match) > 0 {
		dc.Match = match[0]
	}
	return game.AbilityCost{DiscardCards: dc}
}

// DiscardX is "Discard X cards" as a cost (#2527, ADR 0113's
// 2026-10-07 amendment) — Gix, Yawgmoth Praetor's
//
//	Plus(ManaCost("{4}{B}{B}{B}"), DiscardX("X cards"))
//
// The count is the X announced with the activation (CR 602.2b), which
// the effect reads back with ctx.X() exactly as an {X} mana cost's is,
// and the activator names that many cards in hand (`discard_ids`). It
// makes the ability demand an X even when the mana component has none,
// so Register refuses a cost that ALSO puts {X} in its mana cost or
// sacrifices or taps X: one announced number cannot pay two clauses.
// It needs a stack item to carry the announcement, so Register refuses
// it on a mana ability (CR 605.3b). Pass a predicate for "X creature
// cards"; the label is the clause as printed, without the verb.
func DiscardX(label string, match ...func(game.Card) bool) game.AbilityCost {
	dc := &game.DiscardCost{Label: label, CountFromX: true}
	if len(match) > 0 {
		dc.Match = match[0]
	}
	return game.AbilityCost{DiscardCards: dc}
}

// DiscardCardWithManaValueX is "Discard a card with mana value X" as a
// cost (#2190, ADR 0113's 2026-10-07 amendment) — Kozilek, the Great
// Distortion's
//
//	Cost: DiscardCardWithManaValueX("a card with mana value X")
//
// paired with a spell target clause bounded by the same X:
//
//	Targets: TargetSpell("target spell with mana value X").WithManaValueEqualsX()
//
// X is announced with the activation (CR 602.2b) but not paid for: it
// is the mana value the discarded card must have, and the number the
// target clause compares against. The activator names one card in
// `discard_ids` and sends its mana value as `x_value`; the engine
// refuses a card of any other value. Register refuses it beside {X} in
// the mana cost or another claim on the announced X, beside another
// hand-spending component, and on a mana ability (CR 605.3b). The
// label is the clause as printed, without the verb.
func DiscardCardWithManaValueX(label string) game.AbilityCost {
	return game.AbilityCost{DiscardCards: &game.DiscardCost{N: 1, Label: label, ManaValueX: true}}
}

// DiscardAtRandom is "Discard N cards at random" as a cost (ADR 0109
// §7, owner decision 3; CR 701.9b) — Pyromancy's "{3}, Discard a card
// at random:", Meteor Storm's "Discard two cards at random". The
// activator chooses nothing: the engine draws the cards when the cost
// is paid, after every other cost (CR 601.2h), and the effect reads
// them with ctx.DiscardedCard(). The label is the clause as printed,
// without the verb ("a card at random").
func DiscardAtRandom(n int, label string) game.AbilityCost {
	return game.AbilityCost{DiscardCards: &game.DiscardCost{N: n, Label: label, Random: true}}
}

// DiscardYourHand is "Discard your hand" as a cost (#1600, ADR 0020's
// 2026-10-02 amendment) — Null Brooch's "{2}, {T}, Discard your hand:",
// Slate of Ancestry's "{4}, {T}, Discard your hand:". Every card in the
// activator's hand goes when the cost is paid; nothing is named, so the
// client shows no picker and the bot sends no `discard_ids`. An empty
// hand pays it (CR 118.3).
//
// A mana ability takes the same clause off the returned cost —
// Lion's Eye Diamond's
//
//	ManaAbilityCost{Sacrifice: true, DiscardCards: DiscardYourHand().DiscardCards}
//
// — exactly as DiscardACard reaches Skirge Familiar. Register refuses a
// hand clause beside another component that spends a hand card: the
// hand is gone by then, so such a cost could never be paid.
func DiscardYourHand() game.AbilityCost {
	return game.AbilityCost{DiscardCards: &game.DiscardCost{Hand: true, Label: "your hand"}}
}

// PutACardFromHandOnTop is "Put a card from your hand on top of your
// library" as a cost (ADR 0109 §7, #1902) — Penance, Leashling, Hidden
// Retreat. The activator names the card at announce (`top_ids`).
func PutACardFromHandOnTop() game.AbilityCost {
	return game.AbilityCost{PutFromHandOnLibraryTop: 1}
}

// ExileTopOfLibrary is "Exile the top N cards of your library" as a
// cost (ADR 0109 §7, #1902) — Seasoned Tactician's four, Arc-Slogger's
// ten, Royal Herbalist's one. Nothing to choose; a library of fewer
// than N cards can't pay it (CR 118.3). The effect reads the cards
// with ctx.Exiled(), top first.
func ExileTopOfLibrary(n int) game.AbilityCost {
	return game.AbilityCost{ExileFromLibraryTop: n}
}

// MillCardsCost is "Mill N cards" as a cost (#3845, CR 701.17a) —
// The Warring Triad's and Millikin's "{T}, Mill a card:", Rot Farm
// Skeleton's "Mill four cards:". Compose it with the rest of the cost:
//
//	Plus(TapCost(), MillCardsCost(1))
//
// It is never a mana ability's cost: CR 605.1a excludes any ability
// whose cost or effect moves a card to or from a library, so Millikin's
// "{T}, Mill a card: Add {C}" is an Activated row with an AddMana effect
// (#3971). Nothing to choose; a library of fewer than
// N cards can't pay it (CR 701.17b, CR 118.3), so the ability is not
// offered then. It is paid through the ordinary mill, so Rest in Peace
// and Bruvac the Grandiloquent apply. Named MillCardsCost because
// MillCards is the effect primitive.
func MillCardsCost(n int) game.AbilityCost {
	return game.AbilityCost{Mill: n}
}

// RollDieCost is "Roll a d<sides>" as a cost component (#5682,
// game.AbilityCost.RollDie): Clay Golem's "{6}, Roll a d8: Monstrosity X,
// where X is the result" is
//
//	Plus(ManaCost("{6}"), RollDieCost(8))
//
// A cost with a random element is paid after every other one (CR
// 601.2h), through the ordinary dice door, so a replacement of the roll
// applies and "whenever you roll one or more dice" sees it. The effect
// reads the result with CostRollOf. Nothing to choose, and never
// unpayable. Not for a mana ability.
func RollDieCost(sides int) game.AbilityCost {
	return game.AbilityCost{RollDie: sides}
}

// CostRollOf is the result of the dice the item's activation cost rolled
// (RollDieCost): "where X is the result". Their total, which for the one
// die a printed cost rolls is that die. Zero when the cost rolled none,
// or when the roll was replaced with no roll at all.
func CostRollOf(item *game.StackItem) int {
	if item == nil {
		return 0
	}
	total := 0
	for _, r := range item.Paid.Rolled {
		total += r
	}
	return total
}

// ExileCardsFromHand is "Exile N <kind> cards from your hand" as a
// cost component (#1283). The label is the clause as printed, without
// the verb, for the client's picker; a nil match takes any card.
//
// It returns the COMPONENT, for a mana ability's cost:
//
//	Cost: ManaAbilityCost{ExileCards: ExileACardFromHand()},
//
// A CR 602 ability takes ExileFromHand, which wraps the same component
// in an AbilityCost for Plus.
//
// Not DiscardCardsMatching with a different verb: an exiled card is
// not discarded (game.ExileCost).
func ExileCardsFromHand(n int, label string, match func(game.Card) bool) *game.ExileCost {
	return &game.ExileCost{N: n, Label: label, From: game.ZoneHand, Match: match}
}

// ExileCardsFromGraveyard is ExileCardsFromHand one pile over — "Exile
// N <kind> cards from your graveyard" as a cost COMPONENT (#1297), for
// a mana ability's cost. No catalog mana ability prints it yet (Molt
// Tender and Titans' Nest are the ones waiting); the constructor exists
// because the component's two owners share one shape.
func ExileCardsFromGraveyard(n int, label string, match func(game.Card) bool) *game.ExileCost {
	return &game.ExileCost{N: n, Label: label, From: game.ZoneGraveyard, Match: match}
}

// ExileFromASingleGraveyard is "Exile N <kind> cards from a single
// graveyard" as a CR 602 activated ability's cost (Night Soil, S82 #5458):
// the graveyard pick read against every player's graveyard, the N cards
// named all from one of them (game.ExileCost.SingleGraveyard).
func ExileFromASingleGraveyard(n int, label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: &game.ExileCost{N: n, Label: label, From: game.ZoneGraveyard, Match: match, SingleGraveyard: true}}
}

// ProcessCards is "Put N cards an opponent owns from exile into that
// player's graveyard" as a CR 602 activated ability's cost (#5457): Void
// Attendant, and the other Eldrazi Processors' activated abilities. The
// exile-a-card component read against the shared exile zone
// (game.ExileCost with From: ZoneExile): the activator names the cards on
// exile_ids, each one a card an opponent owns, and each goes to its
// owner's graveyard. `match` narrows the cards (nil is any card); a
// face-down card has no characteristics, so a clause with a predicate
// never offers one.
//
//	Cost: Plus(Mana("{1}{G}"), ProcessCards(1, "a card an opponent owns from exile", nil)),
func ProcessCards(n int, label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: &game.ExileCost{N: n, Label: label, From: game.ZoneExile, Match: match}}
}

// ExileASpellYouControl is "Exile a spell you control" as a CR 602
// activated ability's cost (#5655): Synthesis Pod. The exile-a-card
// component read against the stack (game.ExileCost with From: ZoneStack):
// the activator names the spell on exile_ids, a spell they control (an
// ability is never a pick), and it is exiled without resolving and
// without being countered. A copy of a spell is a legal pick and ceases
// to exist. The effect reads the spell as it last existed on the stack
// (CR 608.2h), its mana value with the announced X counted, through
// ctx.Exiled() and Game.LastKnownSpellManaValueForEffect.
//
//	Cost: Plus(ManaCost("{1}{U/P}"), TapCost(), ExileASpellYouControl()),
func ExileASpellYouControl() game.AbilityCost {
	return game.AbilityCost{ExileCards: &game.ExileCost{N: 1, Label: "a spell you control", From: game.ZoneStack}}
}

// ExileFromGraveyard is "Exile N <kind> cards from your graveyard" as
// a CR 602 activated ability's cost (#1297):
//
//	Plus(ManaCost("{R}"), TapCost(), ExileFromGraveyard(2, "two cards", nil))  // Grim Lavamancer
//	Plus(ManaCost("{W}{U}"), TapCost(),
//	    ExileFromGraveyard(1, "a creature card", isCreatureCard))                // Moorland Haunt
//
// The label is the clause as printed, without the verb; the client
// shows it in the picker and the activator names the cards at announce
// (CR 602.2b). A nil match takes any card. The source is never a legal
// pick, so a graveyard ability's "another" needs no predicate.
//
// Not a discard and not ExileThis: the cards are OTHER cards, chosen by
// the activator, and nothing about the move is a keyword action
// (game.ExileCost).
func ExileFromGraveyard(n int, label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: ExileCardsFromGraveyard(n, label, match)}
}

// PutFromGraveyardOnLibraryBottom is "Put N <kind> cards from your
// graveyard on the bottom of your library" as a CR 602 activated
// ability's cost (#6121): Battlefield Scrounger's threshold ability is
//
//	PutFromGraveyardOnLibraryBottom(3, "three cards", nil)
//
// The activator names the cards at announce (CR 602.2b), on `exile_ids`
// like every graveyard pick, in the order they go to the bottom (CR
// 401.4). It is the graveyard exile's pick with a different destination
// (game.ExileCost.ToLibraryBottom): nothing is exiled, and a graveyard
// smaller than N can't pay it (CR 118.3).
func PutFromGraveyardOnLibraryBottom(n int, label string, match func(game.Card) bool) game.AbilityCost {
	ec := ExileCardsFromGraveyard(n, label, match)
	ec.ToLibraryBottom = true
	return game.AbilityCost{ExileCards: ec}
}

// ExileAnyNumberFromGraveyardWithSymbols is "Exile any number of <kind>
// cards from your graveyard with <N> or more <colour> mana symbols among
// their mana costs" as a CR 602 activated ability's cost (Baron Helmut
// Zemo's boast): the activator names the cards at announce, and the
// activation is refused unless their printed costs hold N symbols of the
// colour letter (game.ManaSymbolTotal).
func ExileAnyNumberFromGraveyardWithSymbols(label, color string, atLeast int, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: &game.ExileCost{
		AnyNumber:   true,
		Label:       label,
		From:        game.ZoneGraveyard,
		Match:       match,
		SymbolTotal: &game.ManaSymbolTotal{Color: color, AtLeast: atLeast},
	}}
}

// ExileXFromGraveyardAsCost is "Exile X <kind> cards from your graveyard"
// as a CR 602 activated ability's cost, with X in no other part of the
// cost (Winter, Cursed Rider's exhaust, #4464): the activator announces X
// by naming that many matching cards (game.ExileCost.CountIsX), and the
// effect reads X back as len(ctx.Exiled()).
//
//	Plus(ManaCost("{2}{U}{B}"), TapCost(), ExileXFromGraveyardAsCost("X artifact cards", artifactCard))
func ExileXFromGraveyardAsCost(label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: &game.ExileCost{
		AnyNumber: true,
		CountIsX:  true,
		Label:     label,
		From:      game.ZoneGraveyard,
		Match:     match,
	}}
}

// ExileFromHand is "Exile N <kind> cards from your hand" as a CR 602
// activated ability's cost (#1297) — Holistic Wisdom's "{2}, Exile a
// card from your hand:". The mana ability's component (#1283) wrapped
// for Plus.
func ExileFromHand(n int, label string, match func(game.Card) bool) game.AbilityCost {
	return game.AbilityCost{ExileCards: ExileCardsFromHand(n, label, match)}
}

// ExileACardFromHand is "Exile a card from your hand" — Cadaverous
// Bloom.
func ExileACardFromHand() *game.ExileCost {
	return ExileCardsFromHand(1, "a card", nil)
}

// sacrificeSpec builds the "what may I sacrifice" clause. It reuses
// TargetSpec because the shape is identical — a predicate over
// battlefield cards — but it is NOT targeting: a sacrifice cost
// doesn't target, so hexproof and "can't be the target of" never
// apply to it. The controller filter lives in the engine's cost
// validation (CR 701.21a).
func SacrificeSpec(label string, preds ...CardPredicate) *game.TargetSpec {
	return TargetPermanent(label, preds...)
}

// RemoveCountersFromThis is "Remove N <kind> counters from this
// permanent" — Dragon's Hoard's "Remove a gold counter from this
// artifact" is RemoveCountersFromThis("gold", 1). Paid at announce
// (#625), so a response cannot spend the same counter twice.
func RemoveCountersFromThis(kind string, n int) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{Counter: kind, N: n}}
}

// RemoveCountersOfAnyKindsFromThis is "Remove N counters from this
// permanent" with no kind printed, for N of two or more (#3987):
// Ghost-Spider's "Remove two counters from Ghost-Spider", Gnarlbark Elm's
// "Remove two counters from this creature". The counters may be of any
// kinds the permanent holds, mixed or not, and the activator names how
// many of each as the cost is paid (CR 602.2b, 118.3): a +1/+1 and a
// shield counter is a legal payment.
//
// It is #943's any-kind among payment with the source as its one
// candidate (CounterRemovalCost.Among with no From), so the validator,
// the enumerator and the client's per-kind picker are the among form's.
// "Remove a counter from this creature" (N = 1) has one kind to name and
// stays RemoveCountersFromThis("", 1).
func RemoveCountersOfAnyKindsFromThis(n int) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{N: n, Among: true}}
}

// RemoveCountersFrom is "Remove N <kind> counters from <a permanent
// you control>": Heart of Kiran's "remove a loyalty counter from a
// planeswalker you control" is
//
//	RemoveCountersFrom(game.CounterLoyalty, 1, "a planeswalker you control", Planeswalker())
//
// An empty kind is "a counter" of any kind (Fain, the Broker), and the
// activator names the kind with the permanent; Register refuses an
// empty kind with n > 1, because one kind choice cannot say how a
// "remove two counters" that mixes kinds was paid (from the source,
// that is RemoveCountersOfAnyKindsFromThis).
//
// Like a sacrifice clause the permanent is chosen, not targeted, and
// "you control" is the engine's rule rather than a predicate the card
// file has to remember — the label says it for the player.
func RemoveCountersFrom(kind string, n int, label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{
		Counter: kind,
		N:       n,
		From:    TargetPermanent(label, preds...),
	}}
}

// RemoveCountersOfKindsFrom is RemoveCountersFrom for a clause that names
// two or more kinds: Ion Storm's "Remove a +1/+1 counter or a charge counter
// from a permanent you control" is
//
//	RemoveCountersOfKindsFrom(1, "a permanent you control",
//	    []string{game.CounterPlusOne, "charge"})
//
// The activator names the permanent and which listed kind comes off it; a
// kind outside the list is neither offered nor accepted.
func RemoveCountersOfKindsFrom(n int, label string, kinds []string, preds ...CardPredicate) game.AbilityCost {
	c := RemoveCountersFrom("", n, label, preds...)
	c.RemoveCounters.Kinds = append([]string(nil), kinds...)
	return c
}

// RemoveCountersXFromThis is "Remove X <kind> counters from this
// permanent" and "Remove any number of <kind> counters from this
// permanent" — they are the same cost, because what X can be is
// bounded by what the permanent holds and by nothing else (#789).
// Mage-Ring Network's "Remove any number of storage counters from
// this land" is RemoveCountersXFromThis("storage", 0); a card that
// printed a floor ("X can't be 0") passes 1.
//
// The count is announced at activation, the way MinX announces an
// {X} in a mana component, and reaches the effect through the paid-
// cost record: an activated ability reads ctx.CountersRemoved(), and
// a mana ability's ProducedForPaid is handed the record directly.
func RemoveCountersXFromThis(kind string, min int) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{
		Counter:  kind,
		N:        min,
		Variable: true,
	}}
}

// RemoveAllCountersFromThis is "Remove all <kind> counters from this
// permanent" (Catti-brie of Mithral Hall): the cost takes every counter of
// the kind the source holds, never fewer, and the number removed reaches the
// effect as ctx.CountersRemoved(), zero when none were there (CR 118.3 lets
// a cost of removing nothing be paid).
func RemoveAllCountersFromThis(kind string) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{
		Counter:  kind,
		Variable: true,
		All:      true,
	}}
}

// RemoveCountersAmong is "Remove N <kind> counters from among <a
// clause>" — Iron Spider, Stark Upgrade's "from among artifacts you
// control", Hopeful Initiate's "from among creatures you control"
// (#789):
//
//	RemoveCountersAmong("+1/+1", 2, "artifacts you control", Artifact())
//
// The N counters may be split across any number of the permanents
// the clause matches, in whatever amounts the activator names. Like
// every other counter cost the permanents are chosen, not targeted,
// and "you control" is the engine's rule rather than a predicate the
// card file has to remember.
//
// An empty kind is the ANY-KIND among form (#943): Tekuthal, Inquiry
// Dominus' "Remove three counters from among other artifacts,
// creatures, and planeswalkers you control" takes three counters of
// whatever kinds are there, so the activator names a kind per
// permanent as well as a count. It is the same constructor and the
// same component — the kind question is simply asked once per part
// instead of once per payment.
func RemoveCountersAmong(kind string, n int, label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{
		Counter: kind,
		N:       n,
		From:    TargetPermanent(label, preds...),
		Among:   true,
	}}
}

// RemoveCountersXFromOne is "Remove X counters from <a permanent you
// control>" of ANY kinds, all off a single permanent (Moxite Refinery's
// "Remove X counters from an artifact or creature you control"): the
// activator announces X and names the permanent and the counters of each
// kind it gives, and a payment spread over two permanents is refused. The
// floor is one counter, since X of zero removes nothing and the ability
// then does nothing at all. The count reaches the effect as
// Context.CountersRemoved.
func RemoveCountersXFromOne(label string, preds ...CardPredicate) game.AbilityCost {
	return game.AbilityCost{RemoveCounters: &game.CounterRemovalCost{
		N:            1,
		From:         TargetPermanent(label, preds...),
		Among:        true,
		Variable:     true,
		OnePermanent: true,
	}}
}

// RemoveCountersAmongOthers is RemoveCountersAmong for "from among
// OTHER <permanents> you control": the source is not one of the
// permanents the counters come off (compared by object, not by name).
func RemoveCountersAmongOthers(kind string, n int, label string, preds ...CardPredicate) game.AbilityCost {
	c := RemoveCountersAmong(kind, n, label, preds...)
	c.RemoveCounters.From.ExcludeSource = true
	return c
}

// AddCounterToThis is "Put a <kind> counter on this permanent" as a
// COST — Devoted Druid's "Put a -1/-1 counter on this creature:
// Untap this creature" (#789).
//
// A cost, not an effect, with everything that follows from CR 614.16:
// nothing doubles it (Doubling Season does not make the Druid's
// untapper cost two counters), nothing replaces it, and an activator
// who cannot have the counter put on cannot activate at all
// (CR 118.3).
func AddCounterToThis(kind string, n int) game.AbilityCost {
	return game.AbilityCost{AddCounter: &game.CounterAddCost{Counter: kind, N: n}}
}
