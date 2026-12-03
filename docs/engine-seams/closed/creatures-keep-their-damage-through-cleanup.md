---
title: "Creatures keep their damage through cleanup"
date: 2026-12-03
issues: [6479]
---
**Creatures keep their damage through cleanup** (S82 gap7 f090 and f097, #6479) — `Spec.CreaturesKeepDamageThroughCleanup` declares "Damage isn't removed from creatures during cleanup steps" and `Spec.OpponentsCreaturesKeepDamageThroughCleanup` "Damage isn't removed from creatures your opponents control during cleanup steps". The CR 514.2 sweep (`cleanupDamageScopesLocked`, `keepsDamageBySomeoneElse`) reads the battlefield once and skips each creature a permanent with the static covers, judged through `CatalogAbilityKey` so a permanent that lost its abilities exempts nothing; a phased-out one has none (CR 702.26b). The kept damage is ordinary marked damage. **Cards:** Uthgardt Fury, Patient Zero, Case of the Market Melee (Full).
