# Mulligan audit (mull1): kept hands against the same hands thrown back (#3615, S75)

`TestMulliganAudit` (botarena, opt in with `MULLAUDIT=1` and a dump)
plays all-heuristic precon games, lockstep and rotated, then replays each
deal with one seat forced the other way at one mulligan window: a
mulligan it took is kept, and a marginal keep (two lands or fewer, five
or more, or no spell its lands' colours cast by three mana) is
mulliganed. The game before that window is the same, so each pair is one
hand kept against the same hand thrown back.

```
MULLAUDIT=1 MULLAUDIT_GAMES=20 CMDCTRL_SCRYFALL_DUMP=<dump> MULLAUDIT_OUT=/tmp/audit.jsonl \
  go test ./internal/botarena/ -run TestMulliganAudit -v -timeout 4h
```

Develop `a27a19a08`, the six precon tables, seeds 155000–155019 on
table 0 up to 160000–160019 on table 5: 120 games (480 seat-games, 136
mulligans) and 335 replays. Every game had a winner.

| windows | pairs | bot's choice: wins | other choice: wins | won only with bot's / only with other | missed land drops, own turns 2–4 (bot / other) |
|---|---:|---|---|---|---|
| mulligans it took | 136 | 33, 24% (18–32) | 27, 20% (14–27) | 25 / 19 | 0.31 / 1.22 |
| — one land | 81 | 19, 23% (16–34) | 16, 20% (13–30) | 15 / 12 | 0.26 / 1.33 |
| — one that cost a card | 27 | 6, 22% (11–41) | 3, 11% (4–28) | 6 / 3 | 0.37 / 1.52 |
| marginal keeps | 199 | 52, 26% (21–33) | 41, 21% (16–27) | 33 / 22 | 0.41 / 0.28 |
| — two mana lands | 147 | 34, 23% (17–31) | 26, 18% (12–25) | 23 / 15 | 0.54 / 0.26 |
| — two lands, one castable spell at 2 or less, no ramp (#6702's shape) | 34 | 6, 18% (8–34) | 5, 15% (6–30) | 4 / 3 | 0.47 / 0.26 |
| — five lands or more | 25 | 8, 32% (17–52) | 7, 28% (14–48) | 5 / 4 | 0.00 / 0.24 |

No keep or mulligan rule loses to the other choice. The London bottom
had two wrong shapes in 105 picks, fixed by `Config.OpeningBottomSpells`
(#7179, [bot.md](../bot/3615-which-cards-a-keep-puts-on-the-bottom.md)): five
lands and one spell kept in six (155006, 160005, 160012) or four and one
in five (155019), and an off-colour seven-drop kept over Talisman of
Hierarchy (160008).

| measurement | result |
|---|---|
| the five windows replayed (`MULLAUDIT_JOBS`) | all five picks change: a land under, or Benthic Anomaly; wins 1 of 5 on, 2 of 5 off; casts by own turn 4, 12 on and 8 off |
| head to head against `heuristic-floodbottoms`, precon, 161000–161011 | 72 / 72 of 144, 50.0% (41.9–58.1), Elo +0, pairs 0 / 0 / 72 |
| on against the pin, precon, 161000–161007 | 57 / 39 of 96, 59.4% (49.4–68.7), Elo +66, pairs 15 / 6 / 27 |
| off against the pin, same deals | identical: 57 / 39, pairs 15 / 6 / 27 |
| strength suite | 1085 / 1233, no new misses |

The shapes need two mulligans or more, so no deal of the head to head
reached one; the switch is kept for the wrong picks it removes, with no
regression.
