package testsl

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Each card prints one sentence whose first part applies in an earlier layer
// than the rest. The source loses all abilities in layer 6, and the later part
// must still apply (CR 613.6, #9116).

const (
	oneEffectAura  = "Enchantment — Aura"
	oneEffectEquip = "Artifact — Equipment"
)

func assertOneEffectRestriction(t *testing.T, g *game.Game, id uuid.UUID, want game.Restriction, name string, silenced bool) {
	t.Helper()
	if got := effectstest.LayeredCard(t, g, id).Effective().Restrictions; got&want != want {
		t.Errorf("%s, silenced %v: restrictions %b, want %b", name, silenced, got, want)
	}
}

// Auras and Equipment, on a 3/3 Wurm unless the row says otherwise.
func TestOnePrintedEffectOfEachAuraAndEquipment(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		want           oneEffectWant
		restricts      game.Restriction
		host           string // its type line, if it is not the Wurm
	}{
		{name: "Bard's Bow", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"reach"}, subtype: "Bard"}},
		{name: "Monk's Fist", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 3, subtype: "Monk"}},
		{name: "Black Mage's Rod", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 3, grants: 1, subtype: "Wizard"}},
		{name: "Warrior's Sword", typeLine: oneEffectEquip, want: oneEffectWant{p: 6, tough: 5, subtype: "Warrior"}},
		{name: "White Mage's Staff", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4, grants: 1, subtype: "Cleric"}},
		{name: "Paladin's Arms", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 4, subtype: "Knight"}},
		{name: "Ninja's Blades", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4, grants: 1, subtype: "Ninja"}},
		{name: "Thief's Knife", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4, grants: 1, subtype: "Rogue"}},
		{name: "Samurai's Katana", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"trample", "haste"}, subtype: "Samurai"}},
		{name: "Sage's Nouliths", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 3, grants: 1, subtype: "Cleric"}},
		{name: "Astrologian's Planisphere", typeLine: oneEffectEquip, want: oneEffectWant{grants: 1, subtype: "Wizard"}},
		// It counts itself.
		{name: "Machinist's Arsenal", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, subtype: "Artificer"}},
		// Two soul counters.
		{name: "Reaper's Scythe", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, subtype: "Assassin"}},
		{name: "Red Mage's Rapier", typeLine: oneEffectEquip, want: oneEffectWant{grants: 1, subtype: "Wizard"}},
		{name: "Summoner's Grimoire", typeLine: oneEffectEquip, want: oneEffectWant{grants: 1, subtype: "Shaman"}},
		{name: "Dark Knight's Greatsword", typeLine: oneEffectEquip, want: oneEffectWant{p: 6, tough: 3, subtype: "Knight"}},
		{name: "Dancer's Chakrams", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, grants: 1, keywords: []string{"lifelink"}, subtype: "Performer"}},
		{name: "Dragoon's Lance", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 3, subtype: "Knight"}},
		{name: "Angelic Armaments", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"flying"}, subtype: "Angel"}},
		{name: "Brotherhood Regalia", typeLine: oneEffectEquip, want: oneEffectWant{subtype: "Assassin"}, restricts: game.CantBeBlocked},
		{name: "Inner Demon", typeLine: oneEffectAura, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"flying"}, subtype: "Demon"}},
		{name: "Angelic Destiny", typeLine: oneEffectAura, want: oneEffectWant{p: 7, tough: 7, keywords: []string{"flying", "first strike"}, subtype: "Angel"}},
		{name: "Dub", typeLine: oneEffectAura, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"first strike"}, subtype: "Knight"}},
		{name: "Draconic Destiny", typeLine: oneEffectAura, want: oneEffectWant{p: 4, tough: 4, grants: 1, keywords: []string{"flying", "haste"}, subtype: "Dragon"}},
		{name: "Demonic Embrace", typeLine: oneEffectAura, want: oneEffectWant{p: 6, tough: 4, keywords: []string{"flying"}, subtype: "Demon"}},
		{name: "Fog on the Barrow-Downs", typeLine: oneEffectAura, want: oneEffectWant{subtype: "Spirit"}, restricts: game.CantAttackOrBlock},
		{name: "Retro-Mutation", typeLine: oneEffectAura, want: oneEffectWant{p: 0, tough: 1, subtype: "Turtle"}, restricts: game.CantAttack},
		{name: "Coerced to Kill", typeLine: oneEffectAura, want: oneEffectWant{p: 1, tough: 1, keywords: []string{"deathtouch"}, subtype: "Assassin"}},
		{name: "Transmogrifying Licid", typeLine: oneEffectAura, want: oneEffectWant{p: 4, tough: 4}},
		{name: "Eye of Nidhogg", typeLine: oneEffectAura, want: oneEffectWant{p: 4, tough: 2, keywords: []string{"flying", "deathtouch"}, subtype: "Dragon"}},
		{name: "Awaken the Ancient", typeLine: oneEffectAura, host: "Basic Land — Mountain", want: oneEffectWant{p: 7, tough: 7, keywords: []string{"haste"}, subtype: "Giant"}},
		{name: "Swift Reconfiguration", typeLine: oneEffectAura, want: oneEffectWant{grants: 1, subtype: "Vehicle"}},
		// One creature card in the graveyard.
		{name: "Avatar Destiny", typeLine: oneEffectAura, want: oneEffectWant{p: 4, tough: 4, subtype: "Avatar"}},
		{name: "Alien Symbiosis", typeLine: oneEffectAura, want: oneEffectWant{p: 4, tough: 4, keywords: []string{"menace"}, subtype: "Symbiote"}},
		{name: "Arachnoform", typeLine: oneEffectAura, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"reach"}, subtype: "Goblin"}},
		{name: "Call to Serve", typeLine: oneEffectAura, want: oneEffectWant{p: 4, tough: 5, keywords: []string{"flying"}, subtype: "Angel"}},
		{name: "De-evolve", typeLine: oneEffectAura, want: oneEffectWant{p: -1, tough: 3, subtype: "Salamander"}, restricts: game.CantBlock},
		{name: "Ghoulflesh", typeLine: oneEffectAura, want: oneEffectWant{p: 2, tough: 2, subtype: "Zombie"}},
		{name: "Grave Servitude", typeLine: oneEffectAura, want: oneEffectWant{p: 6, tough: 2}},
		{name: "Sinister Strength", typeLine: oneEffectAura, want: oneEffectWant{p: 6, tough: 4}},
		{name: "Super-Soldier Serum", typeLine: oneEffectAura, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"first strike", "vigilance"}, subtype: "Soldier"}},
		{name: "Tall as a Beanstalk", typeLine: oneEffectAura, want: oneEffectWant{p: 6, tough: 6, keywords: []string{"reach"}, subtype: "Giant"}},
		{name: "Amorphous Axe", typeLine: oneEffectEquip, want: oneEffectWant{p: 6, tough: 3, subtype: "Goblin"}},
		{name: "Captain's Hook", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 3, keywords: []string{"menace"}, subtype: "Pirate"}},
		{name: "Nim Deathmantle", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 5, keywords: []string{"intimidate"}, subtype: "Zombie"}},
		{name: "Psychic Paper", typeLine: oneEffectEquip, restricts: game.CantBeBlocked},
		{name: "Raven Wings", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 3, keywords: []string{"flying"}, subtype: "Bird"}},
		{name: "Runed Stalactite", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4, subtype: "Goblin"}},
		{name: "Sigiled Sword of Valeron", typeLine: oneEffectEquip, want: oneEffectWant{p: 5, tough: 3, keywords: []string{"vigilance"}, subtype: "Knight"}},
		{name: "Silverskin Armor", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4}},
		{name: "Spy Kit", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4}},
		{name: "Stalactite Dagger", typeLine: oneEffectEquip, want: oneEffectWant{p: 4, tough: 4, subtype: "Goblin"}},
	} {
		for _, silenced := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			host := game.Card{InstanceID: uuid.New(), Name: "Host", TypeLine: "Creature — Wurm", Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID}
			if tc.host != "" {
				host.TypeLine, host.Power, host.Toughness = tc.host, 0, 0
			}
			effectstest.PushBattlefieldCardWithTimestamp(g, host)
			effectstest.PushGraveyardCardForTest(me, "Filler")
			effectstest.AdvanceToMain(t, g)
			src := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: tc.name, TypeLine: tc.typeLine, OracleID: lastHostOracle(t, tc.name), Owner: me.ID, Controller: me.ID,
				Counters: map[string]int{"soul": 2},
			})
			g.WithWriteLock(func() {
				if err := g.AttachForEffect(src, game.TargetRef{Kind: game.TargetCard, ID: host.InstanceID}); err != nil {
					t.Fatalf("%s: attach: %v", tc.name, err)
				}
			})
			if silenced {
				effectstest.Gl6LoseAllAbilities(g, src)
			}
			assertOneEffect(t, g, host.InstanceID, tc.want, tc.name, silenced)
			assertOneEffectRestriction(t, g, host.InstanceID, tc.restricts, tc.name, silenced)
		}
	}
}

// Permanents that change others.
func TestOnePrintedEffectOnOtherPermanents(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		target         game.Card
		theirs         bool // the target is an opponent's
		onPlayer       bool // the source is attached to that opponent
		want           oneEffectWant
	}{
		{"Raised by Giants", "Legendary Enchantment — Background", game.Card{TypeLine: "Legendary Creature — Human", Power: 3, Toughness: 3, IsCommander: true}, false, false,
			oneEffectWant{p: 10, tough: 10, subtype: "Giant"}},
		{"Dismiss into Dream", "Enchantment", game.Card{TypeLine: "Creature — Wurm", Power: 3, Toughness: 3}, true, false,
			oneEffectWant{p: 3, tough: 3, grants: 1, subtype: "Illusion"}},
		{"Spark Rupture", "Enchantment", game.Card{TypeLine: "Legendary Planeswalker — Jace", Counters: map[string]int{game.CounterLoyalty: 3}}, false, false,
			oneEffectWant{p: 3, tough: 3}},
		{"Curse of Conformity", "Enchantment — Aura Curse", game.Card{TypeLine: "Creature — Wurm", Power: 1, Toughness: 1}, true, true,
			oneEffectWant{p: 3, tough: 3}},
		{"March of the World Ooze", "Enchantment", game.Card{TypeLine: "Creature — Wurm", Power: 3, Toughness: 3}, false, false,
			oneEffectWant{p: 6, tough: 6, subtype: "Ooze"}},
	} {
		for _, silenced := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			target := tc.target
			target.InstanceID, target.Name, target.Owner, target.Controller = uuid.New(), "Target", me.ID, me.ID
			if tc.theirs {
				target.Owner, target.Controller = opp.ID, opp.ID
			}
			effectstest.PushBattlefieldCardWithTimestamp(g, target)
			effectstest.AdvanceToMain(t, g)
			src := game.Card{InstanceID: uuid.New(), Name: tc.name, TypeLine: tc.typeLine, OracleID: lastHostOracle(t, tc.name), Owner: me.ID, Controller: me.ID}
			if tc.onPlayer {
				src.AttachedTo = game.TargetRef{Kind: game.TargetPlayer, ID: opp.ID}
			}
			effectstest.PushBattlefieldCardWithTimestamp(g, src)
			if silenced {
				effectstest.Gl6LoseAllAbilities(g, src.InstanceID)
			}
			assertOneEffect(t, g, target.InstanceID, tc.want, tc.name, silenced)
		}
	}
}

// Permanents that change themselves. Losing all abilities also takes the
// keywords and abilities the effect gave them, so only the base power and
// toughness and the type are left to check then.
func TestOnePrintedEffectOfASelfChange(t *testing.T) {
	loyalty := func(n int) map[string]int { return map[string]int{game.CounterLoyalty: n} }
	graveyard := func(g *game.Game) {
		for range 7 {
			effectstest.PushGraveyardCardForTest(g.Seats[0], "Filler")
		}
	}
	for _, tc := range []struct {
		card game.Card
		// "During turns other than yours": it is seat 1's in seat 0's turn.
		theirs bool
		setup  func(*game.Game)
		want   oneEffectWant
	}{
		{card: game.Card{Name: "Case of the Gorgon's Kiss", TypeLine: "Enchantment — Case", Solved: true},
			want: oneEffectWant{p: 4, tough: 4, keywords: []string{"deathtouch", "lifelink"}, subtype: "Gorgon"}},
		{card: game.Card{Name: "Circle of the Moon Druid", TypeLine: "Creature — Human Elf Druid", Power: 2, Toughness: 4},
			want: oneEffectWant{p: 4, tough: 2, subtype: "Bear"}},
		{card: game.Card{Name: "Gideon Blackblade", TypeLine: "Legendary Planeswalker — Gideon", Counters: loyalty(4)},
			want: oneEffectWant{p: 4, tough: 4, keywords: []string{"indestructible"}, subtype: "Soldier"}},
		{card: game.Card{Name: "Grand Master of Flowers", TypeLine: "Legendary Planeswalker — Bahamut", Counters: loyalty(7)},
			want: oneEffectWant{p: 7, tough: 7, keywords: []string{"flying", "indestructible"}, subtype: "Dragon"}},
		{card: game.Card{Name: "Kaito, Bane of Nightmares", TypeLine: "Legendary Planeswalker — Kaito", Counters: loyalty(4)},
			want: oneEffectWant{p: 3, tough: 4, keywords: []string{"hexproof"}, subtype: "Ninja"}},
		{card: game.Card{Name: "Goddric, Cloaked Reveler", TypeLine: "Legendary Creature — Human Noble", Power: 3, Toughness: 3},
			setup: func(g *game.Game) {
				g.WithWriteLock(func() {
					_ = g.CreateTokenForEffect(g.Seats[0].ID, game.Card{Name: "Bear", TypeLine: "Token Creature — Bear", Power: 2, Toughness: 2}, 2)
				})
			},
			want: oneEffectWant{p: 4, tough: 4, grants: 1, keywords: []string{"flying"}, subtype: "Dragon"}},
		{card: game.Card{Name: "Possessed Nomad", TypeLine: "Creature — Human Nomad Horror", Power: 3, Toughness: 3}, setup: graveyard,
			want: oneEffectWant{p: 4, tough: 4, grants: 1}},
		{card: game.Card{Name: "Possessed Aven", TypeLine: "Creature — Bird Soldier Horror", Power: 3, Toughness: 3}, setup: graveyard,
			want: oneEffectWant{p: 4, tough: 4, grants: 1}},
		{card: game.Card{Name: "Possessed Barbarian", TypeLine: "Creature — Human Barbarian Horror", Power: 3, Toughness: 3}, setup: graveyard,
			want: oneEffectWant{p: 4, tough: 4, grants: 1}},
		{card: game.Card{Name: "Possessed Centaur", TypeLine: "Creature — Centaur Horror", Power: 3, Toughness: 3}, setup: graveyard,
			want: oneEffectWant{p: 4, tough: 4, grants: 1}},
		{card: game.Card{Name: "Wayward Angel", TypeLine: "Creature — Angel Horror", Power: 4, Toughness: 4}, setup: graveyard,
			want: oneEffectWant{p: 7, tough: 7, keywords: []string{"trample"}}},
		{card: game.Card{Name: "Undercover Skrull", TypeLine: "Creature — Skrull Shapeshifter Villain", Power: 1, Toughness: 1}, setup: graveyard,
			want: oneEffectWant{p: 3, tough: 3, subtype: "Goblin"}},
		{card: game.Card{Name: "Awestruck Cygnet", TypeLine: "Creature — Bird Scout", Power: 2, Toughness: 1},
			setup: func(g *game.Game) {
				g.WithWriteLock(func() { g.IntensifyForEffect("test", 3, g.Battlefield.Cards[0].InstanceID) })
			},
			want: oneEffectWant{p: 4, tough: 4, keywords: []string{"flying", "vigilance"}}},
		{card: game.Card{Name: "Rusted Relic", TypeLine: "Artifact"},
			setup: func(g *game.Game) {
				for range 2 {
					effectstest.PushTestPermanent(g, g.Seats[0].ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
				}
			},
			want: oneEffectWant{p: 5, tough: 5, subtype: "Golem"}},
		{card: game.Card{Name: "Warden of the Wall", TypeLine: "Artifact"}, theirs: true,
			want: oneEffectWant{p: 2, tough: 3, keywords: []string{"flying"}, subtype: "Gargoyle"}},
	} {
		for _, silenced := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			effectstest.AdvanceToMain(t, g)
			c := tc.card
			owner := g.Seats[0].ID
			if tc.theirs {
				owner = g.Seats[1].ID
			}
			c.InstanceID, c.OracleID, c.Owner, c.Controller = uuid.New(), lastHostOracle(t, c.Name), owner, owner
			effectstest.PushBattlefieldCardWithTimestamp(g, c)
			if tc.setup != nil {
				tc.setup(g)
			}
			if !silenced {
				assertOneEffect(t, g, c.InstanceID, tc.want, c.Name, silenced)
				continue
			}
			effectstest.Gl6LoseAllAbilities(g, c.InstanceID)
			if p, tough := effectstest.PtOf(t, g, c.InstanceID); p != tc.want.p || tough != tc.want.tough {
				t.Errorf("%s without abilities is %d/%d, want %d/%d", c.Name, p, tough, tc.want.p, tc.want.tough)
			}
			if tc.want.subtype != "" && !effectstest.LayeredCard(t, g, c.InstanceID).HasSubtype(tc.want.subtype) {
				t.Errorf("%s without abilities is not a %s", c.Name, tc.want.subtype)
			}
		}
	}
}

// A creature whose later part is only a keyword or an ability loses that to the
// same effect that silences it, so what shows is its ability list: one printed
// sentence, one row. Duplicant is here to spare the exile.
func TestOnePrintedEffectOfASelfChangeIsOneWholeRow(t *testing.T) {
	for _, tc := range [][2]string{
		{"Hero of Bretagard", "it has flying and is an Angel"},
		{"Hero of Bretagard", "it has indestructible and is a God"},
		{"Skyknight Squire", "it has flying and is a Knight"},
		{"Repentant Vampire", "this creature is white and has"},
		{"Ezio, Brash Novice", "it has first strike and is an Assassin"},
		{"Duplicant", "power, toughness, and creature types"},
	} {
		var labels []string
		for _, r := range game.AbilityRowsOf(game.Card{Name: tc[0], OracleID: lastHostOracle(t, tc[0])}) {
			if r.Kind == game.AbilityRowStatic {
				labels = append(labels, r.Label)
			}
		}
		if !slices.ContainsFunc(labels, func(l string) bool { return strings.Contains(l, tc[1]) }) {
			t.Errorf("%s: no static row reads %q: %q", tc[0], tc[1], labels)
		}
	}
}
