package maintenance

import (
	"context"
	"errors"
	"fmt"
	"time"

	sensor "go.viam.com/rdk/components/sensor"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
)

var (
	TimeAllowed      = resource.NewModel("viam", "maintenance", "time-allowed")
	errUnimplemented = errors.New("unimplemented")
)

func init() {
	resource.RegisterComponent(sensor.API, TimeAllowed,
		resource.Registration[sensor.Sensor, *Config]{
			Constructor: newMaintenanceTimeAllowed,
		},
	)
}

type Config struct {
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Timezone  string `json:"timezone"`
}

// Validate ensures all parts of the config are valid and important fields exist.
// Returns three values:
//  1. Required dependencies: other resources that must exist for this resource to work.
//  2. Optional dependencies: other resources that may exist but are not required.
//  3. An error if any Config fields are missing or invalid.
//
// The `path` parameter indicates
// where this resource appears in the machine's JSON configuration
// (for example, "components.0"). You can use it in error messages
// to indicate which resource has a problem.
func (cfg *Config) Validate(path string) ([]string, []string, error) {
	// Add config validation code here
	if cfg.StartTime == "" {
		return nil, nil, resource.NewConfigValidationFieldRequiredError(path, "start_time")
	}
	if cfg.EndTime == "" {
		return nil, nil, resource.NewConfigValidationFieldRequiredError(path, "end_time")
	}
	if _, err := time.Parse("15:04", cfg.StartTime); err != nil {
		return nil, nil, fmt.Errorf("%s.start_time: must be in HH:MM (24-hour) format", path)
	}
	if _, err := time.Parse("15:04", cfg.EndTime); err != nil {
		return nil, nil, fmt.Errorf("%s.end_time: must be in HH:MM (24-hour) format", path)
	}
	if cfg.Timezone != "" {
		if _, err := time.LoadLocation(cfg.Timezone); err != nil {
			return nil, nil, fmt.Errorf("%s.timezone: invalid timezone %q", path, cfg.Timezone)
		}
	}

	return nil, nil, nil
}

type maintenanceTimeAllowed struct {
	resource.AlwaysRebuild

	name resource.Name

	logger logging.Logger
	cfg    *Config

	cancelCtx  context.Context
	cancelFunc func()
}

func newMaintenanceTimeAllowed(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (sensor.Sensor, error) {
	conf, err := resource.NativeConfig[*Config](rawConf)
	if err != nil {
		return nil, err
	}

	return NewTimeAllowed(ctx, deps, rawConf.ResourceName(), conf, logger)

}

func NewTimeAllowed(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *Config, logger logging.Logger) (sensor.Sensor, error) {

	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	s := &maintenanceTimeAllowed{
		name:       name,
		logger:     logger,
		cfg:        conf,
		cancelCtx:  cancelCtx,
		cancelFunc: cancelFunc,
	}
	return s, nil
}

func (s *maintenanceTimeAllowed) Name() resource.Name {
	return s.name
}

func (s *maintenanceTimeAllowed) Readings(ctx context.Context, extra map[string]any) (map[string]any, error) {
	allowed, startAt, endAt, now, err := isAllowedAt(time.Now(), s.cfg)
	if err != nil {
		return nil, err
	}
	s.logger.Debugf("now=%s start=%s end=%s allowed=%v",
		now.Format("15:04:05 MST"), startAt.Format("15:04:05 MST"), endAt.Format("15:04:05 MST"), allowed)
	return map[string]any{"is_allowed": allowed}, nil
}

// isAllowedAt reports whether now falls inside cfg's HH:MM window, resolved in the configured
// timezone (defaulting to now's location). Overnight ranges like 22:00-06:00 are handled by
// treating the window as "after startToday OR before endToday". Returns the resolved now, start,
// and end.
func isAllowedAt(now time.Time, cfg *Config) (bool, time.Time, time.Time, time.Time, error) {
	start, err := time.Parse("15:04", cfg.StartTime)
	if err != nil {
		return false, time.Time{}, time.Time{}, now, fmt.Errorf("invalid start_time %q: %w", cfg.StartTime, err)
	}
	end, err := time.Parse("15:04", cfg.EndTime)
	if err != nil {
		return false, time.Time{}, time.Time{}, now, fmt.Errorf("invalid end_time %q: %w", cfg.EndTime, err)
	}
	loc := now.Location()
	if cfg.Timezone != "" {
		if tz, err := time.LoadLocation(cfg.Timezone); err == nil {
			loc = tz
			now = now.In(tz)
		}
	}
	y, m, d := now.Date()
	startToday := time.Date(y, m, d, start.Hour(), start.Minute(), 0, 0, loc)
	endToday := time.Date(y, m, d, end.Hour(), end.Minute(), 0, 0, loc)

	var allowed bool
	if !startToday.After(endToday) {
		allowed = !now.Before(startToday) && now.Before(endToday)
	} else {
		allowed = !now.Before(startToday) || now.Before(endToday)
	}
	return allowed, startToday, endToday, now, nil
}

func (s *maintenanceTimeAllowed) DoCommand(ctx context.Context, cmd map[string]any) (map[string]any, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *maintenanceTimeAllowed) Status(ctx context.Context) (map[string]any, error) {
	return nil, fmt.Errorf("not implemented")
}

func (s *maintenanceTimeAllowed) Close(context.Context) error {
	// Put close code here
	s.cancelFunc()
	return nil
}
