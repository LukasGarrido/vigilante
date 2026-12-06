// Package machines holds the computers that report their health, and what they report.
package machines

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Retention is how long metrics are kept.
const Retention = 7 * 24 * time.Hour

// MaxServers is how many servers a user may connect.
const MaxServers = 10

var (
	// ErrAlreadyConnected means the user already has a computer.
	ErrAlreadyConnected = errors.New("computer already connected")
	// ErrTooManyServers means the user reached MaxServers.
	ErrTooManyServers = errors.New("too many servers")
)

// Computer returns the user's computer, or nil when there is none.
func Computer(ctx context.Context, userID int64) (*models.Machine, error) {
	machines, err := model.Query[models.Machine]().
		WhereEq("user_id", userID).WhereEq("kind", models.MachineComputer).Limit(1).Get(ctx)
	if err != nil || len(machines) == 0 {
		return nil, err
	}

	return &machines[0], nil
}

// All returns every machine of the user, the computer first.
func All(ctx context.Context, userID int64) ([]models.Machine, error) {
	all, err := model.Query[models.Machine]().WhereEq("user_id", userID).OrderBy("kind").OrderBy("id").Get(ctx)
	if all == nil {
		all = []models.Machine{}
	}

	return all, err
}

// Owned returns one of the user's machines, of either kind, or nil when it is not theirs or does not exist.
func Owned(ctx context.Context, userID, id int64) (*models.Machine, error) {
	found, err := model.Query[models.Machine]().WhereEq("id", id).WhereEq("user_id", userID).Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}

	return &found[0], nil
}

// Server returns one of the user's servers, or nil when it is not theirs or does not exist.
func Server(ctx context.Context, userID, id int64) (*models.Machine, error) {
	found, err := model.Query[models.Machine]().
		WhereEq("id", id).WhereEq("user_id", userID).WhereEq("kind", models.MachineServer).Limit(1).Get(ctx)
	if err != nil || len(found) == 0 {
		return nil, err
	}

	return &found[0], nil
}

// ConnectComputer registers the user's computer. The key is shown once: only its hash is stored.
func ConnectComputer(ctx context.Context, userID int64, name string) (models.Machine, string, error) {
	existing, err := Computer(ctx, userID)
	if err != nil {
		return models.Machine{}, "", err
	}
	if existing != nil {
		return models.Machine{}, "", ErrAlreadyConnected
	}

	return connect(ctx, userID, models.MachineComputer, name)
}

// ConnectServer registers one more server of the user.
func ConnectServer(ctx context.Context, userID int64, name string) (models.Machine, string, error) {
	count, err := model.Query[models.Machine]().WhereEq("user_id", userID).WhereEq("kind", models.MachineServer).Count(ctx)
	if err != nil {
		return models.Machine{}, "", err
	}
	if count >= MaxServers {
		return models.Machine{}, "", ErrTooManyServers
	}

	return connect(ctx, userID, models.MachineServer, name)
}

func connect(ctx context.Context, userID int64, kind, name string) (models.Machine, string, error) {
	key, hash, prefix, err := newKey()
	if err != nil {
		return models.Machine{}, "", err
	}
	machine := models.Machine{UserID: userID, Kind: kind, Name: name, KeyHash: hash, KeyPrefix: prefix}
	if err := model.Create(ctx, &machine); err != nil {
		return models.Machine{}, "", err
	}

	return machine, key, nil
}

// Rotate gives the machine a new key. The old one stops working at once.
func Rotate(ctx context.Context, machine *models.Machine) (string, error) {
	key, hash, prefix, err := newKey()
	if err != nil {
		return "", err
	}
	machine.KeyHash, machine.KeyPrefix = hash, prefix

	return key, model.Save(ctx, machine)
}

// Prune deletes metrics older than Retention and returns how many.
func Prune(ctx context.Context, now time.Time) (int64, error) {
	return db.Table("machine_metrics").Where("recorded_at", "<", now.Add(-Retention).UTC()).Delete(ctx)
}
