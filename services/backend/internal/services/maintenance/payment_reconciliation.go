package maintenance

import (
	"context"
	"time"
)

// DefaultPaymentReconcileInterval controls how often pending payments are checked against providers.
const DefaultPaymentReconcileInterval = 15 * time.Minute

// PaymentReconciler defines the minimal contract for reconciling stale pending payments.
type PaymentReconciler interface {
	ReconcilePending(ctx context.Context, now time.Time) error
}

// ReconcilePendingPaymentsTask returns a maintenance Task that queries providers for pending
// orders whose webhooks may have been delayed or missed, and expires abandoned checkouts.
func ReconcilePendingPaymentsTask(reconciler PaymentReconciler) Task {
	return Task{
		Name:     "reconcile_pending_payments",
		Interval: DefaultPaymentReconcileInterval,
		Run: func(ctx context.Context, now time.Time) error {
			if reconciler == nil {
				return nil
			}
			return reconciler.ReconcilePending(ctx, now)
		},
	}
}
