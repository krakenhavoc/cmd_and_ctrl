package game

// autotap_keep.go — #6690: which of two equally good sources an
// auto-tapped payment leaves untapped.
//
// A player who taps by hand pays with a plain land before a land or rock
// that has a use besides its mana (Strip Mine, Kessig Wolf Run, Mind
// Stone), and with either before a creature's own mana ability (Llanowar
// Elves), which could otherwise attack or block. tapSource.Keep carries
// that rank into both comparators: sortTapSources and
// orderUnusedByGenericPreference.
//
// ORDERING ONLY, the bound #1212 set for the wish: no candidate is added
// or dropped on its account, and it sits below every thrift tier (the
// wish, the once-a-turn, hand, sacrifice, energy, pain and frozen tiers),
// the spell's own riders and restricted mana, so it never reaches for a
// Treasure or a point of life to keep an Elf untapped. In the generic
// recruit it also sits below the colours the rest of the hand needs
// (#3604): an Island kept for a held Counterspell is worth more than an
// untapped Elf.
//
// It sits ABOVE restrictiveness in the coloured pass, so a dual land pays
// a {G} before an Elf that makes only {G}. The solver backtracks, so the
// order cannot change whether a plan exists except through the shared
// search and pain budgets. For those, autoTapWishedLocked and
// autoTapCostedLocked try once more in the old order when the new one
// finds nothing (withoutKeep): a cost the planner paid before still pays.

import (
	"slices"

	"github.com/google/uuid"
)

const (
	// keepPlain is a source with nothing to lose by tapping but its mana.
	keepPlain int8 = 0
	// keepUtility is a noncreature permanent with an activated ability
	// that is not a mana ability: tapped for mana, it cannot use that
	// ability until it untaps.
	keepUtility int8 = 1
	// keepManaCreature is a creature tapped for its own mana: it cannot
	// attack, or block until its controller untaps. A creature's GRANTED
	// mana (Cryptolith Rite) is already a last resort (GrantedCreature).
	keepManaCreature int8 = 2
	// keepActivating is the permanent whose own ability the payment
	// activates (tap24, #7559): tapped for mana, it spends what the
	// activation is for. A manland tapped to pay its own animation is a
	// creature that can neither attack nor block.
	keepActivating int8 = 3
)

// autoTapKeepRank is how much leaving c untapped is worth, for the
// ordering above. Read off the permanent as it is now (layers applied),
// so an animated manland is a creature and a land that lost its
// abilities has none to keep.
//
// Caller must hold g.mu (an ability's activation condition reads the
// board).
func autoTapKeepRank(g *Game, c *Card) int8 {
	if c.IsCreature() {
		return keepManaCreature
	}
	for _, ab := range activatedAbilitiesOf(c) {
		// #6996: only an ability that works on the battlefield is lost to
		// a tap. Sheltered Thicket's cycling works only from the hand
		// (AbilityFunctionsFromZone, CR 113.6), so on the battlefield it
		// is a plain dual land, not a utility land kept back.
		if !AbilityFunctionsFromZone(ab, ZoneBattlefield) {
			continue
		}
		// tap62 (#8503): nor is one whose "Activate only if …"
		// instruction (CR 602.5b) is unmet now. Arch of Orazca without
		// the city's blessing is a plain {C} land, so it pays a generic
		// before the Mountain whose {R} the rest of the turn may need.
		// Read as the board stands: a condition this payment's spell
		// would meet on resolving is not foreseen, as nothing else in
		// Keep is.
		if ab.Condition != nil && g != nil && !ab.Condition(g, c.Controller, c.InstanceID) {
			continue
		}
		return keepUtility
	}
	// tap51 (#8275): a mana row with a mana cost and a computed output
	// (Nykthos's devotion, Cabal Stronghold's basic Swamps, Crypt of
	// Agadeem's graveyard) is the land's use besides its plain row. A
	// {1} paid with Nykthos's {C} beside three Islands at devotion 4
	// leaves 3 mana where an Island leaves 4: the Islands can no longer
	// fund the {2}. Ranked as a utility land, so a plain source pays
	// first; a filter land's fixed output is not computed and keeps
	// its rank.
	for _, ab := range manaAbilitiesOf(c) {
		if ab.ManaCost != "" && ab.ProducedFunc != nil {
			return keepUtility
		}
	}
	return keepPlain
}

// stampActivating ranks the permanent an activation's own payment is
// for (the wish's spend context: an activation, its Object) last of
// every Keep tier. Ordering only, as Keep is: the source is still a
// candidate, and a cost nothing else pays still taps it.
//
// tap36 (#7926): and a mana creature the spell or ability being paid
// for targets, on the cast and the activation paths alike. An equip
// onto Llanowar Elves, or a Rancor cast on it, is for that body: tapped
// to pay, it can't attack this turn. Only a creature: a land an Aura
// targets, and the "tap it, then untap it" trick, keep the board's
// order, and a player still pays those by hand.
func stampActivating(sources []tapSource, wish *autoTapWish) {
	if wish == nil {
		return
	}
	stampEmptyKeep(sources, wish)
	if wish.spend.Purpose == SpendPurposeActivate && wish.spend.Object != uuid.Nil {
		for i := range sources {
			if sources[i].CardID == wish.spend.Object && !sources[i].LeavesHand {
				sources[i].Keep = keepActivating
			}
		}
	}
	stampTargetedCreatures(sources, wish.targets())
}

// stampTargetedCreatures is stampActivating's target half (#7926): each
// mana creature among `targets` ranks with the activating permanent,
// last of every Keep tier.
func stampTargetedCreatures(sources []tapSource, targets []uuid.UUID) {
	if len(targets) == 0 {
		return
	}
	for i := range sources {
		s := &sources[i]
		if s.Keep == keepManaCreature && !s.LeavesHand && slices.Contains(targets, s.CardID) {
			s.Keep = keepActivating
		}
	}
}

// autoTapFightRank is what tapping c for mana costs in combat (tap23):
// zero for a permanent that is not a creature, else its power, then its
// toughness, read as it is now (layers applied). The last key of both
// comparators, so between two mana creatures equal on every other key
// a Llanowar Elves pays before a Werebear that could attack or block.
// ORDERING ONLY, as Keep is.
func autoTapFightRank(c *Card) int16 {
	if !c.IsCreature() {
		return 0
	}
	p, t := c.CurrentPower(), c.CurrentToughness()
	if t < 0 {
		t = 0
	}
	p, t = min(p, 400), min(t, 63)
	return int16(1 + p*64 + t)
}

// withoutKeep clears every candidate's Keep and reports whether any was
// set: the planner's fallback to the order it used before #6690.
func withoutKeep(sources []tapSource) bool {
	any := false
	for i := range sources {
		if sources[i].Keep != keepPlain {
			sources[i].Keep = keepPlain
			any = true
		}
	}
	return any
}
