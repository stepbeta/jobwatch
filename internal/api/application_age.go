package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
)

type applicationAgeRuleJSON struct {
	State          string  `json:"state"`
	Clock          string  `json:"clock"`
	WarnAfterDays  int     `json:"warn_after_days"`
	StaleAfterDays int     `json:"stale_after_days"`
	UpdatedAt      *string `json:"updated_at"`
}

func applicationAgeRulesToJSON(rules []model.ApplicationAgeRule) []applicationAgeRuleJSON {
	out := make([]applicationAgeRuleJSON, 0, len(rules))
	for _, r := range rules {
		out = append(out, applicationAgeRuleJSON{
			State:          string(r.State),
			Clock:          string(r.Clock),
			WarnAfterDays:  r.WarnAfterDays,
			StaleAfterDays: r.StaleAfterDays,
			UpdatedAt:      timeString(r.UpdatedAt),
		})
	}
	return out
}

// Thresholds decode as json.Number so a fractional value reaches our
// validation as a 400 validation_failed instead of a generic JSON error.
// An omitted threshold keeps the historical zero (disabled) meaning.
type applicationAgeRuleInput struct {
	State          string      `json:"state"`
	Clock          string      `json:"clock"`
	WarnAfterDays  json.Number `json:"warn_after_days"`
	StaleAfterDays json.Number `json:"stale_after_days"`
}

type applicationAgeRulesInput struct {
	Rules []applicationAgeRuleInput `json:"rules"`
}

func parseThresholdDays(n json.Number) (int, error) {
	if n.String() == "" {
		return 0, nil
	}
	v, err := strconv.Atoi(n.String())
	if err != nil {
		return 0, fmt.Errorf("age thresholds must be whole numbers of days, got %s", n.String())
	}
	return v, nil
}

func (in applicationAgeRuleInput) rule() (model.ApplicationAgeRule, error) {
	warn, err := parseThresholdDays(in.WarnAfterDays)
	if err != nil {
		return model.ApplicationAgeRule{}, err
	}
	stale, err := parseThresholdDays(in.StaleAfterDays)
	if err != nil {
		return model.ApplicationAgeRule{}, err
	}
	return model.ApplicationAgeRule{
		State:          model.ApplicationState(in.State),
		Clock:          model.AgeClock(in.Clock),
		WarnAfterDays:  warn,
		StaleAfterDays: stale,
	}, nil
}

func (s *Server) getApplicationAgeRules(w http.ResponseWriter, r *http.Request) {
	rules, err := db.ListApplicationAgeRules(r.Context(), s.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": applicationAgeRulesToJSON(rules)})
}

func (s *Server) putApplicationAgeRules(w http.ResponseWriter, r *http.Request) {
	var in applicationAgeRulesInput
	if !decodeJSON(w, r, &in) {
		return
	}
	rules := make([]model.ApplicationAgeRule, 0, len(in.Rules))
	for _, item := range in.Rules {
		rule, err := item.rule()
		if err != nil {
			writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
			return
		}
		rules = append(rules, rule)
	}
	updated, err := db.UpdateApplicationAgeRules(r.Context(), s.DB, rules, s.now())
	switch {
	case errors.Is(err, db.ErrInvalidAgeRule):
		writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": applicationAgeRulesToJSON(updated)})
}

// applicationAgeRuleMap indexes rules by state for offer serialization.
func applicationAgeRuleMap(rules []model.ApplicationAgeRule) map[model.ApplicationState]*model.ApplicationAgeRule {
	out := make(map[model.ApplicationState]*model.ApplicationAgeRule, len(rules))
	for i := range rules {
		out[rules[i].State] = &rules[i]
	}
	return out
}

func (s *Server) applicationAgeRules(r *http.Request) (map[model.ApplicationState]*model.ApplicationAgeRule, error) {
	rules, err := db.ListApplicationAgeRules(r.Context(), s.DB)
	if err != nil {
		return nil, fmt.Errorf("load application-age rules: %w", err)
	}
	return applicationAgeRuleMap(rules), nil
}

// stalenessFor computes one offer's staleness from the already-loaded rules.
func stalenessFor(rules map[model.ApplicationState]*model.ApplicationAgeRule, o model.JobOffer,
	lastEventAt *time.Time, now time.Time) stalenessJSON {
	return stalenessToJSON(model.ComputeStaleness(
		rules[o.ApplicationState], o.ApplicationState, o.StateChangedAt, lastEventAt, now))
}

// fillStaleness loads the rules and latest event for a single-offer
// response, then fills last_event_at and staleness.
func (s *Server) fillStaleness(ctx context.Context, out *offerJSON, o model.JobOffer) error {
	rules, err := db.ListApplicationAgeRules(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("load application-age rules: %w", err)
	}
	lastEventAt, err := db.LatestEventAt(ctx, s.DB, o.ID)
	if err != nil {
		return err
	}
	out.LastEventAt = timeStringPtr(lastEventAt)
	out.Staleness = stalenessFor(applicationAgeRuleMap(rules), o, lastEventAt, s.now())
	return nil
}
