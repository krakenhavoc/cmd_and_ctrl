package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// host_exile_sink.go is Config.HostExileNotSink (#10121).
//
// SinkManaLast (mana_sink.go, #4559) takes a repeatable mana-only
// activation only when no other move in the window clears its bar, and
// leaves it out of the best single move. An Aura's "exile enchanted
// creature" row (Purpose.ExilesHost, priced by hostExileValue in
// precon_rows.go) costs only mana, so manaSink reads it as such a sink. It
// is used once: the host is exiled and the Aura goes to the graveyard with
// it. In judged137's seed 13710202, turn 11, the bot at 12 life cast
// Redemption Arc on Demon of Fate's Design and, with {1}{W} still open,
// spent it on Tocasia's Dig Site's surveil (+0.50) over the Arc's exile
// (+11.96). The indestructible, goaded 6/6 then swung with four more
// creatures for 16. oneShotCounters (monstrosity, adapt) and
// classLevelOneShot (a Class level) are the same exception.
//
// With the switch on, the row competes with the window's other moves on
// its price wherever those two do. It still waits for the main phase and
// the stack as a sink does.

// hostExileOneShot reports whether m activates an Aura's row that exiles
// the creature it is attached to (Config.HostExileNotSink).
func (p *Policy) hostExileOneShot(st *state, m legal.Move) bool {
	if !p.cfg.HostExileNotSink || m.Kind != legal.KindActivate {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	if src == nil || src.Controller != st.me || src.AttachedTo == nil {
		return false
	}
	row := activatedRow(src, ap.AbilityIndex)
	return row != nil && row.Purpose != nil && row.Purpose.ExilesHost
}
