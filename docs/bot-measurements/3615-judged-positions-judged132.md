# Judged positions, judged132 (#3615, S75)

20 all-heuristic **four-seat** Commander games (free for all) on develop
`0f3e78b84` (roll-up 152). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --no-tally`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used seeds 1321xxxx. There were 0 stalls, 0
rejected moves and 0 fallbacks, and every game ended with one seat left.
One game (seed 13210100) hit the decision log's 256 MiB cap and dropped its
last 52 records.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (Karlov Manor precons) | 13210100–104 | mkc-blame-game 4, mkc-revenant-recon 1, mkc-deadly-disguise 0, mkc-deep-clue-sea 0 | 9–19 |
| T2 (Modern Horizons 3 precons) | 13210200–204 | m3c-graveyard-overdrive 3, m3c-tricky-terrain 1, m3c-creative-energy 1, m3c-eldrazi-incursion 0 | 11–14 |
| T3 (Bloomburrow precons) | 13210300–304 | blc-family-matters 4, blc-peace-offering 1, blc-animated-army 0, blc-squirreled-away 0 | 11–18 |
| T4 (wide) | 13210400–404 | boros-voltron 3, izzet-spellslinger 2, dimir-ninjas 0, jund-landfall 0 | 9–12 |

## The suite on develop

`boteval strength --no-games` on develop `0f3e78b84`: **2815 / 3003, 0 new
misses** (188 known). With this round's position, develop is 2815 / 3004
with 1 new miss (the new position). The branch passes it: **2816 / 3004, 0
new misses**.

## The random sample: 60 decisions, 0 clear misses

`sample.py` (seeded 132) drew 3 windows per game from rounds 5–9 where the
deciding seat had at least two real moves (not passes, mana or waits). Each
window was judged against the board, the hand and the candidates the
heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 1 (seed 13210104, round 6: Pendant of Prosperity given to heuristic0 at 39 life with Thundermaw Hellkite out, over heuristic3 at 25) |
| T2 | 15 | 0 | 0 |
| T3 | 15 | 0 | 1 (seed 13210303, round 8: Pyreswipe Hawk's steal priced a Clue and Survivor's Med Kit the same, 1.92) |
| T4 | 15 | 0 | 1 (seed 13210401, round 6: Propaganda discarded at cleanup over a Swamp) |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 3 |

The windows covered held instants (Pongify, Beast Within, Infernal Grasp,
Generous Gift, Resculpt, Unexplained Absence), flash creatures held for an
opponent's turn, ninjutsu, trigger orders and targets, goad and vote picks,
equips, blocks and land drops.

## The scans

- **Stalls and refused moves.** None.
- **The last windows of each eliminated seat** (60 seats). Each eliminated
  seat's last three windows with a priced move were read, along with every
  hold it made in its last 40 windows.
  - **#10033** (new, below): seed 13210404, round 6, seq 1142. Oblivion Ring
    took a vanilla 3/3 Elephant token over Third Path Iconoclast and Veyran.
    The next round Veyran, pumped to 8 by doubled magecraft, and six Soldiers
    hit heuristic3 for 14, and a Lightning Bolt finished it. **heuristic3 lost
    that game**, and the izzet deck won.
  - **#10016** (open, evidence added): seed 13210400, round 7, seq 1319.
    heuristic2 (jund-landfall) was at 11 life with Lyra Dawnbringer across the
    table. It cast Courser of Kruphix as bait before Kindred Dominance
    (23.70), which left too little mana for the wipe. Lyra took double strike
    the next turn and hit for 16, so heuristic2 lost with the Dominance in
    hand.
  - **Not a miss.** Seed 13210401, round 7: heuristic2 at 11 held Pongify
    through a 13-damage attack and died. Its only untapped source was Fiery
    Islet, so Aetherize wasn't castable. Kaldra's Germ is indestructible,
    Aurelia wore Lightning Greaves, and Pongify on the Ape or Sram still left
    exactly 11. No line survived.
  - **Not a miss.** Seed 13210302, round 9: Pongify was held through Kalonian
    Hydra's attack at heuristic1 and cast after it. The Hydra was killing a
    rival, and the holder won the game.
- **Holds while dying** (23 seats with a held card in their last windows).
  Most were flash creatures (Selfless Squire, Otherworldly Escort,
  Final-Word Phantom) or removal with no attacker worth it. The two above
  were the only wrong ones.

## Against judged130 and judged131

| | judged130 | judged131 | judged132 |
|---|---|---|---|
| games | 20 four-seat + 8 2HG | 20 heads-up | 20 four-seat |
| random sample | 47 windows, 0 clear (0–7.6%) | 80 windows, 2 clear (0.7–8.7%) | **60 windows, 0 clear (0–6.0%)** |
| targeted scans | 1 wrong window, 1 cause, 0.04 a game | 6 wrong windows, 6 causes, 0.30 a game | **2 wrong windows, 2 causes, 0.10 a game** |

About the same as judged130 at four-seat tables, and lower than judged131's
heads-up games. The intervals all overlap. Both of this round's misses were
removal and wipe pricing in the endgame, not everyday choices.

## #10033: an opponent's cast engines and the Veyran that doubles them

`opposingYield` (`opposing_yield.go`, #6719) counted an opposing row's
firings by its `fires`, but it had no case for `you_cast`. So Third Path
Iconoclast, Murmuring Mystic and Young Pyromancer were priced as their
bodies. A trigger doubler's `InstantSorceryExtraTriggers` (Veyran) was read
only for the bot's own lines. `Config.PriceOpposingCastEngines`
(`opposing_cast_engines.go`) prices a `you_cast` row as follows:

- **One firing** is valued in the units `cast_engines.go`'s `castFiring` uses,
  with team counters counted on the controller's creatures.
- **Firings** are one a turn over `engineTurns`, plus one more for each
  `InstantSorceryExtraTriggers` the controller has, where the row can fire on
  an instant or sorcery.
- **A doubler** is priced at the extra firings it gives its controller's other
  such rows.

Both are weighed by `opposingYieldShare`. The switch is on in DefaultConfig
and off in BaselineConfig.

Tests: `opposing_cast_engines_test.go`. The captured board picks Iconoclast
or Veyran with the switch on and the Elephant with it off. Veyran with
nothing to double changes no pick, and the bot's own engine is not a target.
The strength position is `judged-8960c2bb-1142-s3`.

### Measurements

| measurement | develop `0f3e78b84` | branch |
|---|---|---|
| strength suite | 2815 / 3004, 1 new miss (`judged-8960c2bb-1142-s3`) | **2816 / 3004, 0 new misses** |
| head to head, `heuristic` vs `heuristic-without:PriceOpposingCastEngines` | | **24 / 48, 50.0% (Wilson 36.4–63.6%)**: 0 deals won by the switch in both seatings, 0 by off, 24 split; 8 of the 24 deals played differently, each with the same winning chair |
| `boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f` | 16 / 24, 66.7% (46.7–82.0%), Elo +120 | 15 / 24, 62.5% (42.7–78.8%), Elo +89 |
| seed 13210404 replayed | izzet-spellslinger wins | dimir-ninjas wins; the game turns at round 5 |

The head to head used T4's decks (`dimir-ninjas, izzet-spellslinger,
jund-landfall, boros-voltron`) on seeds 13220000–023, played twice: with the
switch in chairs 0 and 2, then in chairs 1 and 3. Settings were `--lockstep
--block-grace 0 --turn-budget 40 --oracle-text`, with 0 stalls. Against the
pin, the two builds differ on one table: in game 22 (`mono-blue-artifacts,
izzet-spellslinger, orzhov-aristocrats, gruul-counters`, seed 1002, chairs
swapped), develop won and the branch lost. Five other games on that table
played differently but had the same winner. One game in 24 is inside both
intervals. The 48-game head to head is flat.

Games in all: 20 judged, 48 head to head, 1 replay, and 2 × 24 against the
pin, for 117. Every run used `--no-tally`.
