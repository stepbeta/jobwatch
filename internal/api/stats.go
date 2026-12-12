package api

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/stepbeta/jobwatch/internal/db"
	"github.com/stepbeta/jobwatch/internal/model"
)

type journeyMilestoneJSON struct {
	At    string `json:"at"`
	Kind  string `json:"kind"`
	Round int    `json:"round,omitempty"`
	Cause string `json:"cause,omitempty"`
}

type journeyOfferJSON struct {
	ID         int64                  `json:"id"`
	Title      string                 `json:"title"`
	Company    string                 `json:"company"`
	Milestones []journeyMilestoneJSON `json:"milestones"`
}

type journeyResponseJSON struct {
	Cohort int                `json:"cohort"`
	Offers []journeyOfferJSON `json:"offers"`
}

func journeyToJSON(offers []db.JourneyOffer) journeyResponseJSON {
	out := journeyResponseJSON{Cohort: len(offers), Offers: make([]journeyOfferJSON, 0, len(offers))}
	for _, o := range offers {
		item := journeyOfferJSON{
			ID:         o.ID,
			Title:      o.Title,
			Company:    o.Company,
			Milestones: make([]journeyMilestoneJSON, 0, len(o.Milestones)),
		}
		for _, m := range o.Milestones {
			item.Milestones = append(item.Milestones, journeyMilestoneJSON{
				At:    model.FormatTime(m.At),
				Kind:  string(m.Kind),
				Round: m.Round,
				Cause: m.Cause,
			})
		}
		out.Offers = append(out.Offers, item)
	}
	return out
}

// getJourney returns the derived application journeys for the selected
// range. Dates are calendar days in the server's local zone: from is the
// start of its day, to is the end of its day, and both are inclusive.
func (s *Server) getJourney(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseJourneyRange(r, s.now(), s.location())
	if err != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", err.Error())
		return
	}
	offers, err := db.ListJourneys(r.Context(), s.DB, from, to)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, journeyToJSON(offers))
}

// parseJourneyRange reads the from/to query parameters. An absent from
// disables cohort filtering and an absent to means now. The returned from
// is the start of its local day; to is the end of its local day.
func parseJourneyRange(r *http.Request, now time.Time, loc *time.Location) (*time.Time, time.Time, error) {
	query := r.URL.Query()
	var from *time.Time
	var fromDate time.Time
	if value := strings.TrimSpace(query.Get("from")); value != "" {
		day, err := parseRangeDay(value, loc)
		if err != nil {
			return nil, time.Time{}, fmt.Errorf("invalid from date: %w", err)
		}
		from = &day
		fromDate = day
	}
	to := now
	if value := strings.TrimSpace(query.Get("to")); value != "" {
		day, err := parseRangeDay(value, loc)
		if err != nil {
			return nil, time.Time{}, fmt.Errorf("invalid to date: %w", err)
		}
		to = day.AddDate(0, 0, 1).Add(-time.Second)
	}
	if from != nil && fromDate.After(to) {
		return nil, time.Time{}, errors.New("from must not be after to")
	}
	return from, to, nil
}

// parseRangeDay parses YYYY-MM-DD at the start of that day in loc.
func parseRangeDay(value string, loc *time.Location) (time.Time, error) {
	day, err := time.ParseInLocation("2006-01-02", value, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("%q must be a YYYY-MM-DD date", value)
	}
	return day, nil
}
