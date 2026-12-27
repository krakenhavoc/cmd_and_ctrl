package testsl

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 613.6: one printed effect that spans layers carries on in the later ones
// though its source lost its abilities in layer 6 (#8894). "Other creatures
// are Bears" and "have base power and toughness 2/2" are one sentence on Kudo,
// so the two halves are never apart. Separate printed abilities do stop.

type oneEffectWant struct {
	p, tough int // checked when tough > 0
	grants   int // granted ability bundles
	keywords []string
	subtype  string
	green    bool
}

func TestOnePrintedEffectOutlivesItsSourcesAbilities(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		// The permanent the effect changes, seat 0's.
		target game.Card
		stolen bool // owned by seat 1
		extra  int  // more enchantments seat 0 controls
		want   oneEffectWant
	}{
		{"Bello, Bard of the Brambles", "Legendary Creature — Raccoon Bard", game.Card{TypeLine: "Artifact", ManaCost: "{4}"}, false, 0,
			oneEffectWant{p: 4, tough: 4, grants: 1, keywords: []string{"indestructible", "haste"}, subtype: "Elemental"}},
		{"Kudo, King Among Bears", "Legendary Creature — Bear", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{p: 2, tough: 2, subtype: "Bear"}},
		{"Graaz, Unstoppable Juggernaut", "Legendary Artifact Creature — Juggernaut", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{p: 5, tough: 3, subtype: "Juggernaut"}},
		{"Ambush Commander", "Creature — Elf", game.Card{TypeLine: "Basic Land — Forest"}, false, 0,
			oneEffectWant{p: 1, tough: 1, subtype: "Elf", green: true}},
		{"Ygra, Eater of All", "Legendary Creature — Elemental Cat", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{grants: 1, subtype: "Food"}},
		{"Ragost, Deft Gastronaut", "Legendary Creature — Lobster Citizen", game.Card{TypeLine: "Artifact"}, false, 0,
			oneEffectWant{grants: 1, subtype: "Food"}},
		{"Dan Lewis", "Legendary Creature — Human", game.Card{TypeLine: "Artifact"}, false, 0,
			oneEffectWant{grants: 2, subtype: "Equipment"}},
		{"Bram, Baguette Brawler", "Legendary Creature — Human Peasant", game.Card{TypeLine: "Artifact — Food"}, false, 0,
			oneEffectWant{grants: 2, subtype: "Equipment"}},
		{"Gemcutter Buccaneer", "Creature — Orc Pirate", game.Card{TypeLine: "Artifact — Treasure"}, false, 0,
			oneEffectWant{grants: 3, subtype: "Equipment"}},
		{"Senator Peacock", "Legendary Creature — Bird Advisor", game.Card{TypeLine: "Artifact"}, false, 0,
			oneEffectWant{grants: 1, subtype: "Clue"}},
		{"Mephidross Vampire", "Creature — Vampire", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{grants: 1, subtype: "Vampire"}},
		{"Don Andres, the Renegade", "Legendary Creature — Vampire Pirate", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6}, true, 0,
			oneEffectWant{p: 8, tough: 8, keywords: []string{"menace", "deathtouch"}, subtype: "Pirate"}},
		{"Kylem All-Star", "Creature — Human", game.Card{TypeLine: "Enchantment"}, false, 0,
			oneEffectWant{grants: 1, subtype: "Gold"}},
		{"The Bloodbile Swarm", "Legendary Creature — Insect", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{grants: 1, subtype: "Blood"}},
		{"Phyrexian Adapter", "Creature — Phyrexian", game.Card{TypeLine: "Token Artifact — Incubator"}, false, 0,
			oneEffectWant{grants: 1, subtype: "Clue"}},
		{"Gourmand's Talent", "Enchantment — Class", game.Card{TypeLine: "Artifact"}, false, 0,
			oneEffectWant{grants: 1, subtype: "Food"}},
		{"Arterial Alchemy", "Enchantment", game.Card{TypeLine: "Token Artifact — Blood"}, false, 0,
			oneEffectWant{grants: 2, subtype: "Equipment"}},
		{"Opalescence", "Enchantment", game.Card{TypeLine: "Enchantment", ManaCost: "{3}"}, false, 0,
			oneEffectWant{p: 3, tough: 3}},
		{"Starfield of Nyx", "Enchantment", game.Card{TypeLine: "Enchantment", ManaCost: "{3}"}, false, 4,
			oneEffectWant{p: 3, tough: 3}},
		{"March of the Machines", "Enchantment", game.Card{TypeLine: "Artifact", ManaCost: "{3}"}, false, 0,
			oneEffectWant{p: 3, tough: 3}},
		{"Life and Limb", "Enchantment", game.Card{TypeLine: "Basic Land — Forest"}, false, 0,
			oneEffectWant{p: 1, tough: 1, subtype: "Saproling", green: true}},
		{"Nature's Revolt", "Enchantment", game.Card{TypeLine: "Land"}, false, 0,
			oneEffectWant{p: 2, tough: 2}},
		{"Natural Emergence", "Enchantment", game.Card{TypeLine: "Land"}, false, 0,
			oneEffectWant{p: 2, tough: 2, keywords: []string{"first strike"}}},
		{"Aurification", "Enchantment", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6, Counters: map[string]int{"gold": 1}}, false, 0,
			oneEffectWant{keywords: []string{"defender"}, subtype: "Wall"}},
		{"Bludgeon Brawl", "Enchantment", game.Card{TypeLine: "Artifact", ManaCost: "{3}"}, false, 0,
			oneEffectWant{grants: 2, subtype: "Equipment"}},
		{"Armed with Proof", "Enchantment", game.Card{TypeLine: "Artifact — Clue"}, false, 0,
			oneEffectWant{grants: 2, subtype: "Equipment"}},
		{"Mister Cheddar, Cheese Sliver", "Legendary Creature — Rat Sliver", game.Card{TypeLine: "Creature — Rat", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{keywords: []string{"ratmanship"}, subtype: "Sliver"}},
		{"Jandor, Fortuned Traveler", "Legendary Creature — Human Citizen", game.Card{TypeLine: "Creature — Horse", Power: 6, Toughness: 6}, false, 0,
			oneEffectWant{grants: 1, subtype: "Mount"}},
		{"Sigarda's Summons", "Enchantment", game.Card{TypeLine: "Creature — Wurm", Power: 6, Toughness: 6, Counters: map[string]int{game.CounterPlusOne: 1}}, false, 0,
			oneEffectWant{p: 5, tough: 5, keywords: []string{"flying"}, subtype: "Angel"}},
	} {
		for _, silenced := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			src := effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, lastHostOracle(t, tc.name), 4, 4)
			c := tc.target
			c.InstanceID, c.Name, c.Owner, c.Controller = uuid.New(), "Target", me.ID, me.ID
			if tc.stolen {
				c.Owner = g.Seats[1].ID
			}
			target := effectstest.PushBattlefieldCardWithTimestamp(g, c)
			for range tc.extra {
				effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
					InstanceID: uuid.New(), Name: "Enchantment", TypeLine: "Enchantment", ManaCost: "{3}", Owner: me.ID, Controller: me.ID,
				})
			}
			effectstest.AdvanceToMain(t, g)
			if silenced {
				effectstest.Gl6LoseAllAbilities(g, src)
				if !effectstest.LayeredCard(t, g, src).HasLostAllAbilities() {
					t.Fatalf("%s: setup: it kept its abilities", tc.name)
				}
			}
			assertOneEffect(t, g, target, tc.want, tc.name, silenced)
		}
	}
}

func assertOneEffect(t *testing.T, g *game.Game, id uuid.UUID, want oneEffectWant, name string, silenced bool) {
	t.Helper()
	if want.tough > 0 {
		if p, tough := effectstest.PtOf(t, g, id); p != want.p || tough != want.tough {
			t.Errorf("%s, silenced %v: the target is %d/%d, want %d/%d", name, silenced, p, tough, want.p, want.tough)
		}
	}
	card := effectstest.LayeredCard(t, g, id)
	if want.subtype != "" && !card.HasSubtype(want.subtype) {
		t.Errorf("%s, silenced %v: the target is not a %s", name, silenced, want.subtype)
	}
	if n := len(card.Effective().GrantedAbilities); n != want.grants {
		t.Errorf("%s, silenced %v: the target has %d granted abilities, want %d", name, silenced, n, want.grants)
	}
	for _, kw := range want.keywords {
		if !effectstest.Gl6HasKeyword(t, g, id, kw) {
			t.Errorf("%s, silenced %v: the target has no %s", name, silenced, kw)
		}
	}
	if want.green && !slices.Equal(card.EffectiveColors(), []string{"G"}) {
		t.Errorf("%s, silenced %v: the target's colors are %v, want green", name, silenced, card.EffectiveColors())
	}
}

// The ability list shows one row for one ability, the first, so that row says
// everything the effect does.
func TestOnePrintedEffectIsOneWholeRow(t *testing.T) {
	for name, half := range map[string]string{
		"Bello, Bard of the Brambles":   "4/4 Elemental creature in addition to its other types and has indestructible, haste",
		"Kudo, King Among Bears":        "2/2 and are Bears",
		"Graaz, Unstoppable Juggernaut": "5/3 and are Juggernauts",
		"Ambush Commander":              "1/1 green Elf creatures",
		"Ygra, Eater of All":            "Food artifacts in addition to their other types and have",
		"Ragost, Deft Gastronaut":       "Foods in addition to their other types and have",
		"Dan Lewis":                     "Equipment in addition to their other types and have",
		"Bram, Baguette Brawler":        "an Equipment with equip {1} and",
		"Gemcutter Buccaneer":           "Equipment in addition to their other types and have",
		"Senator Peacock":               "Clues in addition to their other types and have",
		"Mephidross Vampire":            "Vampire in addition to its other creature types and has",
		"Don Andres, the Renegade":      "gets +2/+2, has menace and deathtouch, and is a Pirate",
		"Kylem All-Star":                "Gold artifacts in addition to their other types and have",
		"The Bloodbile Swarm":           "Blood artifacts in addition to their other types and have",
		"Phyrexian Adapter":             "other types, and have the respective abilities of those tokens",
		"Gourmand's Talent":             "Foods in addition to their other types and have",
		"Arterial Alchemy":              "Equipment in addition to their other types and have",
		"Opalescence":                   "and has base power and base toughness",
		"Starfield of Nyx":              "and has base power and base toughness",
		"March of the Machines":         "artifact creature with power and toughness",
		"Life and Limb":                 "1/1 green Saproling creatures and Forest lands",
		"Nature's Revolt":               "2/2 creatures that are still lands",
		"Natural Emergence":             "2/2 creatures with first strike",
		"Aurification":                  "and has defender",
		"Bludgeon Brawl":                "an Equipment with equip {X} and",
		"Armed with Proof":              "Equipment in addition to their other types and have",
		"Mister Cheddar, Cheese Sliver": "Rat Slivers in addition to their other types and have ratmanship",
		"On Serra's Wings":              "is legendary, gets +1/+1, and has flying",
		"Blue Mage's Cane":              "gets +0/+2, is a Wizard in addition to its other types, and has",
		"Dismiss into Dream":            "Illusion in addition to its other types and has",
	} {
		n := 0
		for _, r := range game.AbilityRowsOf(game.Card{Name: name, OracleID: lastHostOracle(t, name)}) {
			if r.Kind == game.AbilityRowStatic && strings.Contains(r.Label, half) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%s: %d static rows read %q, want 1", name, n, half)
		}
	}
}

// Bello's own ruling, with the real card that makes it matter: Kenrith's
// Transformation is in his preconstructed deck.
func TestBelloUnderKenrithsTransformationStillMakesFourFours(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	bello := effectstest.B12Push(g, me.ID, "Bello, Bard of the Brambles", "Legendary Creature — Raccoon Bard", lastHostOracle(t, "Bello, Bard of the Brambles"), 3, 3)
	relic := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Big Relic", TypeLine: "Artifact", ManaCost: "{4}", Owner: me.ID, Controller: me.ID,
	})
	effectstest.Enchant(t, g, "Kenrith's Transformation", effectstest.KenrithTransformOracle, bello)
	if p, tough := effectstest.PtOf(t, g, relic); p != 4 || tough != 4 || !effectstest.LayeredCard(t, g, relic).IsCreature() {
		t.Errorf("the relic is %d/%d, want a 4/4 creature", p, tough)
	}
	effectstest.AssertKeywords(t, g, relic, "indestructible", "haste")
}

// Ygra's granted ability really works, not just shows.
func TestYgraWithoutAbilitiesStillGrantsTheFoodAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ygra := effectstest.B12Push(g, me.ID, "Ygra, Eater of All", "Legendary Creature — Elemental Cat", lastHostOracle(t, "Ygra, Eater of All"), 6, 6)
	wurm := effectstest.B12Push(g, me.ID, "Wurm", "Creature — Wurm", "", 6, 6)
	effectstest.AdvanceToMain(t, g)
	effectstest.Gl6LoseAllAbilities(g, ygra)
	effectstest.FloatForTest(g, me, "CC")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, wurm, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate the Food ability: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if d := me.Life - life; d != 3 {
		t.Errorf("gained %d life, want 3", d)
	}
}

// Earl of Squirrel's two sentences are two abilities: the type part began in
// layer 4 and stays, the +1/+1 is another ability and stops with its source.
func TestASeparateAbilityStopsWithItsSource(t *testing.T) {
	for _, silenced := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		earl := effectstest.B12Push(g, me.ID, "Earl of Squirrel", "Creature — Squirrel Advisor", lastHostOracle(t, "Earl of Squirrel"), 4, 4)
		token := effectstest.B12Push(g, me.ID, "Wurm", "Token Creature — Wurm", "", 6, 6)
		effectstest.AdvanceToMain(t, g)
		want := 7
		if silenced {
			effectstest.Gl6LoseAllAbilities(g, earl)
			want = 6
		}
		if !effectstest.LayeredCard(t, g, token).HasSubtype("Squirrel") {
			t.Errorf("silenced %v: the token is not a Squirrel", silenced)
		}
		if p, _ := effectstest.PtOf(t, g, token); p != want {
			t.Errorf("silenced %v: the token's power is %d, want %d", silenced, p, want)
		}
	}
}

// The parts of one printed ability on an Aura, an Equipment and a creature that
// changes itself (#9116).
func TestOnePrintedEffectOfAnAuraAnEquipmentAndASelfChange(t *testing.T) {
	for _, silenced := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Wurm", 3, 3)
		effectstest.AdvanceToMain(t, g)
		wings := effectstest.Enchant(t, g, "On Serra's Wings", lastHostOracle(t, "On Serra's Wings"), host)
		if silenced {
			effectstest.Gl6LoseAllAbilities(g, wings)
		}
		assertOneEffect(t, g, host, oneEffectWant{p: 4, tough: 4, keywords: []string{"flying", "vigilance", "lifelink"}}, "On Serra's Wings", silenced)

		cane := effectstest.SeedEquipment(g, me.ID, "Blue Mage's Cane", lastHostOracle(t, "Blue Mage's Cane"))
		effectstest.FloatForTest(g, me, "CCCC")
		effectstest.EquipTo(t, g, me.ID, cane, host)
		if silenced {
			effectstest.Gl6LoseAllAbilities(g, cane)
		}
		assertOneEffect(t, g, host, oneEffectWant{p: 4, tough: 6, grants: 1, subtype: "Wizard"}, "Blue Mage's Cane", silenced)

		operative := effectstest.B12Push(g, me.ID, "Futurist Operative", "Creature — Human Ninja", lastHostOracle(t, "Futurist Operative"), 3, 4)
		g.WithWriteLock(func() { _ = g.TapTargetForEffect(operative) })
		if silenced {
			effectstest.Gl6LoseAllAbilities(g, operative)
		}
		assertOneEffect(t, g, operative, oneEffectWant{p: 1, tough: 1, subtype: "Citizen"}, "Futurist Operative", silenced)
	}
}
