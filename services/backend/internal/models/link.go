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
	ID             uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ProfileID      uuid.UUID       `gorm:"type:uuid;index;not null"`
	ShortLinkID    *uuid.UUID      `gorm:"type:uuid;uniqueIndex"`
	ShortLink      *ShortLink      `gorm:"foreignKey:ShortLinkID;constraint:OnDelete:SET NULL"`
	Title          string          `gorm:"type:varchar(160);not null"`
	URL            string          `gorm:"type:text;not null"`
	Position       int             `gorm:"not null;default:0;index"`
	IsActive       bool            `gorm:"not null;default:true;index"`
	IsPinned       bool            `gorm:"not null;default:false;index"`
	DeepLinkConfig json.RawMessage `gorm:"type:jsonb;not null;default:'{}'"`
	ClickCount     int64           `gorm:"not null;default:0"`
	CreatedAt      time.Time       `gorm:"type:timestamptz;not null"`
	UpdatedAt      time.Time       `gorm:"type:timestamptz;not null"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}

// ShortLink represents a shortened URL (/s/:code) owned by a User.
type ShortLink struct {
	ID             uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID         uuid.UUID       `gorm:"type:uuid;index;not null"`
	Code           string          `gorm:"type:varchar(32);uniqueIndex;not null"`
	TargetURL      string          `gorm:"type:text;not null"`
	IsCustomAlias  bool            `gorm:"not null;default:false"`
	IsActive       bool            `gorm:"not null;default:true;index"`
	DeepLinkConfig json.RawMessage `gorm:"type:jsonb;not null;default:'{}'"`
	ExpiresAt      *time.Time      `gorm:"type:timestamptz;index"`
	ClickCount     int64           `gorm:"not null;default:0"`
	CreatedAt      time.Time       `gorm:"type:timestamptz;not null"`
	UpdatedAt      time.Time       `gorm:"type:timestamptz;not null"`
	DeletedAt      gorm.DeletedAt  `gorm:"index" json:"-"`
}
