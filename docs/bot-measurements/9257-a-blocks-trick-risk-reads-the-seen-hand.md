# A block's trick risk reads the cards it has seen in the attacker's hand (#9257, S75)

`Config.BlockTrickReadsSeenHand` (`heuristic/block_seen_trick.go`; the bot
page is [7235-a-block-that-costs-nothing-is-taken.md](../bot/7235-a-block-that-costs-nothing-is-taken.md)).
It made no difference in games. It fixes a price that was plainly wrong when
the bot has been shown the attacker's hand.

## The change

`trickRisk` (#6797) priced a pump on the attacker from the board and the hand
count only. With the switch on, the attacker's controller's hand is read as
the bot's seat sees it (`KnownByYou`; the view keeps no other card of an
opponent's hand), as `counter_known.go` reads a seen counterspell (ADR 0247 §3):

- A known instant-speed pump that the controller's open mana pays for widens
  the window from 1 point of toughness to the pump's power, at
  `counterKnownShare` (0.85) instead of `BlockTrickShare` (0.25). A free
  survivor's block (#7235) is not spared it.
- A hand known whole, with no instant-speed card castable, carries no risk.
- Otherwise the board's guess stands.

| test | result |
|---|---|
| `TestBlockReadsASeenGiantGrowth` | A 3/3 attacks a bot at 40 with a 2/5 home, and the bot has seen a Giant Growth in that hand with a Forest open. It stays home. Off, it makes the free block into the 6/6. |
| `TestBlockIgnoresAnUncastableOrUnseenPump` | The same Giant Growth with the Forest tapped, or unseen (even one the view wrongly names): it blocks both ways. |
| `TestBlockKnowsAWholeHandHoldsNoTrick` | A prowess 2/4 against a 1/3, with the whole hand known (a sorcery and a creature): it blocks. Off, it stays home. With one card unseen it's the same both ways. |
| `TestSeenTrickReadsNoHiddenCard` | An unseen pump in hand carried with its name and purpose, ten named pumps in the library, and a pump seen in another seat's hand leave the board-only window unchanged. |

## Head to head

`boteval strength --baseline heuristic-without:BlockTrickReadsSeenHand
--seeds 48 --seed 1000`, the three curated tables, 48 deals × 2 seatings, on
develop `6c1a0b8d3`:

| table | games | on | off | draws | share | 95% CI | Elo |
|---|---:|---:|---:|---:|---:|---|---:|
| mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats | 96 | 48 | 48 | 0 | 50.0% | 40.2–59.8 | +0 |
| mono-green-stompy, mono-white-weenie, boros-voltron, wubrg-dragons | 96 | 48 | 48 | 0 | 50.0% | 40.2–59.8 | +0 |
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 96 | 47 | 47 | 2 | 50.0% | 40.1–59.9 | +0 |
| all | 288 | 143 | 143 | 2 | 50.0% | 44.2–55.8 | +0 (−40 to +40) |

Deals the same policy won in both seatings: 0 on, 0 off; 143 split, 1 with a
draw (both games of that deal ran to the turn budget). Every deck won the same
number of games for each side.

**How often the window comes up.** An instrumented build (not committed)
counted the trick-risk reads over 48 curated games (seeds 1000–1007): 1,278
on the board's guess, 30 against a hand known whole with nothing castable,
and 0 against a seen pump. On these tables the bot rarely knows a card in
an opponent's hand, and none of the 30 moved a block, so the switch didn't
change a game.

## Against the pin and the suite

`boteval strength --seeds 4` against the pin (`7f9090ce8b6f`), on this branch
and on develop `6c1a0b8d3`: the same 24 games, each with the same winner on
the same turn (14 of 24, 58.3%, 95% CI 38.8–75.5, on both). The strength
suite is 2769 of 2960 with the switch on and with it off, with 0 new misses.

## Verdict

On. It's neutral in games, because the arena hardly ever shows the bot an
opponent's hand. It fixes a block that walks into a pump the bot has been
shown, and it drops a guess the bot's own knowledge rules out. The other
plays that ignore a seen card (attacks into a seen fog or removal, the shield
hold, casts into a seen wipe) are #9262. An opponent's revealed library top
and its castable face-up exile are #9263, which needs an owner call.
