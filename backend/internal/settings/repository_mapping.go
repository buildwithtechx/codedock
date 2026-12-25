package settings

import (
	"database/sql"

	"codedock/backend/internal/store"
)

func fromServerSettingsRow(row store.GetServerSettingsRow) *ServerSettings {
	return &ServerSettings{
		ID:                          row.ID,
		TraefikWildcardIP:           row.TraefikWildcardIp,
		RegistrationEnabled:         row.RegistrationEnabled,
		RegistrationDomainAllowlist: row.RegistrationDomainAllowlist,
		CustomDNSResolvers:          row.CustomDnsResolvers,
		DNSValidationEnabled:        row.DnsValidationEnabled,
		IPAllowlist:                 row.IpAllowlist,
		MCPServerEnabled:            row.McpServerEnabled,
		DefaultWildcardDomain:       row.DefaultWildcardDomain,
		PanelDomain:                 row.PanelDomain,
		SiteName:                    row.SiteName,
		PublicIPv4:                  row.PublicIpv4,
		PublicIPv6:                  row.PublicIpv6,
		ShowSponsorshipPopup:        row.ShowSponsorshipPopup,
		DisableTwoStepConfirmation:  row.DisableTwoStepConfirmation,
		CloudflareAPIToken:          row.CloudflareApiToken,
		NamecheapAPIUser:            row.NamecheapApiUser,
		NamecheapAPIKey:             row.NamecheapApiKey,
		NamecheapClientIP:           row.NamecheapClientIp,
		SpaceshipAPIKey:             row.SpaceshipApiKey,
		SpaceshipAPISecret:          row.SpaceshipApiSecret,
		UpdateCheckCron:             row.UpdateCheckCron,
		AutoUpdateEnabled:           row.AutoUpdateEnabled,
		TelemetryEnabled:            row.TelemetryEnabled,
		ConcurrentBuilds:            int(row.ConcurrentBuilds),
		DeploymentTimeout:           int(row.DeploymentTimeout),
		ServerTimezone:              row.ServerTimezone,
		DockerCleanupCron:           row.DockerCleanupCron,
		DiskUsageThreshold:          int(row.DiskUsageThreshold),
		DiskUsageCron:               row.DiskUsageCron,
		CurrentVersion:              row.CurrentVersion,
		LatestVersion:               row.LatestVersion,
		LastUpdateCheck:             row.LastUpdateCheck,
		ProxyErrorPage:              row.ProxyErrorPage,
		UpdatedAt:                   row.UpdatedAt.String,
	}
}

func (r *SettingsRepo) toUpsertServerSettingsParams(cfg *ServerSettings) (store.UpsertServerSettingsParams, error) {
	cf, ncKey, ssKey, ssSecret, err := r.encryptServerCredentials(cfg)
	if err != nil {
		return store.UpsertServerSettingsParams{}, err
	}
	return store.UpsertServerSettingsParams{
		ID:                          cfg.ID,
		TraefikWildcardIp:           cfg.TraefikWildcardIP,
		RegistrationEnabled:         cfg.RegistrationEnabled,
		RegistrationDomainAllowlist: cfg.RegistrationDomainAllowlist,
		CustomDnsResolvers:          cfg.CustomDNSResolvers,
		DnsValidationEnabled:        cfg.DNSValidationEnabled,
		IpAllowlist:                 cfg.IPAllowlist,
		McpServerEnabled:            cfg.MCPServerEnabled,
		DefaultWildcardDomain:       cfg.DefaultWildcardDomain,
		PanelDomain:                 cfg.PanelDomain,
		SiteName:                    cfg.SiteName,
		PublicIpv4:                  cfg.PublicIPv4,
		PublicIpv6:                  cfg.PublicIPv6,
		ShowSponsorshipPopup:        cfg.ShowSponsorshipPopup,
		DisableTwoStepConfirmation:  cfg.DisableTwoStepConfirmation,
		CloudflareApiToken:          cf,
		NamecheapApiUser:            cfg.NamecheapAPIUser,
		NamecheapApiKey:             ncKey,
		NamecheapClientIp:           cfg.NamecheapClientIP,
		SpaceshipApiKey:             ssKey,
		SpaceshipApiSecret:          ssSecret,
		UpdateCheckCron:             cfg.UpdateCheckCron,
		AutoUpdateEnabled:           cfg.AutoUpdateEnabled,
		TelemetryEnabled:            cfg.TelemetryEnabled,
		ConcurrentBuilds:            int32(cfg.ConcurrentBuilds),
		DeploymentTimeout:           int32(cfg.DeploymentTimeout),
		ServerTimezone:              cfg.ServerTimezone,
		DockerCleanupCron:           cfg.DockerCleanupCron,
		DiskUsageThreshold:          int32(cfg.DiskUsageThreshold),
		DiskUsageCron:               cfg.DiskUsageCron,
		CurrentVersion:              cfg.CurrentVersion,
		LatestVersion:               cfg.LatestVersion,
		LastUpdateCheck:             cfg.LastUpdateCheck,
		ProxyErrorPage:              cfg.ProxyErrorPage,
		UpdatedAt:                   sql.NullString{String: cfg.UpdatedAt, Valid: cfg.UpdatedAt != ""},
	}, nil
}

func (r *SettingsRepo) toCreateServerSettingsParams(cfg *ServerSettings) (store.CreateServerSettingsParams, error) {
	p, err := r.toUpsertServerSettingsParams(cfg)
	if err != nil {
		return store.CreateServerSettingsParams{}, err
	}
	return store.CreateServerSettingsParams(p), nil
}
