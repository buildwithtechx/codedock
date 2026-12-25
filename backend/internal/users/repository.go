package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"codedock/backend/internal/store"
	"codedock/backend/internal/utils"
)

type UserRepo struct {
	db      *sql.DB
	queries *store.Queries
	mu      sync.Mutex
}

var FirstUserSetupLock sync.Mutex

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{db: db, queries: store.New(db)}
}

func toNullStringPtr(v *string) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}

func fromNullStringPtr(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func toNullTimePtr(v *time.Time) sql.NullTime {
	if v == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *v, Valid: true}
}

func fromNullTimePtr(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func mapUserFields(id, email, name, passwordHash, role string, isActive, emailVerified bool, planType string, stripeCustomerID, stripeSubID, stripePriceID sql.NullString, createdAt, updatedAt time.Time, lastLogin sql.NullTime) User {
	return User{
		ID:                   id,
		Email:                email,
		Name:                 name,
		PasswordHash:         passwordHash,
		Role:                 UserRole(role),
		IsActive:             isActive,
		EmailVerified:        emailVerified,
		PlanType:             planType,
		StripeCustomerID:     fromNullStringPtr(stripeCustomerID),
		StripeSubscriptionID: fromNullStringPtr(stripeSubID),
		StripePriceID:        fromNullStringPtr(stripePriceID),
		CreatedAt:            createdAt,
		UpdatedAt:            updatedAt,
		LastLogin:            fromNullTimePtr(lastLogin),
	}
}

func (r *UserRepo) CountUsers(ctx context.Context) (int, error) {
	count, err := r.queries.CountUsers(ctx)
	return int(count), err
}

func (r *UserRepo) CreateUser(ctx context.Context, u *User) error {
	if u.ID == "" {
		u.ID = uuid.NewString()
	}
	now := time.Now()
	u.CreatedAt = now
	u.UpdatedAt = now
	if u.PlanType == "" {
		u.PlanType = "free"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.queries.CreateUser(ctx, store.CreateUserParams{
		ID:                   u.ID,
		Email:                u.Email,
		Name:                 u.Name,
		PasswordHash:         u.PasswordHash,
		Role:                 string(u.Role),
		IsActive:             u.IsActive,
		EmailVerified:        u.EmailVerified,
		PlanType:             u.PlanType,
		StripeCustomerID:     toNullStringPtr(u.StripeCustomerID),
		StripeSubscriptionID: toNullStringPtr(u.StripeSubscriptionID),
		StripePriceID:        toNullStringPtr(u.StripePriceID),
		CreatedAt:            u.CreatedAt,
		UpdatedAt:            u.UpdatedAt,
	})
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetUserByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("User", email)
	}
	if err != nil {
		return nil, err
	}
	u := mapUserFields(row.ID, row.Email, row.Name, row.PasswordHash, row.Role, row.IsActive, row.EmailVerified, row.PlanType, row.StripeCustomerID, row.StripeSubscriptionID, row.StripePriceID, row.CreatedAt, row.UpdatedAt, row.LastLogin)
	return &u, nil
}

func (r *UserRepo) GetUserByStripeCustomerID(ctx context.Context, stripeCustomerID string) (*User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetUserByStripeCustomerID(ctx, sql.NullString{String: stripeCustomerID, Valid: true})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("User by StripeCustomerID", stripeCustomerID)
	}
	if err != nil {
		return nil, err
	}
	u := mapUserFields(row.ID, row.Email, row.Name, row.PasswordHash, row.Role, row.IsActive, row.EmailVerified, row.PlanType, row.StripeCustomerID, row.StripeSubscriptionID, row.StripePriceID, row.CreatedAt, row.UpdatedAt, row.LastLogin)
	return &u, nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, id string) (*User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	row, err := r.queries.GetUserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, utils.NewNotFoundError("User", id)
	}
	if err != nil {
		return nil, err
	}
	u := mapUserFields(row.ID, row.Email, row.Name, row.PasswordHash, row.Role, row.IsActive, row.EmailVerified, row.PlanType, row.StripeCustomerID, row.StripeSubscriptionID, row.StripePriceID, row.CreatedAt, row.UpdatedAt, row.LastLogin)
	return &u, nil
}

func (r *UserRepo) ListUsers(ctx context.Context, limit, offset int) ([]User, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	total, err := r.queries.CountUsers(ctx)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.queries.ListUsers(ctx, store.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, 0, err
	}
	users := make([]User, 0, len(rows))
	for _, row := range rows {
		u := mapUserFields(row.ID, row.Email, row.Name, row.PasswordHash, row.Role, row.IsActive, row.EmailVerified, row.PlanType, row.StripeCustomerID, row.StripeSubscriptionID, row.StripePriceID, row.CreatedAt, row.UpdatedAt, row.LastLogin)
		u.ProjectsCount = int(row.ProjectsCount)
		u.ServicesCount = int(row.ServicesCount)
		u.APIKeysCount = int(row.ApiKeysCount)
		users = append(users, u)
	}
	return users, int(total), nil
}

func (r *UserRepo) UpdateUser(ctx context.Context, u *User) error {
	u.UpdatedAt = time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.queries.UpdateUser(ctx, store.UpdateUserParams{
		Email:                u.Email,
		Name:                 u.Name,
		PasswordHash:         u.PasswordHash,
		Role:                 string(u.Role),
		IsActive:             u.IsActive,
		EmailVerified:        u.EmailVerified,
		PlanType:             u.PlanType,
		StripeCustomerID:     toNullStringPtr(u.StripeCustomerID),
		StripeSubscriptionID: toNullStringPtr(u.StripeSubscriptionID),
		StripePriceID:        toNullStringPtr(u.StripePriceID),
		LastLogin:            toNullTimePtr(u.LastLogin),
		UpdatedAt:            u.UpdatedAt,
		ID:                   u.ID,
	})
}

func (r *UserRepo) DeleteUser(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	affected, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if affected == 0 {
		return utils.NewNotFoundError("User", id)
	}
	return nil
}

func (r *UserRepo) CreatePAT(ctx context.Context, pat *PersonalAccessToken) error {
	if pat.ID == "" {
		pat.ID = uuid.NewString()
	}
	if pat.CreatedAt.IsZero() {
		pat.CreatedAt = time.Now().UTC()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	err := r.queries.CreatePersonalAccessToken(ctx, store.CreatePersonalAccessTokenParams{
		ID:              pat.ID,
		UserID:          pat.UserID,
		Name:            pat.Name,
		TokenHash:       pat.TokenHash,
		Prefix:          pat.Prefix,
		AccessLevel:     pat.AccessLevel,
		ProjectScope:    pat.ProjectScope,
		AllowedProjects: toNullStringPtr(pat.AllowedProjects),
		ExpiresAt:       toNullTimePtr(pat.ExpiresAt),
		CreatedAt:       pat.CreatedAt,
	})
	if err != nil {
		return fmt.Errorf("failed to create personal access token: %w", err)
	}
	return nil
}

func (r *UserRepo) ListPATs(ctx context.Context, userID string) ([]*PersonalAccessToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rows, err := r.queries.ListPersonalAccessTokensByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list personal access tokens: %w", err)
	}
	var list []*PersonalAccessToken
	for _, row := range rows {
		list = append(list, &PersonalAccessToken{
			ID:              row.ID,
			UserID:          row.UserID,
			Name:            row.Name,
			Prefix:          row.Prefix,
			AccessLevel:     row.AccessLevel,
			ProjectScope:    row.ProjectScope,
			AllowedProjects: fromNullStringPtr(row.AllowedProjects),
			ExpiresAt:       fromNullTimePtr(row.ExpiresAt),
			CreatedAt:       row.CreatedAt,
		})
	}
	return list, nil
}

func (r *UserRepo) DeletePAT(ctx context.Context, id, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	affected, err := r.queries.DeletePersonalAccessToken(ctx, store.DeletePersonalAccessTokenParams{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("failed to delete personal access token: %w", err)
	}
	if affected == 0 {
		return utils.NewNotFoundError("PersonalAccessToken", id)
	}
	return nil
}
