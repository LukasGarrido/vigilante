package monitor

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/task"

	"app/models"
)

// Concurrency is how many sites are checked at once.
const Concurrency = 10

// Checked is a site after its check, with what the probe saw.
type Checked struct {
	Site   models.Site
	Result Result

	err error
}

// CheckAll probes and records every site, at most Concurrency at a time.
// It returns the saved checks in the order of sites, and the joined errors of
// the ones that could not be saved.
func CheckAll(ctx context.Context, client *http.Client, sites []models.Site) ([]Checked, error) {
	all, err := task.Map(ctx, sites, Concurrency, func(ctx context.Context, site models.Site) (Checked, error) {
		result := ProbeConfirmed(ctx, client, site.URL)
		// An interrupted run says nothing about the site: do not record it as down.
		if err := ctx.Err(); err != nil {
			return Checked{}, err
		}

		// task.Map cancels every other call on an error, so one site that cannot
		// be saved is carried in the value instead.
		updated, err := Record(ctx, site.ID, result)
		if err != nil {
			return Checked{err: fmt.Errorf("site %d: %w", site.ID, err)}, nil
		}

		return Checked{Site: updated, Result: result}, nil
	})
	if err != nil {
		return nil, err
	}

	var saved []Checked
	var failures []error
	for _, checked := range all {
		if checked.err != nil {
			failures = append(failures, checked.err)
			continue
		}
		saved = append(saved, checked)
	}

	return saved, errors.Join(failures...)
}
