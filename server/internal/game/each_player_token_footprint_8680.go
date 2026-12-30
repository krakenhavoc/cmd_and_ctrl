package game

import "github.com/google/uuid"

// each_player_token_footprint_8680.go — the trigger-order check's reading
// of "each player creates N <token>s" (Rendmaw, Creaking Nest, #8680): a
// FootprintCreateToken step that declares TokenForEachPlayer.

// tokenCreatorsLocked is who creates a FootprintCreateToken step's tokens:
// creator alone, or, for a TokenForEachPlayer step, each player still in the
// game as the check runs. Each such player is read (playerReads), so an item
// that could take one out of the game first, and so leave one fewer token,
// keeps the batch asking, as FootprintCondOpponents does. Each player's
// tokens enter under that player's control (CR 111.2), so a watcher of
// entries under one player sees only that player's.
//
// A TokenForEachPlayer step that also says the tokens attack, or that sizes
// them or counts them off the game, is not one this reads: it is refused
// (false). So is one with no player left to create anything.
//
// Caller must hold g.mu.
func (g *Game) tokenCreatorsLocked(a *triggerAccess, s FootprintStep, creator uuid.UUID) ([]uuid.UUID, bool) {
	if !s.TokenForEachPlayer {
		return []uuid.UUID{creator}, true
	}
	if s.TokenAttacking || s.TokenForAttacker || s.TokenAttackPick || s.TokenAttackingEachOpponent ||
		s.TokenPlusOneCounters != 0 || s.TokenCountersFromSpellMV || s.AmountFromDefendersYouControl || s.AmountFromNontokenDeaths {
		return nil, false
	}
	var creators []uuid.UUID
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			a.playerReads[p.ID] = true
			creators = append(creators, p.ID)
		}
	}
	return creators, len(creators) > 0
}

// ownEntryAndLandPlaysSetAside reports whether the trigger row t of a
// permanent on the battlefield, which watches event kinds the batch causes,
// can be set aside because each of them is one its filters exclude: an entry
// (EventETB) for a row that triggers only on its own object's entry
// (ownEntrySetAside's reading), and a zone move for one that sees only lands
// played (landPlayWatchSetAside's). Each of those two set-asides covers a row
// one kind at a time; a row that prints both conditions in one ability
// (Rendmaw, Creaking Nest's "when Rendmaw enters and whenever you play a card
// with two or more card types", #8680) needs both read together, since a
// token's creation emits both an entry and a zone move.
func ownEntryAndLandPlaysSetAside(t TriggeredAbility, emits map[EventKind]bool, entries batchEntries) bool {
	if !(t.Enters || t.OwnEntry) || !t.ZoneMoveWatch.LandPlaysOnly || entries.unknown {
		return false
	}
	for _, k := range t.Watches {
		if emits[k] && k != EventETB && k != EventZoneMove {
			return false
		}
	}
	return true
}
