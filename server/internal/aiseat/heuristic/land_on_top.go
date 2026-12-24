package heuristic

// land_on_top.go is #7331: the land a scry or a surveil would leave on
// top of the bot's library, priced by what drawing it brings within
// reach (Config.LandOnTopByReach).
//
// drawValue wanted a land on top whenever any nonland card in hand
// could not be cast with the bot's sources and the lands in its hand
// (handShortOfMana). A ten-mana Ancient Stone Idol in hand is always
// short, so every Swamp on top was worth half again a mana source,
// above ScryKeep, and a surveil kept it: judged39's six-land board with
// River of Tears in hand, and judged32's Swamp over the Pile On that
// answered Sheoldred at 9 life. It also counted only the battlefield
// toward LandsWanted, so with three lands in hand judged33's surveil
// kept a fourth.
//
// One more land matters while the sources and the lands in hand are
// short of LandsWanted, or when a card in hand is at most landReach mana
// short of them (Craterhoof on six lands): the land on top is one it
// lacks. A card three or more short stays out of reach for turns after
// this draw, so the land is a late land, as landWantedValue prices one.

// landReach is how many mana short a card in hand may be for the land on
// top to count toward it: this draw and the next land drop.
const landReach = 2

// landOnTopValue is drawValue's price of a land with LandOnTopByReach.
func (st *state) landOnTopValue(cfg Config, sources int) float64 {
	hand := st.seatHand()
	lands := 0
	for i := range hand {
		if isLand(&hand[i]) {
			lands++
		}
	}
	if sources+lands < cfg.LandsWanted {
		return st.w.ManaSource * 1.5
	}
	for i := range hand {
		if isLand(&hand[i]) {
			continue
		}
		if short := st.manaShort(cfg, &hand[i], sources, ""); short > 0 && short <= landReach {
			return st.w.ManaSource * 1.5
		}
	}
	// landWantedValue's late land, the lands in hand counted.
	return st.w.ManaSource * 0.3
}
