package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// creature_self_sacrifice.go: a creature's own row that sacrifices it and
// declares nothing (#3615 judged42).
//
// #4318 left an untargeted row with no priced purpose uncharged for its
// self-sacrifice: the flat ActivateBase stands for what the card was
// printed to be cracked for, a Food or a Treasure. #7079 charged a
// granted row, whose card had another job. A nontoken creature is the
// same: its body is the job. Whisperwood Elemental's "Sacrifice this
// creature: Until end of turn, face-up nontoken creatures you control
// gain 'When this creature dies, manifest the top card of your
// library.'" priced the flat +0.50 with the 4/4 free, so the bot
// sacrificed it in its own second main phase with no sweep in sight, and
// in answer to a stun (judged42, two decks). Charged the source
// (selfSacrificeCost), the row is still taken when the creature is dying
// anyway: dyingAnyway scales the charge by the chance a sweep, removal
// or a lost block takes it first, which is when the row was printed to
// be used.

// ownCreatureSacrificeCharged reports whether an unpriced, untargeted row
// pays for sacrificing its source under Config.ChargeCreatureSelfSacrifice:
// the row is the source's own and the source is a nontoken creature.
func (p *Policy) ownCreatureSacrificeCharged(src *protocol.CardView, row *protocol.ActivatedAbilityView) bool {
	return p.cfg.ChargeCreatureSelfSacrifice && src != nil && row != nil && row.SacrificeSelf &&
		row.GrantedBy == nil && !src.IsToken && isCreature(src)
}
