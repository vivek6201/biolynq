"use client"

import * as React from "react"
import Link from "next/link"
import useSWR from "swr"
import type { AdminPaymentItem, PaymentStatus } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { FileText, RefreshCw, RotateCcw } from "lucide-react"
import { toast } from "sonner"

import { FilterPills } from "@/components/filter-pills"
import { PaginationBar } from "@/components/pagination-bar"
import { ReasonDialog } from "@/components/reason-dialog"
import { SearchInput } from "@/components/search-input"
import { api } from "@/lib/api"

const API_BASE = (
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080"
).replace(/\/+$/, "")

const STATUS_OPTIONS = [
  { value: "all", label: "All" },
  { value: "paid", label: "Paid" },
  { value: "pending", label: "Pending" },
  { value: "failed", label: "Failed" },
  { value: "refunded", label: "Refunded" },
  { value: "expired", label: "Expired" },
]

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
  return `₹${rupees.toLocaleString("en-IN", {
    maximumFractionDigits: Number.isInteger(rupees) ? 0 : 2,
  })}`
}

function formatDate(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  })
}

export function PaymentsClient() {
  const [status, setStatus] = React.useState("all")
  const [search, setSearch] = React.useState("")
  const [debouncedSearch, setDebouncedSearch] = React.useState("")
  const [page, setPage] = React.useState(1)
  const [reconcilingId, setReconcilingId] = React.useState<string | null>(null)
  const [refundTarget, setRefundTarget] =
    React.useState<AdminPaymentItem | null>(null)
  const [refunding, setRefunding] = React.useState(false)

  React.useEffect(() => {
    const t = setTimeout(() => {
      setDebouncedSearch(search.trim())
      setPage(1)
    }, 300)
    return () => clearTimeout(t)
  }, [search])

  const { data, isLoading, mutate } = useSWR(
    ["admin-payments", status, debouncedSearch, page],
    () =>
      api.billing.adminListPayments({
        status,
        search: debouncedSearch,
        page,
        page_size: 20,
      }),
  )

  async function handleReconcile(item: AdminPaymentItem) {
    setReconcilingId(item.id)
    try {
      const updated = await api.billing.adminReconcilePayment(item.id)
      await mutate()
      if (updated.status === "paid") {
        toast.success(`Verified & upgraded ${updated.user_email}`)
      } else {
        toast.info(`Provider status: ${updated.status}`)
      }
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to reconcile order",
      )
    } finally {
      setReconcilingId(null)
    }
  }

  async function handleRefundConfirm(reason: string) {
    if (!refundTarget) return
    setRefunding(true)
    try {
      await api.billing.adminMarkRefunded(refundTarget.id, {
        reason,
        revert_to_free: true,
      })
      toast.success(
        `Marked refunded & reverted ${refundTarget.user_email} to Free`,
      )
      setRefundTarget(null)
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to mark refunded",
      )
    } finally {
      setRefunding(false)
    }
  }

  const stats = data?.stats
  const items = data?.items ?? []
  const totalPages = Math.max(1, Math.ceil((data?.total ?? 0) / 20))

  return (
    <div className="space-y-6">
      {/* KPI Strip */}
      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <div className="rounded-2xl border border-border/70 bg-card/70 p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
            Total Revenue
          </p>
          <p className="mt-1 text-2xl font-bold tabular-nums">
            {stats ? formatINR(stats.total_revenue_paise) : "—"}
          </p>
        </div>
        <div className="rounded-2xl border border-border/70 bg-card/70 p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
            Paid Orders
          </p>
          <p className="mt-1 text-2xl font-bold tabular-nums text-emerald-600 dark:text-emerald-400">
            {stats?.paid_count ?? "—"}
          </p>
        </div>
        <div className="rounded-2xl border border-border/70 bg-card/70 p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
            Pending
          </p>
          <p className="mt-1 text-2xl font-bold tabular-nums text-amber-600 dark:text-amber-400">
            {stats?.pending_count ?? "—"}
          </p>
        </div>
        <div className="rounded-2xl border border-border/70 bg-card/70 p-4">
          <p className="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
            Failed / Refunded
          </p>
          <p className="mt-1 text-2xl font-bold tabular-nums">
            {stats ? `${stats.failed_count} / ${stats.refunded_count}` : "—"}
          </p>
        </div>
      </div>

      {/* Filters */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <FilterPills
          options={STATUS_OPTIONS}
          value={status}
          onChange={(v) => {
            setStatus(v)
            setPage(1)
          }}
        />
        <div className="w-full sm:w-72">
          <SearchInput
            value={search}
            onChange={setSearch}
            placeholder="Search email, invoice, or order..."
          />
        </div>
      </div>

      {/* Payments Table */}
      <div className="overflow-hidden rounded-2xl border border-border/70 bg-card/70">
        {isLoading ? (
          <div className="space-y-3 p-5">
            {[0, 1, 2, 3].map((i) => (
              <Skeleton key={i} className="h-12 w-full rounded-xl" />
            ))}
          </div>
        ) : items.length === 0 ? (
          <div className="px-6 py-12 text-center text-sm text-muted-foreground">
            No payments match the current filters.
          </div>
        ) : (
          <div className="divide-y divide-border/60">
            {items.map((item) => {
              const badge = STATUS_BADGE[item.status] ?? {
                label: item.status,
                variant: "outline" as const,
              }
              return (
                <div
                  key={item.id}
                  className="flex flex-col gap-3 px-5 py-4 text-xs transition hover:bg-muted/20 lg:flex-row lg:items-center lg:justify-between"
                >
                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Link
                        href={`/users/${item.user_id}`}
                        className="font-semibold text-foreground hover:underline"
                      >
                        {item.user_email || item.user_id}
                      </Link>
                      <Badge variant="outline" className="font-mono text-[10px] uppercase">
                        {item.plan_slug} · {item.duration_months}m
                      </Badge>
                      <Badge variant={badge.variant} className="font-mono text-[10px]">
                        {badge.label}
                      </Badge>
                    </div>
                    <p className="truncate font-mono text-[11px] text-muted-foreground">
                      {formatDate(item.created_at)} · {item.provider}
                      {item.invoice_number ? ` · ${item.invoice_number}` : ""}
                      {item.provider_order_id ? ` · ${item.provider_order_id}` : ""}
                      {item.provider_payment_id ? ` · ${item.provider_payment_id}` : ""}
                    </p>
                    {item.failure_reason ? (
                      <p className="text-[11px] text-destructive">
                        Reason: {item.failure_reason}
                      </p>
                    ) : null}
                  </div>

                  <div className="flex shrink-0 flex-wrap items-center gap-2">
                    <span className="mr-2 text-sm font-bold tabular-nums text-foreground">
                      {formatINR(item.amount_paise)}
                    </span>

                    {item.status === "pending" ? (
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={reconcilingId === item.id}
                        onClick={() => handleReconcile(item)}
                      >
                        <RefreshCw
                          className={
                            reconcilingId === item.id
                              ? "h-3.5 w-3.5 animate-spin"
                              : "h-3.5 w-3.5"
                          }
                        />
                        <span>Reconcile</span>
                      </Button>
                    ) : null}

                    {item.status === "paid" ? (
                      <>
                        <a
                          href={`${API_BASE}/v1/admin/payments/${encodeURIComponent(item.id)}/invoice`}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex h-8 items-center gap-1.5 rounded-lg border border-border bg-background px-3 text-xs font-medium text-foreground transition hover:bg-accent"
                        >
                          <FileText className="h-3.5 w-3.5 text-muted-foreground" />
                          <span>Invoice</span>
                        </a>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => setRefundTarget(item)}
                        >
                          <RotateCcw className="h-3.5 w-3.5" />
                          <span>Mark refunded</span>
                        </Button>
                      </>
                    ) : null}
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </div>

      {totalPages > 1 ? (
        <PaginationBar
          page={page}
          total={data?.total ?? 0}
          limit={20}
          onPageChange={setPage}
        />
      ) : null}

      <ReasonDialog
        open={Boolean(refundTarget)}
        onOpenChange={(open) => {
          if (!open) setRefundTarget(null)
        }}
        title="Mark payment as refunded?"
        description={
          refundTarget
            ? `Records ${refundTarget.invoice_number ?? refundTarget.id.slice(0, 8)} (${formatINR(refundTarget.amount_paise)}) as refunded and reverts ${refundTarget.user_email} back to the Free plan. Issue the actual refund in Razorpay Dashboard first.`
            : ""
        }
        confirmLabel="Mark refunded & revert"
        placeholder="e.g. Duplicate charge refunded via Razorpay #rfnd_..."
        submitting={refunding}
        onConfirm={handleRefundConfirm}
      />
    </div>
  )
}
