# Judged positions, judged78 (#3615, S75)

judged76's method on develop `4b7e45a1b` (roll-up 90), aimed at the late
game: only windows from round 8 on with one or two players already out.
24 all-heuristic four-seat games on 3 new lineups of four precons, each
from four different Commander sets. Table *t* (1–3) played 8 games at
seeds 7878000 + 100·*t* + *g*, *g* = 0–7 (`--rotate --lockstep
--block-grace 0 --decision-log --decision-log-mode all`, turn budget 40,
`GOMAXPROCS=1`), seeds no judged73–77 round used. Decks come from the
`work/s82-cards` dump, with its 35 `reversible_card` printings flattened to
their front face and its art-series rows dropped. There were 0 stalls and
0 draws. One game (seed 7878306) hit the decision log's 256 MiB cap, so its
last windows were not in the pool.

| table | decks |
|---|---|
| T1 | otc-most-wanted, lcc-veloci-ramp-tor, dsc-jump-scare, m3c-graveyard-overdrive |
| T2 | blc-peace-offering, mkc-deadly-disguise, lcc-explorers-of-the-deep, otc-grand-larceny |
| T3 | m3c-eldrazi-incursion, blc-animated-army, mkc-blame-game, dsc-death-toll |

**The sample.** judged46's quota, drawn with `random.Random(7878022 + t)`:
48 windows, 16 per table (3 target, 3 activate, 4 cast, 2 block, 2
attack, 1 pass, 1 choice). A window qualifies with two or more distinct
non-mana moves, in round 8 or later with at most three players alive
(1585, 1617 and 2392 candidates). The weights are ×4 for a seat that lost,
×3 heads-up (in place of judged46's ×3 for rounds 4–10) and ×1.5 for three
or more non-mana moves, with at most one window per game and kind.
Mulligans and trigger orders are left out. 34 of the 48 windows are
heads-up.

**The judging.** There were three blind passes, one per table. Each sheet
held the board (tapped, attacking, counters, summoning sickness), the
seat's hand, the graveyards and exile, commander damage, the stack, the
last 30 log lines, the moves without mana taps, and the Oracle text of
every card in view. It did not show the bot's pick. Each disagreement was
then reviewed against the rest of the game's log.

- **Result:** 18 clear windows, 19 arguable and 11 trivial. **3 misses:
  6.3% of all windows (Wilson 2.1–16.8). The bot agreed on 15 of 18 clear
  windows (83.3%, 60.8–94.2).** The blind passes had 21 clear windows and
  7 disagreements.
- **The review** changed four blind calls:
  - `T2-12` (seed 7878207, round 10) is an agreement. The judge read two
    blockers and called the bot's first block, Havoc Eater on Baird, the
    wrong one. The seat had five: it blocked Baird, the Golem and Junk
    Winder, took 10 at 14 and killed Baird and the Golem.
  - `T2-14` (seed 7878205, round 12) is arguable. Fractal (22/22) swung
    heads-up at 8 life into four blockers, and the judge kept it home. The
    bot's `DeadAnywayAttacks` read was right: home with Fractal and Kaust,
    Singer, Genestealer, Deeproot Elite and an untapped Vorel still make
    exactly its 12. It died to the crack-back either way.
  - `T3-08` (seed 7878306, round 11) is arguable. The judge flashed
    Selfless Squire against 5 damage. The bot held it, took 5 and cast it
    the next turn against Ulalek's six attackers.
  - `T1-14` (seed 7878101, round 13) is arguable. Olivia's attack into a
    2/5 reach was free value, but the seat was dead to the next swing
    whatever it did.

| window | kind | seed, table, round | issue |
|---|---|---|---|
| `judged-3641e16c-1883-s1` (`T1-10`) | cast | 7878101, T1, round 11 (otc-most-wanted) | #8229 (new, fixed on `-1`) |
| `judged-6a38ef1c-1928-s0` (`T2-11`) | block | 7878203, T2, round 11 (mkc-deadly-disguise) | #8231 (new, fixed on `-2`) |
| `judged-9ebccc00-2282-s1` (`T1-07`) | cast | 7878106, T1, round 13 (m3c-graveyard-overdrive) | #8232 (new, filed) |

- **#8229:** Predators' Hour declares no purpose, so it is the flat
  mana-value proxy, +0.10: below casting in the first main phase, above it
  as leftover mana in the second. All 3 of its casts in the 24 games came
  after combat, where menace and its combat-damage exile do nothing. In
  `T1-10` the judge casts it before combat for Olivia, a 3/3 flier; the
  bot passed, did not attack, and cast it in the second main phase
  (`judged-3641e16c-1895-s1`).
- **#8231:** behind Selfless Squire's own resolved "prevent all damage
  that would be dealt to you this turn", heads-up at 11, the bot put five
  creatures on Kodama of the East Tree and its 1/1 Squire on a 9/13, each
  block priced −0.04 to −2.07. It lost Anya (its commander), Boltbender
  and the Squire. #7728 taught `decideBlock` the shield, but #3066's
  `BlockSetSurvives` still counted the prevented damage and forced a "set
  that survives".
- **#8232:** heads-up at 24 against about 29 power with seven lands open,
  Thrill of Possibility pitching Deadly Dispute is exactly 0.00: two
  draws (+2.40), less the card (−1.20), less Deadly Dispute at its
  mana-value price (−1.20). Deadly Dispute's only sacrifice was Izoni,
  the seat's last creature, and that cast was −5.55 in all 89 of its
  offers. The bot held both cards for two rounds.

**Off the sample.** The scan covered every card offered 10 or more times
and never used. Apart from Predators' Hour (#8229) and Thrill of
Possibility (#8232), nothing in it is a clear miss.
- **Situational:** Eldritch Immunity (253 offers), Temple Bell, Boros
  Reckoner's first strike, Filigree Racer, Tekuthal, Otepec Huntmaster,
  Bident of Thassa, Shifting Ceratops, Redemption Arc, Faerie Mastermind,
  Jolrael, Wrath of God (16), Fallen Shinobi and Lobelia.
- **Sakura-Tribe Elder** (218 offers): held as a blocker, as #7792 asks.
  Its three deaths in the 24 games were all to Skullclamp's equip, for two
  cards each.
- **Deadly Dispute** (89 offers): its only sacrifice was a creature the
  seat needed (the #8232 window).

**In the suite.** judged78 adds 7 `judged` positions:
- **On `-1`:**
  - The #8229 windows `judged-3641e16c-1883-s1` and
    `judged-3641e16c-1895-s1`. Their frozen views predate the purpose the
    card now declares, so both are known misses as captured; stamped with
    it, the bot casts it before combat and keeps it after
    (`suite/issue8229_test.go`).
  - The #8232 miss `judged-9ebccc00-2282-s1`, a known miss.
  - Three agreements:
    - `judged-85490682-1812-s3` (T2-05): no discard for Ghostly
      Pilferer's unblockable on a turn it can't attack.
    - `judged-9c8b7c9e-1967-s2` (T3-14): at 1 life heads-up, the Angels
      swing before Giggling Skitterspike's trigger kills the seat.
    - `judged-54cb4dfc-1946-s1` (T1-16): the steal goes on the untapped
      Curator Beastie.
- **On `-2`:** the #8231 miss `judged-6a38ef1c-1928-s0`, now passing.

## The fix on `-1`: #8229

Predators' Hour now declares Overrun's shape,
`Purpose{TeamPump: {Keywords: [menace]}, Answers: value}`
(`cards/pr/predators_hour.go`). With it, #7697's `finisherOnlyPump`
prices a cast after the bot's last combat as nothing, and a cast before
combat by the attack the menace adds. The granted combat-damage exile
still declares nothing. There is no `Config` switch: the change is the
card's declaration, which both sides of a head to head read, so it is
measured build against build on the same deals.

| measurement | result |
|---|---|
| `judged-3641e16c-1895-s1`, the second main phase after a combat with no attack | stamped with the purpose, the bot passes; as captured it casts for leftover mana (+0.10) (`suite/issue8229_test.go`) |
| `judged-3641e16c-1883-s1`, the first main phase with Olivia | stamped, the bot casts it (team pump, +1.36), the judge's move; as captured it passes |
| develop `4b7e45a1b` against the branch, same deals: T1's lineup at seeds 7878600–615 and otc-most-wanted, blc-family-matters, lcc-ahoy-mateys, mkc-revenant-recon at 7878700–715, rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | otc-most-wanted won 8 / 32 with the declaration (25.0%, Wilson 13.3–42.1) and 7 / 32 without (21.9%, 11.0–38.8). 30 of the 32 deals played the same game. Predators' Hour was cast 4 times in each. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | 15 / 24 (62.5%, 42.7–78.8%), Elo +89, game by game the same as `-2`'s run: no curated deck holds Predators' Hour, and the pin reads the same catalog. 0 stalls. Noise: 24 games |
| strength suite | 2854 positions on `-1` alone, 2633 pass (92%), 221 known misses, 0 new misses; the pin passes 867 |

## The fix on `-2`: #8231

`Config.BlockSetReadsShields` (`block_player_shield.go`, one condition in
`combat.go`'s `decideBlock`; off is `heuristic-without:BlockSetReadsShields`).
#3066's `BlockSetSurvives` forces, when finishing now would kill the bot,
the best block after which some way of spending the free creatures
survives, whatever its score. It counted the damage #7728's player
shield prevents. Under such a shield no block is forced now, and each
block is taken only on its own price.

| measurement | result |
|---|---|
| `judged-6a38ef1c-1928-s0` | the bot finishes blocking; with the switch off it puts Kaust on Kodama at −1.20, as in the game (`suite/issue8231_test.go`) |
| head to head, on vs off: mkc-deadly-disguise, blc-peace-offering, lcc-explorers-of-the-deep, otc-grand-larceny at seeds 7878800–815; mkc-deadly-disguise, dsc-miracle-worker, m3c-creative-energy, otc-desert-bloom at 7878900–915; both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 32 / 64, 50.0% (Wilson 38.1–61.9). Deals the same policy won in both seatings: on 0, off 0. All 32 deals played the same game in both seatings: the switch changed none. 0 draws, 0 stalls. Noise |
| `boteval strength --seeds 4` (curated tables) against the pin | on 15 / 24 (62.5%, 42.7–78.8%), Elo +89; off 15 / 24, identical game by game. 0 stalls. Noise: 24 games |
| strength suite | 2849 positions on `-2` alone, 2631 pass (92%), 218 known misses, 0 new misses; the pin passes 864 |

Each fix is kept because it removes a clearly wrong decision with no
regression in games or the suite.

**Not done this round:**
- #8232 (Thrill of Possibility's discard of a dead card): filed, not fixed.
  Pricing the discard by the card's own casts in the window needs a guard
  against held cards, whose declined casts are priced below passing too.
- The pin's agreement on the clear windows.
