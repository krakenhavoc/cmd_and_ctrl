# Mana, land drops, mulligans and the commander's first cast (#3615, S75)

Another pass on the curated decks, run beside the fifth and sixth and
aimed at mana: which land to play, mulligans, mana rocks, the commander's timing
and mana left unspent. The dump and the three tables are the second
pass's. All runs: develop `7f9090ce8` (before the fifth pass merged),
four seats, `--rotate --lockstep`, turn budget 60,
2026-12-13/14 UTC.

I read decision logs from 24 games (seeds 1000–1007 on each table, all
four seats `heuristic`; the logger's 256 MiB cap cut a few long games
short). What they showed:

- **Missed land drops are a draw problem, not a sequencing one.** 37 of
  288 own turns 2–4 played no land, and in none of them was a land in
  hand. By the land count kept: one-land keeps missed 11 of 24, two-land
  keeps 20 of 99, three-land keeps 6 of 105, four or more none.
- **An untapped land played on a turn its mana went unused.** In 65 land
  drops the bot played a known-untapped land over a known-tapped one; in
  27 of them the untapped land was still untapped at the end of the
  turn (Swamp over Bojuka Bog, Plains over Scoured Barrens, Mountain
  over Gruul Turf).
- **The commander waited.** It was never cast in 20 of 96 seat-games and
  waited a turn or more after it was first castable in 37, outbid by
  cards of the same cost with a bigger body. It was never passed over
  with the mana left unspent.
- **Checked and left alone.** Shock lands enter tapped when the mana is
  not spent that turn. Mana rocks lose only to a land drop, a better
  two-turn line or a two-drop. Fetches are cracked in the main phase.

Four changes were measured head to head, each against the same build
with it off, two seats each, in both seat orders on every table:

| Change | Seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `CommanderFirstCastBonus` 1.50 (kept) | 2000–2023, 3000–3023 | 288 | 149 / 139 of 576: 25.9% (22.5–29.6) vs 24.1% (20.8–27.8) | commander never cast in 7 of 524 seat-games it was offered in vs 28 of 521 (z ≈ 3.6); commander casts 838 vs 783; unspent mana per own turn 1.02 vs 1.14 |
| tapped land on a turn the untapped one idles (dropped) | 2000–2023, 3000–3023, 4000–4023 | 432 | 204 / 227 of 864: 23.6% vs 26.3% | in the 24 logged games, untapped lands left unused over a tapped one: 7 vs 27 |
| free mulligan of a two-land seven with no ramp its lands cast (dropped) | 2000–2023 | 144 | 68 / 74 of 288 | missed drops on turns 2–4: 65 vs 75 of 864; mulligans 131 vs 97 |
| a third mulligan, to five, rather than keep one land or none (dropped) | 2000–2023 | 144 | 73 / 69 of 288 | missed drops 75 vs 74 of 864; it fired about 6 times |

The commander bonus does not move the win rate beyond noise, but it
was ahead in both batches (75/69, 74/70) and the waste it removes is
well beyond noise. A flat `CommanderBonus` of 3.00 was tried first
(76 vs 68 in its first batch, commander casts 423 vs 390) and replaced
by the first-cast bonus, because it also priced a taxed recast over two
spells, which `TestPlanTakesTwoSpellsOverTheTaxedCommander` pins as
wrong.

The tapped-land change removed the waste it was aimed at, but every one
of its three batches leaned against it (67/76, 69/75, 68/76), so it was
dropped. A likely reason: its "idle" test reads only casts from hand and
the command zone, not activated abilities on the battlefield or an
instant drawn later. The two mulligan changes moved missed land drops
too little to measure. None of the three is in the code.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck). The baseline reproduces
the fourth pass's final run game for game. With one policy at every
seat the deck win rates move only against each other, so this table
measures the decks, not the policy.

| Deck | Wins before | Wins after | Commander cast, of seat-games offered, before | after |
|---|---|---|---|---|
| mono-red-aggro | 19, 39.6% (27.0–53.7) | 19, 39.6% (27.0–53.7) | 48 of 48 | 48 of 48 |
| simic-ramp | 8, 16.7% (8.7–29.6) | 5, 10.4% (4.5–22.2) | 43 of 46 | 46 of 46 |
| esper-control | 11, 22.9% (13.3–36.5) | 14, 29.2% (18.2–43.2) | 40 of 47 | 41 of 46 |
| mono-black-aristocrats | 10, 20.8% (11.7–34.3) | 10, 20.8% (11.7–34.3) | 39 of 42 | 39 of 40 |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 9, 18.8% (10.2–31.9) | 45 of 48 | 47 of 48 |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 10, 20.8% (11.7–34.3) | 43 of 46 | 45 of 46 |
| boros-voltron | 18, 37.5% (25.2–51.6) | 23, 47.9% (34.5–61.7) | 34 of 35 | 38 of 39 |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 6, 12.5% (5.9–24.7) | 15 of 15 | 13 of 13 |
| mono-blue-artifacts | 3, 6.2% (2.1–16.8) | 4, 8.3% (3.3–19.6) | 45 of 46 | 47 of 47 |
| izzet-spellslinger | 15, 31.2% (19.9–45.3) | 17, 35.4% (23.4–49.6) | 47 of 47 | 47 of 47 |
| orzhov-aristocrats | 25, 52.1% (38.3–65.5) | 17, 35.4% (23.4–49.6) | 43 of 46 | 44 of 47 |
| gruul-counters | 5, 10.4% (4.5–22.2) | 10, 20.8% (11.7–34.3) | 48 of 48 | 48 of 48 |
| all | 144 of 576 | 144 of 576 | 490 of 514 | 503 of 515 |

The other metrics, before → after: mean turns 11.17 → 10.97; stranded
own turns 112/5391 (2.1%) → 133/5334 (2.5%); idle own turns 17.2% →
17.5%; unspent mana per own turn 0.97, unchanged; missed land drops on
turns 2–4 189/1728 → 190/1727; mulligans per keep 0.28, unchanged; plan
misses 91/1764 → 75/1698; commander casts 772 → 787. No game stalled,
drew or hit the turn budget. The stranded share is within noise
(z ≈ 1.4) over games that all differ, and in the head to head, where
the policies share each game, it was level: 128/5366 vs 131/5392.

**A stall, not fixed.** Table C, seed 2000 stalled in the tapped-land
and both mulligan head to heads (in five of their six runs of that
seed), always at turn 16's end step: seat 0 crews Thopter
Fabricator again and again ("activate, leftover mana (+0.50)", though
crew costs no mana), then a "Crew 2: stop here" prompt leaves no seat a
move the lockstep round commits. It is a crew and pending-prompt bug,
outside this pass. Develop's own four `heuristic` seats play that seed
to a winner.

After rebasing on the fifth pass, `boteval strength --seeds 24` (144
games against the heuristic pinned at `7f9090ce8`) gave this branch 68
of 144, 47.2% (39.2–55.3), and develop with the fifth pass alone 69 of
144, 47.9% (39.9–56.0): no difference either way at that size. The
288-game head to head above is the measurement of this change alone.

`heuristic-nocommanderfirst` seats today's heuristic with the first-cast
bonus off. Reports and decision logs stayed on the cloud machine.
