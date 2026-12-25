package organizations

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"codedock/backend/internal/store"
)

type organizationRepository struct {
	db      *sql.DB
	queries *store.Queries
}

func NewOrganizationRepository(db *sql.DB) OrganizationRepository {
	return &organizationRepository{db: db, queries: store.New(db)}
}

func toNullString(s string) sql.NullString {
	return sql.NullString{String: s, Valid: s != ""}
}

func toNullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: !t.IsZero()}
}

func toOrg(id, name string, createdAt, updatedAt time.Time) *Organization {
	return &Organization{
		ID:        id,
		Name:      name,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}

func toMember(id, orgID string, userID sql.NullString, email, permission, status string, invitedAt time.Time, acceptedAt sql.NullTime) *OrganizationMember {
	return &OrganizationMember{
		ID:             id,
		OrganizationID: orgID,
		UserID:         userID.String,
		Email:          email,
		Permission:     MemberPermission(permission),
		Status:         MemberStatus(status),
		InvitedAt:      invitedAt,
		AcceptedAt:     acceptedAt.Time,
	}
}

func toAddMemberParams(member *OrganizationMember) store.AddOrganizationMemberParams {
	return store.AddOrganizationMemberParams{
		ID:             member.ID,
		OrganizationID: member.OrganizationID,
		UserID:         toNullString(member.UserID),
		Email:          member.Email,
		Permission:     string(member.Permission),
		Status:         string(member.Status),
		InvitedAt:      member.InvitedAt,
		AcceptedAt:     toNullTime(member.AcceptedAt),
	}
}

func (r *organizationRepository) CreateWithOwner(ctx context.Context, org *Organization, owner *OrganizationMember) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	qtx := r.queries.WithTx(tx)
	if err := qtx.CreateOrganization(ctx, store.CreateOrganizationParams{
		ID:        org.ID,
		Name:      org.Name,
		CreatedAt: org.CreatedAt,
		UpdatedAt: org.UpdatedAt,
	}); err != nil {
		return err
	}
	if err := qtx.AddOrganizationMember(ctx, toAddMemberParams(owner)); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *organizationRepository) GetByID(ctx context.Context, id string) (*Organization, error) {
	row, err := r.queries.GetOrganizationByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toOrg(row.ID, row.Name, row.CreatedAt, row.UpdatedAt), nil
}

func (r *organizationRepository) ListByUser(ctx context.Context, userID string) ([]*Organization, error) {
	rows, err := r.queries.ListOrganizationsByUser(ctx, toNullString(userID))
	if err != nil {
		return make([]*Organization, 0), err
	}
	orgs := make([]*Organization, 0, len(rows))
	for _, row := range rows {
		orgs = append(orgs, toOrg(row.ID, row.Name, row.CreatedAt, row.UpdatedAt))
	}
	return orgs, nil
}

func (r *organizationRepository) Update(ctx context.Context, org *Organization) error {
	org.UpdatedAt = time.Now()
	return r.queries.UpdateOrganization(ctx, store.UpdateOrganizationParams{
		ID:        org.ID,
		Name:      org.Name,
		UpdatedAt: org.UpdatedAt,
	})
}

func (r *organizationRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteOrganization(ctx, id)
}

func (r *organizationRepository) AddMember(ctx context.Context, member *OrganizationMember) error {
	return r.queries.AddOrganizationMember(ctx, toAddMemberParams(member))
}

func (r *organizationRepository) GetMember(ctx context.Context, orgID, userID string) (*OrganizationMember, error) {
	row, err := r.queries.GetOrganizationMember(ctx, store.GetOrganizationMemberParams{
		OrganizationID: orgID,
		UserID:         toNullString(userID),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toMember(row.ID, row.OrganizationID, row.UserID, row.Email, row.Permission, row.Status, row.InvitedAt, row.AcceptedAt), nil
}

func (r *organizationRepository) GetMemberByEmail(ctx context.Context, orgID, email string) (*OrganizationMember, error) {
	row, err := r.queries.GetOrganizationMemberByEmail(ctx, store.GetOrganizationMemberByEmailParams{
		OrganizationID: orgID,
		Email:          email,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toMember(row.ID, row.OrganizationID, row.UserID, row.Email, row.Permission, row.Status, row.InvitedAt, row.AcceptedAt), nil
}

func (r *organizationRepository) ListMembers(ctx context.Context, orgID string) ([]*OrganizationMember, error) {
	rows, err := r.queries.ListOrganizationMembers(ctx, orgID)
	if err != nil {
		return make([]*OrganizationMember, 0), err
	}
	members := make([]*OrganizationMember, 0, len(rows))
	for _, row := range rows {
		members = append(members, toMember(row.ID, row.OrganizationID, row.UserID, row.Email, row.Permission, row.Status, row.InvitedAt, row.AcceptedAt))
	}
	return members, nil
}

func (r *organizationRepository) UpdateMember(ctx context.Context, member *OrganizationMember) error {
	return r.queries.UpdateOrganizationMember(ctx, store.UpdateOrganizationMemberParams{
		ID:         member.ID,
		UserID:     toNullString(member.UserID),
		Permission: string(member.Permission),
		Status:     string(member.Status),
		AcceptedAt: toNullTime(member.AcceptedAt),
	})
}

func (r *organizationRepository) GetMemberByID(ctx context.Context, id string) (*OrganizationMember, error) {
	row, err := r.queries.GetOrganizationMemberByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toMember(row.ID, row.OrganizationID, row.UserID, row.Email, row.Permission, row.Status, row.InvitedAt, row.AcceptedAt), nil
}

func (r *organizationRepository) RemoveMember(ctx context.Context, id string) error {
	return r.queries.RemoveOrganizationMember(ctx, id)
}

func (r *organizationRepository) ListInvitesByEmail(ctx context.Context, email string) ([]*OrganizationMember, error) {
	rows, err := r.queries.ListOrganizationInvitesByEmail(ctx, store.ListOrganizationInvitesByEmailParams{
		Email:  email,
		Status: string(MemberStatusPending),
	})
	if err != nil {
		return make([]*OrganizationMember, 0), err
	}
	members := make([]*OrganizationMember, 0, len(rows))
	for _, row := range rows {
		members = append(members, toMember(row.ID, row.OrganizationID, row.UserID, row.Email, row.Permission, row.Status, row.InvitedAt, row.AcceptedAt))
	}
	return members, nil
}

func (r *organizationRepository) GetUserRole(ctx context.Context, userID string) (string, error) {
	role, err := r.queries.GetUserRole(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return role, err
}
