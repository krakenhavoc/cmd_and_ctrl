---
title: "An additional cost paid with cards from outside the game, named by artist"
date: 2026-12-10
issues: [6479]
---
**An additional cost paid with cards from outside the game, named by artist** (S82 GAP12, #6479, CR 400.11c, 601.2h, 607.2a, 607.2q, [ADR 0198](decisions/0198-outside-the-game-is-the-card-database-without-a-sideboard.md) amendment of 2026-12-10) — `game.ExileCost.From` takes `ZoneOutside` (the caster's own container), with the set rule `SameArtist` / `DistinctNames` as data (`ExileCost.SetRuleMet`, `Game.ExileCostSetPickForEffect`), built with `effects.ExileFromOutsideCost`; the picks ride `exile_ids` and move to exile at cast, linked to the permanent. A deck with no sideboard names the cards with the `outside_cost_name` action (artist prompt, then a collection pick minting each card as its printing by that artist, `deck.Collection.PrintingByArtist`). Card: Greatest Show in the Multiverse (Full).
