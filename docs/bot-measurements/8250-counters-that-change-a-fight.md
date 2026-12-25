# Counters that change a fight (#8250, S75)

`Config.PriceLastingPumps` (`lasting_pump.go`, one call in `target_purpose.go`; off =
`heuristic-without:PriceLastingPumps`). On in `DefaultConfig`, off in
`BaselineConfig`. [What it does](../bot/8250-counters-that-change-a-fight.md).

**What changes.** Gift of the Viper's target entry declares its +1/+1, reach and
deathtouch counters. With the switch, a pick on the bot's own creature is worth what
they change in its fight once blocks are declared, or the save against a spell on the
stack. Declaring them alone does not make the bot cast the card.

**The windows.** Rebuilt from the issue: the audit's decks are not in the tree, so its
two games were not replayed. `aiseat/gift_of_the_viper_bot_test.go` plays both fights
on the engine.

| window | switch off | switch on |
|---|---|---|
| 11900203: Goreclaw 7/6 attacks, a 6/6 with protection from red and blue blocks | passes; Goreclaw dies | casts it on Goreclaw (+7.54), which lives and kills the blocker |
| 11900403: the bot's 4/4 blocks a 5/5 with lifelink | passes; the 4/4 dies for nothing | casts it on the 4/4 (+5.81), which trades |

**Games.** No curated deck holds the card, so the runs deal `counters-battle`
(`botarena/counters_deck.go`), BattleDeck in red and green with eight Gifts of the
Viper. Seeds, tables and the rule were fixed before the first game: drop it if the
interval of the head to head lies below 50%, if the suite loses a position, or if a
logged cast is outside the declare-blockers step with no spell to answer, or helps an
opponent's creature.

| run | games | branch wins | share (95% CI) | Elo | pairs same / split |
|---|---:|---:|---|---:|---|
| `boteval strength`, `counters-battle` in all four chairs, `heuristic` vs `heuristic-without:PriceLastingPumps`, seeds 8250000–039, both seatings, lockstep, turn budget 40 | 80 | 59 | 73.8% (63.2–82.1%) | +179 | 25 (22/3) / 15 |
| `boteval arena`, the same deck, two chairs each, `--rotate`, seeds 8250500–523, lockstep, turn budget 40, every decision logged | 24 | 19 | 79.2% (59.5–90.8%) | | |

**How often it acted.** In the 24 logged games the switched-off chairs cast the card 0
times in 10,266 offers, and the switched-on chairs 85 times in 6,614. Every cast was on
the bot's own creature.

- 75 came after blocks with nothing on the stack. In 67 an opposing creature in that
  fight died: 31 times the bot's creature lived, 36 times it was a trade. One finished a
  player with an unblocked Wurm. One lost its target to a Lightning Bolt in response.
  In 6 the seat made no decision after that combat, so the log does not show the result.
- 10 answered a Lightning Bolt. The creature lived in 6; in the other 4 it was gone by
  the end of the combat or turn, as when a second Bolt followed.

**Strength suite.** 2644 of 2856 with the switch on and with it off, and no choice
differs: no frozen view has a lasting pump on the wire.

**What the games cannot show.** `counters-battle` has eight copies in 65 cards, and the
switched-off side holds them as dead cards, so +179 is the price of never casting an
eighth of the deck. A Commander deck with one copy will gain far less. The creatures
are vanilla, apart from flying and trample, so first strike, indestructible and
protection are held by unit tests only.

Kept: it fixes the issue's windows, it acts, and it wins the head to head.
