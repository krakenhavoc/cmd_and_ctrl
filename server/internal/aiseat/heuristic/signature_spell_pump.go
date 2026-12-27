package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// signature_spell_pump.go — #8615 (Config.SignaturePumpAtItsAttack): an
// Oathbreaker deck's team-pump signature spell is worth the attack it
// adds, without the mana-value proxy, when it kills no one.
//
// #7697 (finisher_payment.go) keeps the proxy beside a team pump that adds
// an attack, so a kill the lethal check misses is still cast
// (finisher-lethal-d97e91d9-1266-s0). The proxy stands for the card a cast
// spends. A signature spell spends none: it goes back to the command zone
// every time (ADR 0249), and what each cast costs is its mana plus {2} on
// every later cast, its own tax. judged102, seed 10200302 round 4: Overrun
// was cast for +5.50 with a lone 1/1 Arbor Elf to attack. The pump was
// 1.20 (the Elf swung as a 4/4 trampler, 3 more damage, at a seat on 15)
// and the proxy 4.30. Beast Within on Polukranos (4.29), Garruk's −1 for a
// Beast (2.73), Rancor (1.97) and Scavenging Ooze (1.77) lost to it.
//
// With the switch on, a cast from the command zone of the bot's own
// signature spell whose purpose declares the team pump and nothing else
// priced (finisherOnlyPump's test) leaves the proxy out unless
// finisherCastValue prices it as lethal. So it is worth the attack it adds
// and nothing more. A lethal Overrun keeps its LethalBonus, and a signature
// spell that declares anything else is priced as before.
//
// Off (BaselineConfig and the arena's
// `heuristic-without:SignaturePumpAtItsAttack`) the proxy stays beside the
// pump, as before.

// signaturePumpShortOfKill reports whether a cast of card from the zone
// `from` is the bot's own team-pump signature spell, declaring nothing
// else priced, that finisherCastValue does not price as lethal
// (Config.SignaturePumpAtItsAttack).
func (p *Policy) signaturePumpShortOfKill(st *state, card *protocol.CardView, from string) bool {
	if !p.cfg.SignaturePumpAtItsAttack || from != "command" || card == nil || !card.IsSignatureSpell ||
		card.Purpose == nil || card.Purpose.TeamPump == nil {
		return false
	}
	rest := *card.Purpose
	rest.TeamPump, rest.TeamPumpPerCreature = nil, false
	rest.TeamPumpMinPower, rest.TeamPumpSubtype, rest.TeamPumpExceptSubtype = 0, "", ""
	if rest.Priced() {
		return false
	}
	_, why := p.finisherCastValue(st, card)
	return !strings.Contains(why, "lethal")
}
