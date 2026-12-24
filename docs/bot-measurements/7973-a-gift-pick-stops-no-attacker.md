# A pick that only helps an attacker doesn't stop its damage (#7973)

**Change.** `Config.GiftPicksSaveNothing` (`gift_attacker_save.go`). The
lethal-attack credit that `CreditAttackerRemoval` (#7089) gives a pick of an
attacker is taken back for each pick that only helps an opponent's creature.
That is a +1/+1 counter bullet (`CounterBulletIsGift`, #7347), a helpful
statement's pick (`HelpfulCastSparesOpponents`, #7713), or a pick in a clause
the card declares `Beneficial`. Inscription of Abundance's, Jund Charm's and
Quandrix Command's "put two +1/+1 counters on target creature" bullets now
declare `Beneficial`. Off is `heuristic-without:GiftPicksSaveNothing`.

**Why.** data74, seed 7407302, turn 6, seat 0's declare-attackers step. The
bot (`dsc-jump-scare`) was at 12 life with no creature, and Hakbal (7/7),
Alandra (5/7) and a Squid were attacking it for 13. It cast Inscription of
Abundance's counters at the attacking Hakbal at +17.54. The counter bullet's
gift had taken back the pick's removal price (−8.41). But `attackerRemovalSave`
read the plain pick as removing Hakbal, which drops the 13 below 12, and it
credited `shieldLethalSave`.

**Unit tests.** `TestInscriptionCountersAreNoRemovalAtAnAttacker` uses the
frozen window `help-opp-6d88a5c5-1025-s3`, which also joins the strength suite.
With the switch on the bot passes. With it off it casts the counters on Hakbal.
`TestGiftAttackerSaveLeavesOtherWindowsAlone` checks that judged52's Presumed
Dead window is unchanged.

## Games

On develop `c5efa0d51` plus this change. Two seats with the switch against two
without, rotated. Every seed was played twice with the policies' chairs swapped,
on the table `blc-squirreled-away, dsc-jump-scare, lcc-explorers-of-the-deep,
mkc-revenant-recon`. Settings: lockstep, `--block-grace 0`, turn budget 40, 40
life, `GOMAXPROCS=1`, from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| seeds | games | switch on wins | 95% CI | pairs: on both / off both / split | stalls |
|---|---:|---:|---|---|---:|
| 7973000–011 | 24 | 12 / 24 (50.0%) | 31.4–68.6% | 0 / 0 / 12 | 0 |

Every deal was won by the same deck in both seatings. That is noise, as
expected for a decision that comes up once in 24 games. The change is kept
because it removes a clearly wrong cast with no regression.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, seeds 1000–1003, pin
`7f9090ce8b6f`). Develop `c5efa0d51` and this branch both win 16 / 24 (66.7%,
46.7–82.0%), Elo +120, pairs 5 / 1 / 6. The suite is 2504 / 2767 on the
branch, 0 new misses (pin 832). Develop is 2503: on develop's code, the new
position is its one miss.
