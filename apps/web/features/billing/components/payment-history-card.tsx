"use client"

import * as React from "react"
import useSWR from "swr"
import type { PaymentStatus, PaymentSummary } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { FileText, RefreshCw } from "lucide-react"
import { toast } from "sonner"

import { useAuthStore } from "@/features/auth/store/auth-store"
import { api } from "@/lib/api"

const STATUS_BADGE: Record<
  PaymentStatus,
  {
    label: string
    variant: "default" | "success" | "destructive" | "muted" | "outline"
  }
> = {
  paid: { label: "Paid", variant: "success" },
  pending: { label: "Pending", variant: "outline" },
  failed: { label: "Failed", variant: "destructive" },
  refunded: { label: "Refunded", variant: "muted" },
  expired: { label: "Expired", variant: "muted" },
}

function formatINR(paise: number): string {
  const rupees = paise / 100
  return `₹${Number.isInteger(rupees) ? rupees : rupees.toFixed(2)}`
}

function formatDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleDateString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
  })
}

export function PaymentHistoryCard() {
  const hydrate = useAuthStore((s) => s.hydrate)
  const {
    data: payments = [],
    isLoading,
    mutate,
  } = useSWR("billing-payments", () => api.billing.listPayments(25))
  const { data: vouchers = [], isLoading: vouchersLoading } = useSWR(
    "billing-vouchers",
    () => api.billing.listMyVouchers(25),
  )
  const [checkingId, setCheckingId] = React.useState<string | null>(null)

  async function handleCheckStatus(item: PaymentSummary) {
    setCheckingId(item.id)
    try {
      const updated = await api.billing.getOrder(item.id)
      if (updated.status !== item.status) {
        await mutate(
          (prev) =>
            prev?.map((row) => (row.id === updated.id ? updated : row)) ?? prev,
          { revalidate: false },
        )
      }
      if (updated.status === "paid") {
        await hydrate(true)
        toast.success("Payment confirmed! Your plan is now active.")
      } else if (updated.status === "pending") {
        toast.info("Still waiting for confirmation from the payment provider.")
      } else {
        toast.error(`Payment status: ${updated.status}`)
      }
    } catch {
      toast.error("Could not refresh payment status")
    } finally {
      setCheckingId(null)
    }
  }

  if (isLoading || vouchersLoading) {
    return (
      <div className="rounded-2xl border border-border/70 bg-card/60 px-6 py-8 text-sm text-muted-foreground">
        Loading payment history…
      </div>
    )
  }

  if (payments.length === 0 && vouchers.length === 0) {
    return (
      <div className="rounded-2xl border border-dashed border-border/80 bg-muted/15 px-6 py-12 text-center">
        <p className="text-sm font-medium text-foreground">No payments yet</p>
        <p className="mt-1 text-xs text-muted-foreground">
          Your completed orders, redeemed vouchers, and printable invoices will
          appear here.
        </p>
      </div>
    )
  }

  return (
    <div className="overflow-hidden rounded-2xl border border-border/70 bg-card/70">
      <div className="divide-y divide-border/60">
        {vouchers.map((v) => (
          <div
            key={`voucher-${v.id}`}
            className="flex flex-col gap-3 px-5 py-4 transition-colors hover:bg-muted/20 sm:flex-row sm:items-center sm:justify-between sm:px-6"
          >
            <div className="min-w-0 space-y-1">
              <div className="flex flex-wrap items-center gap-2.5">
                <span className="text-sm font-medium capitalize text-foreground">
                  {v.grant_plan_slug} plan
                </span>
                <span className="text-xs text-muted-foreground">
                  {v.grant_duration_months} month
                  {v.grant_duration_months === 1 ? "" : "s"}
                </span>
                <Badge variant="default" className="font-mono text-[10px]">
                  Voucher
                </Badge>
              </div>
              <p className="truncate font-mono text-[11px] text-muted-foreground">
                {formatDate(v.redeemed_at)} · {v.code}
              </p>
            </div>
            <div className="flex shrink-0 items-center justify-between gap-4 sm:justify-end">
              <span className="text-sm font-semibold tabular-nums text-emerald-600 dark:text-emerald-400">
                Free
              </span>
              <a
                href={`/dashboard/billing/voucher/${encodeURIComponent(v.id)}`}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex h-8 items-center gap-1.5 rounded-full border border-border bg-background px-3.5 text-xs font-medium text-foreground transition hover:bg-accent"
              >
                <FileText className="h-3.5 w-3.5 text-muted-foreground" />
                <span>Receipt</span>
              </a>
            </div>
          </div>
        ))}
        {payments.map((item) => {
          const badge = STATUS_BADGE[item.status] ?? {
            label: item.status,
            variant: "outline" as const,
          }
          return (
            <div
              key={item.id}
              className="flex flex-col gap-3 px-5 py-4 transition-colors hover:bg-muted/20 sm:flex-row sm:items-center sm:justify-between sm:px-6"
            >
              <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-2.5">
                  <span className="text-sm font-medium capitalize text-foreground">
                    {item.plan_slug} plan
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {item.duration_months} month
                    {item.duration_months === 1 ? "" : "s"}
                  </span>
                  <Badge
                    variant={badge.variant}
                    className="font-mono text-[10px]"
                  >
                    {badge.label}
                  </Badge>
                </div>
                <p className="truncate font-mono text-[11px] text-muted-foreground">
                  {formatDate(item.created_at)}
                  {item.invoice_number
                    ? ` · ${item.invoice_number}`
                    : ` · Order ${item.id.slice(0, 8)}`}
                  {item.provider_payment_id
                    ? ` · ${item.provider_payment_id}`
                    : ""}
                </p>
              </div>

              <div className="flex shrink-0 items-center justify-between gap-4 sm:justify-end">
                <span className="text-sm font-semibold tabular-nums text-foreground">
                  {formatINR(item.amount_paise)}
                </span>

                {item.status === "paid" ? (
                  <a
                    href={`/dashboard/billing/invoice/${encodeURIComponent(item.id)}`}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="inline-flex h-8 items-center gap-1.5 rounded-full border border-border bg-background px-3.5 text-xs font-medium text-foreground transition hover:bg-accent"
                  >
                    <FileText className="h-3.5 w-3.5 text-muted-foreground" />
                    <span>Invoice</span>
                  </a>
                ) : item.status === "pending" ? (
                  <button
                    type="button"
                    disabled={checkingId === item.id}
                    onClick={() => handleCheckStatus(item)}
                    className="inline-flex h-8 items-center gap-1.5 rounded-full border border-border bg-background px-3.5 text-xs font-medium text-foreground transition hover:bg-accent disabled:opacity-50"
                  >
                    <RefreshCw
                      className={
                        checkingId === item.id
                          ? "h-3.5 w-3.5 animate-spin text-muted-foreground"
                          : "h-3.5 w-3.5 text-muted-foreground"
                      }
                    />
                    <span>Check status</span>
                  </button>
                ) : null}
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
}
