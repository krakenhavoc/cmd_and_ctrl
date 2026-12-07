package game

// KeywordRatmanship is "ratmanship" (Mister Cheddar, Cheese Sliver, S82
// S9-20, #6479): "They can't be blocked except by Cats, Rats, or other
// creatures with ratmanship." Like horsemanship it is an evasion keyword
// with no CR entry; its reminder text is its rule, and
// BlockPairRefusalLocked enforces it.
const KeywordRatmanship = "ratmanship"

// ratmanshipAllowed is the blockers ratmanship allows, as the reminder text
// prints them: the Label of the refusal.
const ratmanshipAllowed = "Cats, Rats, or other creatures with ratmanship"
