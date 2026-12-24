# The twelve never-used activated rows, rerun (#6665)

#6665 listed twelve activated rows the bot almost never used, because each
declared no purpose and kept a flat price below passing. All twelve now
declare what they do. This run asks whether each is used in a real game.

**Changed with it:** Ugin, the Spirit Dragon's −X declares its sweep, and
Chivalric Alliance's Knight its 2/2 body. The games were played on a branch
with its own name for Ugin's sweep. #7789 landed the same sweep first, as
`colored_mana_value_x_or_less` behind `PriceColoredSweeps`, and that is the
one in the code. The games were not rerun on it.

**Games:** 32 four-seat games, 2026-12-24 UTC, `heuristic` in every seat, seeds
66650–66681, rotation on, lockstep. No arena deck holds most of these cards,
so all four seats played one throwaway singleton deck, Atraxa with the
thirteen cards below, artifact and creature fillers and 36 lands. It is not
in the repository. No stalls or draws; median length 19 turns.

The counts are the arena's Cards section for the card's activations, summed
over the four seats. Ugin's cover all three of his abilities.

| card | seat-games offered | seat-games used | windows offered | times used |
|---|---:|---:|---:|---:|
| Abzan Falconer | 23 | 17 | 151 | 25 |
| Chivalric Alliance | 34 | 28 | 1682 | 86 |
| Dauthi Voidwalker | 23 | 11 | 371 | 12 |
| Eladamri, Korvecdal | 21 | 12 | 685 | 15 |
| Ghostly Pilferer | 37 | 10 | 4098 | 11 |
| Kuldotha Forgemaster | 20 | 1 | 1339 | 1 |
| Leyline of Abundance | 27 | 19 | 556 | 61 |
| Llanowar Loamspeaker | 24 | 1 | 336 | 1 |
| Mondrak, Glory Dominus | 30 | 2 | 2041 | 4 |
| Staff of the Storyteller | 32 | 31 | 674 | 80 |
| Tinybones, Bauble Burglar | 30 | 12 | 282 | 22 |
| Twitching Doll | 27 | 1 | 380 | 1 |
| Ugin, the Spirit Dragon | 29 | 29 | 172 | 101 |

Every row was used at least once. Kuldotha Forgemaster, Twitching Doll and
Llanowar Loamspeaker were used in one seat-game each, and Mondrak in two:
Mondrak's row is right only against removal. For the other three the run
doesn't say whether passing was right in the windows they were offered.

**What this cannot show.** There was no control run, so it says nothing about
playing strength. The arena doesn't say which of Ugin's abilities was used, so
his −X is covered by `TestUginExilesWhatXReaches` alone. The right and wrong
board for each row is `TestUnusedRowsOnLiveBoards` (`internal/botarena`).
