package coverage

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// class_level_purpose_test.go — #7080: every Class level either says what
// it adds (level_adds, level_anthems), so the bot prices its level-up, or
// is on this list with why it cannot. A new Class fails here until it
// declares its levels or gives the reason.

var flatClassLevels = map[string]string{
	"Advanced Floral Invocations 2": "a perpetual +1/+1 to creature cards in the graveyard: no reader prices one",
	"Advanced Floral Invocations 3": "lands and creatures cast from the graveyard: a cast permission has no price",
	"Advanced Reconstruction 2":     "fires as cards leave the graveyard: no frequency for it",
	"Advanced Reconstruction 3":     "a cost reduction on casts from outside the hand: no reader",
	"Artificer Class 3":             "an end-step copy of an artifact: no end-step frequency",
	"Artist's Talent 2":             "a cost reduction: no reader",
	"Artist's Talent 3":             "2 more noncombat damage: the damage it adds to is not estimated",
	"Bandit's Talent 2":             "fires only on an opponent with one or no cards in hand at their upkeep: no frequency",
	"Bandit's Talent 3":             "draws for each opponent with one or no cards in hand: no frequency",
	"Barbarian Class 2":             "fires on a dice roll: no frequency",
	"Barbarian Class 3":             "a keyword grant (haste): no reader prices one a static gives",
	"Bard Class 2":                  "a cost reduction: no reader",
	"Blacksmith's Talent 2":         "a free attach at combat: no price for the attach",
	"Blacksmith's Talent 3":         "keyword grants (double strike, haste) to equipped creatures: no reader",
	"Builder's Talent 2":            "fires on a noncreature, nonland permanent entering: no frequency",
	"Does Machines 3":               "three counters that make an artifact a 0/0 creature: no price for the animation",
	"Druid Class 3":                 "turns a land into a creature: the risk to the land is not priced",
	"Fighter Class 2":               "a cost reduction on equip: no reader",
	"Fighter Class 3":               "a forced block for each attacker: no price for it",
	"Fisher's Talent 2":             "bigger tokens from a trigger that depends on the library's top card",
	"Fisher's Talent 3":             "bigger tokens from a trigger that depends on the library's top card",
	"Fortune Teller's Talent 2":     "plays from the library's top: a cast permission has no price",
	"Fortune Teller's Talent 3":     "a cost reduction on casts from outside the hand: no reader",
	"Gossip's Talent 2":             "an attacker that can't be blocked: no price for it",
	"Gossip's Talent 3":             "flickers a creature that connected: worth only its enters trigger",
	"Hunter's Talent 2":             "a pump until end of turn: worth nothing beyond the attack it joins",
	"Hunter's Talent 3":             "an end-step draw: no end-step frequency",
	"Innkeeper's Talent 2":          "ward {1}: no reader prices one a static gives",
	"Innkeeper's Talent 3":          "doubles counters on every permanent: only the +1/+1 half has a reader, on the card",
	"Intermediate Chirography 2":    "fires on the first life loss each turn: no frequency",
	"Intermediate Chirography 3":    "needs a modified creature to die that turn: no frequency",
	"Leader's Talent 2":             "fires as its controller's creatures leave: no frequency",
	"Monk Class 2":                  "a bounce: no price for a target the row has yet to pick",
	"Monk Class 3":                  "a card exiled to cast as the turn's second spell: no price for it",
	"Ninja Teen 3":                  "creatures cast from the graveyard: a cast permission has no price",
	"Paladin Class 3":               "a pump until end of turn: worth nothing beyond the attack it joins",
	"Party Dude 3":                  "a pump until end of turn: worth nothing beyond the attack it joins",
	"Ranger Class 3":                "creatures cast from the library's top: a cast permission has no price",
	"Rogue Class 2":                 "a keyword grant (menace): no reader prices one a static gives",
	"Rogue Class 3":                 "plays the cards it exiled: a cast permission has no price",
	"Scavenger's Talent 2":          "a mill of two for each sacrifice: worth too little to price",
	"Scavenger's Talent 3":          "a return paid for with three permanents: not plainly a gain",
	"Sorcerer Class 2":              "creatures that tap for restricted mana: no reader",
	"Warlock Class 3":               "loses each opponent what they lost that turn: no estimate of it",
}

func TestEveryClassLevelSaysWhatItAddsOrWhyNot(t *testing.T) {
	seen := map[string]bool{}
	levels, declared := 0, 0
	for _, s := range effects.All() {
		c := game.Card{Name: s.Name, OracleID: s.OracleID}
		for _, a := range s.Activated {
			if a.ClassLevelTo == 0 {
				continue
			}
			levels++
			key := fmt.Sprintf("%s %d", s.Name, a.ClassLevelTo)
			adds := false
			for _, p := range game.ClassLevelPurposesPtr(&c, a.ClassLevelTo) {
				// A target's until-end-of-turn pump alone (Hunter's
				// Talent 2) tells the trigger's pick, not a price.
				p.Targets = nil
				// How a pick leaves (Monk Class 2) is no price either.
				p.RemovesByBounce = false
				adds = adds || !p.IsZero()
			}
			for _, st := range s.Static {
				adds = adds || (st.Anthem != nil && st.ActiveWhen == game.ClassLevel(a.ClassLevelTo))
			}
			if adds {
				declared++
			}
			_, flat := flatClassLevels[key]
			seen[key] = true
			switch {
			case adds && flat:
				t.Errorf("%s declares what it adds but is listed as flat", key)
			case !adds && !flat:
				t.Errorf("%s declares nothing and gives no reason in flatClassLevels", key)
			}
		}
	}
	for key := range flatClassLevels {
		if !seen[key] {
			t.Errorf("flatClassLevels lists %s, which no card registers", key)
		}
	}
	if levels == 0 {
		t.Fatal("no Class level registered: the test reads nothing")
	}
	t.Logf("%d Class levels, %d say what they add", levels, declared)
}
