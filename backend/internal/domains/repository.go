package domains

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"codedock/backend/internal/store"

	"github.com/google/uuid"
)

type DomainRepo struct {
	queries *store.Queries
}

func NewDomainRepo(db *sql.DB) *DomainRepo {
	return &DomainRepo{queries: store.New(db)}
}

func mapDomainConfig(
	id string,
	serviceID sql.NullString,
	domainName, redirectTo, sslCertStatus, pathPrefix string,
	dnsProvisionStatus, dnsProvider, dnsProvisionedIP string,
	createdAt, updatedAt time.Time,
) DomainConfig {
	return DomainConfig{
		ID:                 id,
		ServiceID:          serviceID.String,
		DomainName:         domainName,
		RedirectTo:         redirectTo,
		SSLCertStatus:      sslCertStatus,
		PathPrefix:         pathPrefix,
		DNSProvisionStatus: dnsProvisionStatus,
		DNSProvider:        dnsProvider,
		DNSProvisionedIP:   dnsProvisionedIP,
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
	}
}

func (r *DomainRepo) ListByService(ctx context.Context, serviceID string) ([]DomainConfig, error) {
	rows, err := r.queries.ListDomainsByService(ctx, sql.NullString{String: serviceID, Valid: true})
	if err != nil {
		return nil, err
	}
	domains := make([]DomainConfig, 0, len(rows))
	for _, row := range rows {
		domains = append(domains, mapDomainConfig(
			row.ID, row.ServiceID, row.DomainName, row.RedirectTo, row.SslCertStatus,
			row.PathPrefix, row.DnsProvisionStatus, row.DnsProvider, row.DnsProvisionedIp,
			row.CreatedAt, row.UpdatedAt,
		))
	}
	return domains, nil
}

func (r *DomainRepo) ListAll(ctx context.Context) ([]DomainConfig, error) {
	rows, err := r.queries.ListAllDomains(ctx)
	if err != nil {
		return nil, err
	}
	domains := make([]DomainConfig, 0, len(rows))
	for _, row := range rows {
		domains = append(domains, mapDomainConfig(
			row.ID, row.ServiceID, row.DomainName, row.RedirectTo, row.SslCertStatus,
			row.PathPrefix, row.DnsProvisionStatus, row.DnsProvider, row.DnsProvisionedIp,
			row.CreatedAt, row.UpdatedAt,
		))
	}
	return domains, nil
}

func (r *DomainRepo) Create(ctx context.Context, d *DomainConfig) error {
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	d.DNSProvisionStatus = DNSProvisionStatusPending
	d.DNSProvider = ""
	d.DNSProvisionedIP = ""
	now := time.Now()
	d.CreatedAt = now
	d.UpdatedAt = now
	return r.queries.CreateDomain(ctx, store.CreateDomainParams{
		ID:                 d.ID,
		ServiceID:          sql.NullString{String: d.ServiceID, Valid: true},
		Hostname:           d.DomainName,
		DomainName:         d.DomainName,
		RedirectTo:         d.RedirectTo,
		SslCertStatus:      d.SSLCertStatus,
		PathPrefix:         d.PathPrefix,
		DnsProvisionStatus: d.DNSProvisionStatus,
		DnsProvider:        d.DNSProvider,
		DnsProvisionedIp:   d.DNSProvisionedIP,
		CreatedAt:          d.CreatedAt,
		UpdatedAt:          d.UpdatedAt,
	})
}

func (r *DomainRepo) UpdateDNSProvisionStatus(ctx context.Context, id string, status string, provider string, provisionedIP string) error {
	err := r.queries.UpdateDomainDNSProvisionStatus(ctx, store.UpdateDomainDNSProvisionStatusParams{
		DnsProvisionStatus: status,
		DnsProvider:        provider,
		DnsProvisionedIp:   provisionedIP,
		UpdatedAt:          time.Now(),
		ID:                 id,
	})
	if err != nil {
		return fmt.Errorf("failed to update domain dns status: %w", err)
	}
	return nil
}

func (r *DomainRepo) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteDomain(ctx, id)
}

func (r *DomainRepo) GetByID(ctx context.Context, id string) (*DomainConfig, error) {
	row, err := r.queries.GetDomainByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	d := mapDomainConfig(
		row.ID, row.ServiceID, row.DomainName, row.RedirectTo, row.SslCertStatus,
		row.PathPrefix, row.DnsProvisionStatus, row.DnsProvider, row.DnsProvisionedIp,
		row.CreatedAt, row.UpdatedAt,
	)
	return &d, nil
}

func (r *DomainRepo) BindUnassignedVerifiedDomainsToSingleService(ctx context.Context, projectID, singleServiceID string) error {
	if projectID == "" || singleServiceID == "" {
		return nil
	}
	return r.queries.BindUnassignedVerifiedDomainsToSingleService(ctx, store.BindUnassignedVerifiedDomainsToSingleServiceParams{
		ServiceID: sql.NullString{String: singleServiceID, Valid: true},
		ProjectID: sql.NullString{String: projectID, Valid: true},
	})
}
