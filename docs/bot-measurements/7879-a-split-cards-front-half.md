# A split card's front half is priced as that half (#7879)

`Config.SplitHalfCasts` (`split_half.go`; off =
`heuristic-without:SplitHalfCasts`). A cast of a split card's front half is
read with that half's name, types and mana cost. Before, it was read as the
card in hand, which joins both halves (CR 709.4b). A fused cast is still both
halves, and no other layout changes.

Found by reading `castFaceOf` while working on #7631.

## Prices

A cast at an opposing 2/2, ten lands, main phase (`split_half_test.go`):

| cast | mana value read, before / after | price before | price after |
|---|---:|---:|---:|
| Commit (of Commit // Memory) | 10 / 4 | +8.28 | +4.68 |
| Connive (of Connive // Concoct) | 9 / 4 | +7.68 | +4.68 |

Both now equal the price of the front half printed as a card of its own. The
difference is the back half's mana value at `SpellPerMana` (0.6).

## Head to head

`boteval strength --no-suite --seeds 16 --seed 78800 --baseline
heuristic-without:SplitHalfCasts` on develop `bb5e82b69` with the change:
four-seat Commander, two seats with the switch and two without, every deal
played in both seatings, lockstep, turn budget 60. The curated tables were
not used. These are eight precon decks chosen because they hold split cards,
mostly Rooms, so the switch comes up more often than at a normal table.

| table | games | on wins | share | 95% CI | Elo |
|---|---:|---:|---:|---|---:|
| dsc-miracle-worker, mkc-revenant-recon, lcc-explorers-of-the-deep, dsc-death-toll | 32 | 16 | 50.0% | 33.6–66.4% | 0 |
| lcc-ahoy-mateys, dsc-jump-scare, m3c-graveyard-overdrive, dsc-endless-punishment | 32 | 14 | 43.8% | 28.2–60.7% | -44 |
| all | 64 | 30 | 46.9% | 35.2–58.9% | -22 (-106 to +63) |

Deal pairs, on / off / split: 1 / 3 / 28. There were 0 stalls. An earlier
8-game trial of the same tables (seeds 78790–791) went 4 to 4.

The games show no difference and do not show a gain. One side won both
seatings in 4 of 32 deals, 3 of them the side without the switch, which is too few to tell from chance, and the
interval still allows a loss of about 100 Elo at these tables. The change is
kept because the old price was a misreading of the card, not a tuned weight.

Cards came from Scryfall's `/cards/collection` (the 409 cards the eight decks
name, and the basics), not from a bulk dump, so another dump's printings may
replay these seeds differently.

## Strength suite

On develop `1fa492f90` with the change: 2398 / 2751 with the switch on,
2397 / 2751 with it off. Two choices changed:

| position | off | on |
|---|---|---|
| `judged-5707d650-1445-s3` | Cast Secret Arcade (+2.80) | Cast Loran of the Third Path (+2.45), as judged |
| `judged-854d4654-624-s1` | Pass, holding Commit (+5.59) | Cast Merrow Reejerey (+3.85), still a miss |

Secret Arcade is the left door of a Room and was priced with Dusty Parlor's
mana too. The position leaves `known-misses.txt`. There are no new misses.

In the second (#7631), the value of holding Commit was inflated the same way
as its cast. The judge casts Cultivate, then Merrow Reejerey, so the bot now
makes the second of the two plays. It stays listed as a known miss.

Two tests of other switches (`OwnRemovalKeepsNoProxy` and
`PriceEnterDestroys`) needed the old price to show their difference, so they
now compare with `SplitHalfCasts` off.
