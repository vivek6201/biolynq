"use client"

import * as React from "react"
import useSWR from "swr"
import type { CouponRecord } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { History, Pause, Pencil, Play, Plus } from "lucide-react"
import { toast } from "sonner"

import { FilterPills } from "@/components/filter-pills"
import { PaginationBar } from "@/components/pagination-bar"
import { SearchInput } from "@/components/search-input"
import { CouponFormDialog } from "@/features/coupons/components/coupon-form-dialog"
import { CouponRedemptionsDialog } from "@/features/coupons/components/coupon-redemptions-dialog"
import { api } from "@/lib/api"

const KIND_OPTIONS = [
  { value: "all", label: "All" },
  { value: "discount", label: "Discounts" },
  { value: "voucher", label: "Vouchers" },
]

const STATUS_OPTIONS = [
  { value: "all", label: "Any status" },
  { value: "active", label: "Active" },
  { value: "paused", label: "Paused" },
  { value: "expired", label: "Expired" },
]

function summarizeCoupon(c: CouponRecord): string {
  if (c.kind === "voucher") {
    return `${c.grant_plan_slug?.toUpperCase() ?? "PLAN"} · ${c.grant_duration_months ?? 1}m free`
  }
  if (c.discount_type === "percent") {
    return `${c.discount_value}% off${c.max_discount_inr ? ` (max ₹${c.max_discount_inr})` : ""}`
  }
  return `₹${c.discount_value} off`
}

export function CouponsClient() {
  const [kind, setKind] = React.useState("all")
  const [status, setStatus] = React.useState("all")
  const [search, setSearch] = React.useState("")
  const [debouncedSearch, setDebouncedSearch] = React.useState("")
  const [page, setPage] = React.useState(1)
  const [createOpen, setCreateOpen] = React.useState(false)
  const [editingCoupon, setEditingCoupon] =
    React.useState<CouponRecord | null>(null)
  const [historyCoupon, setHistoryCoupon] =
    React.useState<CouponRecord | null>(null)
  const [togglingId, setTogglingId] = React.useState<string | null>(null)

  React.useEffect(() => {
    const t = setTimeout(() => {
      setDebouncedSearch(search.trim())
      setPage(1)
    }, 300)
    return () => clearTimeout(t)
  }, [search])

  const { data, isLoading, mutate } = useSWR(
    ["admin-coupons", kind, status, debouncedSearch, page],
    () =>
      api.billing.adminListCoupons({
        kind,
        status,
        search: debouncedSearch,
        page,
        page_size: 20,
      }),
  )

  async function handleToggle(c: CouponRecord) {
    setTogglingId(c.id)
    try {
      const updated = await api.billing.adminSetCouponStatus(c.id, !c.is_active)
      toast.success(
        `${updated.code} ${updated.is_active ? "resumed" : "paused"}`,
      )
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to update status",
      )
    } finally {
      setTogglingId(null)
    }
  }

  const items = data?.items ?? []
  const totalPages = Math.max(1, Math.ceil((data?.total ?? 0) / 20))

  return (
    <div className="space-y-5">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex flex-wrap items-center gap-2">
          <FilterPills
            options={KIND_OPTIONS}
            value={kind}
            onChange={(v) => {
              setKind(v)
              setPage(1)
            }}
          />
          <FilterPills
            options={STATUS_OPTIONS}
            value={status}
            onChange={(v) => {
              setStatus(v)
              setPage(1)
            }}
          />
        </div>

        <div className="flex items-center gap-2">
          <div className="w-56">
            <SearchInput
              value={search}
              onChange={setSearch}
              placeholder="Search code..."
            />
          </div>
          <Button
            size="sm"
            onClick={() => {
              setEditingCoupon(null)
              setCreateOpen(true)
            }}
          >
            <Plus className="h-4 w-4" />
            <span>New</span>
          </Button>
        </div>
      </div>

      <div className="overflow-hidden rounded-2xl border border-border/70 bg-card/70">
        {isLoading ? (
          <div className="space-y-3 p-5">
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} className="h-12 w-full rounded-xl" />
            ))}
          </div>
        ) : items.length === 0 ? (
          <div className="px-6 py-12 text-center text-sm text-muted-foreground">
            No coupons or vouchers yet. Click <strong>New</strong> to create
            one.
          </div>
        ) : (
          <div className="divide-y divide-border/60">
            {items.map((c) => (
              <div
                key={c.id}
                className="flex flex-col gap-3 px-5 py-4 text-xs transition hover:bg-muted/20 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-sm font-bold text-foreground">
                      {c.code}
                    </span>
                    <Badge variant="outline" className="text-[10px] capitalize">
                      {c.kind}
                    </Badge>
                    <Badge
                      variant={c.is_active ? "success" : "muted"}
                      className="text-[10px]"
                    >
                      {c.is_active ? "Active" : "Paused"}
                    </Badge>
                    <span className="font-medium text-foreground">
                      {summarizeCoupon(c)}
                    </span>
                  </div>
                  <p className="text-[11px] text-muted-foreground">
                    Used {c.used_count}
                    {c.max_redemptions ? ` / ${c.max_redemptions}` : " (unlimited)"}
                    {" · "}Per user: {c.per_user_limit}
                    {c.first_purchase_only ? " · First purchase only" : ""}
                    {c.expires_at
                      ? ` · Expires ${new Date(c.expires_at).toLocaleDateString()}`
                      : ""}
                    {c.description ? ` · ${c.description}` : ""}
                  </p>
                </div>

                <div className="flex shrink-0 items-center gap-2">
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => setHistoryCoupon(c)}
                  >
                    <History className="h-3.5 w-3.5" />
                    <span>History</span>
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    onClick={() => {
                      setEditingCoupon(c)
                      setCreateOpen(true)
                    }}
                  >
                    <Pencil className="h-3.5 w-3.5" />
                    <span>Edit</span>
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    disabled={togglingId === c.id}
                    onClick={() => handleToggle(c)}
                  >
                    {c.is_active ? (
                      <>
                        <Pause className="h-3.5 w-3.5" />
                        <span>Pause</span>
                      </>
                    ) : (
                      <>
                        <Play className="h-3.5 w-3.5" />
                        <span>Resume</span>
                      </>
                    )}
                  </Button>
                </div>
              </div>
            ))}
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

      <CouponFormDialog
        open={createOpen}
        onOpenChange={(open) => {
          setCreateOpen(open)
          if (!open) setEditingCoupon(null)
        }}
        coupon={editingCoupon}
        onSaved={() => void mutate()}
      />

      <CouponRedemptionsDialog
        coupon={historyCoupon}
        onOpenChange={(open) => {
          if (!open) setHistoryCoupon(null)
        }}
      />
    </div>
  )
}
