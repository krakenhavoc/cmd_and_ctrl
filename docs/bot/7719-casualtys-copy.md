# Casualty's copy (#7719, S75)

Casualty copies the spell when it is cast, and the copy may take new
targets (CR 702.153a). The cast price counted the creature the cost
sacrifices and nothing the copy does, so a casualty Go for the Throat
(granted by Silverquill, the Disputant) priced as one removal spell less
the Elves, and the hold kept it with Questing Beast, Titania and Goreclaw
at the last opponent (`judged-15cb6502-1068-s3`).

With `Config.PriceCasualtyCopy` (on; `casualty_copy.go`; off is the arena's
`heuristic-casualtynocopy`), a targeted instant or sorcery with one pick
that pays a cost keyed `casualty` adds the price of the same spell at the
best other of its legal targets: not the cast's own pick and not a
creature the cost sacrifices, priced by the harm function the cast's pick
reads. A copy with no pick worth anything adds nothing, since it may keep
the old target. On that board the casualty cast at the Beast prices
+23.99 against the plain cast's +15.60. The position stays a known miss:
#6903's fetch before the casts cracks Verdant Catacombs first, because its
Swamp makes Mortify castable, and the casualty cast follows a window
later.
