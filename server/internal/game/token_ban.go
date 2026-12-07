package game

import "github.com/google/uuid"

// token_ban.go — S8-20: "<player> can't create <subtype> tokens" for a
// duration (Noyd, Keeper of the Void's "You can't ... create Food tokens
// for the rest of the game"; CR 101.2). A ModPlayerCantCreateTokensOfSubtype
// ScopedEffect names the player and the subtype; the token creation asks
// tokenCreationBannedLocked for each token it would mint, and a banned
// token is not created (an instruction left with none creates nothing).

// CantCreateTokensOfSubtypeForEffect registers the ban for `player` on
// tokens with the subtype `subtype`. `label` is the source's name. Reports
// whether a record was written; a blank subtype bans nothing.
//
// Caller must hold g.mu (write).
func (g *Game) CantCreateTokensOfSubtypeForEffect(sourceID, player uuid.UUID, subtype string, d Duration, label string) bool {
	if subtype == "" || player == uuid.Nil {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, uuid.Nil,
		[]Mod{{Kind: ModPlayerCantCreateTokensOfSubtype, Player: player, Text: subtype}}, d, label)
}

// tokenCreationBannedLocked reports whether `player` can't create the token
// `tok` under a live ModPlayerCantCreateTokensOfSubtype record.
//
// Caller must hold g.mu.
func (g *Game) tokenCreationBannedLocked(player uuid.UUID, tok *Card) bool {
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		for _, m := range e.Mods {
			if m.Kind != ModPlayerCantCreateTokensOfSubtype || m.Player != player || !tok.HasSubtype(m.Text) {
				continue
			}
			if g.durationExpiredLocked(e.Duration, false) {
				continue
			}
			return true
		}
	}
	return false
}
