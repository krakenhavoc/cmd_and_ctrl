# Counters and Aetherize in four-player games (#3615, S75)

A fourth baseline-and-diagnose pass on the curated decks, aimed at the
interaction the first three left alone: counters, wipes, removal
targets, blocks. The dump and the three tables are the second pass's.
All runs: develop `547c20f12`, four seats, `--rotate --lockstep`, turn
budget 60, 2026-12-13 UTC. No game stalled, drew or hit the turn
budget.

Baseline and the branch, all four seats `heuristic`, seeds 1000–1047 on
each table (144 games, 48 seat-games per deck):

| Deck | Wins before | Wins after |
|---|---|---|
| mono-red-aggro | 21, 43.8% (30.7–57.7) | 19, 39.6% (27.0–53.7) |
| simic-ramp | 10, 20.8% (11.7–34.3) | 8, 16.7% (8.7–29.6) |
| esper-control | 8, 16.7% (8.7–29.6) | 11, 22.9% (13.3–36.5) |
| mono-black-aristocrats | 9, 18.8% (10.2–31.9) | 10, 20.8% (11.7–34.3) |
| mono-green-stompy | 6, 12.5% (5.9–24.7) | 6, 12.5% (5.9–24.7) |
| mono-white-weenie | 17, 35.4% (23.4–49.6) | 17, 35.4% (23.4–49.6) |
| boros-voltron | 18, 37.5% (25.2–51.6) | 18, 37.5% (25.2–51.6) |
| wubrg-dragons | 7, 14.6% (7.2–27.2) | 7, 14.6% (7.2–27.2) |
| mono-blue-artifacts | 6, 12.5% (5.9–24.7) | 3, 6.3% (2.1–16.8) |
| izzet-spellslinger | 10, 20.8% (11.7–34.3) | 15, 31.3% (19.9–45.3) |
| orzhov-aristocrats | 21, 43.8% (30.7–57.7) | 25, 52.1% (38.3–65.5) |
| gruul-counters | 11, 22.9% (13.3–36.5) | 5, 10.4% (4.5–22.2) |
| all | 144 of 576 | 144 of 576 |

With every seat on one policy the deck win rates move only against each
other, so the table measures the decks, not the policy. The baseline is
the third pass's final run game for game. The other numbers: mean turns
10.96 and 11.17, stranded own turns 108 of 5330 (2.0%) and 112 of 5391
(2.1%), idle own turns 16.9% and 17.2%, missed land drops on turns 2–4
189 of 1728 both times, 0.28 mulligans per keep, plan misses 99 of 1568
and 91 of 1542.

Decision logs of 12 baseline games (seeds 1000–1003 on each table) and
the baseline's Cards section were read for the costliest repeated
mistakes:

1. **Counters for a third seat.** Every opponent's spell on the stack
   was worth the flat `CounterValue`. Of the 10 counters cast at an
   opponent's spell in the logs, 4 countered a spell whose every target
   belonged to a third seat (Mana Drain on an Anguished Unmaking at
   another opponent's creature, Negate and An Offer You Can't Refuse on
   a Despark at one, Fierce Guardianship on a Naturalize at one), and 1
   was Counterspell on that same Unmaking while the bot's own Mana Drain
   was still on the stack. `PriceCounterRelevance`
   (`counter_relevance.go`, kept).
2. **Aetherize as a wipe.** Aetherize was declared as a partial bounce
   of every opposing creature, so it priced at +15 in the bot's own main
   phase, where nothing attacks and it returns nothing. The baseline
   cast it 30 times in 144 games; the one cast in the logs was in its
   caster's precombat main phase with no creature attacking. A new sweep
   class, `attacking_creatures`, and `PriceAttackerSweeps` (kept).
3. **Checked and left alone.** Of the 46 "chump to survive" blocks in
   the logs, 38 were made at 2 to 15 life and 8 at 17 to 35, where the
   attack in front of the bot was big enough to bring it under
   `BlockChumpLife`; the trades were mostly Humans and Goblins blocked
   by bigger creatures. The seven wipes hit 2 to 21 opposing creatures
   and at most one of the bot's own, though
   esper-control cast Damnation four times on turns 5 and 6 into one
   creature per opponent. Instant-speed removal is cast in the bot's own
   main phase ("wait for the main phase"), and Fact or Fiction was
   offered only in the bot's own turn, priced at +1.2 and cast in 2 of
   10 games: the bot spends its mana in its own turn and has none left
   in the opponents' turns. That is the "hold up interaction" lead, too
   big for this pass.

Head to head, the change against the same build with it off, two seats
each, in both seat orders (`on,off,on,off` and `off,on,off,on`), so each
policy plays every deck in every chair. One seat order alone binds each
policy to two of the four decks and measures the decks: the Aetherize
change's first order went 118 to 74 on mono-red-aggro and
orzhov-aristocrats, and 82 to 110 the other way round.

| Change | Tables, seeds | Games | Wins on / off (of seat-games) | Direct measure, on / off |
|---|---|---:|---|---|
| `PriceCounterRelevance` (kept) | A, B, C; 2000–2047, both orders | 288 | 144 / 144 of 576: 25.0% (21.6–28.7) each | counters cast 101 vs 109; in the 12 logged games (seeds 1000–1003, all four seats on one build): counters at a spell already countered or aimed only at a third seat 0 of 9 vs 5 of 10 |
| `PriceAttackerSweeps` (kept) | A, C; 2000–2047 and 3000–3047, both orders | 384 | 200 / 184 of 768: 26.0% (23.1–29.3) vs 24.0% (21.1–27.1) | Aetherize cast 22 times vs 72; the three Aetherize decks won 73 vs 66 |

Neither change moves the win rate beyond noise. Both are kept on the bar
the earlier passes used: each removes waste you can measure at no
measurable cost. `heuristic-nocounterrelevance` and
`heuristic-noattackersweeps` seat today's heuristic with one of them
off. Reports and decision logs stayed on the cloud machine.
