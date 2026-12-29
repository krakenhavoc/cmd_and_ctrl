package effects

import (
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// static_labels.go — #2410: the player-facing wording the shared static
// and replacement constructors put on their rows. An art tile's ◆ chip
// lists a card's static abilities by StaticAbility.Label; a constructor
// that sets it gives every card that calls it wording at once, built
// from the constructor's own arguments.
//
// The tone is docs/adding-cards.md's Caveats rule: a sentence a player
// reads, no engine vocabulary (no layer, no "static", no "replacement").
// What a label cannot know — the closure a card passes for "who
// qualifies" — it does not claim: a row whose subject is a predicate
// says what it gives and leaves the subject to the card.

// signedPT renders a power/toughness change the way the card prints it:
// "+1/+1", "-2/-2", "+3/-1".
func SignedPT(power, toughness int) string {
	return fmt.Sprintf("%+d/%+d", power, toughness)
}

// joinWords joins "a", "a and b", "a, b and c".
func joinWords(words []string) string {
	switch len(words) {
	case 0:
		return ""
	case 1:
		return words[0]
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// irregularPlurals are the creature types whose plural is not "+s".
var irregularPlurals = map[string]string{
	"Elf": "Elves", "Wolf": "Wolves", "Werewolf": "Werewolves",
	"Dwarf": "Dwarves", "Thief": "Thieves", "Fungus": "Fungi",
	"Sphinx": "Sphinxes", "Fish": "Fish", "Sheep": "Sheep",
	"Wolverine": "Wolverines", "Cyclops": "Cyclopes", "Octopus": "Octopuses",
	"Ouphe": "Ouphes", "Djinn": "Djinn", "Homunculus": "Homunculi",
	"Mouse": "Mice", "Merfolk": "Merfolk", "Samurai": "Samurai",
	"Kithkin": "Kithkin", "Moonfolk": "Moonfolk", "Orc": "Orcs",
}

func pluralType(t string) string {
	if p, ok := irregularPlurals[t]; ok {
		return p
	}
	return t + "s"
}

// subject is the filter as a noun phrase: "Other Goblins you control",
// "Elves", "Creatures you control of the chosen type".
func (f TribeFilter) subject() string {
	var who string
	switch {
	case f.Chosen && f.YoursOnly:
		who = "creatures you control of the chosen type"
	case f.Chosen:
		who = "creatures of the chosen type"
	case len(f.Tribes) == 0:
		who = "creatures"
	default:
		plurals := make([]string, len(f.Tribes))
		for i, t := range f.Tribes {
			plurals[i] = pluralType(t)
		}
		who = strings.Join(plurals, " and ")
	}
	if f.YoursOnly && !f.Chosen {
		who += " you control"
	}
	if f.Others {
		who = "other " + who
	}
	return strings.ToUpper(who[:1]) + who[1:]
}

// restrictionClause names the bits of a restriction set a player reads
// on a card: "can't attack", "can't attack or block", "can't attack,
// block, or crew Vehicles", "can't attack or block, and its activated
// abilities can't be activated". `x` is the second set
// (game.ExtraRestriction).
// Empty when either set holds a bit this wording does not cover, so the
// row falls back to its kind rather than saying half of it.
func restrictionClause(r game.Restriction, x game.ExtraRestriction) string {
	var parts []string
	rest := r
	for _, p := range []struct {
		bit  game.Restriction
		text string
	}{
		{game.CantAttack, "attack"},
		{game.CantBlock, "block"},
	} {
		if rest&p.bit != 0 {
			parts = append(parts, p.text)
			rest &^= p.bit
		}
	}
	restX := x
	if restX&game.CantCrew != 0 {
		parts = append(parts, "crew Vehicles")
		restX &^= game.CantCrew
	}
	var clauses []string
	if len(parts) > 0 {
		clauses = append(clauses, "can't "+joinOrSerial(parts))
	}
	if rest&game.CantBeBlocked != 0 {
		clauses = append(clauses, "can't be blocked")
		rest &^= game.CantBeBlocked
	}
	// #9478: Arrest's "its activated abilities can't be activated" and
	// Faith's Fetters' "… unless they're mana abilities" (CR 602.5). A
	// set holding CantActivateMana without CantActivate prints nothing
	// a card says, so it stays unworded.
	var activation string
	switch rest & (game.CantActivate | game.CantActivateMana) {
	case game.CantActivate | game.CantActivateMana:
		activation = "its activated abilities can't be activated"
	case game.CantActivate:
		activation = "its activated abilities can't be activated unless they're mana abilities"
	}
	if activation != "" {
		rest &^= game.CantActivate | game.CantActivateMana
	}
	if rest != 0 || restX != 0 || (len(clauses) == 0 && activation == "") {
		return ""
	}
	clause := strings.Join(clauses, " and ")
	switch {
	case activation == "":
		return clause
	case clause == "":
		return activation
	}
	return clause + ", and " + activation
}

// joinOrSerial is "attack", "attack or block", "attack, block, or crew
// Vehicles": the printed list form.
func joinOrSerial(parts []string) string {
	if len(parts) < 3 {
		return strings.Join(parts, " or ")
	}
	return strings.Join(parts[:len(parts)-1], ", ") + ", or " + parts[len(parts)-1]
}

// queryNoun renders a PermanentQuery as the thing a player sees on the
// board: "Island", "artifact", "Island or Swamp". Empty for a query it
// cannot say plainly.
func queryNoun(q game.PermanentQuery) string {
	words := append(append([]string{}, q.Subtypes...), q.Types...)
	if len(words) == 0 {
		return ""
	}
	noun := strings.Join(words, " or ")
	if q.HasExactPT {
		noun = fmt.Sprintf("%d/%d %s", q.ExactPower, q.ExactToughness, noun)
	}
	return noun
}

func queriesNoun(qs []game.PermanentQuery) string {
	var nouns []string
	for _, q := range qs {
		if n := queryNoun(q); n != "" {
			nouns = append(nouns, n)
		}
	}
	return strings.Join(nouns, " or ")
}

// attackTargetLabel words an AttackTargetRestriction.
func attackTargetLabel(r game.AttackTargetRestriction) string {
	switch {
	case r.NotOwner && r.NotOwnersPlaneswalkers:
		return "Can't attack its owner or its owner's planeswalkers."
	case r.NotOwner:
		return "Can't attack its owner."
	case r.NotPlayer != uuid.Nil:
		return "Can't attack a certain player or their planeswalkers."
	case len(r.DefenderMustControl) > 0:
		if n := queriesNoun(r.DefenderMustControl); n != "" {
			return "Can't attack unless defending player controls " + articleFor(strings.ToLower(n)) + " " + n + "."
		}
		return "Can't attack unless defending player controls a certain permanent."
	case len(r.DefenderMustNotControl) > 0:
		n := game.PermanentQueriesNoun(r.DefenderMustNotControl)
		return "Can't attack if defending player controls " + articleFor(strings.ToLower(n)) + " " + n + "."
	case r.DefenderMustBePoisoned:
		return "Can't attack unless defending player is poisoned."
	case r.DefenderMustBeMonarch:
		return "Can't attack unless defending player is the monarch."
	case r.DefenderGraveyardAtLeast > 0:
		return fmt.Sprintf("Can't attack unless defending player has %d or more cards in their graveyard.", r.DefenderGraveyardAtLeast)
	case len(r.ControllerMustControlMore) > 0:
		if n := queriesNoun(r.ControllerMustControlMore); n != "" {
			return "Can't attack unless you control more " + n + "s than defending player."
		}
		return "Can't attack unless you control more of a certain permanent than defending player."
	case r.ControllerMustHaveCitysBlessing:
		return "Can't attack unless you have the city's blessing."
	case r.ControllerMustHaveActivated != "":
		return "Can't attack unless you have paid its " + r.ControllerMustHaveActivated + " cost once."
	case r.OpponentMustHaveBeenDealtDamage:
		return "Can't attack unless an opponent has been dealt damage this turn."
	case r.CantAttackDuringExtraTurns:
		return "Can't attack during extra turns."
	case r.MustBePairedWithKeyword != "":
		return "Can't attack unless paired with a creature with " + r.MustBePairedWithKeyword + "."
	case r.ControllerHandAtLeast > 0:
		return fmt.Sprintf("Can't attack unless you have %d or more cards in hand.", r.ControllerHandAtLeast)
	case r.ControllerGraveyardAtLeast > 0:
		return fmt.Sprintf("Can't attack unless you have %d or more cards in your graveyard.", r.ControllerGraveyardAtLeast)
	case r.ControllerHandAtMost > 0:
		return fmt.Sprintf("Can't attack unless you have %d or fewer cards in hand.", r.ControllerHandAtMost)
	case len(r.ControllerMustControl) > 0:
		if n := queriesNoun(r.ControllerMustControl); n != "" {
			return "Can't attack unless you control " + articleFor(strings.ToLower(n)) + " " + n + "."
		}
		return "Can't attack unless you control a certain permanent."
	case len(r.ControllerMustControlAnother) > 0:
		if n := queriesNoun(r.ControllerMustControlAnother); n != "" {
			return "Can't attack unless you control another " + n + "."
		}
		return "Can't attack unless you control another certain permanent."
	case len(r.AnotherOnBattlefieldForbids) > 0:
		if n := queriesNoun(r.AnotherOnBattlefieldForbids); n != "" {
			return "Can't attack if there's another " + n + " on the battlefield."
		}
		return "Can't attack if there's another certain permanent on the battlefield."
	case r.NotAlreadyAttackedThisTurn:
		return "Can't attack a player it already attacked this turn."
	case r.PlayerMustHaveActedLastTurn:
		return "Can't attack a player who didn't cast a spell or put a nontoken permanent onto the battlefield during their last turn."
	}
	return ""
}

// counterCountPhrase is "a +1/+1 counter" / "three charge counters" in
// the wording of an enters-with-counters row.
func counterCountPhrase(n int, kind string) string {
	if n == 1 {
		return "a " + kind + " counter"
	}
	return fmt.Sprintf("%d %s counters", n, kind)
}

// rowLabelFromHeader turns a card's CR 616 prompt header ("Pariah —
// damage to you is dealt to enchanted creature instead") into the
// chip's sentence by dropping the card's name: "Damage to you is dealt
// to enchanted creature instead." Used by the families whose cards each
// already carry a header that reads as the printed ability.
func rowLabelFromHeader(header string) string {
	if _, after, ok := strings.Cut(header, " — "); ok {
		header = after
	}
	header = strings.TrimSpace(header)
	if header == "" {
		return ""
	}
	header = strings.ToUpper(header[:1]) + header[1:]
	if !strings.HasSuffix(header, ".") {
		header += "."
	}
	return header
}

// Labelled is s with the wording its ◆ chip shows (#2410), for a card
// whose static comes from a shared constructor that cannot know the
// card's subject.
func Labelled(s game.StaticAbility, label string) game.StaticAbility {
	s.Label = label
	return s
}

// ContinuesFromEarlierLayer marks a static the later-layer part of one
// printed effect whose first part is another row of the same card: "other
// creatures are Food artifacts … and have '…'" (Ygra). CR 613.6: once the
// type half has applied in layer 4, this half applies too, even if the
// source has lost its abilities by then (#8894). A separate printed ability
// must not be marked: it stops with its source.
//
// A permanent's ability list shows one row for one ability and leaves this
// half out (game.AbilityRowsOf), so the FIRST row's label must carry the
// whole printed sentence.
func ContinuesFromEarlierLayer(s game.StaticAbility) game.StaticAbility {
	s.ContinuesAfterRemoval = true
	return s
}

// attachedTypesLabel words SetAttachedTypes: "Attached permanent becomes
// an Elk creature."
func attachedTypesLabel(types, subtypes []string) string {
	var words []string
	words = append(words, subtypes...)
	for _, t := range types {
		words = append(words, strings.ToLower(t))
	}
	if len(words) == 0 {
		return "Attached permanent's type is changed."
	}
	phrase := strings.Join(words, " ")
	return "Attached permanent becomes " + articleFor(strings.ToLower(phrase)) + " " + phrase + "."
}

// colorWords turns wire colour letters into "white", "blue and black".
func colorWords(letters []string) string {
	names := map[string]string{"W": "white", "U": "blue", "B": "black", "R": "red", "G": "green"}
	words := make([]string, 0, len(letters))
	for _, l := range letters {
		if n, ok := names[l]; ok {
			words = append(words, n)
		} else {
			words = append(words, l)
		}
	}
	return joinWords(words)
}

// OnePrintedEffect is one printed static ability written as a row per layer:
// "equipped creature gets +1/+1, has flying, and is a Knight in addition to
// its other types". The row in the earliest layer carries `label`, the whole
// printed sentence, and the others are its later-layer parts
// (ContinuesFromEarlierLayer, CR 613.6, #9116). Give it only the parts of
// one ability: a separate printed ability stops with its source.
func OnePrintedEffect(label string, parts ...game.StaticAbility) []game.StaticAbility {
	first := 0
	for i, p := range parts {
		if p.Layer < parts[first].Layer {
			first = i
		}
	}
	out := make([]game.StaticAbility, len(parts))
	for i, p := range parts {
		if i == first {
			// The row that starts the ability is the one the ability list shows.
			p.ContinuesAfterRemoval = false
			out[i] = Labelled(p, label)
		} else {
			out[i] = ContinuesFromEarlierLayer(p)
		}
	}
	return out
}
