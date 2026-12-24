# Instant-speed interaction (#6596, S75)

Round 3's instant-speed pass. All runs: develop `ad5fc7925`, the dump
from `work/s82-cards` with its 35 `reversible_card` printings flattened,
2026-12-14 UTC.

**The finding.** 30 all-heuristic games with decision logs, `boteval
arena --seats heuristic ×4 --rotate --lockstep --block-grace 0`, 10 on
each curated table (seeds 9100–9109, 9200–9209, 9300–9309). Counted from
the Layer B windows: an applied cast of an instant from hand whose every
pick is an opposing creature and whose purpose declares `remove`, damage
or an exile.

| | develop | `HoldInstantRemoval` on |
|---|---:|---:|
| instant creature removal cast | 157 | 125 |
| in the bot's own first main phase, empty stack | 87 | 45 |
| on an opponent's turn | 18 (11.5%, 7.4–17.4) | 42 (33.6%, 25.9–42.3) |
| of those, in response to something on the stack | 4 | 36 |
| of those, in an end step with an empty stack | 4 | 6 |

Fact or Fiction was offered in 64 windows and Teferi's Protection in 31
on develop, every one of them on the bot's own turn; with the hold the
counts are 52 and 74, still all on its own turn. Fact or Fiction prices
1.20 (no declared draw), below every development cast, so the seat taps
out around it. The hold does not change that.

**`HoldInstantRemoval` (kept).** The rule is in
[bot.md](../bot.md#instant-removal-waits-for-an-opponents-turn-6596-s75).
In each of the 45 own-main-phase casts that remain, removing the pick
gains `cant_block.go`'s swing more than `PassThreshold`: the hold lets
removal that opens the attack go. A first version released the hold whenever the pick
could block any creature of the bot's; that kept 62 of them, because
nearly every untapped creature can block something.

| Measure | Games | Result |
|---|---:|---|
| head to head against `heuristic-noholdremoval`, seeds 1000–1023 | 144 | 75 / 68, 52.4% (44.3–60.5), Elo +17; one stall |
| the same, seeds 2000–2023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 |
| both batches | 288 | 148 / 139, 51.6% (45.8–57.3) |
| against `heuristic-pinned` (`7f9090ce8`), seeds 1000–1023 | 144 | 83 / 61, 57.6% (49.5–65.4), Elo +53 |
| develop alone against the pin, the same deals | 144 | 72 / 72, 50.0% (41.9–58.1); deal pairs won both ways 11 and 11, against 18 and 7 with the hold |

The stall (seeds 1000–1023, table C, seed 1023, the current side in
chairs 0 and 2) replays in `boteval arena --seats
heuristic,heuristic-noholdremoval,heuristic,heuristic-noholdremoval
--seed 1020 --games 4 --rotate --lockstep`: at turn 12's end step a
seat's Layer A pass is not applied while the other live seat's "Crew 2:
stop here" choice is pending. No removal decision is involved. The
strength suite is unchanged: 226 of 243, the pin 202, no new miss.
`heuristic-noholdremoval` seats today's heuristic without the hold.
Reports and decision logs stayed on the cloud machine.
