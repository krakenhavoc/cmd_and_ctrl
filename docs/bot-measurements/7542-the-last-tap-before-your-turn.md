# The last tap before your turn (#7542, S75)

Smart auto-pass now stops at the end step of the player whose turn comes
just before yours when you hold an untargeted `{T}` ability that costs
nothing but the tap and mana (ADR 0009's amendment of 2026-12-23). This
counts how often that is. There is no config switch: the heuristic seats
don't read `answers_now`, so no bot decision changes.

`boteval arena --autopass`, four heuristic seats, `--lockstep --rotate
--block-grace 0`, 8 games a table, on pass26's tables T0–T3 and seeds. Each
table was played twice, with the rule and with `lastTapVerdict` returning
its input. A log line per opponent's end-step window, not committed, gave the
per-seat counts. Both runs have the same windows and the same bot actions in
the same order. "Stops" are at an opponent's empty end step; every other
row of the two reports is identical.

| table | decks | seeds | windows | stops before | stops after | extra |
|---|---|---|---:|---:|---:|---:|
| T0 | esper-control, izzet-spellslinger, simic-ramp, mono-blue-artifacts | 7630000–7630007 | 898 | 82 | 89 | 7 |
| T1 | mkc-deep-clue-sea, lcc-ahoy-mateys, otc-grand-larceny, m3c-creative-energy | 7630100–7630107 | 774 | 17 | 18 | 1 |
| T2 | dsc-miracle-worker, mkc-revenant-recon, blc-family-matters, orzhov-aristocrats | 7630200–7630207 | 995 | 56 | 57 | 1 |
| T3 | wubrg-dragons, dsc-death-toll, lcc-explorers-of-the-deep, otc-quick-draw | 7630300–7630307 | 898 | 75 | 76 | 1 |
| all | 32 games, 128 seat-games | | 3,565 | 230 | 240 | 10 |

That is 0.3 more stops a game over all four seats, about one for every 13
seat-games. The ten stops are in ten different rounds of six seat-games, so
no seat had more than one extra stop in a round, and each was at the end step
just before that seat's turn. The rows that held them: Hangarback Walker 5,
Thermo-Alchemist 2, Temple Bell 2, Sinister Starfish 1. No stop was lost.

**What the games can't show.** The bot used the ability in none of the ten
windows, so by the tool's bot lens all ten are false stops. pass26's log, on
an older build, had it use one in 15 of 134. Whether a player wants the stop
is the owner's decision, not something these games measure. T4 and T5, which
use an audit deck that isn't committed, were not replayed, and no stop here
came from a row the rule stops on for nothing (Winding Canyons, Oran-Rief).
A player who uses one such row and holds a second gets priority again in
that same end step, and holds again.
