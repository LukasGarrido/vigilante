package machines

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

const (
	// OfflineAfter is how long without a report before the owner is told. The agent reports every 30 seconds.
	OfflineAfter = 5 * time.Minute
	// DiskLimit and DiskRelief are the percentages that raise and clear the disk alert. The gap stops it from flapping.
	DiskLimit  = 90.0
	DiskRelief = 85.0
)

// Alert emails what changed since the last run: a machine that went quiet or came back, and a disk that filled up.
// A mail that fails is not noted, so the next run tries again.
func Alert(ctx context.Context, now time.Time) error {
	all, err := model.Query[models.Machine]().WhereNotNull("last_seen_at").OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	var first error
	for _, machine := range all {
		if err := alertOne(ctx, machine, now); err != nil && first == nil {
			first = err
		}
	}

	return first
}

func alertOne(ctx context.Context, machine models.Machine, now time.Time) error {
	owner, err := model.Find[models.User](ctx, machine.UserID)
	if err != nil {
		return err
	}
	seen := *machine.LastSeenAt

	switch quiet := now.Sub(seen) >= OfflineAfter; {
	case quiet && machine.OfflineAlertedAt == nil:
		if err := mail.To(owner).Send(ctx, mails.MachineOffline{Machine: machine, LastSeen: seen}); err != nil {
			return err
		}
		return setFlag(ctx, machine.ID, "offline_alerted_at", &now)
	case !quiet && machine.OfflineAlertedAt != nil:
		gap := seen.Sub(*machine.OfflineAlertedAt) + OfflineAfter
		if err := mail.To(owner).Send(ctx, mails.MachineBack{Machine: machine, Gap: max(gap, 0)}); err != nil {
			return err
		}
		return setFlag(ctx, machine.ID, "offline_alerted_at", nil)
	}

	return alertDisk(ctx, machine, owner, now)
}

func alertDisk(ctx context.Context, machine models.Machine, owner models.User, now time.Time) error {
	latest, err := model.Query[models.MachineMetric]().
		WhereEq("machine_id", machine.ID).OrderByDesc("recorded_at").Limit(1).Get(ctx)
	if err != nil || len(latest) == 0 {
		return err
	}
	used := percentOf(latest[0].DiskUsed, latest[0].DiskTotal)

	switch {
	case used >= DiskLimit && machine.DiskAlertedAt == nil:
		if err := mail.To(owner).Send(ctx, mails.DiskAlmostFull{Machine: machine, Percent: used}); err != nil {
			return err
		}
		return setFlag(ctx, machine.ID, "disk_alerted_at", &now)
	case used < DiskRelief && machine.DiskAlertedAt != nil:
		return setFlag(ctx, machine.ID, "disk_alerted_at", nil)
	}

	return nil
}

// setFlag touches one column, so a report that arrives meanwhile is not overwritten.
func setFlag(ctx context.Context, id int64, column string, at *time.Time) error {
	_, err := db.Table("machines").WhereEq("id", id).Update(ctx, db.Values{column: at})

	return err
}

func percentOf(part, total int64) float64 {
	if total <= 0 {
		return 0
	}

	return float64(part) / float64(total) * 100
}
