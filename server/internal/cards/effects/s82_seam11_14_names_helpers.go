package effects

import (
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_14_names_helpers.go — naming a token in a live game (S82 GAP11
// seam S11-14, owner answer Q29 (a), #6479).
//
//	Naming Screen         "As a creature token you control enters, name it
//	                       using up to four letters."
//	Pirk, Heroic Captain  "create a legendary Spacecraft token. ... Name it."
//
// Q28 (b) settled that nobody types free text into a live game, and Q29 (a)
// how such a card names a token: a closed choice. The prompt offers "a new
// name", which the engine fills with a unique one (Naming Screen: a word of
// up to four letters from NamingScreenWords, a fixed and reviewed list;
// Pirk: "Spacecraft 1", "Spacecraft 2", ...), or the name of any creature
// (Naming Screen) or legendary permanent (Pirk) you control. Every choice
// the game can see, sharing a name or not, stays the player's.
//
// The name is a name-setting effect on the token (CR 612.8: it loses any
// names it had and has only the chosen one), a layer 3 scoped effect pinned
// to the token for as long as it remains on the battlefield. The prompt is
// a keyed option pick (no closure; the option labels and the names travel
// as data), so the table stays a restore point while it waits.

// NamingScreenWords is the fixed, reviewed list Naming Screen's "a new name"
// draws from (Q29 (a)): ordinary words of up to four letters, letters only,
// in the order they are offered. "Remember this is a family event."
var NamingScreenWords = []string{
	"Ace", "Bolt", "Cog", "Dash", "Echo", "Fern", "Gale", "Hope",
	"Iris", "Jade", "Kite", "Lark", "Mint", "Nova", "Opal", "Pip",
	"Quip", "Rune", "Sage", "Tide", "Vale", "Wren", "Yarn", "Zest",
	"Brim", "Clay", "Dune", "Elm", "Flit", "Glow", "Hush", "Ivy",
	"Jolt", "Kelp", "Lux", "Moss", "Nook", "Oak", "Pine", "Reed",
	"Sky", "Twig", "Vim", "Wisp", "Zany", "Bree", "Cove", "Dawn",
}

// namingScreenSyllables make a further name, two syllables of two letters,
// once every word of the list is taken.
var namingScreenSyllables = []string{"Ba", "Bo", "Ki", "Lu", "Mo", "Na", "Pi", "Ru", "Ta", "Zu"}

// nameIsTaken reports whether some permanent on the battlefield has the
// name, or (with a card database wired) a card in the Oracle card reference
// does, so a new name shares a name with nothing (CR 201.2a), Omnipresent
// Impostor included.
func nameIsTaken(g *game.Game, name string) bool {
	if game.CardNameInReference != nil && game.CardNameInReference(name) {
		return true
	}
	for _, c := range g.Battlefield.Cards {
		if game.PermanentHasName(c, name) {
			return true
		}
	}
	return false
}

// NamingScreenNewName is the unique name Naming Screen's "a new name" is:
// the first word of NamingScreenWords no permanent (and no card) has, then
// the first two-syllable name of four letters.
func NamingScreenNewName(g *game.Game) string {
	for _, w := range NamingScreenWords {
		if len(w) <= 4 && !nameIsTaken(g, w) {
			return w
		}
	}
	for _, a := range namingScreenSyllables {
		for _, b := range namingScreenSyllables {
			if w := a + strings.ToLower(b); !nameIsTaken(g, w) {
				return w
			}
		}
	}
	return "Zuzu"
}

// NumberedNewName is "<base> 1", "<base> 2", ...: the first no permanent on
// the battlefield has (Pirk's Spacecraft, Q29 (a)).
func NumberedNewName(g *game.Game, base string) string {
	for n := 1; ; n++ {
		if w := base + " " + strconv.Itoa(n); !nameIsTaken(g, w) {
			return w
		}
	}
}

// nameTheTokenThen sets the token's name to the chosen option's name.
// Carry is [the token]; Words are the names, one per option, in order.
var nameTheTokenThen = OptionPickThen("option-pick/s11-14-name-the-token", func(ctx *Context, r game.OptionPicked) error {
	if len(r.Carry) == 0 {
		return nil
	}
	index := r.Index
	if index < 0 {
		// Nobody chose (the chooser left): the new name, which shares
		// nothing.
		index = 0
	}
	if index >= len(r.Words) {
		return nil
	}
	name := r.Words[index]
	// An earlier answer's name is a scoped effect the layer pass has not
	// read yet.
	ctx.Game.RecomputeLayersIfStaleLocked()
	if index == 0 && len(r.Nums) > 0 && nameIsTaken(ctx.Game, name) {
		// Another token answered first and took it (two tokens entering
		// together are asked together): the new name is the next one.
		name = newNameOfKind(ctx.Game, r.Nums[0], name)
	}
	SetTokenName(ctx.Game, r.Source, r.Carry[0], name)
	return nil
})

// SetTokenName gives the permanent `token` the name `name` (CR 612.8),
// from `source`, for as long as it remains on the battlefield. Caller holds
// g.mu.
func SetTokenName(g *game.Game, source, token uuid.UUID, name string) {
	if name == "" {
		return
	}
	var c *game.Card
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == token {
			c = &g.Battlefield.Cards[i]
			break
		}
	}
	if c == nil {
		return
	}
	g.RegisterScopedEffectForEffect(source, []game.AffectedObject{game.PinObject(token, c.EnteredBattlefieldAt)},
		[]game.Mod{game.SetNameMod(name)}, g.PinnedTo(game.IndefiniteDuration(), token), "named "+name)
}

// The kinds of "a new name" (Q29 (a)), carried on the prompt as data.
const (
	// NewNameWord is Naming Screen's: a word from NamingScreenWords.
	NewNameWord = 0
	// NewNameSpacecraft is Pirk's: "Spacecraft 1", "Spacecraft 2", ...
	NewNameSpacecraft = 1
)

// newNameOfKind is the unique name of that kind now. `was` is ignored: a
// fresh one is chosen whenever it is asked.
func newNameOfKind(g *game.Game, kind int, _ string) string {
	if kind == NewNameSpacecraft {
		return NumberedNewName(g, "Spacecraft")
	}
	return NamingScreenNewName(g)
}

// NameTheToken asks `chooser` to name the permanent `token` (Q29 (a)):
// first "A new name (<name>)" of `kind` (NewNameWord, NewNameSpacecraft),
// then each of `names` (the names of the
// chooser's permanents the card allows, in battlefield order, each once).
// `source` is the card that names it.
func NameTheToken(g *game.Game, chooser, source, token uuid.UUID, question string, kind int, names []string) error {
	newName := newNameOfKind(g, kind, "")
	words := []string{newName}
	options := []game.ChoiceOption{{Label: "A new name (" + newName + ")"}}
	for _, n := range names {
		dup := false
		for _, w := range words {
			if strings.EqualFold(w, n) {
				dup = true
				break
			}
		}
		if dup || n == "" {
			continue
		}
		words = append(words, n)
		options = append(options, game.ChoiceOption{Label: "Name it " + n})
	}
	ctx := NewContext(g, &game.StackItem{Kind: game.StackItemSpell, Controller: chooser, Owner: chooser, SourceCardID: source})
	return PickOption{
		Player:   chooser,
		Question: question,
		Options:  options,
		ThenKey:  nameTheTokenThen,
		Carry:    []uuid.UUID{token},
		Words:    words,
		Nums:     []int{kind},
	}.Apply(ctx)
}

// NamesOfYourPermanents is the name of each permanent `player` controls
// that `match` admits, other than `except`, in battlefield order: what a
// Q29 (a) prompt offers besides a new name. A permanent's name is the one
// it has now; one with no name offers none.
func NamesOfYourPermanents(g *game.Game, player, except uuid.UUID, match func(c *game.Card) bool) []string {
	var out []string
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == except || c.Controller != player || c.FaceDown || (match != nil && !match(c)) {
			continue
		}
		if n := strings.TrimSpace(c.Effective().Name); n != "" {
			out = append(out, n)
		}
	}
	return out
}
