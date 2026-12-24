# A cast's copy of a legend the bot already has (#7575)

**What changed.** A spell that creates a token copy of its target (Stolen
Identity and its cipher copies) had no entry for the target, so an opponent's
permanent was priced as if it were destroyed. The spell now declares the copy
(`makes_token_copy`), and a legend the bot already controls is worth only what
the legend rule (CR 704.5j) leaves: usually nothing. Every other pick keeps its
price.

**Switch.** `Config.CastCopiesReadLegends`, on by default, off in
`BaselineConfig`. `heuristic-without:CastCopiesReadLegends` turns it off.

**The position.** No branch had data56's seed 7710001 frozen, so its turn 9
board is a unit test (`TestCipherCopyPassesUpALegendTheBotHas`), rebuilt from
the issue's list. `TestACipherCopyDoesNotCopyALegendTheBotHas` plays the same
choice through the real cards, the cipher trigger and the move enumerator. With
the switch off, both copy the second Black Widow.

**Games.** Switch on against switch off, `boteval strength --tables curated
--seeds 5 --seed 7575000`, each deal played twice with the chairs swapped.

| Decks | Games | On | Off | Share on (95% Wilson) |
|---|---:|---:|---:|---|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 10 | 5 | 5 | 50.0% (23.7%–76.3%) |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 10 | 5 | 5 | 50.0% (23.7%–76.3%) |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 10 | 5 | 5 | 50.0% (23.7%–76.3%) |
| **All** | 30 | 15 | 15 | 50.0% (33.2%–66.8%) |

**What the games cannot show.** Anything about this switch. No curated deck
holds a card that declares the copy, and the cube decks of data56 are not in the
repository. All 15 pairs split, as they do when both sides play the same game:
the run shows only that nothing else moved.

**Strength suite.** 2135 of 2549 after, with no new miss. `boteval strength`
asks the suite with the default configuration only, so the count before is read
from the known-misses ledger, which lists every miss exactly and did not change:
2135. No position offers one of these cards' casts.

**Kept** for the position: the old pick spent a free copy on a token that died
at once, with four other creatures on offer.
