package model

import (
	"testing"
	"time"
)

func TestComputeStaleness(t *testing.T) {
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	daysAgo := func(d int) *time.Time {
		t := now.Add(-time.Duration(d) * 24 * time.Hour)
		return &t
	}
	applied := &ApplicationAgeRule{State: AppApplied, Clock: AgeClockState, WarnAfterDays: 14, StaleAfterDays: 30}
	offer := &ApplicationAgeRule{State: AppOffer, Clock: AgeClockState, WarnAfterDays: 5, StaleAfterDays: 10}
	interview := &ApplicationAgeRule{State: AppInterview, Clock: AgeClockActivity, WarnAfterDays: 7, StaleAfterDays: 14}
	disabled := &ApplicationAgeRule{State: AppApplied, Clock: AgeClockState}

	tests := []struct {
		name    string
		rule    *ApplicationAgeRule
		state   ApplicationState
		changed *time.Time
		last    *time.Time
		want    Staleness
	}{
		{"applied warns at 14 days", applied, AppApplied, daysAgo(14), nil,
			Staleness{Level: StalenessWarn, Days: 14, Clock: AgeClockState}},
		{"applied is stale at 30 days", applied, AppApplied, daysAgo(30), nil,
			Staleness{Level: StalenessStale, Days: 30, Clock: AgeClockState}},
		{"applied is ok before warning", applied, AppApplied, daysAgo(13), nil,
			Staleness{Level: StalenessOK, Days: 13, Clock: AgeClockState}},
		{"offer is stale at 10 days", offer, AppOffer, daysAgo(10), nil,
			Staleness{Level: StalenessStale, Days: 10, Clock: AgeClockState}},
		{"recent activity resets interview", interview, AppInterview, daysAgo(20), daysAgo(2),
			Staleness{Level: StalenessOK, Days: 2, Clock: AgeClockActivity}},
		{"older activity does not move the anchor back", interview, AppInterview, daysAgo(9), daysAgo(20),
			Staleness{Level: StalenessWarn, Days: 9, Clock: AgeClockActivity}},
		{"terminal state is never stale", applied, AppAccepted, daysAgo(100), nil,
			Staleness{Level: StalenessOK, Days: 0, Clock: ""}},
		{"disabled rule is ok", disabled, AppApplied, daysAgo(100), nil,
			Staleness{Level: StalenessOK, Days: 0, Clock: AgeClockState}},
		{"missing rule is ok", nil, AppApplied, daysAgo(100), nil,
			Staleness{Level: StalenessOK, Days: 0, Clock: ""}},
		{"missing anchor is ok", applied, AppApplied, nil, nil,
			Staleness{Level: StalenessOK, Days: 0, Clock: AgeClockState}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeStaleness(tt.rule, tt.state, tt.changed, tt.last, now)
			if got != tt.want {
				t.Errorf("ComputeStaleness = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestApplicationAgeRuleValidate(t *testing.T) {
	valid := ApplicationAgeRule{State: AppApplied, Clock: AgeClockState, WarnAfterDays: 7, StaleAfterDays: 10}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid rule rejected: %v", err)
	}
	// A zero stale threshold disables stale but still allows warning.
	warnOnly := ApplicationAgeRule{State: AppApplied, Clock: AgeClockState, WarnAfterDays: 7}
	if err := warnOnly.Validate(); err != nil {
		t.Errorf("warn-only rule rejected: %v", err)
	}
	for _, r := range []ApplicationAgeRule{
		{State: "unknown", Clock: AgeClockState},
		{State: AppApplied, Clock: "calendar"},
		{State: AppApplied, Clock: AgeClockState, WarnAfterDays: -1},
		{State: AppApplied, Clock: AgeClockState, WarnAfterDays: 20, StaleAfterDays: 10},
	} {
		if err := r.Validate(); err == nil {
			t.Errorf("invalid rule accepted: %+v", r)
		}
	}
}
