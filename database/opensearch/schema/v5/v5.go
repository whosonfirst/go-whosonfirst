// Package v5 embeds the opt-in Spelunker schema for graph and temporal queries.
// Use it with document.PrepareSpelunkerV5Document. Mapping metadata describes
// intended capabilities, not whether existing documents have been backfilled.
package v5

import "embed"

// FS contains the index creation payload and index settings.
//
//go:embed *.json
var FS embed.FS
