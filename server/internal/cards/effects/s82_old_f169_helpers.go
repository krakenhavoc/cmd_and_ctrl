package effects

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f169_helpers.go — watermarks, letters and name lengths for the
// Unstable cards of gap7 batch f169 (S7-10, #6479).

// F169Watermarks maps the name of each watermark the Scryfall record knows
// (2026-11-23 bulk file) to the name a player reads in "choose a watermark".
// A watermark Scryfall adds later is a row to add here; a test reads the dump,
// when there is one, and fails for a watermark this table lacks.
var F169Watermarks = map[string]string{
	"abzan": "Abzan", "agentsofsneak": "Agents of S.N.E.A.K.", "airnomads": "Air Nomads", "arena": "Arena",
	"atarka": "Atarka", "azorius": "Azorius", "boros": "Boros", "brokers": "Brokers", "cabaretti": "Cabaretti",
	"colorpie": "Color Pie", "conspiracy": "Conspiracy", "crossbreedlabs": "Crossbreed Labs", "cutiemark": "Cutie Mark",
	"d&d": "Dungeons & Dragons", "dci": "DCI", "desparked": "Desparked", "dimir": "Dimir", "dromoka": "Dromoka",
	"earthkingdom": "Earth Kingdom", "echoverse": "Echoverse", "firenation": "Fire Nation", "flavor": "Flavor",
	"fnm": "FNM", "foretell": "Foretell", "goblinexplosioneers": "Goblin Explosioneers", "golgari": "Golgari",
	"gruul": "Gruul", "herospath": "Hero's Path", "izzet": "Izzet", "jeskai": "Jeskai", "juniorapac": "Junior APAC Series",
	"junioreurope": "Junior Series Europe", "kolaghan": "Kolaghan", "leagueofdastardlydoom": "League of Dastardly Doom",
	"lorehold": "Lorehold", "maestros": "Maestros", "mardu": "Mardu", "mirran": "Mirran", "mtg": "Magic: The Gathering",
	"nerf": "Nerf", "obscura": "Obscura", "ojutai": "Ojutai", "orderofthewidget": "Order of the Widget", "orzhov": "Orzhov",
	"phyrexian": "Phyrexian", "planeswalker": "Planeswalker", "prismari": "Prismari", "quandrix": "Quandrix",
	"rakdos": "Rakdos", "riveteers": "Riveteers", "selesnya": "Selesnya", "set": "Set symbol", "silumgar": "Silumgar",
	"silverquill": "Silverquill", "simic": "Simic", "sultai": "Sultai", "temur": "Temur", "transformers": "Transformers",
	"watertribe": "Water Tribe", "witherbloom": "Witherbloom", "wotc": "Wizards of the Coast",
}

// F169WatermarkOptions is the rows of "choose a watermark": each watermark's
// name, in alphabetical order.
func F169WatermarkOptions() []string {
	out := make([]string, 0, len(F169Watermarks))
	for _, name := range F169Watermarks {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// F169WatermarkKey is the Scryfall name of the watermark whose option name is
// `option`, "" for a name that is none.
func F169WatermarkKey(option string) string {
	for key, name := range F169Watermarks {
		if name == option {
			return key
		}
	}
	return ""
}

// F169ChosenWatermarkIs reports whether c's printing has the watermark the
// source permanent chose as it entered.
func F169ChosenWatermarkIs(c *game.Card, source *game.Card) bool {
	key := F169WatermarkKey(source.ChosenOption)
	return key != "" && strings.EqualFold(c.PrintedWatermark(), key)
}

// F169Consonants is the letters "choose a consonant" offers: the letters that
// are not vowels (A, E, I, O, U, Y, CR 123.6e).
func F169Consonants(except string) []string {
	var out []string
	for _, r := range Alphabet {
		l := string(r)
		if strings.ContainsRune("AEIOUY", r) || strings.ContainsRune(except, r) {
			continue
		}
		out = append(out, l)
	}
	return out
}

// F169LetterCount is how many times letter appears in name, without regard to
// case.
func F169LetterCount(name, letter string) int {
	if letter == "" {
		return 0
	}
	return strings.Count(strings.ToLower(name), strings.ToLower(letter))
}

// F169NameLength is the number of characters in a name, spaces and
// punctuation included: the measure of "the longest name".
func F169NameLength(name string) int { return utf8.RuneCountInString(name) }

// F169HasTheLongestNameInItsOwnersHand is the predicate of "a card from it
// with the longest name": the card's name is at least as long as that of every
// card in the hand of its owner (several tie, and the chooser takes any).
func F169HasTheLongestNameInItsOwnersHand() CardPredicate {
	return func(g *game.Game, _ uuid.UUID, c game.Card) bool {
		owner := g.PlayerByIDForEffect(c.Owner)
		if owner == nil || owner.Hand == nil {
			return false
		}
		n := F169NameLength(c.Name)
		for _, h := range owner.Hand.Cards {
			if F169NameLength(h.Name) > n {
				return false
			}
		}
		return true
	}
}

// F169SpellNameLettersGained is Staff of the Letter Magus' trigger body: the
// controller gains 1 life for each time the chosen letter appears in the name
// of the spell that was cast. A face-down spell has no name (CR 708.2a).
func F169SpellNameLettersGained(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.CardID == uuid.Nil {
		return nil
	}
	spell, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok || spell.FaceDown {
		return nil
	}
	n := F169LetterCount(spell.Effective().Name, g.ChosenOptionOf(item.SourceCardID))
	if n == 0 {
		return nil
	}
	return GainLife{Amount: n}.Apply(NewContext(g, item))
}

// F169PowerAndToughnessEqualToWatermarksAmongPermanentsYouControl is "<this>'s
// power and toughness are each equal to the number of <name> watermarks among
// permanents you control" (Knight of the Widget): a characteristic-defining
// ability (CR 604.3, CR 613.4a) counted live in layer 7a, over the permanents
// the source's controller controls, itself included, each with the watermark
// its printing has.
func F169PowerAndToughnessEqualToWatermarksAmongPermanentsYouControl(name, watermarkName, watermark string) game.StaticAbility {
	return game.StaticAbility{
		Label:     name + "'s power and toughness are each equal to the number of " + watermarkName + " watermarks among permanents you control.",
		Layer:     game.Layer7PT,
		SubLayer:  game.SubLayer7A_CDA,
		AppliesTo: SelfOnly,
		Apply: func(c *game.Characteristic, _ *game.Card, g *game.Game, source *game.Card) {
			n := CountPermanentsYouControl(g, source, func(p *game.Card) bool {
				return strings.EqualFold(p.PrintedWatermark(), watermark)
			})
			c.Power, c.Toughness = n, n
		},
	}
}

// F169Bordered matches a card whose printing has the border `color`
// (Scryfall's spelling: "black", "white", "silver", ...). A card with no
// printing has no border.
func F169Bordered(color string) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		p := c.Facts()
		return p != nil && p.BorderColor != "" && strings.EqualFold(p.BorderColor, color)
	}
}

// F169TheTopCardTake is S.N.E.A.K. Dispatcher's registered take: the "rest" of
// the look is the card on top when it is not taken. A card without the Agents of
// S.N.E.A.K. watermark was never offered, so it goes on its owner's choice of the
// top or bottom of its library; one that has the watermark and was declined
// stays where it is ("Otherwise" is the card with no watermark).
var F169TheTopCardTake = RegisterTake("take/s82-old-f169-sneak-dispatcher", TakeDef{
	Reveal: true,
	Label:  "S.N.E.A.K. Dispatcher — reveal it and put it into your hand",
	Then: func(g *game.Game, res TakeFromLibraryResult) error {
		var put []uuid.UUID
		for _, id := range res.Rest {
			if c, ok := g.LookupCardForEffect(id); ok && !strings.EqualFold(c.PrintedWatermark(), "agentsofsneak") {
				put = append(put, id)
			}
		}
		if len(put) == 0 {
			return nil
		}
		return g.PutInLibraryInChosenOrderThenForEffect(game.PutInLibrarySpec{
			Chooser:   res.Player,
			Source:    res.Source,
			Cards:     put,
			From:      game.ZoneLibrary,
			Placement: game.LibraryPlaceTopOrBottom,
			Reason:    "S.N.E.A.K. Dispatcher — put it on your choice of the top or bottom of its owner's library",
		})
	},
})

// F169LookAtTheTopCard is S.N.E.A.K. Dispatcher's ability: look at the top card
// of the target player's library; if it has an Agents of S.N.E.A.K. watermark you
// may reveal it and put it into your hand (it goes to its owner's hand,
// CR 400.3), otherwise put it on your choice of the top or bottom of its owner's
// library.
func F169LookAtTheTopCard(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	player := TargetedPlayer(ctx)
	if player == uuid.Nil {
		return nil
	}
	looker := ctx.Controller()
	return TakeFromLibraryToHand{
		Player: looker,
		Cards:  g.LookAtTopOfPlayersLibraryForEffect(looker, player, 1),
		Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
			return strings.EqualFold(c.PrintedWatermark(), "agentsofsneak")
		},
		Max:          1,
		Optional:     true,
		LibraryOwner: player,
		Label:        "S.N.E.A.K. Dispatcher — you may reveal it and put it into your hand",
		Key:          F169TheTopCardTake,
	}.Apply(ctx)
}

// F169TapEachPermanentWithOneWordInItsName is "tap each permanent target player
// controls with exactly one word in its name", read as the instruction resolves.
func F169TapEachPermanentWithOneWordInItsName(ctx *Context, player uuid.UUID) error {
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == player && !c.Tapped && len(strings.Fields(c.Effective().Name)) == 1 {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (TapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}

// F169UntapEachPermanentYouControlWithAWatermark is "untap each permanent you
// control with a watermark", read as the instruction resolves.
func F169UntapEachPermanentYouControlWithAWatermark(ctx *Context) error {
	var ids []uuid.UUID
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if c.Controller == ctx.Controller() && c.Tapped && c.PrintedWatermark() != "" {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (UntapTarget{Target: id}).Apply(ctx.AsGroupMember()); err != nil {
			return err
		}
	}
	return nil
}
