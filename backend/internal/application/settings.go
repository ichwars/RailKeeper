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

func NewSettingsService(db *sql.DB, configured ...digitaltarget.Allowlist) *SettingsService {
	var targets digitaltarget.Allowlist
	if len(configured) != 0 {
		targets = configured[0]
	}
	return configuration.NewSettingsService(settingsdata.New(db), targets.Configured(), func(ctx context.Context, provider, host string, port int) error {
		if provider == digitaltarget.ECoS && port != defaultECoSPort {
			return fmt.Errorf("ECoS-TCP-Verbindungen verwenden Port %d", defaultECoSPort)
		}
		if host == "" {
			return nil
		}
		if provider != digitaltarget.ECoS {
			input, err := normalizeDigitalCenterInput(DigitalCenterConnectionInput{Host: host, Port: port}, port)
			if err != nil {
				return err
			}
			host = input.Host
		}
		if provider == "intellibox3" {
			provider = digitaltarget.Z21
		}
		lookup, cancel := context.WithTimeout(ctx, 4*time.Second)
		defer cancel()
		_, err := targets.Resolve(lookup, provider, host, port, nil)
		return err
	})
}
