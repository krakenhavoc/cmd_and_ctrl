package game

import "github.com/google/uuid"

// mana_color_replacement.go — S82 (#5458): False Dawn's two clauses,
//
//	"Until end of turn, spells and abilities you control that would add
//	 colored mana instead add that much white mana. Until end of turn, you
//	 may spend white mana as though it were mana of any color."
//
// THE RULES.
//
//   - CR 614.1a: "instead" makes the first a replacement effect, and
//     CR 106.12b names the event: a spell or ability producing mana while
//     it resolves. Every production reaches produceManaLocked, which opens
//     RepEventProduceMana (produce_mana.go): a land's and a creature's mana
//     ability, a spell's "Add {B}{B}{B}" and a triggered mana ability alike.
//   - CR 106.1a / 106.1b: colourless is not a colour, so {C} is left as it
//     is, and "that much" keeps the amount: {R}{G} becomes {W}{W}.
//   - CR 609.4b: "spend as though it were mana of any color" changes how
//     the player may pay, not the cost or the mana.
//
// THE SHAPE. Two ScopedEffect kinds, plain data, each lasting until end
// of turn (CR 514.2) whatever happens to the spell that made them:
//
//   - ModManaYouAddIsColor (a replacement): a production by a spell or an
//     ability the record's Player controls, carrying coloured mana other
//     than Colors[0], has every coloured mana rewritten to Colors[0] —
//     Hall of Gemstone's rewrite (applyLandManaColorLocked) without its
//     "lands tapped for mana" gate. "You control" is the controller of the
//     source object producing it: the permanent's controller, the spell's
//     controller on the stack, and otherwise the player the mana is for
//     (a card exiled from a hand, whose ability that player activated).
//   - ModSpendColorAsAnyColor (a rules gate): the record's Player may spend
//     mana of colour Colors[0] as though it were mana of any colour, read
//     by spendGrantLocked beside the printed statics, so every payment and
//     every affordability probe sees it.

// ModManaYouAddIsColor is "until end of turn, spells and abilities <Player>
// controls that would add colored mana instead add that much <Colors[0]>
// mana" (False Dawn). Scope ScopeGame.
const ModManaYouAddIsColor ModKind = "manaYouAddIsColor"

// ModSpendColorAsAnyColor is "until end of turn, <Player> may spend
// <Colors[0]> mana as though it were mana of any color" (False Dawn).
// Scope ScopeGame.
const ModSpendColorAsAnyColor ModKind = "spendColorAsAnyColor"

// ManaYouAddIsColorThisTurnForEffect registers ModManaYouAddIsColor for
// `player` until end of turn. Registers nothing for a colour that is not
// one of the five. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) ManaYouAddIsColorThisTurnForEffect(sourceID, player uuid.UUID, color, label string) bool {
	if player == uuid.Nil || !isFiveColor(color) {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, player,
		[]Mod{{Kind: ModManaYouAddIsColor, Player: player, Colors: []string{color}}}, g.UntilEndOfTurnDuration(), label)
}

// SpendColorAsAnyColorThisTurnForEffect registers ModSpendColorAsAnyColor
// for `player` until end of turn. Reports whether a record was written.
//
// Caller must hold g.mu (write).
func (g *Game) SpendColorAsAnyColorThisTurnForEffect(sourceID, player uuid.UUID, color, label string) bool {
	if player == uuid.Nil || !isFiveColor(color) {
		return false
	}
	return g.RegisterScopedRuleEffectForEffect(sourceID, ScopeGame, player,
		[]Mod{{Kind: ModSpendColorAsAnyColor, Player: player, Colors: []string{color}}}, g.UntilEndOfTurnDuration(), label)
}

// playerColorModProblem is registration's and restore's check on either
// kind: a player and one of the five colours.
func playerColorModProblem(m Mod) string {
	if m.Player == uuid.Nil || len(m.Colors) != 1 || !isFiveColor(m.Colors[0]) {
		return string(m.Kind) + " needs a player and exactly one of W, U, B, R, G"
	}
	return ""
}

// manaProducerControllerLocked is who controls the spell or ability
// producing ev's mana: the source permanent's controller, the source
// spell's controller, or else the player the mana is for.
//
// Caller must hold g.mu.
func (g *Game) manaProducerControllerLocked(ev *ReplacementEvent) uuid.UUID {
	if c := findBattlefieldCard(g, ev.ManaSource); c != nil {
		return c.Controller
	}
	for _, it := range g.StackMeta {
		if it != nil && it.Kind == StackItemSpell && it.SourceCardID == ev.ManaSource {
			return it.Controller
		}
	}
	return ev.ManaPlayer
}

// manaYouAddIsColorAppliesLocked is the kind's AppliesTo: a production by
// a spell or ability the player controls that carries coloured mana of
// another colour.
//
// Caller must hold g.mu.
func manaYouAddIsColorAppliesLocked(g *Game, m Mod, ev *ReplacementEvent) bool {
	if ev.Kind != RepEventProduceMana || len(m.Colors) != 1 {
		return false
	}
	differs := false
	for _, c := range ev.ManaColors {
		if isFiveColor(c) && c != m.Colors[0] {
			differs = true
			break
		}
	}
	return differs && g.manaProducerControllerLocked(ev) == m.Player
}

// noteScopedSpendGrantsLocked folds the live ModSpendColorAsAnyColor
// records naming `payer` into a spend grant.
//
// Caller must hold g.mu.
func (g *Game) noteScopedSpendGrantsLocked(payer uuid.UUID, out *spendGrant) {
	for i := range g.ScopedEffects {
		for _, m := range g.ScopedEffects[i].Mods {
			if m.Kind == ModSpendColorAsAnyColor && m.Player == payer && len(m.Colors) == 1 &&
				!g.durationExpiredLocked(g.ScopedEffects[i].Duration, false) {
				out.note(false, m.Colors[0])
			}
		}
	}
}
