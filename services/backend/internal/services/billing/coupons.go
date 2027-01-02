package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vivek6201/biolynq/internal/models"
	couponrepo "github.com/vivek6201/biolynq/internal/repository/coupon"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	"github.com/vivek6201/biolynq/internal/shared"
	"github.com/vivek6201/biolynq/internal/utils"
)

var couponCodeRegex = regexp.MustCompile(`^[A-Z0-9_-]{3,40}$`)

// WithCoupons attaches the coupon repository to billing.Service.
func (s *Service) WithCoupons(repo couponrepo.Repository) *Service {
	s.coupons = repo
	return s
}

// ValidateCouponInput previews a discount coupon for a specific plan & duration.
type ValidateCouponInput struct {
	Code           string `json:"code" validate:"required,min=3,max=40"`
	PlanSlug       string `json:"plan_slug" validate:"required,min=2,max=64"`
	DurationMonths int    `json:"duration_months" validate:"required,oneof=1 6 12"`
}

// CouponValidationResult is returned by POST /v1/billing/coupons/validate.
type CouponValidationResult struct {
	Code          string `json:"code"`
	Label         string `json:"label"`
	OriginalPaise int    `json:"original_paise"`
	DiscountPaise int    `json:"discount_paise"`
	FinalPaise    int    `json:"final_paise"`
	Currency      string `json:"currency"`
}

// RedeemVoucherInput redeems a free-plan voucher code directly without Razorpay.
type RedeemVoucherInput struct {
	Code string `json:"code" validate:"required,min=3,max=40"`
}

// RedeemVoucherResultDTO is returned to the creator on successful voucher redemption.
type RedeemVoucherResultDTO struct {
	Code          string `json:"code"`
	Plan          string `json:"plan"`
	PlanExpiresAt string `json:"plan_expires_at"`
}

// CreateCouponInput creates a discount coupon or plan voucher in Admin.
type CreateCouponInput struct {
	Code                string     `json:"code" validate:"required,min=3,max=40"`
	Description         string     `json:"description" validate:"omitempty,max=300"`
	Kind                string     `json:"kind" validate:"required,oneof=discount voucher"`
	DiscountType        string     `json:"discount_type" validate:"omitempty,oneof=percent fixed_inr"`
	DiscountValue       int        `json:"discount_value" validate:"min=0"`
	MaxDiscountINR      *int       `json:"max_discount_inr"`
	MinOrderINR         int        `json:"min_order_inr" validate:"min=0"`
	GrantPlanSlug       string     `json:"grant_plan_slug" validate:"omitempty,max=64"`
	GrantDurationMonths *int       `json:"grant_duration_months"`
	ApplicablePlans     []string   `json:"applicable_plans"`
	ApplicableDurations []int      `json:"applicable_durations"`
	MaxRedemptions      *int       `json:"max_redemptions"`
	PerUserLimit        int        `json:"per_user_limit" validate:"min=0"`
	FirstPurchaseOnly   bool       `json:"first_purchase_only"`
	StartsAt            *time.Time `json:"starts_at"`
	ExpiresAt           *time.Time `json:"expires_at"`
	IsActive            *bool      `json:"is_active"`
}

// UpdateCouponInput edits an existing coupon/voucher in Admin.
type UpdateCouponInput struct {
	Description         *string    `json:"description" validate:"omitempty,max=300"`
	DiscountType        *string    `json:"discount_type" validate:"omitempty,oneof=percent fixed_inr"`
	DiscountValue       *int       `json:"discount_value" validate:"omitempty,min=0"`
	MaxDiscountINR      *int       `json:"max_discount_inr"`
	MinOrderINR         *int       `json:"min_order_inr" validate:"omitempty,min=0"`
	ApplicablePlans     *[]string  `json:"applicable_plans"`
	ApplicableDurations *[]int     `json:"applicable_durations"`
	MaxRedemptions      *int       `json:"max_redemptions"`
	PerUserLimit        *int       `json:"per_user_limit" validate:"omitempty,min=0"`
	FirstPurchaseOnly   *bool      `json:"first_purchase_only"`
	StartsAt            *time.Time `json:"starts_at"`
	ExpiresAt           *time.Time `json:"expires_at"`
	IsActive            *bool      `json:"is_active"`
}

// AdminCouponsResponse wraps paginated admin coupon listings.
type AdminCouponsResponse struct {
	Items    []models.Coupon `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// ValidateCoupon checks a discount coupon against all rules and computes the discounted INR amount.
func (s *Service) ValidateCoupon(ctx context.Context, userID uuid.UUID, in ValidateCouponInput) (*CouponValidationResult, error) {
	if s.coupons == nil {
		return nil, fmt.Errorf("%w: coupons are not available", shared.ErrInvalidInput)
	}
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	in.PlanSlug = strings.ToLower(strings.TrimSpace(in.PlanSlug))
	plan, err := s.plans.FindPlanBySlug(ctx, in.PlanSlug)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	originalPaise, err := calculateAmountPaise(plan, in.DurationMonths)
	if err != nil {
		return nil, err
	}

	c, discountPaise, err := s.evaluateDiscountCoupon(ctx, userID, in.Code, plan.Slug, in.DurationMonths, originalPaise, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	finalPaise := originalPaise - discountPaise
	if finalPaise < 0 {
		finalPaise = 0
	}
	return &CouponValidationResult{
		Code:          c.Code,
		Label:         formatCouponLabel(c),
		OriginalPaise: originalPaise,
		DiscountPaise: discountPaise,
		FinalPaise:    finalPaise,
		Currency:      currencyINR,
	}, nil
}

// RedeemVoucher validates and redeems a free-plan voucher atomically (no payment gateway).
func (s *Service) RedeemVoucher(ctx context.Context, userID uuid.UUID, in RedeemVoucherInput) (*RedeemVoucherResultDTO, error) {
	if s.coupons == nil {
		return nil, fmt.Errorf("%w: vouchers are not available", shared.ErrInvalidInput)
	}
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	code := normalizeCode(in.Code)
	if !couponCodeRegex.MatchString(code) {
		return nil, fmt.Errorf("%w: invalid voucher code", shared.ErrInvalidInput)
	}

	res, err := s.coupons.RedeemDirectTx(ctx, code, userID, time.Now().UTC(), func(currentPlan, grantPlan string) error {
		if currentPlan == models.UserPlanFree || currentPlan == grantPlan {
			return nil
		}
		cur, err1 := s.plans.FindPlanBySlug(ctx, currentPlan)
		grt, err2 := s.plans.FindPlanBySlug(ctx, grantPlan)
		if err1 == nil && err2 == nil && cur.PriceMonthlyINR > grt.PriceMonthlyINR {
			return couponrepo.ErrPlanDowngradeBlocked
		}
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, dberr.ErrNotFound), errors.Is(err, couponrepo.ErrCouponWrongKind):
			return nil, fmt.Errorf("%w: invalid voucher code", shared.ErrInvalidInput)
		case errors.Is(err, couponrepo.ErrCouponInactive),
			errors.Is(err, couponrepo.ErrCouponNotStarted),
			errors.Is(err, couponrepo.ErrCouponExpired),
			errors.Is(err, couponrepo.ErrCouponExhausted),
			errors.Is(err, couponrepo.ErrCouponUserLimit),
			errors.Is(err, couponrepo.ErrCouponFirstOrderOnly),
			errors.Is(err, couponrepo.ErrPlanDowngradeBlocked):
			return nil, fmt.Errorf("%w: %s", shared.ErrInvalidInput, rootCauseMessage(err))
		default:
			return nil, err
		}
	}

	if s.cache != nil {
		for _, h := range res.RevokedTokenHashes {
			if h != "" {
				_ = s.cache.Delete(ctx, s.keys.Build("sess", "user", h))
			}
		}
	}
	return &RedeemVoucherResultDTO{
		Code:          res.Coupon.Code,
		Plan:          res.PlanSlug,
		PlanExpiresAt: res.PlanExpiresAt.UTC().Format(time.RFC3339),
	}, nil
}

// ListMyVouchers returns a creator's redeemed voucher history.
func (s *Service) ListMyVouchers(ctx context.Context, userID uuid.UUID, limit int) ([]couponrepo.UserVoucherRow, error) {
	if s.coupons == nil {
		return []couponrepo.UserVoucherRow{}, nil
	}
	return s.coupons.ListUserVouchers(ctx, userID, limit)
}

// AdminListCoupons returns paginated, filtered coupons and vouchers.
func (s *Service) AdminListCoupons(ctx context.Context, filter couponrepo.ListFilter) (*AdminCouponsResponse, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 || filter.PageSize > 100 {
		filter.PageSize = 20
	}
	rows, total, err := s.coupons.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return &AdminCouponsResponse{
		Items:    rows,
		Total:    total,
		Page:     filter.Page,
		PageSize: filter.PageSize,
	}, nil
}

// AdminListCouponRedemptions returns redemption history for a single coupon/voucher.
func (s *Service) AdminListCouponRedemptions(ctx context.Context, couponID uuid.UUID, limit int) ([]couponrepo.RedemptionRow, error) {
	return s.coupons.ListRedemptions(ctx, couponID, limit)
}

// AdminCreateCoupon validates and creates a new discount coupon or voucher.
func (s *Service) AdminCreateCoupon(ctx context.Context, in CreateCouponInput) (*models.Coupon, error) {
	in.Code = normalizeCode(in.Code)
	in.Description = strings.TrimSpace(in.Description)
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	if !couponCodeRegex.MatchString(in.Code) {
		return nil, fmt.Errorf("%w: code must be 3-40 uppercase letters, numbers, _ or -", shared.ErrInvalidInput)
	}
	if in.StartsAt != nil && in.ExpiresAt != nil && !in.ExpiresAt.After(*in.StartsAt) {
		return nil, fmt.Errorf("%w: expires_at must be after starts_at", shared.ErrInvalidInput)
	}
	if in.MaxRedemptions != nil && *in.MaxRedemptions <= 0 {
		return nil, fmt.Errorf("%w: max_redemptions must be greater than zero", shared.ErrInvalidInput)
	}
	if in.MaxDiscountINR != nil && *in.MaxDiscountINR <= 0 {
		return nil, fmt.Errorf("%w: max_discount_inr must be greater than zero", shared.ErrInvalidInput)
	}

	perUser := in.PerUserLimit
	if perUser <= 0 {
		perUser = 1
	}
	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}

	c := &models.Coupon{
		Code:                in.Code,
		Description:         in.Description,
		Kind:                models.CouponKind(in.Kind),
		MinOrderINR:         in.MinOrderINR,
		ApplicablePlans:     marshalStringSlice(in.ApplicablePlans),
		ApplicableDurations: marshalIntSlice(in.ApplicableDurations),
		MaxRedemptions:      in.MaxRedemptions,
		PerUserLimit:        perUser,
		FirstPurchaseOnly:   in.FirstPurchaseOnly,
		StartsAt:            in.StartsAt,
		ExpiresAt:           in.ExpiresAt,
		IsActive:            isActive,
	}

	if c.Kind == models.CouponKindDiscount {
		if in.DiscountType == "" || in.DiscountValue <= 0 {
			return nil, fmt.Errorf("%w: discount_type and positive discount_value are required for discount coupons", shared.ErrInvalidInput)
		}
		if in.DiscountType == string(models.DiscountTypePercent) && in.DiscountValue > 100 {
			return nil, fmt.Errorf("%w: percentage discount cannot exceed 100", shared.ErrInvalidInput)
		}
		dt := models.DiscountType(in.DiscountType)
		c.DiscountType = &dt
		c.DiscountValue = in.DiscountValue
		c.MaxDiscountINR = in.MaxDiscountINR
	} else {
		slug := strings.ToLower(strings.TrimSpace(in.GrantPlanSlug))
		if slug == "" || slug == models.UserPlanFree {
			return nil, fmt.Errorf("%w: a non-free grant_plan_slug is required for vouchers", shared.ErrInvalidInput)
		}
		if in.GrantDurationMonths == nil || *in.GrantDurationMonths <= 0 || *in.GrantDurationMonths > 36 {
			return nil, fmt.Errorf("%w: grant_duration_months must be between 1 and 36", shared.ErrInvalidInput)
		}
		if _, err := s.plans.FindPlanBySlug(ctx, slug); err != nil {
			return nil, fmt.Errorf("%w: grant plan %q not found", shared.ErrInvalidInput, slug)
		}
		c.GrantPlanSlug = &slug
		c.GrantDurationMonths = in.GrantDurationMonths
	}

	if err := s.coupons.Create(ctx, c); err != nil {
		if errors.Is(err, dberr.ErrConflict) {
			return nil, fmt.Errorf("%w: coupon code already exists", shared.ErrInvalidInput)
		}
		return nil, err
	}
	return c, nil
}

// AdminUpdateCoupon edits an existing coupon or voucher.
func (s *Service) AdminUpdateCoupon(ctx context.Context, id uuid.UUID, in UpdateCouponInput) (*models.Coupon, error) {
	if errs := utils.ValidateStruct(&in); errs != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrInvalidInput, errs)
	}
	c, err := s.coupons.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}

	if in.Description != nil {
		c.Description = strings.TrimSpace(*in.Description)
	}
	if in.DiscountType != nil && c.Kind == models.CouponKindDiscount {
		dt := models.DiscountType(*in.DiscountType)
		c.DiscountType = &dt
	}
	if in.DiscountValue != nil && c.Kind == models.CouponKindDiscount {
		if *in.DiscountValue <= 0 {
			return nil, fmt.Errorf("%w: discount_value must be greater than zero", shared.ErrInvalidInput)
		}
		c.DiscountValue = *in.DiscountValue
	}
	if c.Kind == models.CouponKindDiscount && c.DiscountType != nil && *c.DiscountType == models.DiscountTypePercent && c.DiscountValue > 100 {
		return nil, fmt.Errorf("%w: percentage discount cannot exceed 100", shared.ErrInvalidInput)
	}
	if in.MaxDiscountINR != nil {
		if *in.MaxDiscountINR <= 0 {
			return nil, fmt.Errorf("%w: max_discount_inr must be greater than zero", shared.ErrInvalidInput)
		}
		c.MaxDiscountINR = in.MaxDiscountINR
	}
	if in.MinOrderINR != nil {
		c.MinOrderINR = *in.MinOrderINR
	}
	if in.ApplicablePlans != nil {
		c.ApplicablePlans = marshalStringSlice(*in.ApplicablePlans)
	}
	if in.ApplicableDurations != nil {
		c.ApplicableDurations = marshalIntSlice(*in.ApplicableDurations)
	}
	if in.MaxRedemptions != nil {
		if *in.MaxRedemptions <= 0 {
			return nil, fmt.Errorf("%w: max_redemptions must be greater than zero", shared.ErrInvalidInput)
		}
		c.MaxRedemptions = in.MaxRedemptions
	}
	if in.PerUserLimit != nil && *in.PerUserLimit > 0 {
		c.PerUserLimit = *in.PerUserLimit
	}
	if in.FirstPurchaseOnly != nil {
		c.FirstPurchaseOnly = *in.FirstPurchaseOnly
	}
	if in.StartsAt != nil {
		c.StartsAt = in.StartsAt
	}
	if in.ExpiresAt != nil {
		c.ExpiresAt = in.ExpiresAt
	}
	if in.IsActive != nil {
		c.IsActive = *in.IsActive
	}
	if c.StartsAt != nil && c.ExpiresAt != nil && !c.ExpiresAt.After(*c.StartsAt) {
		return nil, fmt.Errorf("%w: expires_at must be after starts_at", shared.ErrInvalidInput)
	}
	if err := s.coupons.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// AdminSetCouponActive toggles the instant pause / kill switch (available to moderator, admin, super_admin).
func (s *Service) AdminSetCouponActive(ctx context.Context, id uuid.UUID, active bool) (*models.Coupon, error) {
	c, err := s.coupons.SetActive(ctx, id, active)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, shared.ErrNotFound
		}
		return nil, err
	}
	return c, nil
}

func (s *Service) evaluateDiscountCoupon(ctx context.Context, userID uuid.UUID, rawCode, planSlug string, durationMonths, originalPaise int, now time.Time) (*models.Coupon, int, error) {
	code := normalizeCode(rawCode)
	if !couponCodeRegex.MatchString(code) {
		return nil, 0, fmt.Errorf("%w: invalid promo code", shared.ErrInvalidInput)
	}
	c, err := s.coupons.FindByCode(ctx, code)
	if err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			return nil, 0, fmt.Errorf("%w: invalid promo code", shared.ErrInvalidInput)
		}
		return nil, 0, err
	}
	if c.Kind != models.CouponKindDiscount || c.DiscountType == nil || c.DiscountValue <= 0 {
		return nil, 0, fmt.Errorf("%w: invalid promo code for checkout", shared.ErrInvalidInput)
	}
	if !c.IsActive {
		return nil, 0, fmt.Errorf("%w: promo code is no longer active", shared.ErrInvalidInput)
	}
	if c.StartsAt != nil && now.Before(c.StartsAt.UTC()) {
		return nil, 0, fmt.Errorf("%w: promo code is not active yet", shared.ErrInvalidInput)
	}
	if c.ExpiresAt != nil && !now.Before(c.ExpiresAt.UTC()) {
		return nil, 0, fmt.Errorf("%w: promo code has expired", shared.ErrInvalidInput)
	}
	if c.MaxRedemptions != nil && c.UsedCount >= *c.MaxRedemptions {
		return nil, 0, fmt.Errorf("%w: promo code limit has been reached", shared.ErrInvalidInput)
	}
	if originalPaise < c.MinOrderINR*100 {
		return nil, 0, fmt.Errorf("%w: order must be at least ₹%d to use this code", shared.ErrInvalidInput, c.MinOrderINR)
	}

	var allowedPlans []string
	_ = json.Unmarshal(c.ApplicablePlans, &allowedPlans)
	if len(allowedPlans) > 0 && !slices.Contains(allowedPlans, planSlug) {
		return nil, 0, fmt.Errorf("%w: promo code does not apply to the %s plan", shared.ErrInvalidInput, planSlug)
	}

	var allowedDurations []int
	_ = json.Unmarshal(c.ApplicableDurations, &allowedDurations)
	if len(allowedDurations) > 0 && !slices.Contains(allowedDurations, durationMonths) {
		return nil, 0, fmt.Errorf("%w: promo code does not apply to the %d-month duration", shared.ErrInvalidInput, durationMonths)
	}

	uses, err := s.coupons.CountUserRedemptions(ctx, c.ID, userID)
	if err != nil {
		return nil, 0, err
	}
	if c.PerUserLimit > 0 && int(uses) >= c.PerUserLimit {
		return nil, 0, fmt.Errorf("%w: you have already used this promo code", shared.ErrInvalidInput)
	}

	if c.FirstPurchaseOnly {
		paidOrders, err := s.coupons.CountUserPaidOrders(ctx, userID)
		if err != nil {
			return nil, 0, err
		}
		if paidOrders > 0 {
			return nil, 0, fmt.Errorf("%w: promo code is valid for first-time purchases only", shared.ErrInvalidInput)
		}
	}

	var discountPaise int
	switch *c.DiscountType {
	case models.DiscountTypePercent:
		discountPaise = (originalPaise * c.DiscountValue) / 100
		if c.MaxDiscountINR != nil && *c.MaxDiscountINR > 0 && discountPaise > *c.MaxDiscountINR*100 {
			discountPaise = *c.MaxDiscountINR * 100
		}
	case models.DiscountTypeFixedINR:
		discountPaise = c.DiscountValue * 100
	}
	if discountPaise > originalPaise {
		discountPaise = originalPaise
	}
	return c, discountPaise, nil
}

func normalizeCode(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func formatCouponLabel(c *models.Coupon) string {
	if c.DiscountType == nil {
		return c.Code
	}
	if *c.DiscountType == models.DiscountTypePercent {
		if c.MaxDiscountINR != nil && *c.MaxDiscountINR > 0 {
			return fmt.Sprintf("%d%% off (max ₹%d)", c.DiscountValue, *c.MaxDiscountINR)
		}
		return fmt.Sprintf("%d%% off", c.DiscountValue)
	}
	return fmt.Sprintf("₹%d off", c.DiscountValue)
}

func marshalStringSlice(in []string) json.RawMessage {
	cleaned := make([]string, 0, len(in))
	for _, s := range in {
		v := strings.ToLower(strings.TrimSpace(s))
		if v != "" && !slices.Contains(cleaned, v) {
			cleaned = append(cleaned, v)
		}
	}
	b, _ := json.Marshal(cleaned)
	return b
}

func marshalIntSlice(in []int) json.RawMessage {
	cleaned := make([]int, 0, len(in))
	for _, n := range in {
		if (n == 1 || n == 6 || n == 12) && !slices.Contains(cleaned, n) {
			cleaned = append(cleaned, n)
		}
	}
	b, _ := json.Marshal(cleaned)
	return b
}

func rootCauseMessage(err error) string {
	for {
		unwrapped := errors.Unwrap(err)
		if unwrapped == nil {
			return err.Error()
		}
		err = unwrapped
	}
}
