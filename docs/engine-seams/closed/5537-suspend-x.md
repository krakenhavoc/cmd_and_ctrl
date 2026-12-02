---
title: "Suspend X"
date: 2026-12-01
issues: [5537]
---
**Suspend X** (#5537, CR 702.62a, CR 107.3d) — "Suspend X—{X}{3}{U}. X can't be 0." `effects.SuspendX(cost)` declares a suspend offer with `SpecialAction.CountersFromX` (Counters 0, label `game.SuspendXLabel`). `SpecialActionDemandsX` is now true for it as well as for an `{X}` turn-face-up cost, so the special action takes `SpecialActionParams.XValue` (wire `x_value`) for it, pays the X in the cost's `{X}` through the activation helper, and `suspendLocked` exiles the card with X time counters. `game.SpecialActionXFloor` is 1 for it ("X can't be 0"): `PerformSpecialAction` refuses a smaller X, `SpecialActionXCeilingForEffect` searches from it, the legal-move enumerator offers the largest affordable X with the X open from the floor (none when only X = 0 is payable), and the view's special-action row carries `x_min` beside `demands_x` / `x_max` so the client's X picker holds X at or above it (the picker opens from a hand card too). A suspend with a fixed N still refuses an X. Catalog data only; nothing new is snapshotted. **Cards:** Aeon Chronicler — Full.
