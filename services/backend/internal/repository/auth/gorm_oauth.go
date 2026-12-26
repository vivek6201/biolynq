package auth

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
)

// OAuthAccountRepository defines persistence operations for linked external OAuth identities.
type OAuthAccountRepository interface {
	FindByProviderAndID(ctx context.Context, provider, providerUserID string) (*models.OAuthAccount, error)
	Create(ctx context.Context, account *models.OAuthAccount) error
}

type gormOAuthAccountRepo struct {
	db *gorm.DB
}

// NewOAuthAccountRepository constructs a GORM-backed OAuthAccountRepository.
func NewOAuthAccountRepository(db *gorm.DB) OAuthAccountRepository {
	return &gormOAuthAccountRepo{db: db}
}

func (r *gormOAuthAccountRepo) FindByProviderAndID(ctx context.Context, provider, providerUserID string) (*models.OAuthAccount, error) {
	var acct models.OAuthAccount
	err := r.db.WithContext(ctx).
		Where("LOWER(provider) = ? AND provider_user_id = ?", strings.ToLower(strings.TrimSpace(provider)), strings.TrimSpace(providerUserID)).
		First(&acct).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, dberr.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &acct, nil
}

func (r *gormOAuthAccountRepo) Create(ctx context.Context, account *models.OAuthAccount) error {
	return dberr.MapPGError(r.db.WithContext(ctx).Create(account).Error)
}
