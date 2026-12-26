# Outs to a wipe in hand (#8588, S75)

`Config.WipeOutsCountHand` (`wipe_outs.go`; off =
`heuristic-without:WipeOutsCountHand`) is [ADR 0247 amendment 2](../decisions/0247-draw-aware-evaluation.md#amendment-2-2026-12-26-8588-outs-in-hand),
#8474 piece 3. It is on in `DefaultConfig` and off in `BaselineConfig`. The
field is in `config_lands.go`, after `WipeReserveCountsOuts`, and it needs
that switch.

**What changes.** #8470 scaled #6658's wipe reserve by the chance the next two
draws hold another wipe. A second wipe already in hand, or a tutor in hand that
can find any card, did not count. Now a sweep's cast pays none of the reserve
when another card in the bot's own hand is one of its deck's wipes, or a tutor
for any card (`game.Purpose.TutorsAnyCard`, carried as
`aiseat.DeckCard.TutorsAnyCard`) while the own-library model still holds a
wipe. A tutor whose search names a card type (Mystical, Worldly, Enlightened
Tutor) is not an out.

Nothing about another seat is read. The fairness tests are
`aiseat/own_deck_test.go` (`TestOwnDeckOfMarksTheSeatsAnyCardTutors`) and
`heuristic/wipe_outs_hand_internal_test.go`
(`TestWipeHandOutsReadNothingOfAnotherSeat`). In that test, an opponent's
wipes and tutors in its hand, its library, its graveyard and exile, another
owner's Wrath in the bot's hand, and a list told for another seat all leave
the reserve whole.

**In a window.** #6658's judged window `judged-d33b07ff-591-s1` is a turn-3
Day of Judgment on a 1/1 and a 3/2 at 40 life, against full hands, with two
wipes left in the library (`TestWipeHandOutsOnTheTurnThreeDayOfJudgment`):

| also in hand | switch | decision |
|---|---|---|
| a second wipe | on | Cast Day of Judgment |
| Demonic Tutor | on | Cast Day of Judgment |
| a tutor for a card type | on | Pass priority |
| a second wipe | off | Pass priority |
| Demonic Tutor | off | Pass priority |

With a second wipe in hand, the bot used to hold the first for a board worth
wiping as if it were the deck's last. Now it spends one.

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:WipeOutsCountHand --no-suite --tables
"mono-red-aggro,simic-ramp,esper-control,mono-black-aristocrats" --seeds 96`,
on develop `46216f990` (roll-up 121) plus this change. That is curated table 1,
the one table that seats both esper-control (Wrath of God, Damnation, Day of
Judgment, and Diabolic Tutor) and mono-black-aristocrats (two wipes, plus Demonic
and Diabolic Tutor). The games are lockstep, with rotation, a turn budget of
60 and each deal played in both seatings, using the flattened `work/s82-cards`
dump (35 `reversible_card` printings flattened, art-series rows dropped).

| table | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---:|---:|---|---|---|---:|
| curated table 1, seeds 1000–1095 | 192 | 95 | 49.5% (42.5–56.5) | −4 (−53 to +45) | 1 (baseline 1) / 95 / 0 | 0 |

By deck, the wins with the switch on against off were: esper-control 27 / 29,
mono-black-aristocrats 19 / 18, mono-red-aggro 18 / 17 and simic-ramp 31 / 33.
Mean turns of a win were 11.3 against 11.4. Only one deal's result moved.

**Against the pin.** `boteval strength --seeds 4` (24 games and the suite)
against `heuristic-pinned` at `7f9090ce8b6f`. Develop `46216f990` and this
branch gave the same 24 games, with the same winner on the same turn: 14 of 24
(58.3%, 38.8–75.5%), Elo +58 (−79 to +196), pairs 4 (3/1) and 8 split, 0
stalls. The suite scored 2742 / 2938 on both, with 0 new misses. The suite's
positions are views with no decklist told, so the switch has nothing to read
there.

**Kept** because it is neutral in games and fixes a price that was plainly
wrong: a wipe cast with a second one in hand was charged as if it were the
deck's last.
