package deck

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Violation is one validation failure. Collected into ValidationError
// so a deck with multiple problems surfaces them all in one round-
// trip — rebuilding a 99-card deck name-by-name because the server
// only reports one issue at a time is miserable UX.
type Violation struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Card, if non-empty, names the card the violation is about.
	Card string `json:"card,omitempty"`
}

// Violation codes. Stable strings so the client can key UI treatments
// off them (e.g. highlight the card row on a color-identity fail).
const (
	CodeWrongCardCount       = "wrong_card_count"
	CodeMissingCommander     = "missing_commander"
	CodeTooManyCommanders    = "too_many_commanders"
	CodeNotLegalCommander    = "not_a_legal_commander"
	CodeColorIdentity        = "color_identity_violation"
	CodeSingleton            = "singleton_violation"
	CodeNotLegalInFormat     = "not_legal_in_format"
	CodeSideboardUnsupported = "sideboard_not_supported_in_commander"
	// CodeSideboardTooLarge flags a sideboard of more than
	// MaxSideboard cards (ADR 0191 §5). NON-fatal: the deck imports and
	// seats, and the sideboard is not carried into the game at all
	// (List.SeatedSideboard), so the server never picks which cards to
	// lose for the player and a saved deck with a large sideboard or
	// maybeboard section still seats.
	CodeSideboardTooLarge = "sideboard_too_large"
	// CodeTooManyCopies flags more cards of one English name than a
	// constructed format allows across the deck and its sideboard (CR
	// 100.2a, 100.4a). Fatal. Commander's one-copy rule keeps
	// CodeSingleton.
	CodeTooManyCopies = "too_many_copies"
	// CodeCommanderNotAllowed flags a commander in a deck for a format
	// that has none (ADR 0222 §2). Fatal.
	CodeCommanderNotAllowed = "commander_not_allowed"
	// CodeSideboardOverLimit flags a constructed sideboard of more
	// cards than the format allows (CR 100.4a). Fatal, unlike
	// CodeSideboardTooLarge: in constructed the sideboard is part of
	// what the rules check, and in Commander it is not.
	CodeSideboardOverLimit = "sideboard_over_limit"
	// CodeAttractionDeckIllegal flags an Attraction deck that breaks CR
	// 717.2a (fewer than ten cards, or two with one English name). ADR
	// 0207 §2: NON-fatal, like an oversized sideboard. The deck imports
	// and seats with no Attraction deck (List.SeatedAttractions), so the
	// server never picks which Attractions to keep.
	CodeAttractionDeckIllegal = "attraction_deck_illegal"
	// CodeStickerSheetsIllegal flags a deck's sticker sheets that break
	// CR 123.2a (fewer than ten, or one twice). Non-fatal: the deck
	// seats with no sheets (List.SeatedStickerSheets, ADR 0208 §2).
	CodeStickerSheetsIllegal = "sticker_sheets_illegal"
	// CodeUnsupportedLayout names cards whose printing carries more
	// faces than the engine can play (ADR 0034). Non-fatal: the card
	// imports as its front face and works as that half. The message
	// says which half, and what is lost.
	CodeUnsupportedLayout = "unsupported_layout"
	// CodeMeldBackFace flags the combined back face of a meld pair
	// (Urza, Planeswalker; Brisela, Voice of Nightmares) listed as a
	// card. It is half of two oversized card backs, never a card of its
	// own (CR 712.4b), so a deck can't hold it; the two meld cards that
	// form it can. Fatal, and names the two cards to add instead.
	// ADR 0145.
	CodeMeldBackFace = "meld_back_face"
	// CodeInvalidPartnerPair flags two commanders that no partner
	// ability pairs, when at least one of them has one or is a
	// Background: a "Partner with" card naming a different card, a
	// Choose a Background commander beside a card that is not a
	// Background, and so on (CR 702.124, #2142, #2874). Carries the
	// card at fault.
	CodeInvalidPartnerPair = "invalid_partner_pair"
	// CodeUnknownCard flags a decklist row whose name did not resolve
	// against the Scryfall index. Surfaced via UnknownCardError and
	// translated into the 422 violations[] list so the client can
	// highlight every offending row at once.
	CodeUnknownCard = "unknown_card"
	// CodeUnsupportedMechanic flags a companion whose condition the
	// server does not check yet (ADR 0172 §2): companionConditions has
	// no entry for it. Fatal, because seating it would be on trust.
	CodeUnsupportedMechanic = "unsupported_mechanic"
	// The companion codes (ADR 0172 §2). Each is fatal but
	// CodeCompanionFromSideboard, the warning that a lone sideboard
	// card was read as the companion (owner decision 3).
	CodeNotACompanion            = "not_a_companion"
	CodeTooManyCompanions        = "too_many_companions"
	CodeCompanionIsCommander     = "companion_is_commander"
	CodeCompanionConditionNotMet = "companion_condition_not_met"
	CodeCompanionNotLegal        = "companion_not_legal"
	CodeCompanionColorIdentity   = "companion_color_identity"
	CodeCompanionFromSideboard   = "companion_from_sideboard"
	// CodeUnknownSource flags a URL-based import whose host isn't
	// one of the supported deck-builders (S06.5). Carries the offending
	// URL in the `card` field so the client can echo it back.
	CodeUnknownSource = "unknown_source"
	// CodeDeckNotFound is a URL-import failure where the upstream
	// returned 404 — the deck was deleted or the ID was wrong.
	CodeDeckNotFound = "deck_not_found"
	// CodeDeckPrivate is a URL-import failure where the upstream
	// returned a JSON 401/403 — the deck exists but is not publicly
	// readable. The user's fix is to flip the deck to Public or paste
	// the JSON/text export directly.
	CodeDeckPrivate = "deck_private"
	// CodeUpstreamBlocked is a URL-import failure where the upstream's
	// CDN (Cloudflare, typically) returned a 403 bot-wall HTML page
	// instead of a JSON response. The deck itself may be public; the
	// server's egress IP is being rate-limited or reputation-scored
	// by the CDN. Distinguished from CodeDeckPrivate so the client
	// can surface the right fix (try Archidekt, paste the text
	// export, or route outbound traffic through a different IP)
	// rather than nudging the user to change Moxfield's privacy
	// setting on a deck that's already public.
	CodeUpstreamBlocked = "upstream_blocked"
	// CodeExternalAPIUnavailable is a URL-import failure for upstream
	// 5xx / connection / timeout errors. Retry-after-a-bit semantics;
	// not the user's fault.
	CodeExternalAPIUnavailable = "external_api_unavailable"
)

// ValidationError bundles one or more Violations into a single error
// value. Implements the error interface so validation composes with
// the rest of the package's error surface.
type ValidationError struct {
	Violations []Violation
}

func (e *ValidationError) Error() string {
	if len(e.Violations) == 0 {
		return "deck: validation failed"
	}
	msgs := make([]string, len(e.Violations))
	for i, v := range e.Violations {
		msgs[i] = v.Message
	}
	return "deck: " + strings.Join(msgs, "; ")
}

// Validate checks a resolved List against a format's deck rules (ADR
// 0222 §2). The empty format is Commander, which is what every caller
// from before formats meant. Commander's check is validateCommander,
// unchanged; any other format's is validateConstructed (format.go),
// driven by the format's game.DeckRules row.
func Validate(list *List, format game.Format) error {
	return ValidateAt(list, Table{Format: format})
}

// Table is what a deck is checked against: the table's format and
// whether it is a Casual table (game.TableSettings.Casual, seam S7-32).
type Table struct {
	// Format is the table's format; the empty format is Commander.
	Format game.Format
	// Casual is the table's "Casual: any card" option: the card-pool
	// check (Scryfall's legalities: Un, acorn, playtest, Alchemy and
	// banned cards) is not made, so any card the catalog has may be
	// played. The deck's shape (size, copies, commander, colour
	// identity) is still the format's.
	Casual bool
}

// TableOf is the Table a game's settings describe.
func TableOf(s game.TableSettings) Table {
	return Table{Format: s.EffectiveFormat(), Casual: s.Casual}
}

// ValidateAt is Validate at a table: a Casual table accepts any card
// (Table.Casual).
//
// A deck with four copies of a banned card breaks one rule once, so a
// violation is listed once however many copies earn it. A client may key
// its list on what a violation says (#9203).
func ValidateAt(list *List, t Table) error {
	err := validateAt(list, t)
	var ve *ValidationError
	if errors.As(err, &ve) {
		ve.Violations = distinctViolations(ve.Violations)
	}
	return err
}

// distinctViolations drops every repeat of an earlier violation.
func distinctViolations(vs []Violation) []Violation {
	seen := make(map[Violation]bool, len(vs))
	out := vs[:0]
	for _, v := range vs {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func validateAt(list *List, t Table) error {
	if list == nil {
		return fmt.Errorf("deck: nil list")
	}
	spec, ok := game.LookupFormat(t.Format)
	if !ok {
		return fmt.Errorf("deck: unknown format %q", t.Format)
	}
	if spec.Format == game.FormatCommander {
		return validateCommander(list, t.Casual)
	}
	if spec.Format == game.FormatOathbreaker {
		return validateOathbreaker(list, spec, t.Casual)
	}
	if spec.Deck.FromPool {
		// A limited deck is legal against a card pool, which a list
		// alone does not carry (ValidateLimited, limited.go).
		return &ValidationError{Violations: []Violation{{
			Code:    CodeNotLegalInFormat,
			Message: fmt.Sprintf("a %s deck is built from a drafted card pool, inside its draft", spec.Name),
		}}}
	}
	return validateConstructed(list, spec, t.Casual)
}

// validateCommander enforces Commander-format rules on a resolved List. At S05
// those rules are:
//
//  1. Exactly one commander, or two that a partner ability pairs
//     (CR 702.124, #2142, #2874). A Background is never the only
//     commander (CR 702.124k).
//  2. Commander itself must be Scryfall-legal in the commander format
//     and a card a commander can be, read from its front face
//     (isLegalCommander, CR 903.3).
//  3. Mainboard + Commanders must total exactly 100 cards.
//  4. All non-basic-land cards are singletons (at most one copy), the
//     commander included.
//  5. Every card is legal in the commander format — specifically,
//     legalities.commander != "banned" and != "not_legal".
//  6. Every card's color_identity is a subset of the commander's
//     color identity (the union of a pair's, CR 702.124c).
//
// A companion (ADR 0172) is outside the 100: the count, singleton and
// colour identity of the deck never include it, and companionViolations
// judges it on its own.
//
// Sideboard cards are surfaced as a warning, not an error — Commander
// doesn't use a sideboard but "I accidentally pasted a Standard deck"
// is a recoverable mistake that shouldn't reject the whole upload.
func validateCommander(list *List, casual bool) error {
	if list == nil {
		return fmt.Errorf("deck: nil list")
	}
	var vs []Violation

	// Commander presence. Two commanders are allowed when a partner
	// ability pairs them (partner.go, CR 702.124, #2142, #2874); no
	// partner ability allows more than two (CR 702.124g).
	switch len(list.Commanders) {
	case 0:
		vs = append(vs, Violation{Code: CodeMissingCommander, Message: noCommanderMessage})
	case 1:
		if v := loneCommanderViolation(list.Commanders[0]); v != nil {
			vs = append(vs, *v)
		}
	case 2:
		if v := commanderPairViolation(list.Commanders[0], list.Commanders[1]); v != nil {
			vs = append(vs, *v)
		}
	default:
		vs = append(vs, Violation{
			Code:    CodeTooManyCommanders,
			Message: fmt.Sprintf("deck has %d commanders; at most two are allowed, and only when a partner ability pairs them", len(list.Commanders)),
		})
	}

	// Commander legality (isLegalCommander). Each commander of a pair is
	// judged on its own (CR 702.124a: "two legendary cards"); a
	// Background is a legendary enchantment, so it passes here and
	// the pair rule above decides whether it may be a commander.
	for _, cmd := range list.Commanders {
		// S7-22: the other commander's variant clause may make this one
		// eligible whatever its type line (commander_variants.go).
		poolLegal := casual || cmd.Legalities["commander"] == "legal"
		if !isLegalCommander(cmd, casual) && (!poolLegal || !variantEligible(list.Commanders, cmd)) {
			vs = append(vs, Violation{
				Code:    CodeNotLegalCommander,
				Card:    cmd.Name,
				Message: notLegalCommanderMessage(cmd, casual),
			})
		}
	}

	// Total count: commanders + mainboard should be 100. A conspiracy may
	// lower the minimum (Advantageous Proclamation, conspiracy_deck.go);
	// the maximum stays 100 (CR 903.5a).
	total := len(list.Commanders) + len(list.Mainboard)
	cr := conspiracyRules(list)
	minCards := 100 - cr.minReduction
	// S10-20: a commander's "your minimum deck size is N" (The Zonian
	// Brawler) sets the minimum in place of the 100; the maximum stays.
	ranged := cr.minReduction > 0
	if n := commanderDeckRulesOf(list.Commanders).minDeckSize; n > 0 && n < 100 {
		minCards, ranged = max(n-cr.minReduction, 0), true
	}
	if rb := commanderRulebreaker(list.Commanders); rb.noMaxDeckSize || commanderDeckRulesOf(list.Commanders).noMaxDeckSize {
		// "No maximum deck size" (rulebreaker.go; The Covert Blue Mage,
		// commander_deck_rules.go): a deck still holds at least 100 cards.
		if total < minCards {
			vs = append(vs, Violation{
				Code:    CodeWrongCardCount,
				Message: cardCountMessage(total, minCards, 0),
			})
		}
	} else if ranged && (total < minCards || total > 100) {
		vs = append(vs, Violation{
			Code:    CodeWrongCardCount,
			Message: cardCountMessage(total, minCards, 100),
		})
	} else if !ranged && total != 100 {
		vs = append(vs, Violation{
			Code:    CodeWrongCardCount,
			Message: cardCountMessage(total, 100, 100),
		})
	}
	// Sovereign's Realm: no basic land cards.
	vs = append(vs, cr.noBasicsViolations(list)...)

	// Singleton: at most one of each non-basic card, unless the card's
	// own text says otherwise (CR 113.6n, CR 903.5b's exception). The
	// commanders are cards of the deck, so they count (#7885).
	seen := make(map[string]int, len(list.Mainboard))
	limits := make(map[string]copyLimit, len(list.Mainboard))
	deckRules := commanderDeckRulesOf(list.Commanders)
	for _, c := range allCards(list) {
		// S8-14: a commander's "<Type> cards in your deck have 'Your deck
		// may contain any number of this card.'" (Mister Cheddar).
		if isBasicLand(c) || deckRules.anyNumber(c) {
			continue
		}
		seen[c.Name]++
		limits[c.Name] = deckCopyLimit(c)
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		n, lim := seen[name], limits[name]
		if lim.any || n <= lim.max {
			continue
		}
		msg := fmt.Sprintf("%q is in the deck %d times; a Commander deck can have one", name, n)
		if slices.ContainsFunc(list.Commanders, func(c cards.Card) bool { return c.Name == name }) {
			msg = fmt.Sprintf("%q is in the deck %d times, counting your commander; a Commander deck can have one", name, n)
		}
		if lim.max > 1 {
			msg = fmt.Sprintf("%q appears %d times; a deck can have up to %d cards named %s", name, n, lim.max, name)
		}
		vs = append(vs, Violation{Code: CodeSingleton, Card: name, Message: msg})
	}

	// Format legality: every card must be commander-legal.
	for _, c := range allCards(list) {
		// Missing entry — treat as unknown / not_legal. Data quality
		// issues in the Scryfall dump shouldn't silently pass.
		if v := commanderPoolViolation(c, casual); v != nil {
			vs = append(vs, *v)
		}
	}

	// Color identity: every mainboard card's identity must be a
	// subset of the commander's identity. Uses string set ops on the
	// single-letter WUBRG values.
	//
	// Two commanders' identities combine (CR 702.124c, 903.4), and a
	// commander's colour chosen before the game counts (CR 903.4b).
	if len(list.Commanders) == 1 || len(list.Commanders) == 2 {
		// A CR 903.4b commander's chosen colour is read off the deck
		// (commander_color.go).
		allowed := commanderAllowedIdentity(list)
		// A Rulebreaker commander (rulebreaker.go) widens what a deck may hold.
		vs = append(vs, colorIdentityViolations(list, allowed)...)
	}

	// The sideboard (ADR 0191). Commander uses none (CR 903.5e), so the
	// cards are not part of the deck, but they are not dropped either:
	// they wait outside the game as the player's own pool, and only an
	// effect that brings a card in from outside the game (a wish,
	// Extrapolate the Impossible) can reach them. The note is
	// non-fatal, and says so, so the player is told what the section
	// does rather than that it does nothing. A sideboard over the cap is
	// a warning too, and is not seated (List.SeatedSideboard).
	if n := len(list.Sideboard); n > MaxSideboard {
		vs = append(vs, Violation{
			Code:    CodeSideboardTooLarge,
			Message: fmt.Sprintf("deck has %d sideboard cards, over the limit of %d; the sideboard is ignored until it has %d or fewer", n, MaxSideboard, MaxSideboard),
		})
	} else if n > 0 {
		vs = append(vs, Violation{
			Code: CodeSideboardUnsupported,
			Message: fmt.Sprintf("deck has %d sideboard cards; Commander doesn't use a sideboard, so they stay outside the game and "+
				"only a card that brings one in from outside the game (a wish, Extrapolate the Impossible) can use them", n),
		})
	}

	// The Attraction deck (ADR 0207 §2, CR 717.2). Not one of the 100,
	// so the count, singleton and colour identity above never saw it.
	// Each card is held to the format's legality like a deck card (the
	// acorn Attractions are not legal); the deck as a whole to CR
	// 717.2a, and an illegal one is said and not seated.
	for _, c := range list.Attractions {
		if v := commanderPoolViolation(c, casual); v != nil {
			vs = append(vs, *v)
		}
	}
	if n := len(list.Attractions); n > 0 && !attractionDeckLegal(list.Attractions) {
		vs = append(vs, Violation{
			Code: CodeAttractionDeckIllegal,
			Message: fmt.Sprintf("the Attraction deck has %d cards; it needs at least %d, each with a different name, "+
				"so it is left out of the game until it has them", n, MinAttractionDeck),
		})
	}

	// The sticker sheets (ADR 0208 §2, CR 123.2a). Not cards, so the
	// count, singleton and colour identity never saw them. Each sheet is
	// held to the format's legality; the pool to CR 123.2a, and an
	// illegal one is said and not seated.
	for _, c := range list.StickerSheets {
		if v := commanderPoolViolation(c, casual); v != nil {
			vs = append(vs, *v)
		}
	}
	if n := len(list.StickerSheets); n > 0 && !stickerSheetsLegal(list.StickerSheets) {
		vs = append(vs, Violation{
			Code: CodeStickerSheetsIllegal,
			Message: fmt.Sprintf("the deck has %d sticker sheets; playing with stickers needs at least %d, each different, "+
				"so they are left out of the game until it has them", n, MinStickerSheets),
		})
	}

	// ADR 0034 — declared simplifications on multi-face layouts, in
	// the same non-fatal shape as the sideboard warning above.
	//
	// Refusing the import would reject a whole deck over a card that
	// is merely cosmetically wrong; SILENCE is what produced #265,
	// where a Sea Gate Restoration arrived on the battlefield as a
	// land with no prompt and nothing said why. A yellow banner is
	// the correct middle.
	vs = append(vs, unsupportedLayoutViolations(list)...)

	// ADR 0145: a meld pair's combined back face is not a card.
	vs = append(vs, meldBackFaceViolations(list)...)

	// ADR 0172: the companion, judged on its own. It is not one of
	// the 100, so none of the checks above saw it.
	vs = append(vs, companionViolations(list, game.FormatCommander.Spec(), casual)...)

	// S82 seam S9-07: the cards' deck-building choices, and what the
	// commanders' choices allow the deck to hold.
	vs = append(vs, deckChoiceViolations(list)...)
	vs = append(vs, choiceRestrictionViolations(list)...)

	if len(vs) == 0 {
		return nil
	}
	return &ValidationError{Violations: vs}
}

// isLegalCommander captures the "can this card be in the command
// zone" predicate: Scryfall marks it legal in Commander, and it is a
// card a commander can be (canLeadADeck).
//
// At a Casual table (seam S7-32) the legality entry is not read: an Un
// or Alchemy legendary creature may lead the deck, but it must still
// be one a commander can be.
func isLegalCommander(c cards.Card, casual bool) bool {
	return (casual || c.Legalities["commander"] == "legal") && canLeadADeck(c)
}

// offBattlefieldCreature is "As long as Grist isn't on the battlefield,
// it's a 1/1 Insect creature in addition to its other types": a creature
// card while the deck is built, whatever its type line says (#5427).
var offBattlefieldCreature = regexp.MustCompile(`isn't on the battlefield, it's an? [^.]*\bcreature\b`)

// canLeadADeck reports whether a card is one CR 903.3 lets be a
// commander, or says itself that it "can be your commander" (CR 903.3a):
//
//   - a legendary creature, Grist among them;
//   - a legendary Vehicle, or a legendary Spacecraft with a printed
//     power and toughness;
//   - a legendary Background, which the pair rules in partner.go then
//     hold to a commander that chose it.
//
// Only the front face is read: a double-faced card outside the game has
// only its front face's characteristics (CR 712.8a), so Westvale Abbey is
// a land here and not the legendary creature on its back.
func canLeadADeck(c cards.Card) bool {
	line, text, power := frontTypeLine(c), c.OracleText, c.Power
	if len(c.CardFaces) > 0 {
		front := c.CardFaces[0]
		text += "\n" + front.OracleText
		if power == "" {
			power = front.Power
		}
	}
	// Mostly "commander"; The Magical City, New prints "Commander".
	if strings.Contains(strings.ToLower(text), "can be your commander") {
		return true
	}
	types, subtypes := splitTypeLine(line)
	if !strings.Contains(types, "Legendary") {
		return false
	}
	if strings.Contains(types, "Creature") || offBattlefieldCreature.MatchString(text) {
		return true
	}
	for _, sub := range strings.Fields(subtypes) {
		switch sub {
		case "Background", "Vehicle":
			return true
		case "Spacecraft":
			return power != ""
		}
	}
	return false
}

// notLegalCommanderMessage says why isLegalCommander refused c.
func notLegalCommanderMessage(c cards.Card, casual bool) string {
	why := "it is not a legendary creature, Vehicle or Spacecraft, and its text doesn't say it can be your commander"
	types, _ := splitTypeLine(frontTypeLine(c))
	switch {
	case canLeadADeck(c) && !casual:
		why = "it is not legal in Commander"
		legal := c.Legalities["commander"]
		switch {
		case legal == "banned":
			why = "it is banned in Commander" + casualHint
		case unreleased(c, legal):
			why = fmt.Sprintf("it is not released yet (it comes out %s), so it is not legal in Commander%s",
				c.ReleasedAt, casualPreviewHint)
		default:
			why += casualHint
		}
	case !strings.Contains(types, "Legendary") && isLegendaryCard(c):
		why = "only its front face counts, and that is not a legendary creature"
	case !strings.Contains(types, "Legendary"):
		why = "it is not legendary"
	}
	return fmt.Sprintf("%q cannot be a commander: %s", c.Name, why)
}

// casualHint ends a not-legal message at a table without the Casual
// option, so the player is told the way to play the card (seam S7-32).
const casualHint = "; only a table with the Casual: any card option accepts it"

// commanderPoolViolation is a card's Commander card-pool check: a card
// is refused when Scryfall marks it not_legal or banned in Commander,
// or has no entry, unless the table is Casual (seam S7-32), which
// accepts any card.
func commanderPoolViolation(c cards.Card, casual bool) *Violation {
	if casual {
		return nil
	}
	legal, ok := c.Legalities["commander"]
	if ok && legal != "not_legal" && legal != "banned" {
		return nil
	}
	return &Violation{
		Code:    CodeNotLegalInFormat,
		Card:    c.Name,
		Message: notLegalMessage(c, "commander", legal),
	}
}

// isBasicLand returns true for basic-land printings, which are
// exempt from the Commander singleton rule. We match on the type
// line rather than a hard-coded name list so Wastes, Snow-Covered
// Forest, and any future basics land correctly.
func isBasicLand(c cards.Card) bool {
	return game.IsBasicLandTypeLine(c.TypeLine)
}

// allCards returns a slice over the commanders + mainboard for
// cards-global checks. Sideboard is excluded — we ignore it for
// gameplay purposes.
func allCards(list *List) []cards.Card {
	out := make([]cards.Card, 0, len(list.Commanders))
	out = append(out, list.Commanders...)
	out = append(out, list.Mainboard...)
	return out
}

// identitySet builds an O(1) lookup set from a color_identity slice.
// Uppercase WUBRG letters, empty slice maps to an empty set (colorless
// commanders can only contain colorless cards).
func identitySet(syms []string) map[string]struct{} {
	out := make(map[string]struct{}, len(syms))
	for _, s := range syms {
		out[strings.ToUpper(s)] = struct{}{}
	}
	return out
}

// layoutSimplifications names, per Scryfall layout, what the engine
// does with a card the multi-face model does not fully play yet
// (ADR 0034).
//
// modal_dfc is deliberately ABSENT: both its faces are playable and
// the face picker chooses between them, so there is nothing to warn
// about. So is `normal` and every other single-faced layout.
//
// `split` left it with ADR 0103: either half is cast (CR 709.3), fuse
// from hand and aftermath from a graveyard, and a Room's doors unlock.
//
// `adventure` LEFT this map in #719, for the same reason modal_dfc was
// never in it: CR 715 is played now. Both halves are offered from
// hand, the Adventure spell exiles as it resolves (CR 715.3d) and its
// owner may cast the creature from exile (CR 715.4). `prepare` left it
// in #1328 for the same reason (ADR 0090): the card is cast as its
// creature half, which CR 722.3 says is the only way it is ever cast,
// and a prepared permanent's prepare spell is cast as a copy out of
// exile. What both still share with every other card is the ordinary
// catalog gap — an Adventure half with no Spec resolves manually, and a
// preparation card with no Spec never becomes prepared, which is the
// `unimplemented` badge's job (ADR 0037) and not a layout warning.
//
// `transform` left it too: the engine turns a permanent over in place
// (game.TransformPermanentForEffect, server/internal/game/transform.go),
// and the roadmap marks transform implemented. A transform card with a
// back face the engine cannot yet produce says so through its Caveats
// or its `unimplemented` badge (ADR 0037), not through a layout banner.
//
// `meld` left it with ADR 0145 (#2699): a meld card imports with its
// pair's combined back face (game.Card.Meld) and melds when its meld
// ability resolves. The combined back face's OWN record is not a card a
// deck can hold, and meldBackFaceViolations refuses it.
//
// `flip`, the last entry, left it with ADR 0151 (#1892): a flip card is
// cast as its top half (CR 710.2) and flips on the battlefield
// (game.FlipPermanentForEffect). The map is empty now and stays, with
// unsupportedLayoutViolations, for the next layout the engine half-plays.
var layoutSimplifications = map[string]string{}

// unsupportedLayoutViolations reports one non-fatal violation per
// distinct simplification, naming the cards it applies to.
//
// Grouped by layout rather than emitted per card because a deck can
// legitimately hold a dozen transform cards and twelve identical
// banners is noise, not information. The cards are named inside the
// message so the player can still see exactly which of their deck is
// affected.
func unsupportedLayoutViolations(list *List) []Violation {
	byLayout := map[string][]string{}
	seen := map[string]bool{}
	for _, c := range allCards(list) {
		note, ok := layoutSimplifications[c.Layout]
		if !ok || note == "" {
			continue
		}
		// One mention per distinct card — a deck running four copies
		// of a transform card lists it once.
		key := c.Layout + "\x00" + c.Name
		if seen[key] {
			continue
		}
		seen[key] = true
		byLayout[c.Layout] = append(byLayout[c.Layout], frontFaceName(c))
	}
	if len(byLayout) == 0 {
		return nil
	}
	layouts := make([]string, 0, len(byLayout))
	for layout := range byLayout {
		layouts = append(layouts, layout)
	}
	sort.Strings(layouts)

	out := make([]Violation, 0, len(layouts))
	for _, layout := range layouts {
		names := byLayout[layout]
		sort.Strings(names)
		out = append(out, Violation{
			Code: CodeUnsupportedLayout,
			Card: names[0],
			Message: fmt.Sprintf("%s: %s (%s)",
				strings.Join(names, ", "),
				layoutSimplifications[layout],
				layout),
		})
	}
	return out
}

// meldBackFaceViolations reports one violation per distinct combined
// back face of a meld pair listed as a card, commander or not (CR
// 712.4b: the back faces "are used only to determine the
// characteristics of the melded permanent"). The message names the
// meld cards that form it, from the record's own meld parts.
func meldBackFaceViolations(list *List) []Violation {
	var out []Violation
	seen := map[string]bool{}
	for _, c := range allCards(list) {
		if !c.IsMeldBackFace() || seen[c.Name] {
			continue
		}
		seen[c.Name] = true
		var halves []string
		for _, p := range c.AllParts {
			if p.Component == "meld_part" {
				halves = append(halves, p.Name)
			}
		}
		sort.Strings(halves)
		msg := fmt.Sprintf("%q is the combined back face of a meld pair, not a card a deck can hold", c.Name)
		if len(halves) == 2 {
			msg = fmt.Sprintf("%q is the combined back face of %s and %s, not a card a deck can hold; add those two cards and meld them", c.Name, halves[0], halves[1])
		}
		out = append(out, Violation{Code: CodeMeldBackFace, Card: c.Name, Message: msg})
	}
	return out
}

// frontFaceName is the name a player will actually see once the card
// is imported — the front face's, not Scryfall's "A // B"
// composite, which is what game.Card carries since ADR 0034.
func frontFaceName(c cards.Card) string {
	if len(c.CardFaces) > 1 && c.CardFaces[0].Name != "" {
		return c.CardFaces[0].Name
	}
	return c.Name
}

// copyLimit is how many copies of one card a deck may hold. The zero
// value is the Commander default of one.
type copyLimit struct {
	any bool // "any number of cards named ~"
	max int  // "up to N cards named ~"; 1 when the card says nothing
}

// deckCopyRule matches the printed deck-construction exception
// (CR 113.6n): "A deck can have any number of cards named ~." and
// "A deck can have up to nine cards named ~."
var deckCopyRule = regexp.MustCompile(`(?i)a deck can have (any number of|up to ([a-z0-9-]+)) cards? named`)

// deckTwoOfThisRule matches "A Commander deck can include two of this card",
// the reminder text of "Partner with itself" (Mothers Yamazaki): the deck may
// have two of the card, and CR 702.124 lets them be its two commanders.
var deckTwoOfThisRule = regexp.MustCompile(`(?i)a commander deck can include two of this card`)

var numberWords = map[string]int{
	"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7,
	"eight": 8, "nine": 9, "ten": 10, "eleven": 11, "twelve": 12,
	"thirteen": 13, "fourteen": 14, "fifteen": 15, "twenty": 20,
}

// deckCopyLimit reads a card's allowance from its own oracle text, on
// any face, so no card is named in the validator. A phrase it cannot
// read (an unknown number word) leaves the singleton default, the
// strict direction.
func deckCopyLimit(c cards.Card) copyLimit {
	lim := copyLimit{max: 1}
	texts := []string{c.OracleText}
	for _, f := range c.CardFaces {
		texts = append(texts, f.OracleText)
	}
	for _, t := range texts {
		if deckTwoOfThisRule.MatchString(t) && lim.max < 2 {
			lim.max = 2
		}
		m := deckCopyRule.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		if !strings.HasPrefix(strings.ToLower(m[1]), "up to") {
			return copyLimit{any: true}
		}
		w := strings.ToLower(m[2])
		n, ok := numberWords[w]
		if !ok {
			n, _ = strconv.Atoi(w)
		}
		if n > lim.max {
			lim.max = n
		}
	}
	return lim
}

// commanderIdentityList is a combined identity set as WUBRG-ordered
// letters, for a violation message.
func commanderIdentityList(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for _, sym := range []string{"W", "U", "B", "R", "G"} {
		if _, ok := set[sym]; ok {
			out = append(out, sym)
		}
	}
	return out
}
