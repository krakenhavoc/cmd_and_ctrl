package heuristic

// survive_blink.go is #8241 (Config.BlinkSurvivesTargetsOnly): a
// `survive` row that exiles its own source and returns it at once
// (Purpose.SurviveBlinksSelf: Aethergeode Miner, Flickering Spirit,
// Shorecrasher Elemental, Deadeye Navigator's grant).
//
// The creature comes back as a new object (CR 400.7), so an item that
// targets it finds no target (CR 608.2b) and does nothing to it: a
// blink answers a Murder, a Swords to Plowshares or a Lightning Bolt
// alike, exile included. It is back on the battlefield before an
// untargeted sweep resolves, though, and the sweep takes it with the
// rest. Seed 780800: under Kozilek's Return, two Aetherstorm Rocs
// refunded the Miner's {E}{E} each time it entered, every blink was
// priced as saving the whole Miner, and the bot blinked it 102 times
// in one turn for nothing.

// blinkSave prices a self-blink against threats t: nothing when a
// declared sweep would take the creature, otherwise the whole save,
// whatever the targeted item does to it.
func blinkSave(t threats, saved float64) (float64, string, bool) {
	if t.sweep {
		return 0, "", false
	}
	return saved, "answer: blink it out from under the targeted item", true
}
