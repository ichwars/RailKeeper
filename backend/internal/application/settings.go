package application

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"railkeeper/backend/internal/configuration"
	"railkeeper/backend/internal/digitaltarget"
	"railkeeper/backend/internal/infrastructure/settingsdata"
)

var ErrSettingsValidation = configuration.ErrSettingsValidation

type SettingsService = configuration.SettingsService
type SettingsPayload = configuration.SettingsPayload
type DigitalProviderSettings = configuration.DigitalProviderSettings
type DigitalCenterSettings = configuration.DigitalCenterSettings

func NewSettingsService(db *sql.DB) *SettingsService {
	return configuration.NewSettingsService(settingsdata.New(db), validateECoSSettingsTarget)
}

func validateECoSSettingsTarget(ctx context.Context, host string, port int) error {
	if port != defaultECoSPort {
		return fmt.Errorf("ECoS-TCP-Verbindungen verwenden Port %d", defaultECoSPort)
	}
	if host == "" {
		return nil
	}
	lookup, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, err := digitaltarget.ResolvePrivateIP(lookup, host, nil)
	return err
}
