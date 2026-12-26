# An activation waits for the bot's own permanent spell (#8350, S75)

This measures `Config.ActivationWaitsForOwnPermanent` (`activation_own_permanent.go`).
With the switch off, the seat is `heuristic-without:ActivationWaitsForOwnPermanent`.
When only the bot's own items are on the stack and one of them is a permanent spell
that targets nothing, a paid activation of the bot's own permanent waits until the
spell resolves ([entry](../bot/8350-an-activation-waits-for-the-bots-own-permanent-spell.md)).

## The issue's windows

These are data99's logged windows, in `heuristic/testdata/data99-*.json.gz`:

| window (seed, round) | on the stack | with the switch off | with it on |
|---|---|---|---|
| 9999100 r14 | Graywater's Fixer | Laurine's goad, sacrificing Thought Vessel, as logged on `06163a87d` (roll-up 97's goad prices now pass it too) | pass |
| 9999100 r13 | Olivia, Opulent Outlaw | Laurine's goad, sacrificing a Blood | pass |
| 9999101 r14 | Nighthawk Scavenger | Laurine's goad, sacrificing Skullclamp | pass |
| 9999100 r9 | Rose Room Treasurer | Steelbane Hydra's {2}{G} destroy | pass |
| 9999201 r8 | Squirrel Sovereign | Wolfwillow Haven's {4}{G} | pass |

The first strength run had one new miss, `judged-400063c3-2033-s3`. There, Redemption
Choir's coven is checked as the Choir enters (CR 603.4), so the token that makes the
third power has to be made while the Choir is on the stack. A permanent spell with a
triggered row labelled by an ability word ("Coven: …") now holds nothing. Every
number below is from the code with that guard.

## Games

All-heuristic four-seat tables, with two seats on and two off. `--rotate --lockstep
--block-grace 0 --turn-budget 40 --oracle-text` and `GOMAXPROCS=1`, on develop
`06163a87d`, using the flattened `work/s82-cards` dump. Each deal is played twice
with the policies swapped (`--rotate` moves a deck with its policy). The rule was
set before the first game: drop the switch if a changed decision is a clear mistake,
or if the on side's interval lies wholly below 50%.

| table | seeds | games | on side wins | Wilson 95% |
|---|---|---:|---:|---|
| `blc-animated-army, m3c-tricky-terrain, otc-desert-bloom, otc-most-wanted` | 9999700–715 | 32 | 14 | 28.2–60.7% |
| `m3c-graveyard-overdrive, blc-squirreled-away, lcc-blood-rites, mkc-deadly-disguise` | 9999800–815 | 32 | 16 | 33.6–66.4% |
| **both** | | **64** | **30 (46.9%)** | **35.2–58.9%** |

30 of the 32 deals came out the same in both seatings (same winning deck, same
length), so the switch changed nothing there. The other two, 9999710 and 9999711,
were won by an off seat in both seatings. 0 stalls. Replayed with decision logs,
each deal changed at the switch's own decision:

- **9999710, round 5:** `blc-animated-army` cast Sol Ring. With the switch off, it
  aimed Wickerbough Elder's destroy in response (+2.85) and then had no mana for the
  plan's Haywire Mite. With the switch on, it let the Ring resolve and cast Evercoat
  Ursine and Haywire Mite. The Elder stayed on offer.
- **9999711, round 6:** with its own Domri, Anarch of Bolas on the stack, the on
  seat held Nevinyrral's Disk (+2.28) until Domri resolved. It then took Domri's −2
  fight (+8.74), with the Disk still on offer.

Neither change is a mistake. The games then diverged and another seat won. With 2
changed deals out of 32, the games can't show a strength difference either way.

## Strength against the pin

`boteval strength --seeds 4` against `heuristic-pinned` (`7f9090ce8b6f`):

| | develop `06163a87d` | branch |
|---|---|---|
| games | 16 / 24, 66.7% (46.7–82.0), Elo +120 | identical game by game (24 of 24) |
| suite | 2675 / 2878 | 2675 / 2878, the same misses (0 new) |

The branch is rebased on roll-up 97 (`be2336346`). Its tests pass there, and the
Fixer window passes with the switch off as well (see the table above).
