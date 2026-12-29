package heuristic

// flash_hold_x_tokens.go is Config.HoldXTokenInstants (#10115).
//
// HoldFlashCreatures (flash_hold.go, #6680) holds an instant that makes
// creature tokens for the end step before the bot's turn: tokens made in
// the bot's own main phase are summoning sick and cannot attack before
// its next turn either way, so waiting costs nothing and keeps the mana
// open. flash_hold.go names Secure the Wastes as the card it was for.
//
// isFlashHold read the cast's purpose for a creature-token count, and an
// "X tokens" card declares none: it declares TokensCounted "x" and the
// token's body (x_tokens.go, #8015), and the count is added only when the
// move's X is priced. So Secure the Wastes and Grand Crescendo were never
// held, and in bot325's 40 four-seat games both were cast in the bot's
// own precombat main phase (Grand Crescendo for X=15, Secure the Wastes
// for X=7), every token sick.
//
// With the switch on, an instant whose purpose makes X creature tokens is
// held like one with a printed count.

// holdsXTokenInstant reports whether ps makes X creature tokens and the
// hold reads them.
func (p *Policy) holdsXTokenInstant(ps purposeSet) bool {
	return p.cfg.HoldXTokenInstants && ps.xTokenBody != nil
}
