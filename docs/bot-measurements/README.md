# Bot measurements

One file per measured change, named `<issue>-<slug>.md`: what changed, the
config switch, the table of games (decks, seeds, count, result with its Wilson
interval), the strength-suite count before and after, and why it was kept or
dropped. Say what the games cannot show.

Earlier measurements are the sections of [`../bot-testing.md`](../bot-testing.md).
Don't add to the end of that file: every branch that does conflicts with the
others (#7515).
