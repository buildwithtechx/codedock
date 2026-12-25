package apps

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/apps/webhooks"
	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
)

type AppServiceRepo struct {
	mu sync.RWMutex
	q  *store.Queries
}

func NewAppServiceRepo(db *sql.DB) *AppServiceRepo {
	return &AppServiceRepo{q: store.New(db)}
}

func toNullString(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

func toAppService(row store.GetAppServiceByIDRow) *AppService {
	var regID *string
	if row.RegistryID.Valid {
		v := row.RegistryID.String
		regID = &v
	}
	spa := row.SpaFallback
	return &AppService{
		ID: row.ID, ProjectID: row.ProjectID, EnvironmentID: row.EnvironmentID,
		Name: row.Name, RepositoryURL: row.RepositoryUrl, GitUserID: row.GitUserID,
		ImageRef: row.ImageRef, Branch: row.Branch, RootDirectory: row.RootDirectory,
		Icon: row.Icon, RuntimeMode: RuntimeMode(row.RuntimeMode),
		InstallCommand: row.InstallCommand, BuildCommand: row.BuildCommand,
		StartCommand: row.StartCommand, DockerfilePath: row.DockerfilePath,
		BuildEngine: BuildEngine(row.BuildEngine), InternalPort: int(row.InternalPort),
		Domain: row.Domain, StaticOutput: row.StaticOutput,
		HealthCheckPath: row.HealthCheckPath, ContainerID: row.ContainerID,
		Status: AppServiceStatus(row.Status), Replicas: int(row.Replicas),
		CPULimit: row.CpuLimit, MemoryLimit: int(row.MemoryLimit),
		SwapDisabled: row.SwapDisabled, DeployToken: row.DeployToken,
		EnablePRPreviews: row.EnablePrPreviews, MaintenanceMode: row.MaintenanceMode,
		RegistryID: regID, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		Optimize: row.Optimize, Stack: row.Stack,
		StopGracePeriodSeconds: int(row.StopGracePeriodSeconds),
		RuntimeVersion:         row.RuntimeVersion, SPAFallback: &spa,
		BuildImage: row.BuildImage, RuntimeImage: row.RuntimeImage,
	}
}

func spaFallbackOrDefault(v *bool) bool {
	if v == nil {
		return true
	}
	return *v
}

func (r *AppServiceRepo) Create(ctx context.Context, svc *AppService) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if svc.ID == "" {
		svc.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	svc.CreatedAt, svc.UpdatedAt = now, now
	if svc.Status == "" {
		svc.Status = AppServiceStatusBuilding
	}
	if svc.InternalPort == 0 {
		svc.InternalPort = 3000
	}
	if svc.EnvironmentID == "" && svc.ProjectID != "" {
		if envID, err := r.q.GetDefaultAppEnvironmentID(ctx, svc.ProjectID); err == nil {
			svc.EnvironmentID = envID
		}
	}
	err := r.q.CreateAppService(ctx, store.CreateAppServiceParams{
		ID: svc.ID, ProjectID: svc.ProjectID, EnvironmentID: svc.EnvironmentID, Name: svc.Name,
		RepositoryUrl: svc.RepositoryURL, GitUserID: svc.GitUserID, ImageRef: svc.ImageRef, Branch: svc.Branch,
		RootDirectory: svc.RootDirectory, Icon: svc.Icon, RuntimeMode: string(svc.RuntimeMode),
		InstallCommand: svc.InstallCommand, BuildCommand: svc.BuildCommand, StartCommand: svc.StartCommand,
		DockerfilePath: svc.DockerfilePath, BuildEngine: string(svc.BuildEngine), InternalPort: int32(svc.InternalPort),
		Domain: svc.Domain, StaticOutput: svc.StaticOutput, HealthCheckPath: svc.HealthCheckPath,
		ContainerID: svc.ContainerID, Status: string(svc.Status), Replicas: int32(svc.Replicas),
		CpuLimit: svc.CPULimit, MemoryLimit: int32(svc.MemoryLimit), SwapDisabled: svc.SwapDisabled,
		DeployToken: svc.DeployToken, EnablePrPreviews: svc.EnablePRPreviews, MaintenanceMode: svc.MaintenanceMode,
		RegistryID: toNullString(svc.RegistryID), CreatedAt: svc.CreatedAt, UpdatedAt: svc.UpdatedAt,
		Optimize: svc.Optimize, Stack: svc.Stack, StopGracePeriodSeconds: int32(svc.StopGracePeriodSeconds),
		RuntimeVersion: svc.RuntimeVersion, SpaFallback: sql.NullBool{Bool: spaFallbackOrDefault(svc.SPAFallback), Valid: true},
		BuildImage: svc.BuildImage, RuntimeImage: svc.RuntimeImage,
	})
	if err != nil {
		return fmt.Errorf("failed to create app service: %w", err)
	}
	return nil
}

func (r *AppServiceRepo) GetByID(ctx context.Context, id string) (*AppService, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	row, err := r.q.GetAppServiceByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("AppService", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get app service: %w", err)
	}
	return toAppService(row), nil
}

func (r *AppServiceRepo) ListByEnvironment(ctx context.Context, environmentID string) ([]*AppService, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListAppServicesByEnvironment(ctx, environmentID)
	if err != nil {
		return nil, fmt.Errorf("failed to list app services by environment: %w", err)
	}
	list := make([]*AppService, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAppService(store.GetAppServiceByIDRow(row)))
	}
	return list, nil
}

func (r *AppServiceRepo) ListByProject(ctx context.Context, projectID string) ([]*AppService, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListAppServicesByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to list app services by project: %w", err)
	}
	list := make([]*AppService, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAppService(store.GetAppServiceByIDRow(row)))
	}
	return list, nil
}

func (r *AppServiceRepo) ListByOrganization(ctx context.Context, organizationID string, search string) ([]*AppService, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	search = strings.TrimSpace(search)
	rows, err := r.q.ListAppServicesByOrganization(ctx, store.ListAppServicesByOrganizationParams{
		OrganizationID: sql.NullString{String: organizationID, Valid: organizationID != ""}, Column2: search, Column3: "%" + search + "%",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list app services by organization: %w", err)
	}
	list := make([]*AppService, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAppService(store.GetAppServiceByIDRow(row)))
	}
	return list, nil
}

func (r *AppServiceRepo) ListAll(ctx context.Context, search string) ([]*AppService, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	search = strings.TrimSpace(search)
	rows, err := r.q.ListAllAppServices(ctx, store.ListAllAppServicesParams{
		Column1: search, Column2: "%" + search + "%",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list all app services: %w", err)
	}
	list := make([]*AppService, 0, len(rows))
	for _, row := range rows {
		list = append(list, toAppService(store.GetAppServiceByIDRow(row)))
	}
	return list, nil
}

func (r *AppServiceRepo) SearchIDsByName(ctx context.Context, term string, limit int) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if limit <= 0 {
		limit = 10
	}
	return r.q.SearchAppServiceIDsByName(ctx, store.SearchAppServiceIDsByNameParams{
		Column1: "%" + strings.TrimSpace(term) + "%", Limit: int32(limit),
	})
}

func (r *AppServiceRepo) Update(ctx context.Context, svc *AppService) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	svc.UpdatedAt = time.Now().UTC()
	return r.q.UpdateAppService(ctx, store.UpdateAppServiceParams{
		Name: svc.Name, RepositoryUrl: svc.RepositoryURL, ImageRef: svc.ImageRef, Branch: svc.Branch,
		RootDirectory: svc.RootDirectory, Icon: svc.Icon, RuntimeMode: string(svc.RuntimeMode),
		InstallCommand: svc.InstallCommand, BuildCommand: svc.BuildCommand, StartCommand: svc.StartCommand,
		DockerfilePath: svc.DockerfilePath, BuildEngine: string(svc.BuildEngine), InternalPort: int32(svc.InternalPort),
		Domain: svc.Domain, StaticOutput: svc.StaticOutput, HealthCheckPath: svc.HealthCheckPath,
		ContainerID: svc.ContainerID, Status: string(svc.Status), Replicas: int32(svc.Replicas),
		CpuLimit: svc.CPULimit, MemoryLimit: int32(svc.MemoryLimit), SwapDisabled: svc.SwapDisabled,
		DeployToken: svc.DeployToken, EnablePrPreviews: svc.EnablePRPreviews, MaintenanceMode: svc.MaintenanceMode,
		RegistryID: toNullString(svc.RegistryID), UpdatedAt: svc.UpdatedAt, Optimize: svc.Optimize,
		Stack: svc.Stack, StopGracePeriodSeconds: int32(svc.StopGracePeriodSeconds), RuntimeVersion: svc.RuntimeVersion,
		SpaFallback: sql.NullBool{Bool: spaFallbackOrDefault(svc.SPAFallback), Valid: true},
		BuildImage:  svc.BuildImage, RuntimeImage: svc.RuntimeImage, ID: svc.ID,
	})
}

func (r *AppServiceRepo) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteAppService(ctx, id)
}

func (r *AppServiceRepo) CreateWebhook(ctx context.Context, w *Webhook) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if w.ID == "" {
		w.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	w.CreatedAt, w.UpdatedAt = now, now
	return r.q.CreateServiceWebhook(ctx, store.CreateServiceWebhookParams{
		ID: w.ID, ServiceID: w.ServiceID, Url: w.URL, Secret: w.Secret,
		Events: w.Events, CreatedAt: w.CreatedAt, UpdatedAt: w.UpdatedAt,
	})
}

func (r *AppServiceRepo) ListWebhooksByService(ctx context.Context, serviceID string) ([]*Webhook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListServiceWebhooksByService(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	list := make([]*Webhook, 0, len(rows))
	for _, row := range rows {
		list = append(list, &Webhook{ID: row.ID, ServiceID: row.ServiceID, URL: row.Url, Secret: row.Secret, Events: row.Events, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return list, nil
}

func (r *AppServiceRepo) DeleteWebhook(ctx context.Context, id, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteServiceWebhook(ctx, store.DeleteServiceWebhookParams{ID: id, ServiceID: serviceID})
}

func (r *AppServiceRepo) CreateLogDrain(ctx context.Context, d *LogDrain) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	now := time.Now().UTC()
	d.CreatedAt, d.UpdatedAt = now, now
	if d.ProjectID == "" {
		if projectID, err := r.q.GetAppServiceProjectID(ctx, d.ServiceID); err == nil {
			d.ProjectID = projectID
		}
	}
	return r.q.CreateLogDrain(ctx, store.CreateLogDrainParams{
		ID: d.ID, ProjectID: d.ProjectID, ServiceID: d.ServiceID, DrainType: string(d.DrainType),
		EndpointUrl: d.EndpointURL, AuthToken: sql.NullString{String: d.APIKey, Valid: true}, CreatedAt: d.CreatedAt, UpdatedAt: d.UpdatedAt,
	})
}

func (r *AppServiceRepo) ListLogDrainsByService(ctx context.Context, serviceID string) ([]*LogDrain, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows, err := r.q.ListLogDrainsByService(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	list := make([]*LogDrain, 0, len(rows))
	for _, row := range rows {
		list = append(list, &LogDrain{ID: row.ID, ProjectID: row.ProjectID, ServiceID: row.ServiceID, DrainType: webhooks.DrainType(row.DrainType), EndpointURL: row.EndpointUrl, APIKey: row.ApiKey, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt})
	}
	return list, nil
}

func (r *AppServiceRepo) DeleteLogDrain(ctx context.Context, id, serviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.q.DeleteLogDrain(ctx, store.DeleteLogDrainParams{ID: id, ServiceID: serviceID})
}
