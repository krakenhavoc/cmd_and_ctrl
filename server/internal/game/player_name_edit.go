package game

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

// player_name_edit.go — S82 seam S10-20 (#6479), Stet, Draconic Proofreader:
//
//	"Whenever Stet attacks, you may exile a card from your graveyard. When you
//	 do, Stet deals 4 damage to any target whose name begins with the same
//	 letter as the exiled card.
//	 {W}: Delete the first letter of target permanent or player's name until
//	 end of turn."
//
// A player's name, to the game, is the name the table shows for the seat: its
// display name, or the seat name when there is none (protocol's seat label).
// "Delete the first letter of target player's name until end of turn" is
// recorded as one TurnTally.PlayerNameEdits entry per deletion; the entries end
// at cleanup (CR 514.2, sweepTurnEndLocked), and the edited name is what
// "whose name begins with" reads and what the seat's view carries as
// game_name. A permanent's name is changed by a layer-3 ModSetName record
// (CR 612.8) built from its current name, until end of turn.
//
// "The first letter" is the first letter of the name (unicode.IsLetter),
// wherever it stands: a name that begins with punctuation keeps it. A name with
// no letter left has none to delete and begins with no letter.

// DeleteFirstLetter is s without its first letter.
func DeleteFirstLetter(s string) string {
	for i, r := range s {
		if unicode.IsLetter(r) {
			return s[:i] + s[i+utf8.RuneLen(r):]
		}
	}
	return s
}

// FirstLetter is the first letter of a name, upper-cased, and whether it has
// one.
func FirstLetter(name string) (rune, bool) {
	for _, r := range name {
		if unicode.IsLetter(r) {
			return unicode.ToUpper(r), true
		}
	}
	return 0, false
}

// NameBeginsWithLetter reports whether `name` begins with `letter` (its first
// letter, case-insensitive).
func NameBeginsWithLetter(name string, letter rune) bool {
	r, ok := FirstLetter(name)
	return ok && r == unicode.ToUpper(letter)
}

// playerBaseName is the name the table shows for p.
func playerBaseName(p *Player) string {
	if n := strings.TrimSpace(p.DisplayName); n != "" {
		return n
	}
	return p.Name
}

// PlayerNameForEffect is p's name as the game reads it now: the name the table
// shows, less each first letter deleted this turn.
//
// Caller must hold g.mu.
func (g *Game) PlayerNameForEffect(p *Player) string {
	if p == nil {
		return ""
	}
	name := playerBaseName(p)
	for _, id := range g.TurnTally.PlayerNameEdits {
		if id == p.ID {
			name = DeleteFirstLetter(name)
		}
	}
	return name
}

// EditedPlayerNameLocked is PlayerNameForEffect when an effect has changed p's
// name this turn, and "" otherwise: the view's game_name.
//
// Caller must hold g.mu.
func (g *Game) EditedPlayerNameLocked(p *Player) string {
	if p == nil {
		return ""
	}
	for _, id := range g.TurnTally.PlayerNameEdits {
		if id == p.ID {
			return g.PlayerNameForEffect(p)
		}
	}
	return ""
}

// DeleteFirstLetterOfPlayerNameForEffect deletes the first letter of the
// player's name until end of turn. A player who has left, or whose name has no
// letter left, is unchanged. Reports whether a letter was deleted.
//
// Caller must hold g.mu (write).
func (g *Game) DeleteFirstLetterOfPlayerNameForEffect(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated {
		return false
	}
	if _, ok := FirstLetter(g.PlayerNameForEffect(p)); !ok {
		return false
	}
	g.TurnTally.PlayerNameEdits = append(append([]uuid.UUID(nil), g.TurnTally.PlayerNameEdits...), player)
	g.layerVersion.Add(1)
	return true
}

// DeleteFirstLetterOfPermanentNameForEffect deletes the first letter of the
// permanent's name until end of turn (a layer-3 ModSetName record from
// `source`, CR 612.8, built from its current name). A permanent with no name
// (a face-down one, CR 708.2) or no letter left is unchanged. Reports whether a
// letter was deleted.
//
// Caller must hold g.mu (write).
func (g *Game) DeleteFirstLetterOfPermanentNameForEffect(source, target uuid.UUID) bool {
	g.RecomputeLayersIfStaleLocked()
	c := g.findBattlefieldCardLocked(target)
	if c == nil || c.FaceDown {
		return false
	}
	name := effectiveNameOf(c)
	if _, ok := FirstLetter(name); !ok {
		return false
	}
	mod := SetNameMod(DeleteFirstLetter(name))
	if strings.TrimSpace(mod.Text) == "" {
		// Its only letter was its whole name: it has no name now.
		mod = LoseNameMod()
	}
	return g.RegisterScopedEffectForEffect(source, []AffectedObject{PinObject(c.InstanceID, c.EnteredBattlefieldAt)},
		[]Mod{mod}, g.PinnedTo(Duration{Kind: UntilEndOfTurn}, c.InstanceID), "delete the first letter of its name")
}

// EffectiveNameOf is a permanent's name through the layers (the printed name
// when no layer pass has run): what "whose name begins with" reads.
func EffectiveNameOf(c Card) string { return effectiveNameOf(&c) }
