# Judged positions, judged111 (#3615, S75)

40 all-heuristic four-seat Commander games on develop `8c7b8652a`, at five
mixed-precon tables, 8 games each, seeds 11110000 + 100·*t* + *g*, *g* = 0–7
(`boteval arena --rotate --lockstep --block-grace 0 --decision-log
--decision-log-mode all --oracle-text --turn-budget 40`, `GOMAXPROCS=1`).
No earlier round used 1111xxxx. Decks came from the `work/s82-cards` dump,
with its 35 `reversible_card` printings flattened to their front face, its
art-series rows dropped and its 27 doubled `X // X` names cut. There were
0 stalls and 0 draws. In 8 games the decision log reached its 256 MiB cap
late, and the game log stands in after that point.

| table | decks |
|---|---|
| T1 | blc-family-matters, otc-most-wanted, dsc-death-toll, m3c-creative-energy |
| T2 | lcc-blood-rites, mkc-deep-clue-sea, blc-peace-offering, otc-grand-larceny |
| T3 | dsc-endless-punishment, m3c-tricky-terrain, lcc-explorers-of-the-deep, mkc-revenant-recon |
| T4 | otc-quick-draw, blc-squirreled-away, mkc-deadly-disguise, dsc-jump-scare |
| T5 | m3c-eldrazi-incursion, dsc-miracle-worker, lcc-ahoy-mateys, otc-desert-bloom |

Every applied decision was put in a per-game digest: the board at each
turn start, each move with its reason and the next three alternatives, the
hand in main phases, and the game log. Each table's 8 games were read in
full, as a strong Commander player would judge them: attacks and blocks, lethal,
removal and wipe targets, X sizes, mana and holds, trigger and choice picks.
I checked every finding below against the board, the oracle text and the
game log.

## Filed

| issue | window | what was wrong |
|---|---|---|
| **#9042** (fixed, `feat/bot-r11-judged111-1`) | 11110405 r10 s1 | Nevinyrral's Disk activated in the first main phase after the bot cast Kaza for its own lethal line. It destroyed all three lethal fliers |
| **#9043** | 11110307 r7 s0 | Disk at an end step while the bot had the best board (Omo, an 8/8, an 8/10, a 7/8 at 29 life), `leftover mana (+0.91)`. A seat that came out of the wipe with Genesis Hydra won |
| **#9044** | 11110203 r8 s2 | Toxic Deluge for X=9 at 18 life, to reach one 5/9 that its held Putrefy killed. X=4 plus Putrefy saves 5 life. The bot died a round later to drains and a Demon swing |
| **#9045** | 11110303 r10 s2 | Cryptic Command at an opponent's Giggling Skitterspike at 9 life. The target trigger dealt 6 to the bot, and the crack-back finished it |
| **#9046** (fixed, `feat/bot-r11-judged111-2`) | 11110502 r8, 11110506 r15 | Necromantic Selection's return pick was flat (every card 0.50): Tower Winder over Endbringer, Cemetery Reaper over Benthic Anomaly |
| **#9047** | 11110201 r11–12 s1 | Chalice of the Void for X=1 while holding Wayfarer's Bauble, then the Bauble cast into its own Chalice |

## Seen, already filed or not filed

- **A granted miracle never cast** (Aminatou, 13 reveals in 5 T5 games, the
  card left in hand): #7970.
- **Removal at a chip attacker at high life** (Reality Shift at an
  attacking Gilded Goose at 35, 11110407 r6): #9030.
- **Removal at a permanent that comes back.** Putrefy and Root Out at
  Spine of Ish Sah, which returns to hand (11110203 r8). Loran at
  Hangarback Walker (11110205 r9). These are the victims' dies rows (#8831,
  #8834).
- **The fog hold.** Riot Control in hand, tapped out at 6 life
  (11110100 r12, 11110104 r8). The bot does cast it in combat when the
  damage is lethal (11110201 r10, 11110202 r10). #8274's hold is the path.
  The two misses are budget against a full hand, and I filed nothing.
- **Hakbal's land-or-draw** took the draw with lands in hand twice, then
  discarded a land at cleanup (11110306 r3, r4). #7656 settled that
  choice. It's arguable, and I filed nothing.
- **Judged and dropped:** Reverberate's copy of Rootcast Apprenticeship
  (11110400 r9). The counters went onto Anya when the original resolved,
  not the copy, so the evidence doesn't show the copy's pick.
  Champion of Dusk drawing 5 for 5 at 11 life (11110204 r8) is close, and
  I didn't file it.

## Judged right (a sample)

- 11110405 r5: Walking Ballista pings finished a seat. 11110307 r11: a
  Ballista ping kill from 5.
- 11110501 r7, 11110507 r7 and r8, 11110306 r9: Toxic Deluge sized to
  spare the caster's own key creatures.
- 11110102 r7: Deluge of Doom at 13 took Goldspan Dragon, three
  commanders and two token armies. Persistent Constrictor persisted.
- 11110103 r11: Martial Coup X=5 at 9 life, against the attack that kills
  next turn.
- 11110400 r5: Beast Within held, then cast at the end step on Kalonian Hydra.
- 11110201 r10, 11110202 r10: Riot Control in blocks against lethal damage.
- 11110507 r12: an all-in swing because the crack-back was lethal anyway.

## Games

The tally on this branch counts 168 games: 40 judged, 32 replays of T4 on the #9042
branch, 48 head to head, and 2 × 24 strength (develop and the
branch). `feat/bot-r11-judged111-2` adds its own: a T5 replay (8) and its
strength run. Each run's line is in `games-tally/`.
