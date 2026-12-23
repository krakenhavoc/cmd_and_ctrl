# Attackers kept home (#6608, S75)

`Config.AttackKeepsBlockers` (see
[bot.md](../bot.md#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)).
All runs: develop `43f689f79` plus the change, four seats, `--rotate
--lockstep`, turn budget 60, 2026-12-15 UTC, the dump from
`work/s82-cards` with its 35 `reversible_card` printings flattened.

| run | seeds | result |
|---|---|---|
| head to head, `heuristic` vs `heuristic-noblockersathome` | 2000–2023 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66); same policy won both seatings in 16 deals (9 current, 7 baseline), 56 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 80 / 64, 55.6% (47.4–63.4), Elo +39 (−18 to +96); both seatings in 24 deals (16 current, 8 pinned) |

**Suite.** Three of the issue's five judged windows pass:
`judged-703686f5-1213-s3` (2 life, every creature home),
`judged-0cb874c7-1685-s1` (5 life, the Thopters home) and
`judged-ebe19919-966-s0` (Zulaport Cutthroat home, priced at its board
value). The suite is 278 of 309, the pin 214, and every agreement still
passes. A first version that counted every opponent's swing as lethal
at once kept Cloud home at 35 life in `judged-df04bd5c-866-s0`, a
window the judge says to attack in; sharing the crack-back among the
opponents fixed it.

Two still miss. In `judged-df04bd5c-917-s1` (8 poison) the threat is
the Phyrexian Hydra with Goreclaw's attack trigger, +1/+1 and trample,
which the view does not show before the attack: unpumped, the two
Goblins at home chump it and Neriv is not needed. In
`judged-df04bd5c-692-s1` (31 life, no poison) the judge keeps two
Goblins home against the same Hydra; on the life curve at 31 that is
worth less than a Goblin's attack at the focus seat.

The games are noise. The change is kept because it removes judged
mistakes with no regression.

**Second slice: attack pumps and trample in the crack-back.**
`Config.CrackBackAttackPumps` and `Config.CrackBackTrample` (see
[bot.md](../bot.md#an-attacker-is-charged-what-it-is-worth-at-home-6608-s75)),
with Goreclaw's attack trigger declared (`fires: self_attacks`,
`team_pump`, `team_pump_min_power` 4). The 34 strength positions whose
frozen views show Goreclaw now carry that declaration, as a live view
of the same window does (additive). All runs: develop `45c7c1bab` plus
the change, four seats, `--rotate --lockstep`, turn budget 60,
2026-12-15 UTC, the dump from `work/s82-cards` with its 35
`reversible_card` printings flattened.

| run | seeds | result |
|---|---|---|
| head to head, both switches on against both off | 2000–2023 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61); same policy won both seatings in 3 deals (2 current, 1 baseline), 69 split |
| `heuristic` vs `heuristic-pinned`, the change | 1000–1023 | 77 / 67, 53.5% (45.3–61.4), Elo +24 (−32 to +81); both seatings in 29 deals (17 current, 12 pinned) |

`judged-df04bd5c-917-s1` now passes: with the pumped Hydra an 8/8
infect trampler, Neriv at home soaks 4 of its 8 poison, and the
Goblins one each. The suite is 297 of 310 (judged 38 of 52), the pin
214. `judged-df04bd5c-692-s1` still misses: at 31 life and no poison a
Goblin at home saves one poison of the pumped Hydra's 8, worth less
than the focus bonus on a Goblin's attack. The games are noise; the
change is kept for the judged mistake it removes, with no regression.
