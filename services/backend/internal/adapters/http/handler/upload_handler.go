package handler

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/adapters/http/middleware"
	"github.com/vivek6201/biolynq/internal/adapters/storage"
	"github.com/vivek6201/biolynq/internal/utils"
)

const presignTTL = 5 * time.Minute

var allowedImageExt = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
	"image/gif":  "gif",
}

var purposeMaxBytes = map[string]int64{
	"avatar":     2 * 1024 * 1024,  // 2 MB
	"thumbnail":  2 * 1024 * 1024,  // 2 MB
	"background": 10 * 1024 * 1024, // 10 MB (supports animated GIFs)
}

// UploadHandler issues short-lived presigned PUT URLs for direct browser-to-S3/R2 uploads.
type UploadHandler struct {
	store storage.ObjectStore
}

// NewUploadHandler creates an UploadHandler backed by any S3-compatible ObjectStore.
func NewUploadHandler(store storage.ObjectStore) *UploadHandler {
	return &UploadHandler{store: store}
}

type presignUploadRequest struct {
	ContentType string `json:"content_type" validate:"required"`
	SizeBytes   int64  `json:"size_bytes" validate:"required,gt=0"`
	Purpose     string `json:"purpose" validate:"required,oneof=avatar thumbnail background"`
}

// Presign returns a signed PUT URL and the final public URL for uploading an image.
func (h *UploadHandler) Presign(c *fiber.Ctx) error {
	if h.store == nil {
		return utils.FailMessage(c, fiber.StatusServiceUnavailable, "STORAGE_UNAVAILABLE", "image uploads are not configured")
	}

	user, ok := middleware.UserFromCtx(c)
	if !ok || user == nil {
		return utils.FailMessage(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
	}

	req, ok := utils.ParseAndValidate[presignUploadRequest](c)
	if !ok {
		return nil
	}

	contentType := strings.ToLower(strings.TrimSpace(req.ContentType))
	ext, allowed := allowedImageExt[contentType]
	if !allowed {
		return utils.FailMessage(c, fiber.StatusBadRequest, "INVALID_FILE_TYPE", "only JPEG, PNG, WebP, and GIF images are allowed")
	}

	maxBytes := purposeMaxBytes[req.Purpose]
	if req.SizeBytes > maxBytes {
		return utils.FailMessage(c, fiber.StatusBadRequest, "FILE_TOO_LARGE", fmt.Sprintf("image must be %d MB or smaller", maxBytes/(1024*1024)))
	}

	key := fmt.Sprintf("%s/%s/%s.%s", req.Purpose, user.UserID.String(), uuid.NewString(), ext)
	uploadURL, err := h.store.PresignPut(c.UserContext(), key, contentType, presignTTL)
	if err != nil {
		return utils.FailMessage(c, fiber.StatusInternalServerError, "PRESIGN_FAILED", "failed to prepare upload URL")
	}

	return utils.OK(c, fiber.Map{
		"upload_url":         uploadURL,
		"public_url":         h.store.PublicURL(key),
		"key":                key,
		"content_type":       contentType,
		"expires_in_seconds": int(presignTTL.Seconds()),
	})
}
