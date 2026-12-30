package heuristic

// holdup_kept_anchor.go is #10328's Config.HoldUpWeighsEveryAnchor: a
// line that keeps one hold card's mana open is still weighed against a
// dearer hold it strands.
//
// holdUp (holdup.go) goes through the reserves of mana worth keeping open
// (holdAnchors), one per hold card. It returned at the first reserve the
// decision's line left open, as if the line kept every hold. In look45's
// seed 4545301 (round 9, seq 1870) mono-blue-artifacts, on 6 life, held
// Cyclonic Rift's overload (a hold card at 5.85, seven mana) and had nine
// mana open. Academy Ruins' activation (+2.30) left six: Aetherize's four
// stayed open, so holdUp returned there and the Rift's hold set, already
// priced, was dropped. The bot tapped down to three mana and died in the
// next seat's turn with the Rift in hand.
//
// With the switch on, a reserve the line keeps is noted and the loop goes
// on. When the line keeps one, only a held wipe's reserve (an untargeted
// held removal, heldWipeCard) is weighed against it: the line is worth its
// own value plus the dearest hold it keeps, and it is kept unless the
// wipe's hold set beats that by holdUp's margin. Held targeted removal is
// left as it was: let through, it held Withering Torment over Warren
// Soultrader (judged-6dd23ab3-668-s1) and Chaos Warp over Lightning
// Greaves (judged-72a61490-1086-s1), two judged misses. A line that keeps
// every reserve, or none, is decided as before.

// keptAnchorLoses reports whether the best hold set, worth holdVal, beats
// the line that keeps a hold of its own, worth lineVal with that hold, by
// more than margin.
func (p *Policy) keptAnchorLoses(holdVal, lineVal, margin float64) bool {
	return holdVal > lineVal+margin
}
