# #7733: the flash hold's pass keeps the sorcery-speed casts

**Switch:** `Config.FlashHoldCastsTheRest` (`flash_hold_rest.go`). It is on in
`DefaultConfig` and off in `BaselineConfig`. Turn it off with
`heuristic-without:FlashHoldCastsTheRest`.

**What changed.** `flashToEndStep` (#6680) turns the bot's own main-phase
decision into a pass when the line's only cast is a flash creature or an
instant token maker. With the switch on, the best other cast on offer is made
first, if it is not an instant, has no flash and is priced above
`PassThreshold`. The next window decides the hold again. A land drop on offer
goes first, as `LandBeforeHold` (#6787) plays it. Before, the pass left every
sorcery-speed card in hand until the bot's next turn.

**Where it was found.** data60 played 64 all-heuristic four-seat games on
develop `2e34ff8ee` (roll-up 59): the 24 Commander precons in six tables and the
8 wide decks in two. Seeds were 7910000 + 100·t + 0…7, lockstep, rotation,
`--block-grace 0`, `GOMAXPROCS=1` (#7387). The hold passed the bot's main phase
36 times, and 19 of those held cards were still in hand at the bot's next turn,
because the mana it kept went on other instants and Clue cracks in the
opponents' turns. Seed 7910001: Ancient Stone Idol was held for three turns on
3 and then 1 life, with an empty board, 10–11 untapped lands and six castable
permanents in hand. Seed 7910100: Singer of Swift Rivers was held on 2 life over
Seafloor Oracle, Merfolk Sovereign and three others.

## Games

The games are head to head against the same binary with the switch off: both
seatings of every deal, lockstep, rotation, `--block-grace 0`, `GOMAXPROCS=1`.
They were played on the four data60 tables that hold the flash cards above.
Decks come from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened.

| tables | seeds | games | current wins | share (95% CI) | Elo | pairs (cur / base / split) |
|---|---|---:|---:|---|---:|---|
| `blc-animated-army, lcc-blood-rites, mkc-deep-clue-sea, otc-grand-larceny`; `blc-family-matters, lcc-explorers-of-the-deep, dsc-endless-punishment, m3c-graveyard-overdrive`; `atraxa-superfriends, dimir-ninjas, jund-landfall, selesnya-tokens`; `azorius-counters, golgari-reanimator, group-hug, mardu-vampires` | 7911000 + 100·t + 0…11 | 96 | 47 | 49.0% (39.2–58.8) | −7 | 1 / 2 / 45 |

In 35 of the 48 deals, both seatings were the same game, the same winner on the
same turn.

Against the pin, `boteval strength --seeds 8 --seed 7912000` (curated,
`GOMAXPROCS=1`):

| build | wins | share (95% CI) | Elo | pairs (cur / pin / split) |
|---|---:|---|---:|---|
| develop `2e34ff8ee` | 31 / 48 | 64.6% (50.4–76.6) | +104 | 9 / 2 / 13 |
| the branch | 32 / 48 | 66.7% (52.5–78.3) | +120 | 10 / 2 / 12 |

**Suite:** 2224 / 2664 on the branch (pin 796), with no new misses. It is one
more than develop: `judged-4e55b92c-272-s1` (Thalia over the hold's pass) now
passes, so its line left `known-misses.txt`. The gated `land-hold-b30613e3-2211-s0`
caught the first version of this change casting Endbringer before the turn's
land, which is why a land drop on offer goes first.

Deal 7911006 on the first table went to the switch-off side in both
seatings. Replayed with the decision log, the rule fired twice for the
switch-on mkc-deep-clue-sea seat. In round 7 it cast Puresteel Paladin before
holding Final-Word Phantom. In round 12, heads-up on 5 life, it cast On the
Trail (+2.10) before holding Ancient Stone Idol (+16.12), which left 8 of its
10 lands for the Idol. It lost in round 13. A cast that leaves the held card
unpayable may want a higher bar; these games are too few to set one.

## Why it is kept

The games can't separate it from noise. The rule fires a few times a game at
most, and most deals play out the same either way. It is kept because it removes
a clearly wrong decision: passing a whole main phase with sorcery-speed cards in
hand, on 1 or 2 life, for a held card that then often isn't cast. The head
to head shows no regression, and no suite position regresses.
`TestFlashHoldCastsTheSorcerySpeedCreatureFirst` fails with the switch off.
`TestFlashHoldStillPassesAlone` and
`TestFlashHoldDoesNotCastAnotherFlashCard` keep the pass where nothing else is
on offer, or only another flash card.
