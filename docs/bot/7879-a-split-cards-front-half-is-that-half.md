# A split card's front half is that half (#7879, S75)

Off the stack and the battlefield a split card shows both halves joined
(CR 709.4b), in its mana cost and its type line, and `castFaceOf` took a cast
of face 0 for the card as shown. So Commit // Memory's Commit ({3}{U}) was
priced as a ten-mana spell, a Room's left door as both doors, and a sorcery
half beside an instant half as an instant. With `Config.SplitHalfCasts`
(`split_half.go`), every reader of a cast sees the front half's name, types
and cost. The declared purpose, rows, modes and targets on the card are
already the front half's, so they stay. A fused cast (`fuse: true`,
CR 702.102a) is both halves and keeps its price, and so does every card that
is not a split card. `BaselineConfig()` turns it off,
`heuristic-without:SplitHalfCasts` in the arena.
[Measurement](../bot-measurements/7879-a-split-cards-front-half.md).
