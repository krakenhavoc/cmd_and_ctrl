package deck

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// deck_choices_seat.go — S82 GAP10 seam S10-01 (#6479): deck-building
// choices that ARE the card's characteristics in every zone.
//
//	Built Bear                       "Legacy (During deckbuilding, circle any
//	                                  number of the following. ...)"
//	Your Favorite Missing Character  "During deckbuilding, choose any two
//	                                  colors, up to three creature types, a
//	                                  new name, and one of the following
//	                                  abilities for this card to have."
//	The Faction Dragon               "If The Faction Dragon is your commander,
//	                                  choose a faction during deck building.
//	                                  This card's mana cost is that faction's
//	                                  mana symbols."
//
// A choice made while building the deck is made before the game: the card
// is, in the game, what its owner made of it, in every zone, as though it
// were printed so. So the choice is written onto the seated card's printed
// values (deckChoiceRule.seat): a name, colours, a type line, a mana cost,
// power and toughness, keywords, and an ability the card gains as a granted
// ability bundle (game.Card.GrantedAbilities, the copiable grant of
// copy_grants.go). They are the card's copiable values (CR 707.2), so a
// copy of it is what it is, and nothing about them is a route from the game
// to a function: they are data, carried by the snapshot as the printed
// fields always were. Card.DeckChoices keeps the choice too, for an ability
// that reads it ("the chosen faction").
//
// The choices are written in C2's deck text, as every S9-07 choice is:
//
//	1 Built Bear {choice: deathtouch, mana, +1/+1}
//	1 Your Favorite Missing Character {choice: W, U, Elf, Wizard, name=Sir Fluffington, surveil}
//	1 The Faction Dragon {choice: Abzan}
//
// The grant keys below are the effects package's (cards/effects), each the
// card's own bundle; TestDeckChoiceGrantsResolve holds them to the catalog.

// Built Bear's Legacy menu: the points each choice costs, and what it is.
var builtBearOptions = []struct {
	word   string
	points int
}{
	{"flash", 1}, {"deathtouch", 1}, {"reach", 1}, {"vigilance", 1}, {"ward", 1},
	{"mana", 2}, {"+1/+1", 3}, {"+0/+2", 3}, {"draw", 4},
}

// The bundle keys of the abilities a deck-building choice gives a card.
const (
	BuiltBearWardGrant = "built-bear/ward-2"
	BuiltBearManaGrant = "built-bear/any-color"
	BuiltBearDrawGrant = "built-bear/enters-draw"

	FavoriteCharacterCounterGrant = "your-favorite-missing-character/enters-counter"
	FavoriteCharacterSurveilGrant = "your-favorite-missing-character/upkeep-surveil"
	FavoriteCharacterEquipGrant   = "your-favorite-missing-character/equip-less"
	FavoriteCharacterDamageGrant  = "your-favorite-missing-character/noncreature-ping"
)

// favoriteCharacterAbilities maps the written word to the bundle.
var favoriteCharacterAbilities = map[string]string{
	"counter": FavoriteCharacterCounterGrant,
	"surveil": FavoriteCharacterSurveilGrant,
	"equip":   FavoriteCharacterEquipGrant,
	"damage":  FavoriteCharacterDamageGrant,
}

// FavoriteCharacterNameMax caps the name a player gives Your Favorite
// Missing Character (owner answer Q28 (b)): letters and spaces only.
const FavoriteCharacterNameMax = 30

// Factions are the factions The Faction Dragon may choose (owner answer Q27
// (a)): the ten Ravnica guilds, the five Alara shards, the five Tarkir
// clans and the five Strixhaven colleges, each with its colours in WUBRG
// order. The key is the faction's watermark as Scryfall spells it.
var Factions = map[string][]string{
	"azorius": {"W", "U"}, "dimir": {"U", "B"}, "rakdos": {"B", "R"}, "gruul": {"R", "G"}, "selesnya": {"W", "G"},
	"orzhov": {"W", "B"}, "izzet": {"U", "R"}, "golgari": {"B", "G"}, "boros": {"W", "R"}, "simic": {"U", "G"},
	"bant": {"W", "U", "G"}, "esper": {"W", "U", "B"}, "grixis": {"U", "B", "R"}, "jund": {"B", "R", "G"}, "naya": {"W", "R", "G"},
	"abzan": {"W", "B", "G"}, "jeskai": {"W", "U", "R"}, "sultai": {"U", "B", "G"}, "mardu": {"W", "B", "R"}, "temur": {"U", "R", "G"},
	"lorehold": {"W", "R"}, "prismari": {"U", "R"}, "quandrix": {"U", "G"}, "silverquill": {"W", "B"}, "witherbloom": {"B", "G"},
}

func init() {
	deckChoiceRules = append(deckChoiceRules,
		deckChoiceRule{
			// Built Bear.
			phrase:    "During deckbuilding, circle any number of the following",
			want:      "any of flash, deathtouch, reach, vigilance, ward, mana, +1/+1, +0/+2, draw, e.g. {choice: deathtouch, mana}",
			normalize: choiceBuiltBear,
			optional:  true,
			seat:      seatBuiltBear,
		},
		deckChoiceRule{
			// Your Favorite Missing Character.
			phrase:    "During deckbuilding, choose any two colors, up to three creature types, a new name, and one of the following abilities",
			want:      "two colours, up to three creature types, name=<letters and spaces> and one of counter, surveil, equip, damage, e.g. {choice: W, U, Elf, name=Sir Fluffington, surveil}",
			normalize: choiceFavoriteCharacter,
			identity:  func(vals []string) []string { return append([]string(nil), vals[:2]...) },
			seat:      seatFavoriteCharacter,
		},
		deckChoiceRule{
			// The Faction Dragon.
			phrase:        "choose a faction during deck building",
			want:          "a faction (a Ravnica guild, Alara shard, Tarkir clan or Strixhaven college), e.g. {choice: Abzan}",
			normalize:     choiceFaction,
			commanderOnly: true,
			identity:      func(vals []string) []string { return append([]string(nil), Factions[strings.ToLower(vals[0])]...) },
			seat:          seatFactionDragon,
		},
	)
}

// choiceBuiltBear reads any number of different Legacy choices, returned in
// the printed order.
func choiceBuiltBear(vals []string) ([]string, bool) {
	seen := map[string]bool{}
	for _, v := range vals {
		w := strings.ToLower(strings.TrimSpace(v))
		known := false
		for _, o := range builtBearOptions {
			if o.word == w {
				known = true
			}
		}
		if !known || seen[w] {
			return nil, false
		}
		seen[w] = true
	}
	var out []string
	for _, o := range builtBearOptions {
		if seen[o.word] {
			out = append(out, o.word)
		}
	}
	return out, true
}

// BuiltBearCostIncrease is the generic mana Legacy adds: one point is free,
// and every 2 points spent beyond it is {1}.
func BuiltBearCostIncrease(vals []string) int {
	points := 0
	for _, v := range vals {
		for _, o := range builtBearOptions {
			if o.word == v {
				points += o.points
			}
		}
	}
	if points <= 1 {
		return 0
	}
	return (points - 1) / 2
}

// seatBuiltBear writes the circled choices onto Built Bear.
func seatBuiltBear(vals []string, c *game.Card) {
	c.ManaCost = addGenericMana(c.ManaCost, BuiltBearCostIncrease(vals))
	for _, v := range vals {
		switch v {
		case "flash", "deathtouch", "reach", "vigilance":
			c.Keywords = append(c.Keywords, v)
		case "ward":
			c.GrantedAbilities = append(c.GrantedAbilities, game.GrantKey(BuiltBearWardGrant))
		case "mana":
			c.GrantedAbilities = append(c.GrantedAbilities, game.GrantKey(BuiltBearManaGrant))
		case "draw":
			c.GrantedAbilities = append(c.GrantedAbilities, game.GrantKey(BuiltBearDrawGrant))
		case "+1/+1":
			c.Power++
			c.Toughness++
		case "+0/+2":
			c.Toughness += 2
		}
	}
}

// addGenericMana adds n to a mana cost's generic part.
func addGenericMana(cost string, n int) string {
	if n <= 0 {
		return cost
	}
	generic := 0
	var rest strings.Builder
	for _, sym := range strings.SplitAfter(cost, "}") {
		if sym == "" {
			continue
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(sym, "{"), "}")
		if g, err := strconv.Atoi(inner); err == nil {
			generic += g
			continue
		}
		rest.WriteString(sym)
	}
	return "{" + strconv.Itoa(generic+n) + "}" + rest.String()
}

// choiceFavoriteCharacter reads two different colours, up to three
// different creature types, one name=<name> and one ability word, in any
// order. It returns the colours (WUBRG order), "name=<name>", the ability
// word, then the creature types as the vocabulary spells them.
func choiceFavoriteCharacter(vals []string) ([]string, bool) {
	var colors, types []string
	name, ability := "", ""
	for _, v := range vals {
		v = strings.TrimSpace(v)
		lower := strings.ToLower(v)
		switch {
		case strings.HasPrefix(lower, "name="):
			n, ok := favoriteCharacterName(v[len("name="):])
			if !ok || name != "" {
				return nil, false
			}
			name = n
		case favoriteCharacterAbilities[lower] != "":
			if ability != "" {
				return nil, false
			}
			ability = lower
		case choiceColorNames[lower] != "":
			colors = append(colors, v)
		default:
			t, ok := game.CanonicalCreatureType(v)
			if !ok {
				return nil, false
			}
			for _, have := range types {
				if have == t {
					return nil, false
				}
			}
			types = append(types, t)
		}
	}
	cs, ok := choiceColors(colors, 2)
	if !ok || name == "" || ability == "" || len(types) > 3 {
		return nil, false
	}
	return append(append(cs, "name="+name, ability), types...), true
}

// favoriteCharacterName is a written name tidied: letters and single spaces,
// at most FavoriteCharacterNameMax characters, not empty.
func favoriteCharacterName(raw string) (string, bool) {
	words := strings.Fields(raw)
	n := strings.Join(words, " ")
	if n == "" || len([]rune(n)) > FavoriteCharacterNameMax {
		return "", false
	}
	for _, r := range n {
		if r != ' ' && !(r >= 'a' && r <= 'z') && !(r >= 'A' && r <= 'Z') {
			return "", false
		}
	}
	return n, true
}

// FavoriteCharacterChoice splits a normalised choice into its parts.
func FavoriteCharacterChoice(vals []string) (colors []string, name, ability string, types []string) {
	if len(vals) < 4 {
		return nil, "", "", nil
	}
	return vals[:2], strings.TrimPrefix(vals[2], "name="), vals[3], vals[4:]
}

// seatFavoriteCharacter writes the chosen name, colours, creature types and
// ability onto the card.
func seatFavoriteCharacter(vals []string, c *game.Card) {
	colors, name, ability, types := FavoriteCharacterChoice(vals)
	if name == "" {
		return
	}
	c.Name = name
	c.Colors = append([]string(nil), colors...)
	c.ColorIdentity = append([]string(nil), colors...)
	c.TypeLine = "Legendary Creature"
	if len(types) > 0 {
		c.TypeLine += " — " + strings.Join(types, " ")
	}
	if g := favoriteCharacterAbilities[ability]; g != "" {
		c.GrantedAbilities = append(c.GrantedAbilities, game.GrantKey(g))
	}
}

// choiceFaction reads one faction, returned capitalised ("Abzan").
func choiceFaction(vals []string) ([]string, bool) {
	if len(vals) != 1 {
		return nil, false
	}
	w := strings.ToLower(strings.TrimSpace(vals[0]))
	if _, ok := Factions[w]; !ok {
		return nil, false
	}
	return []string{strings.ToUpper(w[:1]) + w[1:]}, true
}

// FactionManaCost is a faction's mana symbols: one of each of its colours.
func FactionManaCost(faction string) string {
	var b strings.Builder
	for _, c := range Factions[strings.ToLower(faction)] {
		b.WriteString("{" + c + "}")
	}
	return b.String()
}

// seatFactionDragon writes the faction's mana cost, and so its colours (CR
// 202.2), onto The Faction Dragon.
func seatFactionDragon(vals []string, c *game.Card) {
	f := strings.ToLower(vals[0])
	if _, ok := Factions[f]; !ok {
		return
	}
	c.ManaCost = FactionManaCost(f)
	c.Colors = append([]string(nil), Factions[f]...)
	c.ColorIdentity = append([]string(nil), Factions[f]...)
}

// partnerCopyPhrase is Enolc, Perfect Clone's "If Enolc is one of two partner
// commanders, it's a copy of your other commander except it retains its
// name. (Including mana cost.)"
const partnerCopyPhrase = "it's a copy of your other commander except it retains its name"

// partnerCopyOf is the other commander when the i-th commander is one of two
// and prints partnerCopyPhrase. Whether the pair may be commanders together
// (partner, CR 702.124) is Validate's.
func (l *List) partnerCopyOf(i int) (cards.Card, bool) {
	if len(l.Commanders) != 2 || i < 0 || i > 1 {
		return cards.Card{}, false
	}
	c, other := l.Commanders[i], l.Commanders[1-i]
	if !strings.Contains(strings.ToLower(c.OracleText), partnerCopyPhrase) {
		return cards.Card{}, false
	}
	// Two such cards would each copy the other: neither has values of its
	// own to give, so neither is seated as a copy.
	if strings.Contains(strings.ToLower(other.OracleText), partnerCopyPhrase) {
		return cards.Card{}, false
	}
	return other, true
}

// seatPartnerCopy seats c as a copy of the other commander in every zone,
// mana cost included, keeping its own name and its own printing's picture
// (CR 707.9b: the exception is part of the copiable values).
func seatPartnerCopy(c, other cards.Card) game.Card {
	out := toGameCard(other, true)
	out.Name = c.Name
	out.ScryfallID = c.ID.String()
	return out
}
