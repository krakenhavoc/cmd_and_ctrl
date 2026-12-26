# #8425: the counter risk reads a counter known to be in a hand

**Switch:** `Config.ReadKnownCounters` (`server/internal/aiseat/heuristic/counter_known.go`),
on in `DefaultConfig`, off in `BaselineConfig` and in the arena's
`heuristic-without:ReadKnownCounters`. Measured on develop `c34b051fa`
(roll-up 107) by bot160 (round 11, A, R132).

## The change

ADR 0246's `counterChance` gave each unseen card of a blue seat's hand the
same small share, so a hand the bot had looked at read the same as one it
never saw. Now, when an opponent's hand holds a card the bot knows of
(`known_by_you`) that is a counter (an instant or flash card with
`target_mode: "stack_spell"` that declares `remove`), and the seat's open mana
pays its cost in amount and in colour (`openManaOf`, `openSourcesOf`), that
seat counts at least `counterKnownShare` (0.85) for a **noncreature** key
spell. The wire doesn't say what a counter can target. Negate, Dovin's Veto,
Force of Negation and An Offer You Can't Refuse counter only noncreature
spells, so a creature spell keeps the per-card share. A bait key spell is
tested against its own risk.

## Positions

`counter_known_test.go` uses bot155's seed 1552005 round 7 board, cut down.
The seat holds a known Dovin's Veto and has an Island and a Plains open. The
bot's key spell is Lord Windgrace (the planeswalker).

| board | on | off |
|---|---|---|
| Veto known, Island and Plains open (risk 9% → 85%) | holds | casts |
| no Plains: the Veto can't be paid | casts | casts |
| a Veto that costs three, two open | casts | casts |
| the Veto not known | casts | casts |
| a creature spell | casts | casts |

## Games

| measurement | result |
|---|---|
| head to head, `boteval strength --current heuristic --baseline heuristic-without:ReadKnownCounters`, tables `dimir-ninjas, azorius-counters, blc-peace-offering, lcc-explorers-of-the-deep` and `dimir-ninjas, azorius-counters, otc-quick-draw, selesnya-tokens`, seeds 16000000–015, both seatings, turn budget 40 | 31 / 62 decided, 50.0% (Wilson 37.9–62.1), Elo +0. Pairs: 0 won by the same policy in both seatings, 31 split, 1 drawn (seed 16000011 on the second table, both seatings stopped at turn 10) |
| all-on arena, the first table, seeds 16020000–015, decision log `all` | a known counter in an opponent's hand in 5 of 16 games (An Offer You Can't Refuse, Arcane Denial, Counterspell, Dispel). The rule fired in 2 of them: seed 16020007 turn 7 cast a bait before Austere Command and before Ruinous Intrusion at 85–86%, and seed 16020010 turn 9 cast Ms. Bumbleflower as bait before Spine of Ish Sah at 85% |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 4 / 1, 7 split; the same 24 games as develop `c34b051fa` |
| strength suite | 2700 / 2906, 0 new misses, as on develop |

## What the games can't show

A known counter with mana to cast it is rare, and rarer still at a
noncreature key spell, so the head to head is noise, as #8425 expected
("a gap in what the rule reads, not yet a measured loss"). The change is kept
because it removes a clearly wrong read with no regression. Still open: the
optional protocol stamp for what a counter can target (noncreature, creature,
instant or sorcery). With that stamp, a known Counterspell or Arcane Denial
could hold a creature spell too.
