# A mana sink and the stack (#6692, S75)

`Config.SinkWaitsForStack` is described in [bot.md](../bot.md) ("A mana sink
waits for the stack"). Found by #3615's round-9 pass on priority windows,
the 48 decision-logged games of [Held removal and the
stack](6691-held-removal-and-the-stack.md) (develop `800e46342`, seeds
12000–12409), 2026-12-17 UTC.

Re-deciding every logged window with an untargeted sink held while the stack
is not empty changes 14 decisions, each a sink turned into a pass: Mirror
Entity's {X} with the bot's own Wild Slash, Sword of Hearth and Home, Danitha
or Akroma's Will on the stack in the middle of a turn plan (4), Mirror Entity
and Polukranos's monstrosity in the bot's draw step in response to an
opponent's Smothering Tithe trigger (4), Bristly Bill's doubling with Bill's
own landfall counter still on the stack (4), Purphoros's pump after blocks
with a trigger on the stack (1), and one more Mirror Entity in the draw step.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-sinkonstack`, curated | 1000–1031 | 192 | 97 / 95, 50.5% (43.5–57.5), Elo +4 (−45 to +53) | 1 / 0, 95 split |
| `boteval strength` against the pin, curated, with this change and #6691 | 1000–1023 | 144 | 82 / 62, 56.9% (48.8–64.7), Elo +49 (−8 to +106) | 17 / 7 |

Both runs used develop `800e46342` with this change and #6691; the head to
head differs only in this switch. The games cannot tell it from noise: only
table B and C decks hold the sinks it touches. It is kept for the decisions it
fixes. The strength suite gains four `sink-on-stack-*` positions (gated):
today's heuristic passes all four and the pin one, and no other position
changes.
