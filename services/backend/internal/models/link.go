package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BioLink represents a link item displayed on a creator's public Profile page.
// ShortLinkID is optionally set when the user toggles "Convert to Short Link".
type BioLink struct {
	ID             uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	ProfileID      uuid.UUID       `gorm:"type:uuid;index;not null" json:"profile_id"`
	ShortLinkID    *uuid.UUID      `gorm:"type:uuid;uniqueIndex" json:"short_link_id"`
	ShortLink      *ShortLink      `gorm:"foreignKey:ShortLinkID;constraint:OnDelete:SET NULL" json:"short_link,omitempty"`
	Title          string          `gorm:"type:varchar(160);not null" json:"title"`
	URL            string          `gorm:"type:text;not null" json:"url"`
	ThumbnailURL   string          `gorm:"type:text;not null;default:''" json:"thumbnail_url"`
	Position       int             `gorm:"not null;default:0;index" json:"position"`
	IsActive       bool            `gorm:"not null;default:true;index" json:"is_active"`
	IsPinned       bool            `gorm:"not null;default:false;index" json:"is_pinned"`
	DeepLinkConfig json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"deep_link_config"`
	ClickCount     int64           `gorm:"not null;default:0" json:"click_count"`
	CreatedAt      time.Time       `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt      time.Time       `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}

// ShortLink represents a shortened URL (/s/:code) owned by a User.
type ShortLink struct {
	ID             uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID         uuid.UUID       `gorm:"type:uuid;index;not null" json:"user_id"`
	Code           string          `gorm:"type:varchar(32);uniqueIndex;not null" json:"code"`
	TargetURL      string          `gorm:"type:text;not null" json:"target_url"`
	IsCustomAlias  bool            `gorm:"not null;default:false" json:"is_custom_alias"`
	IsActive       bool            `gorm:"not null;default:true;index" json:"is_active"`
	DeepLinkConfig json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"deep_link_config"`
	ExpiresAt      *time.Time      `gorm:"type:timestamptz;index" json:"expires_at"`
	ClickCount     int64           `gorm:"not null;default:0" json:"click_count"`
	CreatedAt      time.Time       `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt      time.Time       `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}
