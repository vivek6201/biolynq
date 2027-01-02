package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	paymentadapter "github.com/vivek6201/biolynq/internal/adapters/payment"
	"github.com/vivek6201/biolynq/internal/models"
	couponrepo "github.com/vivek6201/biolynq/internal/repository/coupon"
	"github.com/vivek6201/biolynq/internal/repository/dberr"
	billingsvc "github.com/vivek6201/biolynq/internal/services/billing"
	"github.com/vivek6201/biolynq/internal/shared"
)

type memCouponRepo struct {
	byID        map[uuid.UUID]*models.Coupon
	byCode      map[string]*models.Coupon
	redemptions []models.CouponRedemption
	users       map[uuid.UUID]*models.User
	paidOrders  map[uuid.UUID]int64
}

func newMemCouponRepo(users map[uuid.UUID]*models.User) *memCouponRepo {
	return &memCouponRepo{
		byID:       make(map[uuid.UUID]*models.Coupon),
		byCode:     make(map[string]*models.Coupon),
		users:      users,
		paidOrders: make(map[uuid.UUID]int64),
	}
}

func (m *memCouponRepo) FindByCode(_ context.Context, code string) (*models.Coupon, error) {
	c, ok := m.byCode[strings.ToUpper(strings.TrimSpace(code))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (m *memCouponRepo) FindByID(_ context.Context, id uuid.UUID) (*models.Coupon, error) {
	c, ok := m.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	cp := *c
	return &cp, nil
}

func (m *memCouponRepo) List(_ context.Context, _ couponrepo.ListFilter) ([]models.Coupon, int64, error) {
	out := make([]models.Coupon, 0, len(m.byID))
	for _, c := range m.byID {
		out = append(out, *c)
	}
	return out, int64(len(out)), nil
}

func (m *memCouponRepo) ListRedemptions(_ context.Context, couponID uuid.UUID, _ int) ([]couponrepo.RedemptionRow, error) {
	var out []couponrepo.RedemptionRow
	for _, r := range m.redemptions {
		if r.CouponID == couponID {
			out = append(out, couponrepo.RedemptionRow{CouponRedemption: r})
		}
	}
	return out, nil
}

func (m *memCouponRepo) ListUserVouchers(_ context.Context, userID uuid.UUID, _ int) ([]couponrepo.UserVoucherRow, error) {
	var out []couponrepo.UserVoucherRow
	for _, r := range m.redemptions {
		if r.UserID != userID {
			continue
		}
		c, ok := m.byID[r.CouponID]
		if !ok || c.Kind != models.CouponKindVoucher {
			continue
		}
		slug, dur := "", 0
		if c.GrantPlanSlug != nil {
			slug = *c.GrantPlanSlug
		}
		if c.GrantDurationMonths != nil {
			dur = *c.GrantDurationMonths
		}
		out = append(out, couponrepo.UserVoucherRow{
			ID:                  r.ID,
			Code:                c.Code,
			GrantPlanSlug:       slug,
			GrantDurationMonths: dur,
			RedeemedAt:          r.RedeemedAt,
		})
	}
	return out, nil
}

func (m *memCouponRepo) FindUserVoucherByID(_ context.Context, redemptionID, userID uuid.UUID) (*couponrepo.UserVoucherRow, error) {
	for _, r := range m.redemptions {
		if r.ID != redemptionID || r.UserID != userID {
			continue
		}
		c, ok := m.byID[r.CouponID]
		if !ok || c.Kind != models.CouponKindVoucher {
			return nil, dberr.ErrNotFound
		}
		slug, dur := "", 0
		if c.GrantPlanSlug != nil {
			slug = *c.GrantPlanSlug
		}
		if c.GrantDurationMonths != nil {
			dur = *c.GrantDurationMonths
		}
		return &couponrepo.UserVoucherRow{
			ID:                  r.ID,
			Code:                c.Code,
			GrantPlanSlug:       slug,
			GrantDurationMonths: dur,
			RedeemedAt:          r.RedeemedAt,
		}, nil
	}
	return nil, dberr.ErrNotFound
}

func (m *memCouponRepo) CountUserRedemptions(_ context.Context, couponID, userID uuid.UUID) (int64, error) {
	var cnt int64
	for _, r := range m.redemptions {
		if r.CouponID == couponID && r.UserID == userID {
			cnt++
		}
	}
	return cnt, nil
}

func (m *memCouponRepo) CountUserPaidOrders(_ context.Context, userID uuid.UUID) (int64, error) {
	return m.paidOrders[userID], nil
}

func (m *memCouponRepo) Create(_ context.Context, c *models.Coupon) error {
	if _, exists := m.byCode[strings.ToUpper(c.Code)]; exists {
		return dberr.ErrConflict
	}
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	cp := *c
	m.byID[cp.ID] = &cp
	m.byCode[strings.ToUpper(cp.Code)] = &cp
	return nil
}

func (m *memCouponRepo) Update(_ context.Context, c *models.Coupon) error {
	cp := *c
	m.byID[cp.ID] = &cp
	m.byCode[strings.ToUpper(cp.Code)] = &cp
	return nil
}

func (m *memCouponRepo) SetActive(_ context.Context, id uuid.UUID, active bool) (*models.Coupon, error) {
	c, ok := m.byID[id]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	c.IsActive = active
	cp := *c
	return &cp, nil
}

func (m *memCouponRepo) RedeemDirectTx(_ context.Context, code string, userID uuid.UUID, now time.Time, planTierCheck func(currentPlan, grantPlan string) error) (*couponrepo.RedeemVoucherResult, error) {
	c, ok := m.byCode[strings.ToUpper(strings.TrimSpace(code))]
	if !ok {
		return nil, dberr.ErrNotFound
	}
	if c.Kind != models.CouponKindVoucher || c.GrantPlanSlug == nil || c.GrantDurationMonths == nil {
		return nil, couponrepo.ErrCouponWrongKind
	}
	if !c.IsActive {
		return nil, couponrepo.ErrCouponInactive
	}
	if c.StartsAt != nil && now.Before(c.StartsAt.UTC()) {
		return nil, couponrepo.ErrCouponNotStarted
	}
	if c.ExpiresAt != nil && !now.Before(c.ExpiresAt.UTC()) {
		return nil, couponrepo.ErrCouponExpired
	}
	if c.MaxRedemptions != nil && c.UsedCount >= *c.MaxRedemptions {
		return nil, couponrepo.ErrCouponExhausted
	}
	uses, _ := m.CountUserRedemptions(context.Background(), c.ID, userID)
	if c.PerUserLimit > 0 && int(uses) >= c.PerUserLimit {
		return nil, couponrepo.ErrCouponUserLimit
	}
	u := m.users[userID]
	grantSlug := *c.GrantPlanSlug
	if planTierCheck != nil {
		if err := planTierCheck(u.EffectivePlan(), grantSlug); err != nil {
			return nil, err
		}
	}
	base := now
	if u.EffectivePlan() == grantSlug && u.PlanExpiresAt != nil && u.PlanExpiresAt.After(now) {
		base = u.PlanExpiresAt.UTC()
	}
	exp := base.AddDate(0, *c.GrantDurationMonths, 0)
	u.Plan = grantSlug
	u.PlanExpiresAt = &exp
	c.UsedCount++
	m.redemptions = append(m.redemptions, models.CouponRedemption{
		ID:         uuid.New(),
		CouponID:   c.ID,
		UserID:     userID,
		RedeemedAt: now,
	})
	cp := *c
	return &couponrepo.RedeemVoucherResult{
		Coupon:        &cp,
		PlanSlug:      grantSlug,
		PlanExpiresAt: exp,
		UserEmail:     u.Email,
	}, nil
}

func TestCouponsAndVouchersRules(t *testing.T) {
	ctx := context.Background()
	userID := uuid.New()
	payRepo := newMemPaymentRepo()
	payRepo.users[userID] = &models.User{
		ID:     userID,
		Email:  "buyer@example.com",
		Status: models.UserStatusActive,
		Plan:   models.UserPlanFree,
	}
	planRepo := &memPlanRepoForBilling{
		plans: map[string]*models.Plan{
			"free":  {ID: uuid.New(), Slug: "free", IsDefault: true, IsActive: true, IsPublic: true},
			"basic": {ID: uuid.New(), Slug: "basic", Name: "Basic", PriceMonthlyINR: 199, PriceAnnualINR: 149, IsActive: true, IsPublic: true},
			"pro":   {ID: uuid.New(), Slug: "pro", Name: "Pro", PriceMonthlyINR: 399, PriceAnnualINR: 299, IsActive: true, IsPublic: true},
		},
	}
	coupons := newMemCouponRepo(payRepo.users)
	reg := paymentadapter.NewRegistry()
	reg.Register(paymentadapter.NewMockProvider("secret"))
	svc := billingsvc.NewService(payRepo, planRepo, reg, nil).WithCoupons(coupons)

	// 1) Percent coupon capped at ₹100, restricted to pro + 12 months.
	maxCap := 100
	maxRed := 2
	created, err := svc.AdminCreateCoupon(ctx, billingsvc.CreateCouponInput{
		Code:                "save50",
		Kind:                "discount",
		DiscountType:        "percent",
		DiscountValue:       50,
		MaxDiscountINR:      &maxCap,
		ApplicablePlans:     []string{"pro"},
		ApplicableDurations: []int{12},
		MaxRedemptions:      &maxRed,
		PerUserLimit:        1,
		FirstPurchaseOnly:   true,
	})
	if err != nil {
		t.Fatalf("AdminCreateCoupon discount: %v", err)
	}
	if created.Code != "SAVE50" {
		t.Fatalf("expected uppercased code SAVE50, got %s", created.Code)
	}

	// Reject wrong plan.
	if _, err := svc.ValidateCoupon(ctx, userID, billingsvc.ValidateCouponInput{
		Code: "SAVE50", PlanSlug: "basic", DurationMonths: 12,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected wrong plan rejected, got %v", err)
	}

	// Reject wrong duration.
	if _, err := svc.ValidateCoupon(ctx, userID, billingsvc.ValidateCouponInput{
		Code: "SAVE50", PlanSlug: "pro", DurationMonths: 1,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected wrong duration rejected, got %v", err)
	}

	// Valid on pro + 12m, capped at ₹100 (10000 paise).
	val, err := svc.ValidateCoupon(ctx, userID, billingsvc.ValidateCouponInput{
		Code: "save50", PlanSlug: "pro", DurationMonths: 12,
	})
	if err != nil {
		t.Fatalf("ValidateCoupon: %v", err)
	}
	if val.DiscountPaise != 10000 || val.FinalPaise != 299*12*100-10000 {
		t.Fatalf("unexpected discount calculation: %+v", val)
	}

	// Kill switch blocks coupon immediately.
	if _, err := svc.AdminSetCouponActive(ctx, created.ID, false); err != nil {
		t.Fatalf("AdminSetCouponActive: %v", err)
	}
	if _, err := svc.ValidateCoupon(ctx, userID, billingsvc.ValidateCouponInput{
		Code: "SAVE50", PlanSlug: "pro", DurationMonths: 12,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected paused coupon rejected, got %v", err)
	}

	// 2) Voucher redemption grants Pro for 3 months, then blocks repeat use by same user.
	dur3 := 3
	max1 := 1
	_, err = svc.AdminCreateCoupon(ctx, billingsvc.CreateCouponInput{
		Code:                "PRO3M",
		Kind:                "voucher",
		GrantPlanSlug:       "pro",
		GrantDurationMonths: &dur3,
		MaxRedemptions:      &max1,
		PerUserLimit:        1,
	})
	if err != nil {
		t.Fatalf("AdminCreateCoupon voucher: %v", err)
	}
	res, err := svc.RedeemVoucher(ctx, userID, billingsvc.RedeemVoucherInput{Code: "pro3m"})
	if err != nil {
		t.Fatalf("RedeemVoucher: %v", err)
	}
	if res.Plan != "pro" || payRepo.users[userID].Plan != "pro" {
		t.Fatalf("expected user upgraded to pro, got %+v", res)
	}
	if _, err := svc.RedeemVoucher(ctx, userID, billingsvc.RedeemVoucherInput{Code: "PRO3M"}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected exhausted voucher rejected, got %v", err)
	}

	// 3) Lower-tier voucher cannot downgrade an active Pro user.
	dur1 := 1
	_, err = svc.AdminCreateCoupon(ctx, billingsvc.CreateCouponInput{
		Code:                "BASIC1M",
		Kind:                "voucher",
		GrantPlanSlug:       "basic",
		GrantDurationMonths: &dur1,
		PerUserLimit:        1,
	})
	if err != nil {
		t.Fatalf("AdminCreateCoupon basic voucher: %v", err)
	}
	if _, err := svc.RedeemVoucher(ctx, userID, billingsvc.RedeemVoucherInput{Code: "BASIC1M"}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected downgrade blocked, got %v", err)
	}

	// 4) 100%-off discount coupon settles directly without Razorpay.
	user2 := uuid.New()
	payRepo.users[user2] = &models.User{
		ID: user2, Email: "free100@example.com", Status: models.UserStatusActive, Plan: models.UserPlanFree,
	}
	_, err = svc.AdminCreateCoupon(ctx, billingsvc.CreateCouponInput{
		Code:          "FREE100",
		Kind:          "discount",
		DiscountType:  "percent",
		DiscountValue: 100,
		PerUserLimit:  1,
	})
	if err != nil {
		t.Fatalf("AdminCreateCoupon FREE100: %v", err)
	}
	co, err := svc.CreateCheckout(ctx, user2, "free100@example.com", "free100", billingsvc.CheckoutInput{
		PlanSlug: "basic", DurationMonths: 1, CouponCode: "free100",
	})
	if err != nil {
		t.Fatalf("CreateCheckout FREE100: %v", err)
	}
	if co.Status != string(models.PaymentStatusPaid) || co.AmountPaise != 0 || payRepo.users[user2].Plan != "basic" {
		t.Fatalf("expected 100%% coupon settled immediately, got %+v userPlan=%s", co, payRepo.users[user2].Plan)
	}

	// 5) AdminUpdateCoupon rejects switching fixed_inr (200) -> percent without lowering value, and rejects <=0 caps.
	fixedCoupon, err := svc.AdminCreateCoupon(ctx, billingsvc.CreateCouponInput{
		Code:          "FLAT200",
		Kind:          "discount",
		DiscountType:  "fixed_inr",
		DiscountValue: 200,
	})
	if err != nil {
		t.Fatalf("AdminCreateCoupon FLAT200: %v", err)
	}
	pctType := "percent"
	if _, err := svc.AdminUpdateCoupon(ctx, fixedCoupon.ID, billingsvc.UpdateCouponInput{
		DiscountType: &pctType,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected fixed_inr 200 -> percent rejected, got %v", err)
	}
	zero := 0
	if _, err := svc.AdminUpdateCoupon(ctx, fixedCoupon.ID, billingsvc.UpdateCouponInput{
		MaxRedemptions: &zero,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected max_redemptions=0 rejected, got %v", err)
	}
	neg := -10
	if _, err := svc.AdminUpdateCoupon(ctx, fixedCoupon.ID, billingsvc.UpdateCouponInput{
		MaxDiscountINR: &neg,
	}); !errors.Is(err, shared.ErrInvalidInput) {
		t.Fatalf("expected negative max_discount_inr rejected, got %v", err)
	}
}
