package game

import "github.com/google/uuid"

// land_mana_type_replacement.go — #5458 (S82 seam
// land-mana-type-replacement): Deep Water's
//
//	"{U}: Until end of turn, if you tap a land you control for mana, it
//	 produces {U} instead of any other type."
//
// THE RULES.
//
//   - CR 614.1a: "instead" makes it a replacement effect, and CR 106.12b
//     names the event: a land's mana ability with {T} in its cost (CR
//     106.12, "tap [a permanent] for mana") while it resolves and produces
//     mana. ReplacementEvent.ManaFromTap carries that.
//   - CR 106.1b: "There are six types of mana: white, blue, black, red,
//     green, and colorless." The card says "type", not "color", so {C} is
//     replaced too: a Wastes makes {U}. That is the difference from Hall of
//     Gemstone's ModLandManaIsColor and False Dawn's ModManaYouAddIsColor,
//     which leave colourless alone.
//   - Each mana of the production becomes one {U}, so the amount is kept: a
//     land that taps for {C}{C} makes {U}{U}.
//
// THE SHAPE. One ScopedEffect kind, plain data, lasting until end of turn
// (CR 514.2) whatever happens to the enchantment: ModLandManaIsTypeForPlayer
// names the player (Player) whose lands it covers and the one type
// (Colors[0]). "A land you control" is the land's controller as it is
// tapped. The auto-tap planner prices it through the same replacement window
// (priceProducedSlotsLocked), so a Wastes under Deep Water is booked as {U}.

// ModLandManaIsTypeForPlayer is "until end of turn, if <Player> taps a land
// they control for mana, it produces <Colors[0]> instead of any other type"
// (Deep Water). Scope ScopeGame. A replacement kind (readerReplacement).
const ModLandManaIsTypeForPlayer ModKind = "landManaIsTypeForPlayer"

// LandsYouTapProduceTypeThisTurnForEffect registers
// ModLandManaIsTypeForPlayer for `player` until end of turn. Registers
// nothing for a colour that is not one of the five. Reports whether a record
// was written.
//
// Caller must hold g.mu (write).
func (g *Game) LandsYouTapProduceTypeThisTurnForEffect(sourceID, player uuid.UUID, color, label string) bool {
	if player == uuid.Nil || !isFiveColor(color) {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, player,
		[]Mod{{Kind: ModLandManaIsTypeForPlayer, Player: player, Colors: []string{color}}}, g.UntilEndOfTurnDuration(), label)
}

// landManaIsTypeForPlayerAppliesLocked is the kind's AppliesTo: a land the
// player controls tapped for mana (CR 106.12) that is producing some mana of
// another type, colourless included (CR 106.1b).
//
// Caller must hold g.mu.
func landManaIsTypeForPlayerAppliesLocked(g *Game, m Mod, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventProduceMana || !ev.ManaFromTap || len(m.Colors) != 1 {
		return false
	}
	differs := false
	for _, c := range ev.ManaColors {
		if c != m.Colors[0] {
			differs = true
			break
		}
	}
	if !differs {
		return false
	}
	land := findBattlefieldCard(g, ev.ManaSource)
	return land != nil && land.IsLand() && land.Controller == m.Player
}

// applyLandManaIsTypeLocked rewrites every mana of the production, of any
// type, to the one type; the amount is kept.
func applyLandManaIsTypeLocked(m Mod, ev *ReplacementEvent) {
	if len(m.Colors) != 1 {
		return
	}
	out := make([]string, len(ev.ManaColors))
	for i := range ev.ManaColors {
		out[i] = m.Colors[0]
	}
	ev.ManaColors = out
}
