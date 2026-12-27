# Chalice of the Void counters its own side too (#9047)

Chalice of the Void counters each spell, whoever casts it, whose mana value
is the number of charge counters on it. In judged111's seed 11110201, round
12, the bot had its own Chalice on one counter and cast Wayfarer's Bauble
into it. The view said only "Counter that spell".

The row now declares `counters_mana_value: source_charge_counters`, and a
card says `cant_be_countered` when the bot's cast of it couldn't be. With
`Config.ReadsManaValueCounters` (`chalice_counters.go`):

- A cast whose mana value is the count is declined, whoever controls the
  Chalice. An X spell counts the X it is cast for, a face-down spell has mana
  value 0, and a commander's tax is not counted. A spell that can't be
  countered is cast as before. The lethal search leaves out a countered
  spell.
- A Chalice cast for X costs a card (`Weights.Hand`) for each other card of
  the bot's own, in hand or in the command zone, that it would counter. A
  card with X in its cost can be cast for another X, so it is not charged.

The bot casts a Chalice only for the X the move list offers, which is the
largest it can pay. Banefire's own condition and Cavern of Souls' mana are
not known before the cast, so such a spell is read as counterable. A free
cast offered by an effect that is resolving (a cascade) is not read.

`BaselineConfig()` turns it off; `heuristic-without:ReadsManaValueCounters`
seats today's heuristic without it.
