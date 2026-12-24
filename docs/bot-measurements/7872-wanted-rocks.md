# A mana rock the hand wants is not fed to an outlet (#7872)

**The question.** How often the bot gives up a mana source on a `develop` that
has #7689 (`c478a8b8cc`), at what price, and which of those are wrong.

64 all-heuristic four-seat games, lockstep, rotated, `--block-grace 0`,
`GOMAXPROCS=1`, decision log `all`, 16 games a table:

| table | seeds |
|---|---|
| otc-quick-draw, dsc-death-toll, lcc-ahoy-mateys, m3c-creative-energy | 680100–115 |
| selesnya-tokens, blc-squirreled-away, lcc-ahoy-mateys, mardu-vampires | 796300200–215 |
| mkc-deep-clue-sea, otc-most-wanted, dsc-miracle-worker, lcc-blood-rites | 787200100–115 |
| mardu-vampires, m3c-eldrazi-incursion, blc-peace-offering, golgari-reanimator | 787200200–215 |

A nonland mana source was sacrificed in 99 windows:

| given up to | windows | price |
|---|---:|---|
| Commander's Sphere's own draw | 35 | +0.70 in 33, +0.58, +1.00 (dying) |
| Mind Stone's own draw | 24 | +0.70 |
| Hedron Archive's, Dreamstone Hedron's own draw | 7 | +1.90, +3.10 |
| Bartolomé del Presidio's counter | 8 | +0.45 to +0.95 |
| Deadly Dispute's cost | 8 | +0.40 to +1.20 |
| anything else (Carrion Feeder, edicts, devour, Olivia, …) | 17 | |

**The rocks' own draws are right, or cost nothing.** None came before round 5,
or before round 6 for the Sphere. All 24 of Mind Stone's left sources that cover
the hand's two dearest cards, and the {1} and the tap were mana the bot had no
better cast for (once it passed over a castable Lightning Greaves). 33 of the
Sphere's 35 were covered the same way, and the other two were dying anyway. In 6
Sphere draws the bot had no other source untapped and
no land drop, so the card mostly waited a turn. Holding those (not counting the
Sphere's own mana as open in `ManaSourceWaitsForUse`) would gain a mana the bot
has no cast for, and it fails the two judged27 windows that
`TestASpareRockIsStillCashedIn` pins. It was tried and dropped. So no rule was added for Mind Stone's own row.

**The outlets are wrong while the hand wants the rock.** Bartolomé ate both
Talismans on turn 3 with Edgar Markov and three spells uncast, Fellwar Stone and
Thought Vessel on turn 4 with Edgar and Malakir Bloodwitch uncast, and a Talisman
with Austere Command and Damnation in hand. Deadly Dispute took a four-source
seat's Thought Vessel beside Vampire tokens. A rock that is not spare cost its
board value (1.00, or 0.55 once tapped), and a +1/+1 counter is 1.45.

**What changed.** `Config.WantedRockCostsMana` (`wanted_rock.go`): a rock costs
its untapped value plus `RampPerMana` for each mana it makes that the other
sources are short of the spare test's own bar.

**Replays.** Of the 99 windows, 7 change: Bartolomé's five wanted rocks become a
pass, Dispute takes a Vampire token instead of the Vessel, and Commander's Sphere
is cast before Dispute takes Dimir Signet. The other 92 are as before, among them
Bartolomé's three spare rocks (7 to 10 sources, one card at most to cast).

**The same 64 deals with the switch on.** 97 windows, none of which the
switch changes. Bartolomé is fed a rock 3 times (8 before), each of them spare.
58 games are identical; two of the six that differ have another winner.

**Head to head** against `heuristic-without:WantedRockCostsMana`
(`boteval strength --no-suite --seeds 6 --seed 787200300`):

| table | games | current | share | 95% CI |
|---|---:|---:|---:|---|
| mardu-vampires, otc-most-wanted, blc-peace-offering, lcc-blood-rites | 12 | 6 | 50.0% | 25.4–74.6% |
| mardu-vampires, otc-quick-draw, selesnya-tokens, m3c-creative-energy | 12 | 6 | 50.0% | 25.4–74.6% |
| **all** | 24 | 12 | 50.0% | 31.4–68.6% |

All 12 deal pairs were split. The games show no regression and are far too few
to show a gain: the choice came up in 5 of the 64 games above.

**Suite.** 2388 / 2751 with no new miss. Two known misses pass and leave the
list, both Laurine, the Diversion's goad paid with a wanted rock:
`judged-ce272312-546-s3` (Mind Stone) and `judged-7bd6bdf4-748-s0` (Sol Ring).

**Left.** Among spare rocks Deadly Dispute gave up a tapped Sol Ring beside
Arcane Signet and Mind Stone: a spare rock costs 0.50 whatever mana it makes.
