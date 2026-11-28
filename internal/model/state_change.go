package model

import "time"

// StateChangeSource explains what wrote a state-history row.
type StateChangeSource string

const (
	// StateSourceManual is a direct PATCH of the application state.
	StateSourceManual StateChangeSource = "manual"
	// StateSourceEvent is a transition caused by creating a timeline event.
	StateSourceEvent StateChangeSource = "event"
	// StateSourceScan is the automatic ghosting performed by a scan.
	StateSourceScan StateChangeSource = "scan"
	// StateSourceMerge is a state adopted from an absorbed offer.
	StateSourceMerge StateChangeSource = "merge"
	// StateSourceMigration is the labelled reconciliation row written by the
	// one-time history backfill.
	StateSourceMigration StateChangeSource = "migration"
)

// Valid reports whether s is a known state-change source.
func (s StateChangeSource) Valid() bool {
	switch s {
	case StateSourceManual, StateSourceEvent, StateSourceScan, StateSourceMerge, StateSourceMigration:
		return true
	}
	return false
}

// StateChange is one append-only application-state transition.
type StateChange struct {
	ID         int64
	OfferID    int64
	From       ApplicationState
	To         ApplicationState
	OccurredAt time.Time // when the transition took effect
	RecordedAt time.Time // when the application wrote the row
	Source     StateChangeSource
	EventID    *int64
}
