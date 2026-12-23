# Judged positions, judged41 (#3615, S75)

judged30's method on develop `3ded33523` (roll-up 45), on cube and
combat tables. 128 all-heuristic four-seat games on 16 new lineups
drawn with Python's `random.Random(7471000)` and checked against every
lineup named on #6980: twelve of four of tapaudit11's 40-card `ta11c-*`
cube decks and four of two cube decks beside two combat curated decks
(mono-green-stompy, jund-landfall, mono-red-aggro, boros-voltron,
mono-white-weenie, gruul-counters). Table *t* (1–16) played 8 games at
seeds 7471000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0`, turn budget 60, decision logs, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
the cube decks were built into the measuring binary only, as in
data33–43). 0 stalls, 0 draws.

The sample is judged30's (two or more distinct non-mana moves, no two
sharing a label; ×4 for a seat that lost, ×3 for rounds 4–10, ×1.5 for
three or more non-mana moves; at most one window per game and kind),
with judged40's combat quota per table: 4 attack, 4 block, 2 target, 1
cast, 1 activate, 1 choice (`random.Random(7471022 + t)`). That is 208
windows. Eight blind passes judged them (two tables each). Two second
reviews re-derived the 20 clear windows the bot got wrong, with its
move and the rest of the turn shown: 10 kept, 3 arguable, 7 where the
judge was wrong (a blocker already declared, a move the bot made later
in the turn, Changeling Outcast that can't block). `suite run`
reproduced the in-game pick on all 114 clear windows.

| kind | judged (arguable, trivial) | heuristic agrees | misses | pin agrees |
|---|---:|---|---:|---:|
| attack | 64 (31, 0) | 32 of 33 (97%, 85–99) | 1 | 24 |
| block | 64 (29, 5) | 27 of 30 (90%, 74–97) | 3 | 27 |
| target | 32 (11, 2) | 16 of 19 (84%, 62–94) | 3 | 11 |
| cast | 16 (4, 0) | 10 of 12 (83%, 55–95) | 2 | 8 |
| activate | 16 (6, 0) | 10 of 10 (100%, 72–100) | 0 | 10 |
| choice | 16 (3, 3) | 9 of 10 (90%, 60–98) | 1 | 9 |
| **all** | **208 (84, 10)** | **104 of 114 (91%, 85–95)** | **10 (4.8%, 3–9)** | **89** |

Over all 208 windows the miss rate is 4.8% (3–9), inside judged33–37's
intervals and above judged40's 1.4% (0–4). Over the clear windows it is
10 of 114, 8.8% (5–15), against judged40's 3.8% (1–11). The judges
called 84 windows arguable (40%, judged40 62%), most of them combat.
Attacks and blocks miss 4 of 63 clear windows. The pin misses 25 of the
114, 9 of the 10 misses among them, so today's lead is 15 windows. Two
causes are new and fixed here: #7430 (Carpet of Flowers at a seat with
no Island, 2 windows, below) and #7431 (Love Song of Night and Day's
chapter III counter on an opponent's creature, 1 window,
`feat/bot-r11-judged41-2`). The other misses are evidence on open
issues: #7235 (no block by a lifelink Startled Relic Sloth that kills
the 4/2 Army), #7141 (a Goblin Army chump into flanking at 36 life; a
block that missed Raph and Leo's second combat), #7242 (Mindlash
Sliver's discard keeps Elvish Healer over High Priest of Penance),
#6724 (This Is How It Ends at the only creature of a seat on 8, which
with the unblocked attackers eliminates it, not cast) and two on #3615
(a free vigilance attack by Standing Troops skipped; Morbid Bloom's
graveyard exile before Black Widow's drain).

**In the suite.** 32 more `judged` positions, tagged by kind with a
third tag for the reviewer's cause, `pin-miss` or `agree`: the 10
misses, with the bot's move as a reject (each has a `known-misses.txt`
line until a fix removes it), the 16 clear windows only the pin misses,
and one agreement per kind. On develop `3ded33523` plus the positions,
today's heuristic passes 1790 of 2137 and the pin 670.

## Carpet of Flowers at the seat with the Islands (#7430)

`Config.PickCountsTargetsPermanents` (bot.md [A count of what the
target opponent controls](../bot.md#a-count-of-what-the-target-opponent-controls-7430-s75)).
Off, as the arena's `heuristic-countpickflat`, Carpet of Flowers went
at heuristic2 (Sol Ring and a Raven, no Island) with only heuristic3
holding one (`judged-7ea0c192-313-s0`), and at heuristic2's one Island
over heuristic3's Island and Hallowed Fountain
(`judged-a64e442d-685-s0`). Both pass, and leave `known-misses.txt`:
1792 of 2137, no other position changes.
`TestCarpetOfFlowersTargetsTheSeatWithIslands` and
`TestCarpetOfFlowersCountsEveryIsland` pin the two windows.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-countpickflat` on judged41's T2 (ta11c-07-bg, ta11c-10-wub, ta11c-00-wu, ta11c-13-wrg) and T6 (ta11c-12-brg, ta11c-09-ug, ta11c-13-wrg, ta11c-15-wbg), both seatings, rotated, lockstep | 7473000–7473015, 7473100–7473115 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split |
| `boteval strength --seeds 8` against the pin, develop then the branch with both judged41 fixes | 7473200–7473207 | 48 | 30 / 48 on both, 62.5% (48.4–74.8), Elo +89; pairs 10 / 4 / 10; all 48 games the same winner on the same turn |
| against the pin on judged41's T3 (ta11c-18-wbr, ta11c-03-rg, ta11c-12-brg, ta11c-15-wbg) and T6, the Carpet and Love Song tables, both seatings, rotated, lockstep: develop `3ded33523`, then the branch with both judged41 fixes | 7474300–7474315, 7474600–7474615 | 64 | develop 33 / 64, 51.6% (39.6–63.4), Elo +11, pairs 5 / 4 / 23; branch 34 / 64, 53.1% (41.1–64.8), Elo +22, pairs 6 / 4 / 22; 12 of the 32 deals end differently |

The games cannot tell the switch from noise: the window is a rare
trigger on one deck. It is kept because it removes a clearly wrong
decision with no regression in the games or the suite.

## Love Song of Night and Day's counters on the bot's own creatures (#7431)

Chapter III ("put a +1/+1 counter on each of up to two target
creatures") declared its clause neither Beneficial nor Harmful, and its
summary label ("— III: a +1/+1 counter on each of up to two creatures")
is not #6563's undeclared-counter wording, which wants "on target
creature". So the pick was priced as removal, and the counter went on
heuristic2's Hydra Omnivore 8/8 with Gravewaker 5/5 flying at home and
the last opponent on 11 (`judged-7ad67a21-1842-s0`). The clause is now
`effects.Beneficial` (#6572), read by the existing
`Config.PriceBeneficialPicks` (off in the arena's
`heuristic-nobeneficialpicks`), so there is no new Config field.
`TestLoveSongChapterThreeIsBeneficial` pins the declaration.

The judged view was frozen without the flag, so it stays a known miss.
`beneficial-pick-7ad67a21-1842-s0` is the same board with today's view
of the card (`pick_target.beneficial`); it passes and the pin misses it.
The suite is 1793 of 2138 (pin 670), no other position changes. The
games are the table above: the curated strength run is identical game
for game, and the two cube tables against the pin are within noise.

## An undeclared bullet's player pick on a value row (#7421)

`Config.UndeclaredModePicks` (`mode_player_pick.go`) prices a pick of
another player by an undeclared bullet of a modal row declared `value` at
nothing, and charges such a bullet that sacrifices its own source for it
([bot.md](../bot.md#an-undeclared-bullets-player-pick-on-a-value-row-7421-s75)).
Off, as the arena's `heuristic-modepickdamage`, Survivor's Med Kit's
RadAway was priced +2.30 at the leader over Stimpak's +0.50 with no rad
counter anywhere (`judged-58d72452-925-s2`). With it RadAway is −1.10 at
an opponent and the bot draws; the window passes and leaves
`known-misses.txt`, and no other position changes: 1800 of 2156 (pin 672).
`TestMedKitDrawsOverRadAwayPosition` pins the window with the switch on
and off; `TestAnUndeclaredRowKeepsItsPlayerPickPrice` is its guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-modepickdamage`, two tables with blc-squirreled-away (the only precon or curated deck with Survivor's Med Kit): blc-squirreled-away, lcc-explorers-of-the-deep, mkc-revenant-recon, otc-quick-draw; and blc-squirreled-away, dsc-death-toll, m3c-graveyard-overdrive, lcc-veloci-ramp-tor; both seatings, rotated | 7421000–7421015 and 7421100–7421115 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0; pairs 1 / 1 / 30 split |
| `boteval strength --tables precon --seeds 4` against the pin, with the change | 7394000–7394003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 8 / 2 / 14 |
| the same deals on judged39-1 | 7394000–7394003 | 48 | identical: every game the same winner on the same turn |

The games cannot tell the fix from noise: the Med Kit is in one deck and
is used once a game at most. It is kept because it removes a clearly
wrong decision with no regression in the suite or the games.

## Aurora Shifter's copy pick names the copy (#7422)

Aurora Shifter's reflexive "becomes a copy of another target creature you
control" asked its pick with the reason "another target creature you
control", and nothing else in the view named the copy, so
`PriceBecomeCopyPicks` (`copy_pick.go`) never read it and
`own_pick_gain.go` ranked the biggest body first: the bot copied Satya,
Aetherflux Genius, its legendary commander (`judged-0dce49f8-1253-s3`).
The reason is now "another target creature you control for this creature
to become a copy of" ([bot.md](../bot.md), the `PriceBecomeCopyPicks` paragraph),
read under the existing switches, so there is no new Config field. The
frozen window predates the wording and stays a known miss;
`TestAuroraShifterDoesNotCopyItsLegendaryCommanderPosition` plays a copy
of it with the new reason, which takes a creature that is not legendary,
while the frozen view still copies Satya. Aurora Shifter is the only
reflexive "becomes a copy of" trigger in the catalog.

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength` against the pin on two tables with m3c-creative-energy (the only precon or curated deck with Aurora Shifter): m3c-creative-energy, lcc-explorers-of-the-deep, mkc-revenant-recon, otc-quick-draw; and m3c-creative-energy, blc-family-matters, dsc-death-toll, mkc-blame-game | 7422000–7422007 | 32 | 19 / 13, 59.4% (42.3–74.5), Elo +66; pairs 5 / 2 / 9. judged39-1 on the same deals: the same totals, 31 games identical and one with the same winner a turn later |
| `boteval strength --tables precon --seeds 4` against the pin | 7394000–7394003 | 48 | 30 / 18, 62.5% (48.4–74.8), Elo +89; identical to judged39-1 game for game |

The suite is 1799 of 2156 on both (pin 672). The change is a card's
wording, so it cannot be seated against itself; it is kept because it
removes a clearly wrong decision with no regression.

## An untap paid for a permanent already untapped (#7425)

`Config.IdleUntapPayments` (`untap_payment.go`) declines a "you may pay …
to untap it?" of the bot's own permanent while it is already untapped
([bot.md](../bot.md#an-untap-paid-for-a-permanent-already-untapped-7425-s75)).
Off, as the arena's `heuristic-payuntapped`, the bot paid Mana Vault's
upkeep {4} with the Vault untapped (tapaudit18: 6 upkeeps in 64 games).
`TestManaVaultUpkeepIsDeclinedWhileTheVaultIsUntapped` is the 103300 round
7 upkeep, with the switch on and off; `TestATappedManaVaultIsAnsweredAsBefore`
is its guard.

No precon or curated deck has Mana Vault, and tapaudit18's `ta21k` decks
are not in the tree, so the games were played on a local build (not
committed) with Mind Stone swapped for Mana Vault in otc-quick-draw,
mkc-revenant-recon, lcc-explorers-of-the-deep and blc-family-matters, at
one table of those four.

| measurement | seeds | games | result |
|---|---|---:|---|
| four seats of today's heuristic, decision log on | 7425000–7425023 | 24 | the rule declined 17 upkeep payments in 12 games; against four `heuristic-payuntapped` seats on the same deals, 2 games end differently |
| head to head against `heuristic-payuntapped`, both seatings, rotated | 7425000–7425023 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --tables precon --seeds 4` against the pin, develop then the branch | 7394000–7394003 | 48 | identical: 30 / 18, 62.5% (48.4–74.8), Elo +89; pairs 8 / 2 / 14 |

The suite is 1768 of 2105 on both (pin 663). The games cannot tell the
fix from noise; it is kept because it removes a clearly wrong payment with
no regression.
