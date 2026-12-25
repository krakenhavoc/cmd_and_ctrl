# Counters a face-down card turns up with, and marks that remove nothing (#7635, S75)

A face-down cast is priced as the card it is, on the reading that it will be
turned up. Hooded Hydra is a printed 0/0 that turns up with five +1/+1
counters, so its face-down cast was worth less than a vanilla creature's. The
server now sends those counters in `turned_face_up.entry_counters`, read off the
catalog's own replacement, and the offer's `turn_up_cost`. With
`Config.PriceTurnedUpCounters` (`face_down_counters.go`), the body counts them
when the bot's mana sources and at most two lands in hand reach that cost, and is
a 2/2 otherwise. Colours are not checked, and a card that turns creatures up for
free (Kaust, Eyes of the Glade) is not read.

A pick of an opponent's permanent that declares nothing is priced as removal.
Bounty Board's bounty counter removes nothing, and the bot paid its last two
mana for one over a creature. Rows that only put such a counter on a creature now
declare a `lasting` direction. With `Config.PriceLastingMarks`
(`lasting_marks.go`), a harm at an opponent's permanent is worth a little
(`OwnPermanentTarget`), a harm at the bot's own or a benefit at an opponent's
costs that, and a benefit at the bot's own keeps its price. `BaselineConfig()`
turns both off, `heuristic-without:PriceTurnedUpCounters` and
`heuristic-without:PriceLastingMarks` in the arena.
[Measurement](../bot-measurements/7635-turned-up-counters-and-marks.md).
