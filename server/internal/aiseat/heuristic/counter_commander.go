package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_commander.go is Config.CounterSavesCommander (#8568, judged98):
// a counter at an opponent's removal aimed at the bot's own commander is
// credited what losing the commander costs, not its body alone.
//
// judged98's game e208fb75 (seed 9800304), round 7: esper-control cast
// Infernal Grasp at izzet-spellslinger's attacking Veyran, Voice of
// Duality. The bot held Swan Song with an Island open and passed (Swan
// Song −0.10). counterThreatOf credited the save with permanentValue,
// Veyran's board price, cut for being tapped in the attack, and
// counterPaybackValue (#7977) took the 2/2 Bird off that. Nothing was
// charged for the commander going to the command zone: the deck's best
// card, cast again two mana dearer for each cast already made (CR 903.8).
//
// sacrificeLoss already prices that loss for an edict (#3615), and an
// alternative cost's sacrifice (#7976) reads it: the untapped body,
// CommanderBonus and CommanderTax for the recast's tax step. A counter
// that keeps the commander on the table saves the same loss.
//
// The credit is the commander's only: other permanents keep #6717's
// board price. And only for a spell that removes it. The spell declares
// "remove", and its target entry's damage, where it declares one, kills
// the commander. A bounce is left out, since a commander returned to its
// owner's hand is recast with no tax step.

// counterCommanderSave is what countering opponent's spell c saves the
// bot on top of its commander bc's board price: bc's loss as
// sacrificeLoss prices it, less the permanentValue the caller already
// counts. Zero when the switch is off, when bc is not the bot's own
// commander, or when the spell does not remove it.
func (st *state) counterCommanderSave(cfg Config, c *protocol.CardView, it *protocol.StackItemView, bc *protocol.CardView, slot int) float64 {
	if !cfg.CounterSavesCommander || c == nil || it == nil || bc == nil {
		return 0
	}
	if !bc.IsCommander || bc.Owner != st.me || bc.Controller != st.me {
		return 0
	}
	if !removesCommander(c, it, bc, slot) {
		return 0
	}
	loss := st.sacrificeLoss(cfg, bc)
	if !cfg.PriceSacrificeLoss {
		// sacrificeLoss is permanentValue with its own switch off: add
		// the command zone's price here.
		loss += cfg.CommanderBonus + st.w.CommanderTax*float64(1+st.commanderCasts(bc.InstanceID))
	}
	return max(loss-st.permanentValue(bc), 0)
}

// removesCommander reports whether spell c, on the stack as it, takes
// permanent bc picked in target slot `slot` off the battlefield: one of
// its purposes declares "remove" and is no bounce, and a damage entry
// for that slot deals bc lethal damage.
func removesCommander(c *protocol.CardView, it *protocol.StackItemView, bc *protocol.CardView, slot int) bool {
	ps := stackItemPurposes(c, it)
	if len(ps) == 0 && c.Purpose != nil {
		ps = []*protocol.PurposeView{c.Purpose}
	}
	for _, p := range ps {
		if !p.Declares("remove") || p.RemovesByBounce {
			continue
		}
		if e := entryAt(p, slot); e != nil && e.Damage > 0 && !damageKills(c, bc, e.Damage) {
			continue
		}
		return true
	}
	return false
}
