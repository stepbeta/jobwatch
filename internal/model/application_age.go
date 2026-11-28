package model

import (
	"fmt"
	"time"
)

// AgeClock selects what an application-age rule measures.
type AgeClock string

const (
	// AgeClockState measures from the time the current state was entered.
	AgeClockState AgeClock = "state"
	// AgeClockActivity measures from the later of the state entry and the
	// last timeline event, so recent activity resets the clock.
	AgeClockActivity AgeClock = "activity"
)

// Valid reports whether c is a known age clock.
func (c AgeClock) Valid() bool {
	return c == AgeClockState || c == AgeClockActivity
}

// ApplicationAgeRule is the age warning configuration of one application
// state. A zero threshold disables that level.
type ApplicationAgeRule struct {
	State          ApplicationState
	Clock          AgeClock
	WarnAfterDays  int
	StaleAfterDays int
	UpdatedAt      time.Time
}

// Validate rejects negative thresholds, a warning beyond the stale
// threshold, and an unknown state or clock.
func (r ApplicationAgeRule) Validate() error {
	if !r.State.Valid() {
		return fmt.Errorf("unknown application state %q", r.State)
	}
	if !r.Clock.Valid() {
		return fmt.Errorf("invalid clock %q for state %q", r.Clock, r.State)
	}
	if r.WarnAfterDays < 0 || r.StaleAfterDays < 0 {
		return fmt.Errorf("age thresholds for state %q must not be negative", r.State)
	}
	if r.StaleAfterDays > 0 && r.WarnAfterDays > r.StaleAfterDays {
		return fmt.Errorf("warning threshold (%d) exceeds stale threshold (%d) for state %q",
			r.WarnAfterDays, r.StaleAfterDays, r.State)
	}
	return nil
}

// StalenessLevel is how overdue an application stage is.
type StalenessLevel string

const (
	StalenessOK    StalenessLevel = "ok"
	StalenessWarn  StalenessLevel = "warn"
	StalenessStale StalenessLevel = "stale"
)

// Staleness is the computed age of an application stage.
type Staleness struct {
	Level StalenessLevel
	Days  int
	Clock AgeClock
}

// TerminalApplicationState reports states that end the application. They
// are never reported stale, even if a rule row is enabled by mistake.
func TerminalApplicationState(s ApplicationState) bool {
	switch s {
	case AppAccepted, AppTurnedDown, AppNegative:
		return true
	}
	return false
}

// ComputeStaleness applies rule to an offer in state. stateChangedAt is the
// effective entry time of the current stage; lastEventAt is the latest
// event time (used by the activity clock). Age is a 24-hour duration in
// whole days. A missing or disabled rule, a terminal state and a missing
// anchor all report ok.
func ComputeStaleness(rule *ApplicationAgeRule, state ApplicationState, stateChangedAt, lastEventAt *time.Time, now time.Time) Staleness {
	out := Staleness{Level: StalenessOK}
	if rule == nil || TerminalApplicationState(state) {
		return out
	}
	out.Clock = rule.Clock
	if rule.WarnAfterDays == 0 && rule.StaleAfterDays == 0 {
		return out
	}
	anchor := stateChangedAt
	if rule.Clock == AgeClockActivity && lastEventAt != nil && (anchor == nil || lastEventAt.After(*anchor)) {
		anchor = lastEventAt
	}
	if anchor == nil || anchor.IsZero() || now.Before(*anchor) {
		return out
	}
	out.Days = int(now.Sub(*anchor) / (24 * time.Hour))
	if rule.StaleAfterDays > 0 && out.Days >= rule.StaleAfterDays {
		out.Level = StalenessStale
	} else if rule.WarnAfterDays > 0 && out.Days >= rule.WarnAfterDays {
		out.Level = StalenessWarn
	}
	return out
}
