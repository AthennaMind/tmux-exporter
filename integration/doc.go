// Package integration runs the exporter against a real tmux server.
//
// The tests sit behind the integration build tag, so go test ./... skips
// them. Run them with:
//
//	make test-integration
//
// TMUX_BINARY picks the tmux under test. TMUX_EXPECTED_VERSION makes the
// tests check that the server reports this version. CI sets both, once
// per tmux release. scripts/build-tmux.sh builds any release from source.
package integration
