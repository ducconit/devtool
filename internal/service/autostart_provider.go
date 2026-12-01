package service

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// AutostartProvider defines the Strategy interface for managing OS autostart on system boot.
type AutostartProvider interface {
	IsEnabled(ctx context.Context) (bool, error)
	SetEnabled(ctx context.Context, enabled bool) error
}

// WailsAutostartProvider integrates directly with Wails v3 AutostartManager.
type WailsAutostartProvider struct{}

// NewWailsAutostartProvider creates a new WailsAutostartProvider instance.
func NewWailsAutostartProvider() *WailsAutostartProvider {
	return &WailsAutostartProvider{}
}

func (p *WailsAutostartProvider) IsEnabled(ctx context.Context) (bool, error) {
	app := application.Get()
	if app == nil || app.Autostart == nil {
		return false, nil
	}
	return app.Autostart.IsEnabled()
}

func (p *WailsAutostartProvider) SetEnabled(ctx context.Context, enabled bool) error {
	app := application.Get()
	if app == nil || app.Autostart == nil {
		return nil
	}
	if enabled {
		return app.Autostart.Enable()
	}
	return app.Autostart.Disable()
}
