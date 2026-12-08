package deck

import (
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_parts.go — S82 GAP10 seam S10-11 (#6479): the tokens a card can
// create, from Scryfall's all_parts (cards.Card.TokenParts, joined over every
// printing by the index), read as Oracle facts.
//
//   - "Cards ... that can create Food tokens" (The Waffle Restaurant's deck
//     rule): the card's text instructs a player to create a Food token, or
//     all_parts links a Food token to it.
//   - "A token of the type of your choice that card can create" (The
//     Traveling Postman): each linked token printing's characteristics
//     (game.PrintedToken), read from the index's record of it.
//   - A token printing's own oracle text facts, by its Scryfall ID (capital
//     offense counts a token's capital letters through the printing ADR 0078
//     draws it with).

var _ game.TokenPrintingFactsSource = (*Collection)(nil)

// foodTokenName is the predefined token's name (CR 111.10b).
const foodTokenName = "Food"

// CanCreateFoodTokens reports whether c can create Food tokens: its text
// instructs a player to create one (any face's), or Scryfall's all_parts
// links a Food token to it.
func CanCreateFoodTokens(c cards.Card) bool {
	for _, p := range c.TokenParts {
		if strings.EqualFold(p.Name, foodTokenName) {
			return true
		}
	}
	if game.TextCreatesFood(c.OracleText) {
		return true
	}
	for _, f := range c.CardFaces {
		if game.TextCreatesFood(f.OracleText) {
			return true
		}
	}
	return false
}

// printedTokensOf is a token printing's record as the printed tokens it
// holds: one, or, for a double-faced printing whose faces do not transform
// (two Roles back to back), one per face. A transforming double-faced token
// (the Incubator) is one token, read by its front face.
func printedTokensOf(t cards.Card) []game.PrintedToken {
	if len(t.CardFaces) < 2 {
		return []game.PrintedToken{{
			ScryfallID: t.ID.String(),
			Name:       t.Name,
			TypeLine:   t.TypeLine,
			Power:      t.Power,
			Toughness:  t.Toughness,
			Colors:     append([]string(nil), t.Colors...),
			Keywords:   append([]string(nil), t.Keywords...),
			Text:       t.OracleText,
		}}
	}
	transforms := false
	for _, f := range t.CardFaces {
		if strings.Contains(strings.ToLower(f.OracleText), "transform") {
			transforms = true
		}
	}
	faces := t.CardFaces
	if transforms {
		faces = faces[:1]
	}
	out := make([]game.PrintedToken, 0, len(faces))
	for _, f := range faces {
		out = append(out, game.PrintedToken{
			ScryfallID: t.ID.String(),
			Name:       f.Name,
			TypeLine:   f.TypeLine,
			Power:      f.Power,
			Toughness:  f.Toughness,
			Colors:     append([]string(nil), f.Colors...),
			Keywords:   append([]string(nil), t.Keywords...),
			Text:       f.OracleText,
			Transforms: transforms,
		})
	}
	return out
}

// printedTokenIdentity is what makes two printed tokens the same type of
// token: every characteristic and the text, not the printing.
func printedTokenIdentity(p game.PrintedToken) string {
	return strings.Join([]string{
		strings.ToLower(p.Name), p.TypeLine, p.Power, p.Toughness,
		strings.Join(p.Colors, ""), strings.Join(p.Keywords, ","), p.Text, strconv.FormatBool(p.Transforms),
	}, "\x00")
}

// tokensOf is the distinct printed tokens c can create, in all_parts order
// (the first printing of each kind), resolved through the index. A part the
// index does not hold is left out.
func (col *Collection) tokensOf(c cards.Card) []game.PrintedToken {
	if col == nil || col.idx == nil || len(c.TokenParts) == 0 {
		return nil
	}
	var out []game.PrintedToken
	seen := map[string]bool{}
	for _, part := range c.TokenParts {
		t, ok := col.idx.Get(part.ID)
		if !ok {
			continue
		}
		for _, p := range printedTokensOf(t) {
			p.Copy = slices.ContainsFunc(ownNames(c), func(n string) bool { return strings.EqualFold(n, p.Name) })
			if id := printedTokenIdentity(p); !seen[id] {
				seen[id] = true
				out = append(out, p)
			}
		}
	}
	return out
}

// TokenPrintingFacts is game.TokenPrintingFactsSource's reader: the facts of
// a token printing's oracle text.
func (col *Collection) TokenPrintingFacts(scryfallID string) (game.OracleFacts, bool) {
	if col == nil || col.idx == nil {
		return game.OracleFacts{}, false
	}
	id, err := uuid.Parse(scryfallID)
	if err != nil {
		return game.OracleFacts{}, false
	}
	t, ok := col.idx.Get(id)
	if !ok {
		return game.OracleFacts{}, false
	}
	return OracleFactsOfCard(t, -1), true
}
