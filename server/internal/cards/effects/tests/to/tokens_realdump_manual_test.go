package teststo

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// tokens_realdump_manual_test.go — #1127, and the guard ADR 0078
// decision 8 asks for. Opt-in against the real Scryfall bulk dump,
// gated on CMDCTRL_SCRYFALL_DUMP so ordinary CI never touches it (the
// file is ~630MB and is not in the repo):
//
//	CMDCTRL_SCRYFALL_DUMP=data/scryfall/default-cards.json \
//	  go test ./internal/cards/effects/ -run RealDumpEveryTokenTemplate -v
//
// e2e-nightly.yml has the dump and runs it there.
//
// WHY A TOKEN TEMPLATE IS CHECKED AGAINST A PRINTED TOKEN CARD. A
// template's Name, type line, P/T and Colors are the token's
// CHARACTERISTICS, and the printed token card is the published record
// of what they are. #1127 is what happens without this test: 21 rows
// declared no colour where every printing of that token is coloured,
// which is a rules bug — a colourless Soldier dodges protection from
// white, is missed by a white lord, survives "destroy all nonwhite
// creatures" and counts wrongly anywhere `Colors` is read — and it sat
// in the table until somebody matched the whole table against the dump
// by hand.
//
// It is also the precondition for ADR 0078's art: a template that
// matches no printing can be given no picture, so this list and that
// one are the same list.
//
// The match is ADR 0078 decision 3's identity rule, minus the art
// half: pool filters (3a) then name / type line / P/T / colours (3b).
// Keywords are decision 3c's soft preference and are deliberately NOT
// compared — the template's Keywords are what the ENGINE grants and
// Scryfall's are what that piece of card prints, and the two disagree
// harmlessly (a Wurmcoil half carries deathtouch; the shared base row
// carries nothing). When #1115 builds the resolver, this test should
// call it instead of re-implementing the rule here.

// knownUnmatchedTokens are the templates that deliberately match no
// printed token card, each with the reason. The test fails on a set
// difference in EITHER direction: a template that stops matching is a
// regression, and a template on this list that starts matching is a
// stale exemption to delete.
var knownUnmatchedTokens = map[string]string{
	// Master of the Wild Hunt Avatar (MTGO Vanguard) creates "a green creature
	// token that's a 2/2 Wolf, a 2/3 Antelope with forestwalk, a 3/2 Cat with
	// shroud, or a 4/4 Rhino with trample, chosen at random". The Wolf and the
	// Rhino are printed tokens; no Antelope or Cat token card with these
	// characteristics was ever printed. The templates follow the oracle text.
	"2/3 green Antelope with forestwalk": "no Antelope token card was printed for Master of the Wild Hunt Avatar",
	"3/2 green Cat with shroud":          "no 3/2 Cat token card was printed for Master of the Wild Hunt Avatar",

	// Court of Embereth (Wilds of Eldraine Commander) creates "a 3/1 red
	// Knight creature token". The only Knight token cards in the dump are 2/2
	// white and 3/3 white ones; no 3/1 red Knight was printed. The template
	// follows the oracle text.
	"3/1 red Knight": "no 3/1 red Knight token card was printed for Court of Embereth",

	// Spawning Pit is a 2004 artifact and its token — "create a 2/2
	// colorless Spawn artifact creature token" — was never printed as
	// a token card; token cards start in 2007. The template is right
	// and the dump simply has no such record. (The dump's "Spawn" is
	// a 3/3 red one from a different card, and "Eldrazi Spawn" is its
	// own token this table already carries.)
	"2/2 colorless Spawn artifact": "no token card was ever printed for Spawning Pit's Spawn",

	// The Eagles Are Coming! (The Hobbit) creates "a 4/4 white Bird
	// Soldier creature token with flying". The dump's only 4/4 Bird
	// Soldier token card (thob) lists no colour, but the token is what
	// the card's oracle text makes it: white, which matters for
	// protection and "destroy target white creature". The template
	// follows the oracle text, as the table's header says it must.
	"4/4 white Bird Soldier with flying": "the printed Bird Soldier token card carries no colour in the dump; the oracle text of The Eagles Are Coming! says white",

	// Carrion (Visions, 1997) creates "X 0/1 black Insect creature
	// tokens". No 0/1 Insect token card of any colour exists in the
	// dump (a Scryfall search for t:token t:insect pow=0 tou=1 finds
	// none), for the same reason as Spawning Pit: the card predates
	// token cards. The template follows the oracle text (#2096).
	"0/1 black Insect": "no token card was ever printed for Carrion's Insects",

	// Tombstone Stairwell (Mirage, 1996) creates "a 2/2 black Zombie
	// creature token with haste named Tombspawn" (#1997). It predates
	// token cards, and no Tombspawn token card was ever printed. The
	// template follows the oracle text.
	"2/2 black Zombie with haste named Tombspawn": "no token card was ever printed for Tombstone Stairwell's Tombspawn",

	// Nested Ghoul (Mirrodin, 2003) creates "a 2/2 black Phyrexian
	// Zombie creature token". It predates token cards, and the dump has
	// no 2/2 black Phyrexian Zombie token card (the Phyrexian subtype
	// came with the 2021 oracle pass). The template follows the oracle
	// text.
	"2/2 black Phyrexian Zombie": "no Phyrexian Zombie token card was ever printed for Nested Ghoul",

	// Wurmcoil Engine's current oracle says "3/3 colorless Phyrexian
	// Wurm artifact creature token"; the printed token card, from
	// 2010, is named "Wurm" — it predates the 2021 Phyrexian subtype
	// pass. Decision (#1127): keep "Phyrexian Wurm". The engine
	// follows the current oracle because that is what the RULES read
	// — "Phyrexian" and "Wurm" are both subtypes a lord or a removal
	// spell can name — and a token card is a prop, not a rules text.
	// The cost is that this row keeps the text fallback until someone
	// pins an id through ADR 0078 decision 6's override seam.
	"3/3 colorless Phyrexian Wurm artifact": "printed token card says \"Wurm\"; the engine follows the current oracle",

	// Shuri, Vibranium Technologist (Marvel Super Heroes Commander) creates
	// "a 1/1 colorless Robot Hero artifact creature token with flying". The
	// only printed Robot Hero token card (tmsc) is 2/1, so no printing
	// matches a 1/1; the template follows the card's oracle text (#4455).
	"1/1 colorless Robot Hero artifact with flying": "the only printed Robot Hero token card is 2/1; Shuri, Vibranium Technologist's oracle text says 1/1",

	// Blessed Sanctuary (Jumpstart) creates "a 2/2 white Unicorn creature
	// token". The dump has no Unicorn token card of that size and colour,
	// so no printing matches; the template follows the card's oracle text
	// (#4893).
	"2/2 white Unicorn": "no 2/2 white Unicorn token card was ever printed; Blessed Sanctuary's oracle text says 2/2 white",
	// Wurmquake (Phyrexia: All Will Be One, #5479) creates "an X/X green
	// Phyrexian Wurm creature token with trample and toxic 1". Its printed
	// token card (ONC) is */*, which a fixed size can never match; the
	// template is 0/0 and the card sets X as it creates the token.
	"0/0 green Phyrexian Wurm with trample and toxic 1": "the printed token card is */*; Wurmquake sets X/X as it creates it",
	// Kura, the Boundless Sky (Kamigawa: Neon Dynasty) creates "an X/X green Spirit
	// creature token, where X is the number of lands you control". The printed token
	// card is */*; the card sets X/X as it creates the token.
	"0/0 green Spirit": "the printed token card is */*; Kura, the Boundless Sky sets X/X as it creates it",
	// Stitcher Geralf creates "an X/X blue Zombie creature token"; the printed token card is */*.
	"0/0 blue Zombie": "the printed token card is */*; Stitcher Geralf sets X/X as it creates it",
	// Corpseweft creates "a tapped X/X black Zombie Horror creature token"; the printed token card is */*.
	"0/0 black Zombie Horror": "the printed token card is */*; Corpseweft sets X/X as it creates it",
	// Soul Separator creates a black Zombie with power and toughness equal to the exiled card's; the printed token card is */*.
	"0/0 black Zombie": "the printed token card is */*; Soul Separator sets its power and toughness as it creates it",
	// Cynette, Jelly Drover creates "a 1/1 blue Jellyfish creature token with flying"; Scryfall lists no token card for her.
	"1/1 blue Jellyfish with flying": "no Jellyfish token card was printed for Cynette, Jelly Drover",
	// Psemilla, Meletian Poet (Foundations Jumpstart) creates "a 2/2 white Nymph
	// enchantment creature token". No Nymph token card was ever printed, so the
	// template follows the card's oracle text (as Shuri's Robot Hero does).
	"2/2 white Nymph enchantment creature": "no Nymph token card was ever printed; Psemilla, Meletian Poet's oracle text says a 2/2 white Nymph enchantment creature",
	// Balefang the Unslayable creates "a tapped Baneslayer Angel token"; Scryfall lists no token card for it.
	"5/5 white Angel named Baneslayer Angel": "no Baneslayer Angel token card was printed for Balefang the Unslayable",
	// Nivea, Beloved Battlemage (Mystery Booster Commander) creates an Akroma, Angel of Wrath
	// token; no such token card is in the dump, so the template follows the card's oracle text.
	"6/6 white Legendary Angel named Akroma, Angel of Wrath with flying, first strike, vigilance, trample, haste and protection from black and from red": "no Akroma token card is in the dump; Nivea's oracle text defines it",

	// Jeskai Baller (Mystery Booster 2) creates "a 1/1 white Athlete creature
	// token". The Athlete token was never printed as a token card; the
	// template follows the oracle text.
	"1/1 white Athlete": "no Athlete token card was printed for Jeskai Baller",

	// Worzel, the Protector (Mystery Booster Commander) creates "ten Scryb Sprites tokens". Scryb Sprites
	// is printed only as a card ("Creature — Faerie"), never as a token card; the template follows the oracle text.
	"1/1 green Faerie with flying named Scryb Sprites": "Scryb Sprites was never printed as a token card; Worzel's oracle text says a green 1/1 Faerie with flying",

	// Monkey Cage (Jumpstart 2022, Mercadian Masques) creates "X 2/2 green Monkey
	// creature tokens". No Monkey token card was printed for it; the template follows
	// the oracle text.
	"2/2 green Monkey": "no Monkey token card was printed for Monkey Cage",
	// Questing Phelddagrif (Secret Lair Drop) makes "a 1/1 green Hippo creature token"; the only Hippo token card in the dump is a 3/3.
	"1/1 green Hippo": "no 1/1 green Hippo token card in the dump; Questing Phelddagrif prints the token in its text",
	// Marath, Will of the Wild (Commander Legends) creates "an X/X green Elemental creature
	// token". The printed token card is */*, which a fixed size can never match; the template is
	// 0/0 and the card sets X/X as it creates the token.
	"0/0 green Elemental": "the printed token card is */*; Marath, Will of the Wild sets X/X as it creates it",
	// Profane Transfusion (Commander Legends) creates "an X/X colorless Horror artifact creature
	// token". The printed token card is */*, which a fixed size can never match; the template is
	// 0/0 and the card sets X/X as it creates the token.
	"0/0 colorless Horror artifact": "the printed token card is */*; Profane Transfusion sets X/X as it creates it",
	// Grakmaw, Skyclave Ravager creates "an X/X black and green Hydra creature token"; the printed
	// token card is */* (and lists no colours), so a fixed size never matches.
	"0/0 black and green Hydra": "the printed token card is */*; Grakmaw, Skyclave Ravager sets X/X as it creates it",
	// Experimental Overload (Core Set 2021) creates "an X/X blue and red Weird creature token". The printed
	// token card is */*, which a fixed size can never match; the template is 0/0 and the card sets X/X as it
	// creates the token.
	"0/0 blue and red Weird": "the printed token card is */*; Experimental Overload sets X/X as it creates it",
	// Chainer's Torment (Dominaria) chapter III creates "an X/X black Nightmare Horror creature token". The
	// printed token card is */*, which a fixed size can never match; the template is 0/0 and the card sets
	// X/X as it creates the token.
	"0/0 black Nightmare Horror": "the printed token card is */*; Chainer's Torment sets X/X as it creates it",
	// Kin-Tree Invocation (Khans of Tarkir) creates "an X/X black and green Spirit Warrior creature token".
	// The printed token card is */*, which a fixed size can never match; the template is 0/0 and the card
	// sets X/X as it creates the token.
	"0/0 black and green Spirit Warrior": "the printed token card is */*; Kin-Tree Invocation sets X/X as it creates it",

	// Thunderheads (Weatherlight) creates "a 3/3 blue Weird creature token with defender and flying". The
	// only printed token is the Weird face of the Weird // Goblin double-faced token (GK1), and the match
	// reads a token card's top-level characteristics, not its faces.
	"3/3 blue Weird with defender and flying": "printed only as a face of a double-faced token (Thunderheads)",

	// Kalitas, Bloodchief of Ghet creates "a black Vampire creature token" whose power and toughness are the
	// destroyed creature's; the printed token card is */*, which a fixed size can never match.
	"0/0 black Vampire": "the printed token card is */*; Kalitas, Bloodchief of Ghet sets its power and toughness as it creates it",

	// Dune-Brood Nephilim (Guildpact) creates "a 1/1 colorless Sand creature token for each land you control". The
	// token was never printed as a token card, so the dump has no Sand to match.
	"1/1 colorless Sand": "no token card was ever printed for Dune-Brood Nephilim's Sand",

	// Tomb of Urami (Saviors of Kamigawa) creates "Urami, a legendary 5/5 black Demon Spirit creature token
	// with flying". No token card was printed for Urami (a 2005 card); the template follows the oracle text.
	"5/5 black Legendary Demon Spirit named Urami with flying": "no Urami token card was printed for Tomb of Urami",

	// Rukh Egg (Eighth Edition) creates "a 4/4 red Bird creature token with flying". Its current
	// Oracle text says Bird; the only printed token card is the older "Rukh" (Token Creature — Rukh),
	// so no 4/4 red Bird token card exists. The template follows the oracle text.
	"4/4 red Bird with flying": "no 4/4 red Bird token card was printed for Rukh Egg (the printed token is named Rukh)",
	// Penumbra Kavu (Apocalypse) creates "a 3/3 black Kavu creature token" and Haunted Angel
	// "a 3/3 black Angel creature token with flying"; neither was ever printed as a token card
	// (the only Kavu token is the all-colours one, and the Angel tokens are white or blue).
	"3/3 black Kavu":              "no 3/3 black Kavu token card was printed; Penumbra Kavu's oracle text says 3/3 black",
	"3/3 black Angel with flying": "no 3/3 black Angel token card was printed; Haunted Angel's oracle text says 3/3 black with flying",

	// Pure Reflection (Invasion) creates "an X/X white Reflection creature token". No token card was
	// ever printed for it (the dump's Reflection is a 3/2 blue one from Alirios); the template is 0/0 and
	// the card sets X/X as it creates the token.
	"0/0 white Reflection": "no token card was printed for Pure Reflection's X/X white Reflection; the card sets X/X as it creates it",

	// Infernal Genesis (Prophecy, S82 OLD batch 675) creates "1/1 black Minion
	// creature tokens". The only black Minion token card in the dump is a */*
	// one; no 1/1 black Minion was printed. The template follows the oracle text.
	"1/1 black Minion": "no 1/1 black Minion token card was printed for Infernal Genesis",

	// Keeper of the Beasts (Exodus, 1998) creates "a 2/2 green Beast creature
	// token"; no Beast token card of that size was printed for it.
	"2/2 green Beast": "no 2/2 green Beast token card was printed for Keeper of the Beasts",
	// Spike Breeder (Stronghold, S82 OLD batch 748) creates "a 1/1 green Spike
	// creature token". The card is from 1998 and its token was never printed as
	// a token card; the dump has no Spike token. The template follows the oracle
	// text.
	"1/1 green Spike": "no 1/1 green Spike token card was printed for Spike Breeder",
	// Spirit Mirror (Tempest, S82 OLD batch 769) creates "a 2/2 white Reflection creature
	// token" and Mongrel Pack "four 1/1 green Dog creature tokens". Neither was printed as
	// a token card (the dump's Reflection is a 3/2 blue one and its Dogs are white). The
	// templates follow the oracle text.
	"2/2 white Reflection": "no 2/2 white Reflection token card was printed for Spirit Mirror",
	"1/1 green Dog":        "no 1/1 green Dog token card was printed for Mongrel Pack",

	// Diamond Kaleidoscope (Visions, 1997, S82 OLD batch 788) creates "a 0/1
	// colorless Prism artifact creature token"; no Prism token card was ever
	// printed, as token cards start in 2007. The template follows the oracle text.
	"0/1 colorless Prism artifact": "no Prism token card was printed for Diamond Kaleidoscope",

	// Goblin Scouts (Mirage, 1996) creates "three 1/1 red Goblin Scout creature
	// tokens with mountainwalk"; token cards start in 2007 and none was printed
	// for it. The template follows the oracle text.
	"1/1 red Goblin Scout with mountainwalk": "no Goblin Scout token card was printed for Goblin Scouts",

	// Mirage (1996) predates token cards: Jungle Patrol makes "a 0/1 green
	// Wall creature token with defender named Wood" and Basalt Golem "a 0/2
	// colorless Wall artifact creature token with defender". Neither was ever
	// printed as a token card; the templates follow the oracle text.
	"0/1 green Wall with defender named Wood":   "no Wood token card was printed for Jungle Patrol (S82 OLD b813)",
	"0/2 colorless Wall artifact with defender": "no 0/2 Wall artifact token card was printed for Basalt Golem (S82 OLD b813)",

	// Errand of Duty (Alliances, 1996, S82 OLD batch 817) creates "a 1/1 white Knight
	// creature token with banding"; no Knight token with banding was ever printed, as
	// token cards start in 2007. The template follows the oracle text.
	"1/1 white Knight with banding": "no Knight token with banding was printed for Errand of Duty",
	// Wall of Kelp (Homelands, S82 OLD batch 821) creates "a 0/1 blue Plant Wall
	// creature token with defender named Kelp". The card is from 1996 and its
	// token was never printed as a token card. The template follows the oracle
	// text.
	"0/1 blue Plant Wall named Kelp with defender": "no Kelp token card was printed for Wall of Kelp",
	// Caribou Range (Ice Age, S82 OLD batch 828) creates "a 0/1 white Caribou
	// creature token". The card is from 1995 and its token was never printed as
	// a token card; the dump has no Caribou token. The template follows the oracle
	// text.
	"0/1 white Caribou": "no 0/1 white Caribou token card was printed for Caribou Range",
	// Broken Visage (Homelands, S82 OLD batch 827) creates "a black Spirit
	// creature token" whose power and toughness are the sacrificed creature's,
	// set as it is created, so the template is 0/0. The dump has no black Spirit
	// token card at all for it to match.
	"0/0 black Spirit": "X/X: Broken Visage sets the Spirit's size as it is created, and no black Spirit token card was printed",

	// Homarid Spawning Bed (Fallen Empires, 1994) creates "X 1/1 blue Camarid
	// creature tokens". No Camarid token card was ever printed (token cards start in
	// 2007) and the dump has none. The template follows the oracle text.
	"1/1 blue Camarid": "no token card was ever printed for Homarid Spawning Bed's Camarid",
	// Boris Devilboon (Legends) creates "a 1/1 black and red Demon creature token named Minor Demon". No token card
	// was printed for it; the template follows the oracle text.
	"1/1 black and red Demon named Minor Demon": "no Minor Demon token card was printed for Boris Devilboon",
	// Master of the Hunt (Legends) creates "a 1/1 green Wolf creature token named Wolves of the Hunt" with
	// banding with others of that name. No token card was printed for it; the template follows the oracle text.
	"1/1 green Wolf named Wolves of the Hunt with bands with other creatures named Wolves of the Hunt": "no Wolves of the Hunt token card was printed for Master of the Hunt",

	// Bottle of Suleiman (Arabian Nights, S82 OLD batch 893) creates "a 5/5 colorless Djinn
	// artifact creature token with flying". No Djinn token card of that size was ever printed
	// (the dump's only Djinn tokens are the 2/2 blue Djinn Monk). The template follows the
	// oracle text.
	"5/5 colorless Djinn artifact with flying": "no 5/5 colorless Djinn token card was printed for Bottle of Suleiman",

	// Firecat Blitz (Judgment, S82 seam x-sized-cost-components) creates "X 1/1 red Elemental Cat
	// creature tokens with haste". No Elemental Cat token card was printed for it; the template
	// follows the oracle text.
	"1/1 red Elemental Cat with haste": "no Elemental Cat token card was printed for Firecat Blitz",

	// Nuisance Engine (Mirrodin, S82 OLD gap c022) creates "a 0/1 colorless Pest
	// artifact creature token". No token card was printed for it: the dump's Pest
	// tokens are the 1/1 black and green ones of Strixhaven and later. The
	// template follows the oracle text.
	"0/1 colorless Pest artifact": "no token card was ever printed for Nuisance Engine's Pest",

	// Wirefly Hive (Darksteel, S82 OLD gap d069) creates "a 2/2 colorless Insect
	// artifact creature token with flying named Wirefly". The 2004 card never had
	// a token card. The template follows the oracle text.
	"2/2 colorless Insect artifact with flying named Wirefly": "no token card was ever printed for Wirefly Hive's Wirefly",
	// Baru, Fist of Krosa (Future Sight) creates "an X/X green Wurm creature token, where X is the
	// number of lands you control". No */* Wurm token card was printed; the template is 0/0 and the
	// card sets X/X as it creates the token.
	"0/0 green Wurm": "no */* Wurm token card was printed; Baru, Fist of Krosa sets X/X as it creates it",
	// Wand of the Elements (Darksteel, S82 OLD gap batch d068, #5605) creates "a 2/2 blue
	// Elemental creature token with flying" and "a 3/3 red Elemental creature token". It
	// predates token cards and the dump has no Elemental token of either size and colour.
	// The templates follow the oracle text.
	"2/2 blue Elemental with flying": "no token card was ever printed for Wand of the Elements' blue Elemental",
	"3/3 red Elemental":              "no token card was ever printed for Wand of the Elements' red Elemental",
	// Helm of Kaldra (Fifth Dawn) creates "Kaldra, a legendary 4/4 colorless
	// Avatar creature token". No token card was ever printed for it; the
	// template follows the oracle text (S82 gap batch d079).
	"4/4 colorless Legendary Avatar named Kaldra": "no token card was ever printed for Helm of Kaldra's Kaldra",

	// Summoning Station (Fifth Dawn, S82 gap batch d080) creates "a 2/2 colorless
	// Pincher creature token". No token card was ever printed for it (token
	// cards start in 2007); the template follows the oracle text.
	"2/2 colorless Pincher": "no token card was ever printed for Summoning Station's Pincher",

	// Tatsumasa, the Dragon's Fang (Champions of Kamigawa, S82 gap batch d119)
	// creates "a 5/5 blue Dragon Spirit creature token with flying". The only
	// Dragon Spirit token cards in the dump are a red 5/5 and a red and green
	// 5/4; no blue one was printed. The template follows the oracle text.
	"5/5 blue Dragon Spirit with flying": "no blue Dragon Spirit token card was printed for Tatsumasa's Dragon Spirit",

	// Spaghetti Junction (Mystery Booster 2 playtest, S82 gap batch e004)
	// creates "Atlantakul, a legendary 20/20 colorless Eldrazi creature token
	// with annihilator 2". No Atlantakul token card is in the dump; the
	// template follows the oracle text.
	"20/20 colorless Legendary Eldrazi named Atlantakul with annihilator 2": "no token card was ever printed for Spaghetti Junction's Atlantakul",
	// Friarball (Mystery Booster 2 playtest, S82 #6479) creates "a 2/2 white
	// Monk creature token". The only Monk token cards in the dump are 1/1s
	// with prowess; the template follows the oracle text.
	"2/2 white Monk": "no 2/2 white Monk token card was printed for Friarball's Monk",

	// MagicConsecrated Sphinx (Unknown Event playtest, S82 gap7 batch f019)
	// makes "a 1/1 colorless Gamer creature token". No Gamer token card is
	// in the dump; the template follows the oracle text.
	"1/1 colorless Gamer": "no Gamer token card was printed for MagicConsecrated Sphinx",
	// Chicken Egg (Unglued, S82 gap7 batch f020) makes "a 4/4 red Giant Bird
	// creature token". No Giant Bird token card is in the dump; the
	// template follows the oracle text.
	"4/4 red Giant Bird": "no Giant Bird token card was printed for Chicken Egg",
	// Mystery Booster 2 playtest cards (S82 gap7 f039, #6479): no token cards were printed for
	// Generated Horizons' Forest, Gorilla Tactics' Gorilla or Imaginary Friends' Spirit; the
	// templates follow the oracle text.
	"colorless Forest land":        "no token card was printed for Generated Horizons' Forest",
	"2/2 green Gorilla":            "no token card was printed for Gorilla Tactics' Gorilla",
	"0/0 white Spirit with flying": "no token card was printed for Imaginary Friends' Spirits",
	// Smelt // Herd // Saw (Mystery Booster 2 playtest, S82 gap7 batch f042) creates "three 2/2 green Elk
	// creature tokens". The only Elk token card in the dump is a 3/3 green one; no 2/2 was printed. The
	// template follows the oracle text.
	"2/2 green Elk": "Smelt // Herd // Saw: no printed 2/2 Elk token (the printed Elk is 3/3)",
	// The same card's Saw creates "two 1/2 red Half creature tokens"; no Half token card is in the dump.
	"1/2 red Half": "Smelt // Herd // Saw: no printed Half token card",
	// gap7 f046 (#6479): Yuma, Plant Parent's Kirri, a legendary 4/2 green
	// Plant Warrior; no token card was printed for it (the only 4/2 Plant
	// Warrior token card is not legendary and not named Kirri).
	"4/2 green Legendary Plant Warrior named Kirri": "no Kirri token card was printed for Yuma, Plant Parent",
	// Uktabi Kong (Unhinged, S82 gap batch f050, #6479) creates "a 1/1 green Ape
	// creature token". The only Ape token cards in the dump are 3/3 green ones
	// (and the red Ape Villain); the template follows the oracle text.
	"1/1 green Ape": "no 1/1 green Ape token card was printed for Uktabi Kong's Ape",
	// 17-Year Cicadas (Unknown Event, S82 gap batch f050, #6479) creates "ten 1/1
	// white Insect creature tokens with flying". The only white Insect token card
	// in the dump is 2/1; the template follows the oracle text.
	"1/1 white Insect with flying": "no 1/1 white Insect token card was printed for 17-Year Cicadas's Insects",
	// Cat Oven (Unknown Event, S82 gap7 f053) creates "a 1/1 black Cat
	// creature token". The Cat token cards in the dump are 2/1 black and 1/1
	// green, white and so on; no 1/1 black one was printed. The template
	// follows the oracle text.
	"1/1 black Cat": "no 1/1 black Cat token card was printed for Cat Oven's Cat",
	// Chatterstorm and Awaken the Woods (Unknown Event, S82 gap7 f054) creates
	// "a 1/1 green Forest Dryad Squirrel land creature token". The Forest
	// Dryad token cards in the dump have no Squirrel type; the template
	// follows the oracle text.
	"1/1 green Forest Dryad Squirrel": "no Forest Dryad Squirrel token card was printed for Chatterstorm and Awaken the Woods",
	// Delve too Deep (Unknown Event, S82 gap7 f055) creates "a 7/7 black and
	// red Demon creature token". The Demon token cards in the dump are black
	// (5/5 and 6/6 with flying, 3/3, */*); none is black and red. The
	// template follows the oracle text.
	"7/7 black and red Demon": "no 7/7 black and red Demon token card was printed for Delve too Deep",
	// Elemental, My Dear (Unknown Event, S82 gap7 f056) creates "an 0/0 Blue
	// Elemental creature token". No 0/0 blue Elemental token card was printed;
	// the template follows the oracle text.
	"0/0 blue Elemental": "no 0/0 blue Elemental token card was printed for Elemental, My Dear",
	// gap7 f047 (#6479): Flock of Rabid Sheep's Sheep, "named Rabid Sheep"; the
	// printed token card for it is named Sheep.
	"2/2 green Sheep named Rabid Sheep": "Flock of Rabid Sheep names its Sheep Rabid Sheep; the printed token card is named Sheep",
	// Sagrada Familiar (Unknown Event, S82 gap7 f068, #6479) creates "1/1
	// Stained Glass artifact creature tokens that are all colors". No token card was
	// printed for it; the template follows the oracle text.
	"1/1 white and blue and black and red and green Stained Glass artifact creature": "no Stained Glass token card was printed for Sagrada Familiar",
	// Segovian Sword (Unknown Event, S82 gap7 f069) creates "a -1/-1 blue Squid
	// creature token". No -1/-1 Squid token card was printed (the dump's Squids
	// are 1/1 with islandwalk); the template follows the oracle text.
	"-1/-1 blue Squid": "no -1/-1 blue Squid token card was printed for Segovian Sword",
	// Tarkiran Towelsbane (Unknown Event, S82 gap7 f071) creates "five 1/1 red
	// Human Rebel creature tokens". No Human Rebel token card was printed; the
	// template follows the oracle text.
	"1/1 red Human Rebel": "no 1/1 red Human Rebel token card was printed for Tarkiran Towelsbane",
	// The Bird Champion and The Cookout Creator (Unknown Event, S82 gap7 f072)
	// create "a 1/1 green and blue Bird creature token with flying" and "a 1/1
	// colorless Human creature token". Neither token card was printed; the
	// templates follow the oracle text.
	"1/1 green and blue Bird with flying": "no 1/1 green and blue Bird token card was printed for The Bird Champion",
	"1/1 colorless Human":                 "no 1/1 colorless Human token card was printed for The Cookout Creator",
	// Night Out in Vegas (Unknown Event, S82 gap7 f064) creates "two 2/2 white
	// Performer creature tokens". No 2/2 white Performer token card was printed (the
	// dump's only Performer tokens are Unfinity's blue Octopus Performers); the
	// template follows the oracle text.
	"2/2 white Performer": "no 2/2 white Performer token card was printed for Night Out in Vegas",
	// Then, Dreadmaws Ate Everyone (Unknown Event, S82 gap7 f171, #6479) creates
	// "6/6 green Dinosaur creature tokens with trample named Colossal Dreadmaw".
	// No token card was printed for it; the template follows the oracle text.
	"6/6 green Dinosaur with trample named Colossal Dreadmaw": "no Colossal Dreadmaw token card was printed for Then, Dreadmaws Ate Everyone",
	// The Legend of Arena (Mystery Booster playtest, S82 gap7 f237) creates "a 2/1
	// red Human Wizard creature token". No such token card was printed; the
	// template follows the oracle text.
	"2/1 red Human Wizard": "no 2/1 red Human Wizard token card was printed for The Legend of Arena",
	// Saheeli, Poet's Muse (Mystery Booster playtest, S82 gap7 f238) creates
	// "five 3/3 Dinosaur artifact creature tokens". No such token card was
	// printed; the template follows the oracle text.
	"3/3 colorless Dinosaur artifact creature": "no 3/3 colorless Dinosaur artifact creature token card was printed for Saheeli, Poet's Muse",
	// Symbol Status (Unhinged, S82 gap7 f163, #6479) creates "a 1/1 colorless
	// Expansion-Symbol creature token". No token card was printed for it; the
	// template follows the oracle text.
	"1/1 colorless Expansion-Symbol": "no Expansion-Symbol token card was printed for Symbol Status",
	// Evil Comes to Fruition (Archenemy: Nicol Bolas, S82 gap7 f219, #6479)
	// creates "seven 3/3 green Elemental creature tokens". No such token card was
	// printed; the template follows the oracle text.
	"3/3 green Elemental": "no 3/3 green Elemental token card was printed for Evil Comes to Fruition",
	// The Iron Guardian Stirs (Archenemy, S82 gap7 f221, #6479) creates "a 4/6
	// colorless Golem artifact creature token". No 4/6 Golem token card was
	// printed (the Golem tokens are 4/4); the template follows the oracle text.
	"4/6 colorless Golem artifact creature": "no 4/6 Golem token card was printed for The Iron Guardian Stirs",
	// The Cobra King (Unknown Event) creates "a 1/1 blue Serpent creature
	// token named Cobra Coil": no token card was printed for it, and the
	// card's own text gives every characteristic (owner answer Q18 a).
	"1/1 blue Serpent named Cobra Coil": "The Cobra King: a token its own text defines (Q18 a)",
	// The Big Idea (Unstable, S82 S9-03, #6479) creates "1/1 red Brainiac
	// creature tokens". Its only token card (Unstable tokens) is silver-bordered, which
	// the ADR 0078 pool leaves out; the template matches that card.
	"1/1 red Brainiac": "The Big Idea: the Brainiac token card is silver-bordered (Unstable tokens)",
}

// printedToken is the slice of a Scryfall record this match needs.
type printedToken struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Lang        string            `json:"lang"`
	Layout      string            `json:"layout"`
	TypeLine    string            `json:"type_line"`
	Power       string            `json:"power"`
	Toughness   string            `json:"toughness"`
	Colors      []string          `json:"colors"`
	BorderColor string            `json:"border_color"`
	SetType     string            `json:"set_type"`
	ImageURIs   map[string]string `json:"image_uris"`
}

func TestRealDumpEveryTokenTemplateMatchesAPrintedToken(t *testing.T) {
	path := os.Getenv("CMDCTRL_SCRYFALL_DUMP")
	if path == "" {
		t.Skip("set CMDCTRL_SCRYFALL_DUMP to match the token table against the real dump")
	}
	pool := loadPrintedTokenPool(t, path)
	t.Logf("eligible printed token records: %d", len(pool))
	if len(pool) < 1000 {
		t.Fatalf("only %d eligible token printings — the pool filter or the dump is wrong", len(pool))
	}
	byName := make(map[string][]printedToken, len(pool))
	for _, r := range pool {
		n := normalizeTokenName(r.Name)
		byName[n] = append(byName[n], r)
	}

	templates := tokenTemplatesUnderTest()
	unmatched := map[string]string{}
	display := map[string]string{}
	for _, label := range templates {
		display[label.key] = label.display
		if matchPrintedToken(byName, label.card) == 0 {
			unmatched[label.key] = describeTemplate(label.card)
		}
	}

	for key, why := range unmatched {
		// S8-36 (Q18 (a)): a token its defining card's own text describes
		// has no printed token card by design; the coverage audit holds it
		// to that card's text instead (TestSelfDefinedTokensAreDefinedByTheirCard).
		if _, selfDefined := effects.SelfDefinedTokens[key]; selfDefined {
			continue
		}
		if _, ok := knownUnmatchedTokens[key]; !ok {
			t.Errorf("%s matches no printed token card (%s).\n"+
				"\tEither the template's characteristics are wrong — check the oracle text of the card "+
				"that makes it — or it is a deliberate exemption and belongs in knownUnmatchedTokens with a reason.",
				display[key], why)
		}
	}
	for key := range knownUnmatchedTokens {
		if _, ok := unmatched[key]; !ok {
			t.Errorf("%q now matches a printed token card: remove it from knownUnmatchedTokens", key)
		}
	}
	t.Logf("%d templates checked, %d unmatched (all expected)", len(templates), len(unmatched))
}

type labelledTemplate struct {
	key     string // the table key, or the constructor name
	display string // how the key reads in a failure message
	card    game.Card
}

// tokenTemplatesUnderTest is every plain row plus the behaviour
// templates that live in tokens.go — the ones with a mana or activated
// ability, which are still printed token cards and still have to be
// right.
func tokenTemplatesUnderTest() []labelledTemplate {
	out := make([]labelledTemplate, 0, len(effects.TokenTable)+12)
	for _, k := range effects.TokenKeys() {
		out = append(out, labelledTemplate{key: k, display: strconv.Quote(k), card: effects.TokenCard(k)})
	}
	for _, bt := range []struct {
		name string
		card game.Card
	}{
		{"TreasureToken()", effects.TreasureToken()},
		{"GoldToken()", effects.GoldToken()},
		{"FoodToken()", effects.FoodToken()},
		{"ClueToken()", effects.ClueToken()},
		{"BloodToken()", effects.BloodToken()},
		{"PowerstoneToken()", effects.PowerstoneToken()},
		{"HeartwoodToken()", effects.HeartwoodToken()},
		{"MutagenToken()", effects.MutagenToken()},
		{"EldraziSpawnToken()", effects.EldraziSpawnToken()},
		{"BlueShapeshifterToken()", effects.BlueShapeshifterToken()},
		{"ColorlessShapeshifterToken()", effects.ColorlessShapeshifterToken()},
		{"SmaugToken()", effects.SmaugToken()},
	} {
		out = append(out, labelledTemplate{key: bt.name, display: bt.name, card: bt.card})
	}
	// #1236: the Army token is DERIVED from the amass keyword's
	// subtype rather than tabled (ADR 0087 decision 2), so the dump is
	// the only thing that can say the derivation is right. Every
	// species printed today, which is the whole set a card can ask
	// for — a ninth from a future set becomes a row here on the day
	// the card that amasses it is registered.
	for _, subtype := range []string{"Zombie", "Orc", "Goblin", "Sliver"} {
		name := "ArmyToken(" + strconv.Quote(subtype) + ")"
		out = append(out, labelledTemplate{key: name, display: name, card: effects.ArmyToken(subtype)})
	}
	return out
}

// matchPrintedToken counts the pool records whose identity equals the
// template's: name, (card types, subtypes), printed P/T, colours.
func matchPrintedToken(byName map[string][]printedToken, tmpl game.Card) int {
	_, wantTypes, wantSubs := game.ParseTypeLine(tmpl.TypeLine)
	wantP, wantT := "", ""
	if effectstest.ContainsString(wantTypes, "Creature") {
		wantP, wantT = strconv.Itoa(tmpl.Power), strconv.Itoa(tmpl.Toughness)
	}
	n := 0
	for _, r := range byName[normalizeTokenName(tmpl.Name)] {
		_, gotTypes, gotSubs := game.ParseTypeLine(r.TypeLine)
		if !sameStringSet(gotTypes, wantTypes) || !sameStringSet(gotSubs, wantSubs) {
			continue
		}
		if r.Power != wantP || r.Toughness != wantT {
			continue
		}
		if !sameStringSet(r.Colors, tmpl.Colors) {
			continue
		}
		n++
	}
	return n
}

// loadPrintedTokenPool streams the dump and keeps the records ADR
// 0078 decision 3a admits: an English, black-bordered `layout: token`
// printing with art, from a set whose type is not memorabilia,
// minigame or funny.
func loadPrintedTokenPool(t *testing.T, path string) []printedToken {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer func() { _ = f.Close() }()

	dec := json.NewDecoder(f)
	tok, err := dec.Token()
	if err != nil {
		t.Fatalf("read opening token: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		t.Fatalf("expected a top-level JSON array, got %v", tok)
	}
	var pool []printedToken
	for dec.More() {
		var r printedToken
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("decode record: %v", err)
		}
		switch {
		case r.Layout != "token",
			r.Lang != "en",
			len(r.ImageURIs) == 0,
			r.BorderColor != "black",
			r.SetType == "memorabilia", r.SetType == "minigame", r.SetType == "funny":
			continue
		}
		pool = append(pool, r)
	}
	return pool
}

// normalizeTokenName is index.go's normalizeName: trim, collapse
// internal whitespace, lowercase.
func normalizeTokenName(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as, bs := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(as)
	sort.Strings(bs)
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

func describeTemplate(c game.Card) string {
	colors := "colourless"
	if len(c.Colors) > 0 {
		colors = strings.Join(c.Colors, "")
	}
	return fmt.Sprintf("name %q, type line %q, %d/%d, colours %s",
		c.Name, c.TypeLine, c.Power, c.Toughness, colors)
}
