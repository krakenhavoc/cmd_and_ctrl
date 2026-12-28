package legal

import (
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// survive_target.go is #7396 (ADR 0009's amendment of 2026-12-23): what
// an opponent's item that targets a permanent of the seat's lets
// `survive` answer.
//
// Indestructible stops only destruction, and lethal damage, which
// destroys (CR 702.12b, 704.5g); a regeneration shield replaces only a
// destruction (CR 701.19a). Neither does anything against an exile
// (Swords to Plowshares), a bounce, a steal (Coercive Recruiter) or a
// shuffle (Chaos Warp). So an opponent's item aimed at a permanent of
// yours matches `survive` only when it could destroy that permanent: its
// text destroys, deals damage, cuts toughness, fights, or the reading
// can't tell. Every other saving kind matches as before: a sacrifice
// outlet or a protection row still answers an exile.
//
// The engine declares how a targeted clause removes only in places
// (TargetPurpose.Returns, Threatens, Flickers), so, as for an item that
// targets you (#7334, target_on_you.go), the reading is the item's
// Oracle text: an ability's own printed clause first, otherwise the
// card's text from the card database the server installs at boot. No
// text, a hidden or granted source, a copy, or a text with no targeting
// clause keeps `survive`: a missed response costs the player more than
// an extra stop.
//
// A row that declares Purpose.Saves (Selfless Spirit's "creatures you
// control", Ainok Strike Leader's creature tokens) covers that class
// only. When `survive` matches only through targets, such a row matches
// only when one of those targets is its own source or in its class
// (savesATarget): Selfless Spirit doesn't answer an Abrade aimed at an
// artifact. A sweep, an edict or a combat that involves the seat is not
// narrowed by class.

// targetSavingKinds is what the opponent's item `e`, which targets the
// seat's permanent `c`, lets the saving kinds answer, and it records `c`
// when indestructible could save it.
func (w *answerWindow) targetSavingKinds(g *game.Game, e stackEntry, c *game.Card) game.Answers {
	if !survivableTarget(g, e) {
		return savingAnswers &^ game.AnswerSurvive
	}
	w.surviveTargets = append(w.surviveTargets, c)
	return savingAnswers
}

// survivableTarget reports whether the opponent's item `e` could destroy
// what it targets, as far as its text says: false only when the text is
// read and nothing in its targeting clause destroys or damages.
func survivableTarget(g *game.Game, e stackEntry) bool {
	text, label, ok := stackEntryText(g, e)
	if !ok {
		return true
	}
	known, destroys := readSurvivableText(text, label)
	return !known || destroys
}

var (
	// permanentTargetRE is a clause that targets something.
	permanentTargetRE = regexp.MustCompile(`(?i)\btargets?\b`)
	// destroysRE is what indestructible or regeneration can stop: a
	// destruction, damage (lethal damage destroys, CR 704.5g), a cut to
	// toughness, a fight, or a toughness the text sets.
	destroysRE = regexp.MustCompile(`(?i)\bdestroy|\bdamage\b|/-\s*(?:\d|x)|\bfights?\b|\btoughness\b`)
)

// readSurvivableText reads a card's Oracle text for its clauses that
// target. Each line is one ability; an activated ability's cost (before
// the first colon) is left out. For an ability, `label` picks its line
// as readTargetOnYouText does (abilityLine). known is false when no line
// targets anything; destroys is set when one that is read destroys,
// deals damage or cuts toughness.
func readSurvivableText(text, label string) (known, destroys bool) {
	text = reminderTextRE.ReplaceAllString(strings.ReplaceAll(text, "−", "-"), "")
	var effects []string
	for _, line := range strings.Split(text, "\n") {
		effect := line
		if i := strings.Index(line, ":"); i >= 0 && !strings.Contains(line[:i], ".") {
			effect = line[i+1:]
		}
		if permanentTargetRE.MatchString(effect) {
			effects = append(effects, effect)
		}
	}
	if i := abilityLine(effects, label); i >= 0 {
		effects = effects[i : i+1]
	}
	for _, effect := range effects {
		known = true
		if destroysRE.MatchString(effect) {
			destroys = true
		}
	}
	return known, destroys
}

// savesATarget reports whether a row that saves the class `s` covers one
// of the permanents indestructible could save from the opponents' items
// (surviveTargets): its own source, or one in the class. Saves.Matches
// is an upper bound (Saves.Partial), so a permanent outside it is
// certainly not covered.
func (w *answerWindow) savesATarget(s *game.Saves, source *game.Card) bool {
	for _, c := range w.surviveTargets {
		if source != nil && c.InstanceID == source.InstanceID {
			return true
		}
		if sweepMatchesCard(c, s.Matches) {
			return true
		}
	}
	return false
}

// savesItsSource reports whether a row that saves only its own source
// (Purpose.SurvivesSourceOnly, #8243) could save something from the
// opponents' items that target the seat's permanents: Mondrak's
// indestructible counter answers a Murder at Mondrak, not a Reclamation
// Sage's destroy at your enchantment. It could when one of them
//
//   - targets the source, whatever it does to it: a return to hand answers
//     an exile that regeneration doesn't;
//   - targets what the source is attached to: an Aura dies with its host
//     (CR 704.5m), and Turn to Slag destroys the Equipment too;
//   - targets a permanent with the source's name, which Maelstrom Pulse
//     and Echoing Truth take together;
//   - targets a permanent the row's payment gives up (gaveUp, as
//     sacPaymentNarrow reads it), for a row that declares no `sac_outlet`.
//
// An item that hits more than its target in another way is
// hitsBeyondTargets.
func (w *answerWindow) savesItsSource(source *game.Card, gaveUp ...[]uuid.UUID) bool {
	if source == nil {
		return true
	}
	name := source.Effective().Name
	for _, c := range w.targetsYours {
		if c.InstanceID == source.InstanceID ||
			(source.AttachedTo.Kind == game.TargetCard && source.AttachedTo.ID == c.InstanceID) ||
			(name != "" && c.Effective().Name == name) {
			return true
		}
	}
	for _, ids := range gaveUp {
		for _, id := range ids {
			if w.sacTargets[id] {
				return true
			}
		}
	}
	return false
}

// hitsBeyondTargets is what an opponent's item that has a target, and also
// hits permanents of the seat's it doesn't target, lets the saving kinds
// answer: Star of Extinction's "target land" beside 20 damage to each
// creature. Zero for an item that hits only its targets. It is read where
// the card declares it: a Sweep whose class the seat has something of, or
// HitsUntargetedPermanents, on the card, a chosen mode or the ability's
// row. An item with no catalog row says nothing and reads as its targets
// alone, as before #8243.
func hitsBeyondTargets(g *game.Game, seat uuid.UUID, e stackEntry) game.Answers {
	if e.item == nil {
		return 0
	}
	var said []game.Purpose
	if !e.spell() {
		if p, ok := e.item.AbilityPurpose(battlefieldCardByID(g, e.item.SourceCardID)); ok {
			said = append(said, p)
		}
	} else if e.card != nil {
		said = append(said, game.CardPurposeOfPtr(e.card))
		if modes := game.ModeSpecFor(game.CatalogKey(*e.card)); modes != nil {
			for _, i := range e.item.Modes {
				if i >= 0 && i < len(modes.Options) {
					said = append(said, modes.Options[i].Purpose)
				}
			}
		}
	}
	var kinds game.Answers
	for _, p := range said {
		if p.HitsUntargetedPermanents {
			kinds |= savingAnswers
		}
		if !p.Sweep.IsZero() && sweepReaches(g, seat, p.Sweep.Matches) {
			kinds |= sweepSavingKinds([]game.Sweep{p.Sweep}, true)
		}
	}
	return kinds
}
