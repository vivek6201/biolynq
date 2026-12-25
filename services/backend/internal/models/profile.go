package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Profile represents a user's public Link-in-Bio page.
// Bio links, custom forms, and page themes link to Profile.ID.
type Profile struct {
	ID          uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID      uuid.UUID       `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	Username    string          `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	DisplayName string          `gorm:"type:varchar(120);not null" json:"display_name"`
	Bio         string          `gorm:"type:text;not null;default:''" json:"bio"`
	AvatarURL   string          `gorm:"type:text;not null;default:''" json:"avatar_url"`
	ThemeConfig json.RawMessage `gorm:"type:jsonb;not null;default:'{}'" json:"theme_config"`
	IsPublished bool            `gorm:"not null;default:true" json:"is_published"`
	BioLinks    []BioLink       `gorm:"foreignKey:ProfileID;constraint:OnDelete:CASCADE" json:"bio_links,omitempty"`
	CreatedAt   time.Time       `gorm:"type:timestamptz;not null" json:"created_at"`
	UpdatedAt   time.Time       `gorm:"type:timestamptz;not null" json:"updated_at"`
	DeletedAt   gorm.DeletedAt  `gorm:"index" json:"-"`
}
