package game

// crime_ban.go — "Players can't commit crimes" (Jace's Thuuuuunder
// Junction, S82 seam S11-06).
//
// CR 700.13: "A player commits a crime as that player casts a spell,
// activates an ability, or puts a triggered ability on the stack and that
// spell or ability targets at least one opponent; at least one permanent,
// spell, or ability an opponent controls; and/or at least one card in an
// opponent's graveyard." A rule that says a player can't commit a crime is
// therefore a rule about those three announcements and nothing else: such
// a target can't be chosen as the spell is cast (CR 601.2c), the ability
// activated (CR 602.2b) or the trigger put on the stack (CR 603.3d), and a
// trigger with no other legal choice is removed (CR 603.3d). It is never
// judged again: a target that became an opponent's after it was chosen is
// still legal at resolution (CR 608.2b judges legality, not crimes), and a
// copy's new targets or a changed target (CR 115.7) are no crime at all.
//
// Data, not a func: the rule is a bool on the catalog row
// (CardDef.PlayersCantCommitCrimes) of a face-up command-zone source, read
// live (CR 611.3a), so planeswalking away lifts it at once. The walk is the
// one target matcher every announcement shares — the cast gate, the
// activation gate, a trigger's pick steps and fillable check, random and
// opponent-chosen steps, the bot's enumerator and the view's stamps — and
// TargetSource.announced says which walks are announcements.

// crimesBannedLocked reports whether a face-up command-zone source (a
// plane, an emblem) says "Players can't commit crimes".
//
// Caller must hold g.mu (read is enough).
func (g *Game) crimesBannedLocked() bool {
	if CatalogLookup == nil {
		return false
	}
	banned := false
	g.forEachCommandSourceLocked(func(src *Card) bool {
		if d := catalogDef(catalogAbilityKeyOf(src)); d != nil && d.PlayersCantCommitCrimes {
			banned = true
		}
		return !banned
	})
	return banned
}

// crimeBarredLocked reports whether choosing `ref` on the walk `src` would
// be a crime while crimes are banned: only on an announcement walk.
//
// Caller must hold g.mu.
func (g *Game) crimeBarredLocked(src TargetSource, ref TargetRef) bool {
	if !src.announced || (ref.Kind != TargetPlayer && ref.Kind != TargetCard) {
		return false
	}
	return g.crimesBannedLocked() && g.crimeTargetLocked(src.Controller, ref)
}

// dropCrimeTargetsLocked is crimeBarredLocked over a legal set: the
// enumerator's half, so the picker, the bot and the gate agree.
//
// Caller must hold g.mu.
func (g *Game) dropCrimeTargetsLocked(src TargetSource, lt LegalTargets) LegalTargets {
	if !src.announced || !g.crimesBannedLocked() {
		return lt
	}
	var out LegalTargets
	for _, id := range lt.Players {
		if !g.crimeTargetLocked(src.Controller, TargetRef{Kind: TargetPlayer, ID: id}) {
			out.Players = append(out.Players, id)
		}
	}
	for _, id := range lt.Cards {
		if !g.crimeTargetLocked(src.Controller, TargetRef{Kind: TargetCard, ID: id}) {
			out.Cards = append(out.Cards, id)
		}
	}
	return out
}
