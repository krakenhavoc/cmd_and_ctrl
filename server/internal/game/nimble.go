package game

// KeywordNimble is "nimble" (Brigid, Who's Seen Some Stuff, Mystery
// Booster 2 playtest; S82 seam S11-12, #6479): "This creature can't be
// blocked by creatures with power 3 or greater." Like ratmanship it is an
// evasion keyword with no CR entry; its reminder text is its rule, and
// BlockPairRefusalLocked enforces it with the existing
// cant_be_blocked_by refusal and the label below, so the wire gains no
// refusal token. A token on the ability list, so it can be granted,
// lent and lost like flying.
const KeywordNimble = "nimble"

// nimbleRefused is the blockers nimble refuses, as the reminder text
// prints them: the Label of the refusal.
const nimbleRefused = "creatures with power 3 or greater"

// nimbleMinPower is the lowest power a blocker nimble refuses has.
const nimbleMinPower = 3
