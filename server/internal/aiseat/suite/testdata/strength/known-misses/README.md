# Known misses, one file per position

Add a strength-suite position that today's heuristic misses here, as
`<position id>.txt`: its area, then what the miss is and which issue owns it.
Delete the file in the change that makes the position pass.

These were once lines in one `known-misses.txt`, which every bot branch edited
(#7514). If your branch still edits that file, merge `develop` and run
`scripts/move-known-misses.py --from HEAD` before you commit the merge.
