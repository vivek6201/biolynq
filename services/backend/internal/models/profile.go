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
	ID          uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	UserID      uuid.UUID       `gorm:"type:uuid;uniqueIndex;not null"`
	Username    string          `gorm:"type:varchar(64);uniqueIndex;not null"`
	DisplayName string          `gorm:"type:varchar(120);not null"`
	Bio         string          `gorm:"type:text;not null;default:''"`
	AvatarURL   string          `gorm:"type:text;not null;default:''"`
	ThemeConfig json.RawMessage `gorm:"type:jsonb;not null;default:'{}'"`
	IsPublished bool            `gorm:"not null;default:true"`
	BioLinks    []BioLink       `gorm:"foreignKey:ProfileID;constraint:OnDelete:CASCADE"`
	CreatedAt   time.Time       `gorm:"type:timestamptz;not null"`
	UpdatedAt   time.Time       `gorm:"type:timestamptz;not null"`
	DeletedAt   gorm.DeletedAt  `gorm:"index" json:"-"`
}
