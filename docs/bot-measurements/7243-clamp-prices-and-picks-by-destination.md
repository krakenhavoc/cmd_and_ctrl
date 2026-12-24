# Clamp prices and picks by destination (#7243, #7146, #7147)

**The Entomb re-capture.** `judged-acd6d4dd-1164-s3` froze a
`search_library` prompt from before #7147 added
`casts_from_graveyard` to its options. Dread Return (flashback) and Woe
Strider (escape) now carry it in the frozen view, as a live view of the same
prompt sends (additive, as the `help-opp` re-capture was).

**Measured** on develop `a6a5d431ee` plus the change: `boteval strength
--no-suite --tables precon --seeds 2 --seed 7300`, 24 games for each switch
against its own arena variant (`clamptempkept`, `clampwholeloss`,
`clampdeathsfree`, `impulsenomana`, `librarypickflat`, `entombbest`,
`bouncelandflat`, `manifestdiscards`). Every run is 12 / 24, Elo +0 (−136 to
+136), all 12 deals split, and all eight runs have the same winning chair on
the same turn in every game. So no switch changed a result on these seeds:
the runs show no harm and no strength gain. The evidence for the rules is the
suite of 1449 positions: 195 misses against develop's 201, and no new one.
