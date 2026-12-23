# Draw instants in the end step (#6593, S75)

`Config.HoldDrawsForEndStep` ([bot.md](../bot.md#draw-instants-in-the-end-step-before-the-bots-turn-6593-s75))
casts a draw instant in the end step before the bot's turn. All runs are
on develop `45c7c1bab`, 2026-12-15 UTC, with curated decks dealt from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
Intervals are Wilson 95% over decided games.

**Where the cards are cast.** The issue's 30 games (`boteval arena
--rotate --lockstep --block-grace 0`, four `heuristic` seats, seeds
9100–9109, 9200–9209, 9300–9309, decision logs), once on develop and once
with the change. No stalls in either.

| card | develop: windows own / opponents', games cast in | with the change: windows own / opponents', games cast in, where |
|---|---|---|
| Fact or Fiction | 161 / 0, 3 of 6, all own main phase | 221 / 16, 5 of 7, all own main phase |
| Pull from Tomorrow | 109 / 13, 4 of 6, all own main phase | 96 / 52, 1 of 4, the end step before its turn |
| Sphinx's Revelation | not offered | 26 / 13, 1 of 1, the end step before its turn |
| Counterspell, Mana Drain | 105 / 9, 9 casts, all on opponents' turns | 115 / 15, 13 casts, all on opponents' turns |

The change made 88 holds in those games (48 Pull from Tomorrow, 36
Sphinx's Revelation, 4 Fact or Fiction). In one game the held Pull from
Tomorrow (X=9) kept seven mana open: on the opponent's turn the bot cast
Path to Exile at Legion Warboss and Mana Drain at Strike It Rich, then
Pull from Tomorrow for X=5 in the end step before its turn. Fact or
Fiction's held mana went to Mana Drain the same way. Fact or Fiction is
still cast mostly in the main phase, as one member of a plan with mana
left after it (ADR 0136 §5) or with two mana or more to spare. The games
where Pull from Tomorrow was not cast are ones where a wipe, Elspeth or
Avenger of Zendikar took the mana at sorcery speed.

Flash creatures (Archivist of Oghma, Cathar Commando) are cast in the
bot's own main phase in both builds. Holding one for the end step gives
up blocking on the opponents' turns, so they are left alone.
Counterspells already wait for an opponent's spell.

**Games** (`boteval strength`: two chairs of each policy, every deal in
both seatings, rotated, lockstep, the same seeded deals for both sides;
no stalls):

| measure | seeds | games | result | deal pairs won both ways (this / other) |
|---|---|---:|---|---|
| head to head against `heuristic-noeotdraws` | 1000–1023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5 | 0 / 1, 71 split |
| the same | 2000–2023 | 144 | 71 / 73, 49.3% (41.3–57.4), Elo −5 | 0 / 1, 71 split |
| both batches | | 288 | 142 / 146, 49.3% (43.6–55.1) | 0 / 2 |
| **against `heuristic-pinned`** | 1000–1023 | 144 | **80 / 64, 55.6% (47.4–63.4), Elo +39** | 16 / 8 |
| develop against the pin, same deals | 1000–1023 | 144 | 77 / 67, 53.5% (45.3–61.4), Elo +24 | 16 / 11 |

Replayed with decision logs, the first batch's one-sided deal (table A,
seed 1021) shows no end-step hold at all, so the change did not decide
it. The games cannot separate the change from noise.

**Strength suite:** 323 of 355 with the round-5 judged positions (develop `964a988ba` 322, the pin 222). One new gated position,
`eot-draw-18394f08-1200-s1`: seven untapped lands, the land drop made,
Absorb, An Offer You Can't Refuse and Force of Negation in hand, and
develop casts Pull from Tomorrow for X=5 in its main phase. The change
passes; develop and the pin miss it. No other position moved.

The cast itself is pinned by `eot-fof-4f3d07ed-1434-s2`, a gated position
from a logged game (2026-12-22): the end step before the bot's own turn,
four untapped lands, an empty stack and Fact or Fiction the only instant in
hand. Casting it is right, and passing wastes the mana.

The change also stops the spell floor lifting a draw counted on the
board: Pull from Tomorrow for X=0 (draws nothing, discards one) was
priced +0.10 and cast with two lands in the end step before the bot's
turn.
