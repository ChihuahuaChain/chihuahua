# third_party

`cometbft` is CometBFT v0.39.4 with the median time change of v0.38.27 and
v0.40.1 backported (`state/state.go`, `state/validation.go`,
`types/time/time.go` and their tests), because the v0.39 line has no release
that contains it. Docs, CI files and the end-to-end suites that the node does not
need are left out.

Drop this copy when moving to a CometBFT release that contains the change.
