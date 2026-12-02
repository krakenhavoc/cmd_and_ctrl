package game

import (
	"strconv"
)

// devour_keyword.go — devour as a keyword an effect GIVES an object (S82
// gap7 f002, #6479): Jund's "Whenever a player casts a creature spell
// that's black, red, or green, it gains devour 5."
//
//	702.82a Devour is a static ability. "Devour N" means "As this object
//	        enters, you may sacrifice any number of creatures. This
//	        permanent enters with N +1/+1 counters on it for each creature
//	        sacrificed this way."
//
// A card that PRINTS devour declares it as its own catalog entry
// replacement (effects.Devour), and the deck importer stamps no devour
// token, so nothing here sees it. A granted instance is the token "devour
// N" in the object's ability list, given to the spell by a layer-6 record
// pinned to it (ThatSpellGains), which CR 400.7a carries onto the
// permanent it becomes. The entry look-ahead (CR 614.12) counts those
// tokens on the permanent as it would exist on the battlefield, and the
// gather adds one sacrifice EntryCardChoice per instance (riot's and
// modular's path, riot.go): the same prompt, the same counters on the
// entry event and the same Card.Devoured record a printed devour has. A
// granted instance and a printed one work separately.
//
// NUMBERED like modular: "devour 5", minted by GrantedDevourToken; a bare
// "devour" is no instance.

// KeywordDevour is CR 702.82's family word. The tokens are "devour N".
const KeywordDevour = "devour"

// devourReplacementIDBase is the seventh stride of the self-replacement
// range, after modular's sixth (modular.go).
const devourReplacementIDBase = selfReplacementIDBase + 6*MaxCatalogReplacementSlots

// DevourValue parses one ability token as "devour N".
func DevourValue(token string) (int, bool) {
	return numberedKeywordValue(token, KeywordDevour)
}

// GrantedDevourToken is the ability token an effect gives for "gains
// devour N".
func GrantedDevourToken(n int) string { return KeywordDevour + " " + strconv.Itoa(n) }

// devourKeywordReplacement is one granted devour N instance's entry
// replacement: the sacrifice choice, any number of creatures, N +1/+1
// counters each. Declining is not a graveyard trip: the creature enters
// either way, so there is no Replace.
func devourKeywordReplacement(name string, n int) ReplacementEffect {
	return ReplacementEffect{
		Watches:         []EventKind{EventZoneMove},
		EntryOnly:       true,
		SelfReplacement: true,
		Label:           name,
		PromptQuestion:  name + " — devour " + strconv.Itoa(n) + ": you may sacrifice any number of creatures as it enters.",
		RowLabel:        "Devour " + strconv.Itoa(n) + ": you may sacrifice any number of creatures as it enters; it enters with " + strconv.Itoa(n) + " +1/+1 counters on it for each.",
		EntryCardChoice: &EntryCardChoice{
			Action:    EntryCardSacrifice,
			Matches:   func(c Card) bool { return c.IsCreature() },
			AnyNumber: true,
			Devour:    n,
		},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, src *Card) bool {
			return ev.Kind == RepEventMove && ev.NewZone == ZoneBattlefield && src != nil && ev.CardID == src.InstanceID
		},
		Controller: entryKeywordController,
	}
}
