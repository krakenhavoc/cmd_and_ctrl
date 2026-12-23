# Mana held up for an instant (#6596, S75)

Round 4's pass on planning mana across the turn cycle: `Config.HoldUpMana`
and `Config.PriceShieldSaves`, described in
[bot.md](../bot.md#mana-held-up-for-an-instant-6596-s75). All runs: develop
`43f689f79`, the dump from `work/s82-cards` with its 35 `reversible_card`
printings flattened, 2026-12-15 UTC. `heuristic-noholdup` is today's
heuristic with both off.

**Where the cards are cast.** The same 30 all-heuristic games with
decision logs, `boteval arena --rotate --lockstep --block-grace 0`, 10 on
each curated table (seeds 9100–9109, 9200–9209, 9300–9309), once with
four `heuristic` seats and once with four `heuristic-noholdup`. Windows
are those offering the cast; casts are applied ones.

| card | windows offered, own turn / opponents' | casts with `heuristic` | windows, `heuristic-noholdup` | casts with `heuristic-noholdup` |
|---|---|---|---|---|
| Teferi's Protection | 102 / 64 | 1, an opponent's declare-blockers step against lethal trample damage | 61 / 0 | 2, in its own first main phase with nothing to save |
| Flawless Maneuver | 174 / 68 | 2, each in response to removal on the stack | 24 / 0 | 3, in its own first main phase with nothing to save |
| Fact or Fiction | 62 / 0 | 1, own main phase | 101 / 3 | 2, own main phase |
| Pull from Tomorrow | 114 / 4 | 7 | 111 / 4 | 7 |
| Counterspell, Mana Drain | 124 / 13 | 11, all on an opponent's turn | 145 / 15 | 11, two on its own turn |

The main phase held mana up 14 times in the 30 games: 10 for Teferi's
Protection, at 3 to 7 life against an opponent who could attack for that
much, and 4 for An Offer You Can't Refuse's one mana beside the cast the
window made anyway. Each run had one stall, seed 9308 on table C, in both
builds: the known lockstep stall where a seat's Layer A pass is not
applied while another seat's "Crew 2: stop here" choice is pending (see
[Instant-speed interaction](6596-instant-speed-interaction.md)). One
such window is in the strength suite, gated:
`shield-lethal-d1668c55-1362-s0`, Teferi's Protection at seven life
against Goreclaw and Wolfbriar Elemental trampling past two chump
blockers (the pin passes). The judged position `judged-ea33c0b2-659-s3`
(the free Flawless Maneuver fired at sorcery speed) now passes.

Fact or Fiction is still cast in few of the games it is offered in (#6593):
its four mana are held only beside a counterspell, as the reserve for
both, and a draw alone is worth the same at the end step as now, so the
plan keeps choosing the development that outprices it.

| Measure | Games | Result |
|---|---:|---|
| head to head against `heuristic-noholdup`, seeds 1000–1023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5; deal pairs won both ways 2 and 3, 67 split |
| the same, seeds 2000–2023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5; pairs 3 and 2, 67 split |
| both batches | 288 | 144 / 144, 50.0% (44.3–55.7) |
| `HoldUpMana` alone (against today's heuristic with only it off), seeds 1000–1023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0; pairs 2 and 2 |
| against `heuristic-pinned` (`7f9090ce8`), seeds 1000–1023 | 144 | 81 / 63, 56.2% (48.1–64.1), Elo +44; pairs 15 and 6 |
| develop alone against the pin, the same deals | 144 | 80 / 64, 55.6% (47.4–63.4), Elo +39; pairs 15 and 7 |

Intervals are Wilson 95% over decided games; no head-to-head run stalled.
The games cannot tell the change from noise, where #6596's flat
`KeepAnswerBar` measured Elo −14 on the first batch's deals: the reserve
is weighed against what it costs, so it rarely holds, and a shield decides
a game only when a wipe or a lethal attack comes while it is held. It is
kept for the decisions it fixes: a shield is no longer cast for nothing,
and it is cast against a lethal attack. The strength suite is 277 of 310,
the pin 214.
