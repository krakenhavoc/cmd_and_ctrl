---
title: "Choose a random color"
date: 2026-12-03
issues: [6479]
---
**Choose a random color** (S82 gap7 f090, #6479) — `Game.ChooseRandomColorForEffect(player, source)` draws W, U, B, R or G from the keyed pick stream and stores it as the permanent's chosen colour (`Card.ChosenColor`), so `ProducedChosenColor()` reads it and a restore replays it. **Cards:** Gem Bazaar (Full).
