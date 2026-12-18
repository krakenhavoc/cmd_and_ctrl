package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// kill_mana_creature.go is #6763's Config.KillPricesManaCreatures.
//
// A creature is priced by its body and rows (CreatureValue); ADR 0126
// §2's mana price stops at the rock arm of permanentValue, which a
// creature never reaches. So a fight priced a mana creature as its body
// alone: Voracious Hydra's fight (judged-221bc386-586-s1) took a tapped
// 1/1 flying Thopter token over a tapped Palladium Myr, which makes two
// mana every turn.
//
// With the switch on, a fight that kills an opponent's creature that is
// a repeatable mana source is worth its mana as well, priced as an
// untapped rock that makes the same amount (the kill is permanent, so
// being tapped this turn does not make the lost mana any less) and
// scaled like the rest of a kill (RemovalConfidence and removalBoost).
//
// Only a fight trigger's pick reads it (fightValue): the fight is
// already happening, so the price only moves which creature dies.
// Priced on damage spells too, it made a turn-two Arc Trail at a
// summoning-sick Ornithopter of Paradise outbid a Talisman
// (judged-f97c3990-282-s1, "ramp beats early burn"), which is #6719's
// removal spent on a non-threat.

// killedManaValue is what an opponent loses with creature c's mana:
// ManaSource plus ManaPerExtra for each further mana it makes. Zero for
// a creature that makes no repeatable mana.
func (w Weights) killedManaValue(c *protocol.CardView) float64 {
	n := repeatableMana(c)
	if n <= 0 {
		return 0
	}
	return w.ManaSource + w.ManaPerExtra*float64(n-1)
}
