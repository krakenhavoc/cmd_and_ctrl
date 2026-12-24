# #7563: an attack trigger's draws against the library (S75)

**What changed.** Ambling Stormshell's attack trigger ("whenever this
creature attacks, put three stun counters on it and draw three cards") now
declares `fires: self_attacks` and `draws: 3`. With
`Config.AttackDrawsCheckLibrary` (`attack_deck_out.go`) the bot does not
declare an attacker whose own mandatory attack triggers draw more cards than
its library holds: the trigger resolves in the declare attackers step, so the
bot loses at the next state-based action check (CR 704.5b) before any combat
damage. It picks again without that attacker, or stops attacking. A "you
may" row is left alone. Off: `heuristic-without:AttackDrawsCheckLibrary`.

**Why.** judged49 (#3615; its round is in
[7561-row-counter-picks.md](7561-row-counter-picks.md)) saw the race plan
declare the Stormshell from a library of two twice, and both games were lost
to the empty draw: seed 7590105 (ta11c-01-ub, round 19, at 16 life, "two-turn
race — 9 now + 1 next turn ≥ their 10 life") and seed 7590706 (ta11c-01-ub,
round 14, at 32 life). The recorded views predate the declaration, so the
windows cannot go into the strength suite as they are; the unit tests carry
them instead: `TestStormshellStaysHomeOnATwoCardLibrary` fails with the
switch off, `TestStormshellAttacksWithALibraryToDrawFrom` is the guard, and
`TestAmblingStormshellDeclaresItsAttackDraws` checks the catalog row.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against the switch off (measured as a hand-registered `heuristic-attackdecksout` on develop `cb44bff1a`, the same config), both seatings, rotated, lockstep, `--block-grace 0`, `GOMAXPROCS=1` per game (#7387; one run of 16, T1 first seating, at `GOMAXPROCS=2` after an out-of-memory kill): judged49's T1 (ta11c-08-wr, ta11c-13-wrg, ta11c-03-rg, ta11c-01-ub) and T7 (ta11c-09-ug, ta11c-01-ub, ta11c-10-wub, ta11c-19-urg) | 7594100–7594115, 7594200–7594215 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split (an exact mirror); 0 stalls. ta11c-01-ub lost to the empty draw 4 times in each seating. |
| `boteval strength --seeds 8` against the pin (`GOMAXPROCS=4`), develop `a5a6f1cf6` then the change on it | 7595000–7595007 | 48 | 26 / 48 on both, 54.2% (40.3–67.4), Elo +29, pairs 5 / 3 / 16; all 48 games the same |

The suite is 2092 of 2549 on both (pin 767); no position changes. No
curated deck holds the Stormshell, and in the 64 head-to-head games the
library never ran that short while it could attack, so the games cannot
show the change. It is kept because it removes a decision that lost two
games outright, with no regression.
