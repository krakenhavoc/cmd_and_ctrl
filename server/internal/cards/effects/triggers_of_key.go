package effects

import (
	"reflect"
	"strings"
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// triggers_of_key.go — the catalog half of game/triggers_of_key.go
// (#5683): a token created "with … all triggered abilities of the exiled
// cards" (The Book of Vile Darkness's Vecna).

// derivedTriggerDefs memoises the definitions lookupDef builds for the
// derived keys. A definition handed out must be pointer-stable (the
// composite-key memo compares parts by pointer) and is read under many
// games' locks at once, so it is built once per key. The catalog is
// complete before the first lookup: the keys are only ever written by a
// resolving ability.
var derivedTriggerDefs sync.Map

// derivedTriggerDef answers a game.TriggersOfKey or game.KeywordTriggerKey
// part, or nil for any other key and for a card with no triggered
// ability.
func derivedTriggerDef(key string) *game.CardDef {
	if !strings.HasPrefix(key, game.GrantKeyPrefix) {
		return nil
	}
	if d, ok := derivedTriggerDefs.Load(key); ok {
		return d.(*game.CardDef)
	}
	var d *game.CardDef
	if lender, ok := game.TriggersOfKeyLender(key); ok {
		text := "All triggered abilities of an exiled card."
		oracleID, _, _ := strings.Cut(lender, "#")
		if spec, found := Registry[oracleID]; found && spec.Name != "" {
			text = "All triggered abilities of " + spec.Name + "."
		}
		d = game.TriggersOnlyDef(Defs[lender], text)
	} else if lender, ok := game.MergedPartLender(key); ok {
		// ADR 0223: every ability of a component under a mutated
		// permanent (CR 702.140e).
		text := "All abilities of a card under it."
		oracleID, _, _ := strings.Cut(lender, "#")
		if spec, found := Registry[oracleID]; found && spec.Name != "" {
			text = "All abilities of " + spec.Name + ", under it."
		}
		d = game.MergedPartDef(Defs[lender], text)
	} else if lender, ok := game.TextBoxPartLender(key); ok {
		// S11-01: the text box of another card, as a layer-6 grant
		// (game/text_box_grant.go): every ability, as a merged part.
		text := "The text box of another card."
		if name := registryName(lender); name != "" {
			text = "The text box of " + name + "."
		}
		d = game.TextBoxPartDef(Defs[lender], text)
	} else if name, lender, ok := game.KeywordPartLender(key); ok {
		// S82 GAP12: one keyword ability of another entry, as its marked
		// rows (game/keyword_abilities.go).
		d = game.KeywordRowsDef(keywordLenderDef(lender), name, keywordPartText(name, lender))
	} else if lender, rows, ok := game.PrintedAbilityPartLender(key); ok {
		// S82 GAP12: one printed ability of another card
		// (game/printed_abilities.go): the rows the part names.
		d = game.PrintedAbilityPartDef(Defs[lender], rows, printedAbilityText(lender, rows))
	} else if aug, host, ok := game.AugmentPartLender(key); ok {
		// S7-09: an augment card combined with a host.
		augName, hostName := registryName(aug), registryName(host)
		d = game.AugmentPartDef(key, Defs[aug], Defs[host], augName, hostName,
			"All abilities of "+augName+", combined with "+hostName+".")
	} else {
		d = game.KeywordTriggerDef(key)
	}
	if d == nil {
		return nil
	}
	actual, _ := derivedTriggerDefs.LoadOrStore(key, d)
	return actual.(*game.CardDef)
}

// CreateTokenWithTriggeredAbilitiesOf is "create <token> with … all
// triggered abilities of <cards>" (CR 111.3: the creating effect defines
// the token's text). Each lender is read as it is now, where it is
// (game.TriggeredTextOf), and what it has becomes part of the token's
// own copiable text before the token enters, so a lent "when this
// enters" triggers for the token's own arrival.
func CreateTokenWithTriggeredAbilitiesOf(ctx *Context, template game.Card, lenders []game.Card) error {
	for _, l := range lenders {
		parts, keywords := game.TriggeredTextOf(l)
		template.GrantedAbilities = append(template.GrantedAbilities, parts...)
		template.Keywords = append(template.Keywords, keywords...)
	}
	return CreateToken{Controller: ctx.Controller(), Template: template, N: 1}.Apply(ctx)
}

// registryName is the printed name of the card filed under a catalog key,
// empty when none is.
func registryName(key string) string {
	oracleID, _, _ := strings.Cut(key, "#")
	if spec, found := Registry[oracleID]; found {
		return spec.Name
	}
	return ""
}

// keywordLenderDef is the definition whose rows a keyword part lends: a
// card's, a token's or a grant bundle's entry. Nil for the empty lender
// (a keyword with no rows) and for a derived key, so a keyword part never
// resolves through another derived definition.
func keywordLenderDef(lender string) *game.CardDef {
	if lender == "" {
		return nil
	}
	return Defs[lender]
}

// keywordPartText is a keyword part's granted-abilities line: "Ward, from
// Hexbane Tortoise." or "Kicker." when no card is filed under the lender.
func keywordPartText(name, lender string) string {
	text := strings.ToUpper(name[:1]) + name[1:]
	if n := registryName(lender); n != "" {
		return text + ", from " + n + "."
	}
	return text + "."
}

// printedAbilityText is the line a player reads for one printed ability
// of the card filed under `key`: the ability's printed text in quotes
// when the card's Oracle text is known and its grouping names exactly
// those rows, else the card's name.
func printedAbilityText(key string, rows game.PrintedAbilityRows) string {
	name := registryName(key)
	if game.OracleRulesText != nil {
		oracleID, _, _ := strings.Cut(key, "#")
		if text, ok := game.OracleRulesText(oracleID); ok {
			abilities, _ := game.PrintedAbilitiesOf(Defs[key], text)
			for _, a := range abilities {
				if a.Keyword == "" && reflect.DeepEqual(a.Rows, rows) {
					return "\u201c" + a.Text + "\u201d (" + name + ")"
				}
			}
		}
	}
	if name == "" {
		return "An ability of another card."
	}
	return "An ability of " + name + "."
}
