package game

// deworded.go — deworded (Mystery Booster 2's Muraganda Eldrazi, S82
// GAP8b, #6479): "Deworded (This creature counts as having no
// abilities.)"
//
// The keyword is in no Comprehensive Rules edition C2 pins; the card's
// reminder text is the rule. It changes no ability: everything the
// creature has still works (its devoid, its keywords, anything granted to
// it). It changes the ANSWER to "does this creature have no abilities?"
// (CR 113.1; Muraganda Petroglyphs, Ruxa, Jasmine Boreal), and that one
// question is Card.HasNoAbilities, which reads the token off the layered
// ability list. So a deworded creature that loses deworded counts its
// abilities again, and one granted deworded counts as having none.
//
// "This creature": a static ability of a permanent, so only on the
// battlefield (CR 113.6); a card elsewhere answers from its printed text
// (PrintsNoAbilities), where a card that prints deworded prints an
// ability.

// KeywordDeworded is the canonical token for deworded.
const KeywordDeworded = "deworded"
