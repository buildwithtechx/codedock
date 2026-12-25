package volumes

import (
	"context"
	"database/sql"

	"codedock/backend/internal/store"
)

type serviceVolumeRepo struct {
	q *store.Queries
}

func NewServiceVolumeRepo(db *sql.DB) ServiceVolumeRepository {
	return &serviceVolumeRepo{q: store.New(db)}
}

func toServiceVolume(row store.ServiceVolume) ServiceVolume {
	return ServiceVolume{
		ID:            row.ID,
		ServiceID:     row.ServiceID,
		HostPath:      row.HostPath,
		ContainerPath: row.ContainerPath,
		CreatedAt:     row.CreatedAt,
	}
}

func (r *serviceVolumeRepo) Create(ctx context.Context, volume *ServiceVolume) error {
	return r.q.CreateServiceVolume(ctx, store.CreateServiceVolumeParams{
		ID:            volume.ID,
		ServiceID:     volume.ServiceID,
		HostPath:      volume.HostPath,
		ContainerPath: volume.ContainerPath,
		CreatedAt:     volume.CreatedAt,
	})
}

func (r *serviceVolumeRepo) GetByID(ctx context.Context, id string) (*ServiceVolume, error) {
	row, err := r.q.GetServiceVolumeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	volume := toServiceVolume(row)
	return &volume, nil
}

func (r *serviceVolumeRepo) ListByService(ctx context.Context, serviceID string) ([]ServiceVolume, error) {
	rows, err := r.q.ListServiceVolumesByService(ctx, serviceID)
	if err != nil {
		return nil, err
	}
	volumes := make([]ServiceVolume, 0, len(rows))
	for _, row := range rows {
		volumes = append(volumes, toServiceVolume(row))
	}
	return volumes, nil
}

func (r *serviceVolumeRepo) Update(ctx context.Context, volume *ServiceVolume) error {
	return r.q.UpdateServiceVolume(ctx, store.UpdateServiceVolumeParams{
		HostPath:      volume.HostPath,
		ContainerPath: volume.ContainerPath,
		ID:            volume.ID,
		ServiceID:     volume.ServiceID,
	})
}

func (r *serviceVolumeRepo) Delete(ctx context.Context, id string) error {
	return r.q.DeleteServiceVolume(ctx, id)
}
