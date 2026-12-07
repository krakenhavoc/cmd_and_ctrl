package effects

import (
	"fmt"
	"strings"
	"sync"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// self_defined_tokens.go is S82 seam S8-36 (#6479, owner answer Q18 (a)):
// tokens that no printed token card stands behind, because the card that
// makes them describes them in full in its own text.
//
//	Jalira's Show  "create a 1/1 red Performer creature token with flying"
//	Gunk Slug      "create three Gunk token cards ... (Gunk is a colorless
//	                sorcery card with no mana cost that has cycling {4}.)"
//
// C2 matches every token row to a printed token card in the Scryfall dump
// (TestRealDumpEveryTokenTemplateMatchesAPrintedToken) and every token
// card to a printed record (conjurable_cards.go). The owner allowed a token
// whose characteristics come only from the defining card's text when that
// text gives every one of them; a token the text only NAMES (Wurmcoil
// Broodmother's "Wurmcoil Engine token", Fleem) stays out.
//
// So the exemption is data, not a test-side list: SelfDefinedTokens maps
// each such token to the oracle ID of the card whose text defines it. The
// printed-token audit exempts exactly these keys, and the coverage audit
// (TestSelfDefinedTokensAreDefinedByTheirCard) holds each one to its
// defining card's Oracle text in the dump: the card must exist and its
// text must name the token. A token row is plain TokenTable data or a
// TokenTemplate (abilities under game.TokenKey); a token CARD is a
// TokenTemplate filed as a conjurable record, so CreateTokenCards builds
// it exactly as it builds a printed one.

// SelfDefinedTokens maps a self-defined token — a TokenTable key, or the
// name of a token template or token card — to the oracle ID of the card
// whose own text defines it.
var SelfDefinedTokens = map[string]string{}

var selfDefinedMu sync.Mutex

// DefineTokenByText records that the token `key` is defined by the text of
// the card with oracle ID `definedBy`. Call it from that card's init. Two
// cards may define the same token (Gunk Slug and The Gunky Runner both
// define Gunk); the first recorded stands.
func DefineTokenByText(key, definedBy string) {
	if key == "" || definedBy == "" {
		panic("effects: DefineTokenByText needs a key and a defining oracle ID")
	}
	selfDefinedMu.Lock()
	defer selfDefinedMu.Unlock()
	if _, ok := SelfDefinedTokens[key]; !ok {
		SelfDefinedTokens[key] = definedBy
	}
}

// SelfDefinedTokenRow is TokenCard for a TokenTable row the defining card's
// text describes: the row, recorded as defined by `definedBy`. Call it from
// the card's init and keep the returned template.
func SelfDefinedTokenRow(key, definedBy string) game.Card {
	DefineTokenByText(key, definedBy)
	return TokenCard(key)
}

var selfDefinedTokenCards = map[string]bool{}

// RegisterSelfDefinedTokenCard files the token card `t` that the card with
// oracle ID `definedBy` describes: its printed characteristics (t.Card,
// with no mana cost when the text says so) as a conjurable record, and its
// abilities (t's slots) under game.TokenKey(t.Slug), stamped on the record
// so the card reads them in every zone. A card off the battlefield and a
// token on it (game/token_card.go). Idempotent per slug: a second card
// defining the same token card shares the first registration.
func RegisterSelfDefinedTokenCard(definedBy string, t TokenTemplate) {
	selfDefinedMu.Lock()
	done := selfDefinedTokenCards[t.Slug]
	selfDefinedTokenCards[t.Slug] = true
	selfDefinedMu.Unlock()
	DefineTokenByText(t.Card.Name, definedBy)
	if done {
		return
	}
	if why := CheckTokenTemplate(t); why != "" {
		panic(fmt.Sprintf("effects: self-defined token card %q %s", t.Slug, why))
	}
	key := game.TokenKey(t.Slug)
	if _, taken := Defs[key]; taken {
		panic(fmt.Sprintf("effects: two token templates claim %q", key))
	}
	for i, ab := range t.Activated {
		CheckActivatedAnswers(t.Slug+" token card", fmt.Sprintf("activated ability %d", i), ab, false)
	}
	FileDef(key, BuildTokenDef(t))
	c := t.Card
	c.TokenKey = key
	if c.Layout == "" {
		// A card from a printed record has a layout; HasNoManaCost reads
		// it, so a token card "with no mana cost" can't be cast by paying
		// one (CR 118.6).
		c.Layout = "normal"
	}
	// Off the battlefield a token card has no Token supertype (it gets one
	// as it arrives there, token_card.go).
	c.TypeLine = strings.TrimPrefix(c.TypeLine, "Token ")
	registerConjurables()
	game.RegisterConjurable(c)
}

var selfDefinedTokenTemplates = map[string]bool{}

// RegisterSelfDefinedToken files a token with abilities that the card with
// oracle ID `definedBy` describes (Item Crate's Banana): its abilities under
// game.TokenKey(t.Slug), as a TokenTemplate's are, and returns the template
// with that key stamped on. Idempotent per slug. Call it from the defining
// card's init and keep the returned template.
func RegisterSelfDefinedToken(definedBy string, t TokenTemplate) game.Card {
	selfDefinedMu.Lock()
	done := selfDefinedTokenTemplates[t.Slug]
	selfDefinedTokenTemplates[t.Slug] = true
	selfDefinedMu.Unlock()
	DefineTokenByText(t.Card.Name, definedBy)
	key := game.TokenKey(t.Slug)
	if !done {
		if why := CheckTokenTemplate(t); why != "" {
			panic(fmt.Sprintf("effects: self-defined token %q %s", t.Slug, why))
		}
		if _, taken := Defs[key]; taken {
			panic(fmt.Sprintf("effects: two token templates claim %q", key))
		}
		for i, ab := range t.Activated {
			CheckActivatedAnswers(t.Slug+" token", fmt.Sprintf("activated ability %d", i), ab, false)
		}
		for i, m := range t.Mana {
			CheckManaAnswers(t.Slug+" token", fmt.Sprintf("mana ability %d", i), m)
		}
		FileDef(key, BuildTokenDef(t))
	}
	c := t.Card
	c.TokenKey = key
	return c
}

// ManaShapes is the catalog's mana-ability shapes for `in`, for a token
// template declared outside the core (Item Crate's Banana): the same
// conversion a card's ManaAbilities go through, riders included.
func ManaShapes(in []ManaAbility) []game.ManaAbilityShape { return manaShapes(in) }
