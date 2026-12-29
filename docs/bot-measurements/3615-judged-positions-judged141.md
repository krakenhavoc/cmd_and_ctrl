# Judged positions, judged141 (#3615, S75)

judged141 played 20 all-heuristic **four-seat** Commander games (free for all) on
develop `fdafc6e3e` (roll-up 168). Every table ran `--seats
heuristic,heuristic,heuristic,heuristic --rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally` with
`GOMAXPROCS=1`. The decks came from the `work/s82-cards` dump, with its 35
`reversible_card` printings flattened to their front face and the art-series
rows dropped. No earlier round used seeds 1411xxxx, and no round from judged130
to judged140 seated these four lineups.

There were 0 stalls, 0 rejected moves and 0 fallbacks, and every game ended with
one seat left.

| table | seeds | decks (games won) | rounds |
|---|---|---|---|
| T1 (precons) | 14110100–104 | dsc-miracle-worker 3, lcc-ahoy-mateys 1, otc-grand-larceny 1, m3c-creative-energy 0 | 10–15 |
| T2 (precons) | 14110200–204 | lcc-blood-rites 2, m3c-graveyard-overdrive 2, mkc-revenant-recon 1, otc-desert-bloom 0 | 8–14 |
| T3 (wide decks) | 14110300–304 | azorius-counters 3, golgari-reanimator 2, selesnya-tokens 0, atraxa-superfriends 0 | 12–21 |
| T4 (mixed) | 14110400–404 | mardu-vampires 3, dsc-endless-punishment 1, lcc-explorers-of-the-deep 1, group-hug 0 | 10–13 |

## The random sample: 60 decisions, 0 clear misses

A sampler seeded 141 drew 3 windows per game from rounds 5–9. In each one the
deciding seat had a priced move above 0 other than passing or floating mana, or
it made a move other than a pass. Each window was judged against the board, the
hand and the candidates the heuristic priced.

| tables | windows | clear misses | marginal |
|---|---|---|---|
| T1 | 15 | 0 | 0 |
| T2 | 15 | 0 | 0 |
| T3 | 15 | 0 | 0 |
| T4 | 15 | 0 | 0 |
| **all** | **60** | **0 (Wilson 0–6.0%)** | 0 |

The windows covered held instants (Commit, Anguished Unmaking, Swords to
Plowshares, Generous Gift, Rapid Hybridization at Avenger of Zendikar, Suspended
Sentence, Infernal Grasp), a flashed Final-Word Phantom and High Fae Trickster,
Toxic Deluge waiting for the second main phase, turn plans with a ramp spell
first, a gang block, attack targets, Frantic Search's untaps, surveil, a
commander sent to the command zone, a Genesis Hydra take, Force of Negation on an
opponent's turn, and land drops.

## The scans

- **Stalls and refused moves.** None.
- **Passes at a priced move** in the last two rounds of each seat eliminated by
  life: a pass that left a move priced at 1.0 or more. Most held an instant for
  an opponent's turn, waited for the main phase, or held a Ninja for ninjutsu. I
  read each one through to the seat's elimination. That's where this round's
  miss is.
  - **#10160** (new, fixed, below): seed 14110302, round 11, seq 1763.
  - **Not a miss.** Seed 14110103, round 8: otc-grand-larceny held Baleful
    Mastery at Nightmare Shepherd and Pongify at Satya through the round. It died
    to six 4/4 Angels from Entreat the Angels, which neither card stops.
  - **Not a miss.** Seed 14110401, round 8: group-hug held Generous Gift on 1
    life. It cast it when it was attacked, and the next attacker killed it.
  - **Not a miss.** Seed 14110201, round 7: otc-desert-bloom held Stroke of
    Midnight through its upkeep and draw, then cast it in the same round. It
    died the next round to a swing by four creatures it had nothing to block.
  - **Not a miss.** Seed 14110400, rounds 7–8: dsc-endless-punishment held
    Infernal Grasp and Terminate for mardu-vampires' Edgar Markov and Butcher of
    Malakir, keeping the mana open with "hold up". It cast Terminate in round 8,
    then died to a four-creature swing for 15 (Edgar Markov, Butcher and two
    Vampires) that one more removal spell wouldn't have stopped.

## #10160: removal at a tapped Ojutai while the held pick kills the bot

Seed 14110302 (`golgari-reanimator, selesnya-tokens, atraxa-superfriends,
azorius-counters` in chair order), round 11, seq 1763. heuristic2
(atraxa-superfriends) is on **8 life** in its own main phase, with seven lands
and no creatures. heuristic3 (azorius-counters) has Wan Shi Tong, Librarian as an
**8/8 flier with vigilance**, which hit heuristic2 for 8 the round before. It
also has a tapped Dragonlord Ojutai. heuristic2 holds Assassin's Trophy
(+21.68 at Wan Shi Tong) and Beast Within (+16.92 at Wan Shi Tong), both
"held for an opponent's turn".

The line `holdUp` picked ("hold up: 2 mana for Counterspell … Assassin's Trophy
first") cast **Assassin's Trophy at the tapped Ojutai (+6.39)**. `atBestPick`
would move such a cast to the card's best held pick. But #10007
(`hold_untap_hexproof.go`) keeps a cast at a tapped "hexproof as long as it's
untapped" pick where it is, because the held picks can still be answered on the
turn the hold waits for. A counter war over the Trophy used up the rest of the
mana. Wan Shi Tong took Lightning Greaves (shroud) in heuristic3's main phase,
attacked for 8, and **heuristic2 was eliminated**.

**Fix.** `Config.LethalPickOverHexproof` (`hexproof_pick_lethal.go`, on in
DefaultConfig, off in BaselineConfig) skips #10007's exception in `atBestPick`
when the held pick is an opposing creature whose combat power reaches the bot's
life and none of the bot's creatures could block it. One condition in
`held_pick.go`.

- **Strength position** `judged-ebcc847c-1763-s2`: Trophy at Wan Shi Tong. Today's
  heuristic passes it, and it fails with the switch off
  (`TestHexproofPickLethalPosition10160`). `TestHexproofPickLethalPositionNeedsTheKill10160`
  checks the same board on 9 life, and with a 1/1 flier of the bot's beside it.
  In both, the cast stays at Ojutai.
- **Suite** (same binaries): develop 2834 / 3022 with 1 new miss (this position);
  the branch **2835 / 3022 with 0 new misses**.
- **Against the pin** `7f9090ce8b6f` (`--tables curated --seeds 4`): develop and
  the branch both won 16 / 24 (66.7%, 46.7–82.0%, Elo +120, pairs 4 / 0 / 8). The
  totals are the same.
- **Head to head**: `heuristic` against `heuristic-without:LethalPickOverHexproof`
  on T3's decks and curated table 2 (`mono-green-stompy, mono-white-weenie,
  boros-voltron, wubrg-dragons`), seeds 14120000–015, each deal in both seatings,
  lockstep, turn budget 40: **32 / 64, 50.0% (Wilson 38.1–61.9%), Elo +0**. All 32
  deals were split, so neither side won a deal in both seatings. The window is rare
  and these deals never decided on it.
- **Replay of 14110302.** Trophy now goes at Wan Shi Tong. With the Trophy on the
  stack, though, the bot casts Beast Within at the tapped Ojutai (+1.63). The
  second spell spends the {1} it needs for Flusterstorm's tax (and adds to the
  storm count), the Trophy is countered, and the seat dies to Wan Shi Tong in the
  same combat. The game's winner doesn't change. That second decision is a
  separate cause, filed as **#10162** and not fixed here.

## Against judged139 and judged140

| | judged139 | judged140 | judged141 |
|---|---|---|---|
| games | 20 four-seat, develop `02bf55c8a` | 20 heads-up, develop `02bf55c8a` | 20 four-seat, develop `fdafc6e3e` |
| random sample | 60 windows, 0 clear (0–6.0%), 1 marginal | 80 windows, 1 clear (0.2–6.7%), 0 marginal | **60 windows, 0 clear (0–6.0%)**, 0 marginal |
| targeted scans | 1 wrong window, 1 cause, 0.05 a game | 2 wrong windows, 2 causes, 0.10 a game | **1 wrong window, 1 cause, 0.05 a game** (+1 found in the fix's replay, #10162) |

The four-seat miss rate is the same as judged136, judged138 and judged139. All
the intervals overlap. As in judged138 and judged139, the miss was held removal
that wasn't spent at the pick that killed the seat. This time a narrow release
(#10007) sent the card at a weaker pick.
