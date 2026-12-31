package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_attach_loss.go is Config.OwnAttachLossAtCard (#10391).
//
// Seed 19511003, round 3: heuristic1 had cast Martial Impetus (+1/+1 and
// goaded) on heuristic3's Goldvein Hydra, and activated Seal of Cleansing
// at it with an empty stack, +0.40 over passing. #7274's
// removalRowHarmsOwn did make the pick a loss (opponentsChoiceValue),
// but the loss was permanentValue, and an attached buff is priced at
// Weights.AttachedAura (#727): its worth is the boost its host carries.
// That holds for an Aura on the bot's own creature, whose boost the bot
// keeps pricing on the host. On another player's permanent the bot
// prices no boost for itself, so the Aura was worth 0.10, and the goad
// that sends the Hydra at the other seats nothing at all.
//
// With the switch on, losing the bot's own Aura or Equipment attached to
// a permanent the bot's side does not control costs no less than the
// card does unattached (Weights.permanentValue: ADR 0126 §3's mana-value
// floor and its rows). An attachment on the bot's own permanents, and
// anything unattached, are priced as before.

// ownAttachLoss is what losing c, a permanent of the bot's side, costs.
func (st *state) ownAttachLoss(cfg Config, c *protocol.CardView) float64 {
	v := st.permanentValue(c)
	if !cfg.OwnAttachLossAtCard || c.Controller != st.me || !isType(c, "aura") && !isEquipment(c) {
		return v
	}
	host := st.attach.hostOf(c)
	if host == nil || st.ourSide(host) {
		return v
	}
	return max(v, st.w.permanentValue(c))
}
