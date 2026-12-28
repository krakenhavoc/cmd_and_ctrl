# An answer cast only for Bombardment's copy waits (#9299, S75)

2026-12-27/28 UTC, develop `61f5669da` plus the branch. Switch:
`Config.HoldCastFuel` (`heuristic/cast_fuel_hold.go`, in `config_timing.go`; off =
`heuristic-without:HoldCastFuel`). On in `DefaultConfig`, off in `BaselineConfig`.

Arcane Bombardment copies a graveyard card for the first instant or sorcery each
turn (#7895), and that copy was the whole price of an Aetherize with nothing
attacking. The bot now keeps such an instant for a later turn's trigger, as late as
the end step before its own turn. The rules are in
[the order page](../bot/the-order-rocks-first-then-draws-then-the-rest.md).

Holding puts the copy off by up to a turn cycle. Two limits on that were settled
before any run below: only an instant that answers something is held, and a copy
likely to help this turn (draws, tutors, Treasures or lands, with mana left to use
them) is taken now unless the opponents' creatures could take half the bot's life.

Card data: a partial dump (one printing of each arena deck's card, its tokens and
the basics), so these games may not replay move for move on a full one.

## On the engine

`aiseat/cast_fuel_game_test.go` plays the turns out. One Aetherize in hand,
Bombardment out, a graveyard of Hordeling Outburst:

| table | switch off | switch on |
|---|---|---|
| 2 seats, nobody attacks | own main phase | seat 1's end step, copy made |
| 4 seats, nobody attacks | own main phase | seat 3's end step, copy made |
| 4 seats, five 3/3s each | own main phase | seat 1's attack, copy made |

With draws in the graveyard on that last board, the bot with the switch off dies to
the three attacks, and with it on lives.

## Strength

| run | result |
|---|---|
| `strength --no-games`, on and off | 2772 / 2963 both; the same move and reason in every position |
| on against off, `izzet-spellslinger`, `otc-quick-draw`, `otc-desert-bloom`, `otc-most-wanted`, seeds 9299000-9299023, 48 games | 25 / 48, 52.1% (95% CI 38.3%-65.5%) |
| on against off, `izzet-spellslinger` twice with `golgari-reanimator`, `selesnya-tokens`, same seeds, 48 games | 24 / 48, 50.0% (36.4%-63.6%) |
| both | 49 / 96, 51.0% (41.2%-60.8%) |

**No strength difference shows, and these games could hardly show one.** In 47 of the
48 deals the two seatings ended alike, with the same chair winning on the same turn.
The other (9299001) went to the switch both ways. The tally files name revision
`e0d627b60`, a local commit since folded into this one; the measured code is the
committed code but for comments.

## How often it changes a move

`arena --lockstep --rotate --block-grace 0`, all four seats with the switch on, 24
games on each line-up (seeds 9299100-9299123 and 9299200-9299223). A logging build,
not committed, asked the same bot with the switch off at every window with such a
cast. It was checked first on the engine boards above, where it must fire.

| line-up | games | games with a Bombardment out | games where a move changed |
|---|---|---|---|
| first | 24 | 12 | 1 |
| second | 24 | 8 | 3 |

**The switch rarely matters: 4 games of 48.** It moved one card in each:

| card | first held | what became of it |
|---|---|---|
| Aetherize | own main phase, 29 life | cast into an attack ten turns later (+4.97), with the copy |
| Shock | own main phase, 24 life | shot a creature two turns later, with the copy |
| Shock | own second main phase, 16 life | last end step before its turn, with the copy, at 6 life |
| Lightning Strike | own main phase, 40 life | shot a creature later in the same phase, with the copy |

None was discarded or stranded. Of the holds that changed no move, one Lightning
Strike was discarded, with the bot at 2 life; the bot with the switch off chose the
same play there.

The second Shock shows the cost. Its copy was worth about 8 to 10 by the bot's own
price, and it came three turns later than it would have, while the bot fell from 16
life to 6. The kept Shock answered nothing in between.

## Not covered

- **The issue's own game, seed 2590204, was not replayed decision by decision.** The
  test boards are its position in small.
- A ritual's mana is not on the wire, so a graveyard of rituals is copied in an end
  step, where the mana is lost.
- Burn that could go to a player counts as an answer, so Shock and Lightning Strike
  wait as Aetherize does. That is where the cost above comes from.
- With two Aetherizes in hand the bot can cast both into one attack, though the first
  returns every attacker. It did so before this change as well, and that is left alone.
