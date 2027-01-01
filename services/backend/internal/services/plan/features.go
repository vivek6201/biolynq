package plan

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/vivek6201/biolynq/internal/models"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

// ListFeatures returns the full platform feature catalog for admin dropdowns.
func (s *Service) ListFeatures(ctx context.Context) ([]models.Feature, error) {
	items, err := s.repo.ListFeatures(ctx)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []models.Feature{}
	}
	return items, nil
}

// CreateFeature registers a new capability in the platform feature catalog.
func (s *Service) CreateFeature(ctx context.Context, in CreateFeatureInput) (*models.Feature, error) {
	in.Key = strings.ToLower(strings.TrimSpace(in.Key))
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Category = strings.ToLower(strings.TrimSpace(in.Category))
	if in.Category == "" {
		in.Category = "general"
	}

	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if !slugRegex.MatchString(in.Key) {
		return nil, fmt.Errorf("%w: key must be 3-64 lowercase letters, numbers, _ or -", shared.ErrInvalidInput)
	}

	f := &models.Feature{
		Key:         in.Key,
		Name:        in.Name,
		Description: in.Description,
		ValueType:   in.ValueType,
		Category:    in.Category,
		IsAvailable: in.IsAvailable,
	}
	if err := s.repo.CreateFeature(ctx, f); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, fmt.Errorf("%w: feature key already exists", shared.ErrInvalidInput)
		}
		return nil, err
	}
	return f, nil
}

// UpdateFeature modifies a catalog feature's metadata, value type, or availability status.
func (s *Service) UpdateFeature(ctx context.Context, key string, in UpdateFeatureInput) (*models.Feature, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	f, err := s.repo.FindFeatureByKey(ctx, key)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	if in.Name != nil {
		f.Name = strings.TrimSpace(*in.Name)
	}
	if in.Description != nil {
		f.Description = strings.TrimSpace(*in.Description)
	}
	if in.ValueType != nil {
		f.ValueType = *in.ValueType
	}
	if in.Category != nil {
		cat := strings.ToLower(strings.TrimSpace(*in.Category))
		if cat == "" {
			cat = "general"
		}
		f.Category = cat
	}
	if in.IsAvailable != nil {
		f.IsAvailable = *in.IsAvailable
	}
	if err := s.repo.UpdateFeature(ctx, f); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.Delete(ctx, s.keys.Build("plan", "public"))
	}
	return f, nil
}

func (s *Service) validateAndBuildFeatures(ctx context.Context, inputs []PlanFeatureInput) ([]models.PlanFeature, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	out := make([]models.PlanFeature, 0, len(inputs))

	for _, f := range inputs {
		key := strings.ToLower(strings.TrimSpace(f.FeatureKey))
		if key == "" {
			continue
		}
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("%w: duplicate feature key %q", shared.ErrInvalidInput, key)
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
		out = append(out, models.PlanFeature{
			FeatureKey: key,
			Enabled:    f.Enabled,
			LimitValue: f.LimitValue,
		})
	}

	exists, err := s.repo.FeaturesExist(ctx, keys)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: one or more feature keys do not exist in the catalog", shared.ErrInvalidInput)
	}
	return out, nil
}
