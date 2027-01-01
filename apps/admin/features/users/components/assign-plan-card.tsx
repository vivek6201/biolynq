"use client"

import * as React from "react"
import useSWR from "swr"
import { ApiError } from "@workspace/api-client"
import { Badge } from "@workspace/ui/components/badge"
import { Button } from "@workspace/ui/components/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { DatePicker } from "@workspace/ui/components/date-picker"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"
import { Loader2, Lock } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/lib/api"

interface AssignPlanCardProps {
  userId: string
  currentPlan: string
  currentExpiresAt: string | null
  canManage: boolean
  onAssigned: () => Promise<unknown> | void
}

type DurationPreset = "1m" | "6m" | "1y" | "lifetime" | "custom"

const DURATION_ITEMS: { value: DurationPreset; label: string }[] = [
  { value: "1m", label: "1 month" },
  { value: "6m", label: "6 months" },
  { value: "1y", label: "1 year" },
  { value: "lifetime", label: "Lifetime (no expiry)" },
  { value: "custom", label: "Custom date" },
]

function addMonthsDateInput(months: number): string {
  const d = new Date()
  d.setUTCMonth(d.getUTCMonth() + months)
  return d.toISOString().slice(0, 10)
}

function toDateInputValue(iso: string | null): string {
  if (!iso) return ""
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ""
  return d.toISOString().slice(0, 10)
}

export function AssignPlanCard({
  userId,
  currentPlan,
  currentExpiresAt,
  canManage,
  onAssigned,
}: AssignPlanCardProps) {
  const { data: plans, isLoading: plansLoading } = useSWR("admin-plans", () =>
    api.admin.listPlans(),
  )

  const [selectedSlug, setSelectedSlug] = React.useState(currentPlan || "free")
  const [duration, setDuration] = React.useState<DurationPreset>(() =>
    currentExpiresAt ? "custom" : "lifetime",
  )
  const [expiresDate, setExpiresDate] = React.useState(() =>
    toDateInputValue(currentExpiresAt),
  )
  const [saving, setSaving] = React.useState(false)

  React.useEffect(() => {
    setSelectedSlug(currentPlan || "free")
  }, [currentPlan])

  React.useEffect(() => {
    const dateVal = toDateInputValue(currentExpiresAt)
    setExpiresDate(dateVal)
    setDuration(dateVal ? "custom" : "lifetime")
  }, [currentExpiresAt])

  function handleDurationChange(next: DurationPreset) {
    setDuration(next)
    if (next === "1m") setExpiresDate(addMonthsDateInput(1))
    else if (next === "6m") setExpiresDate(addMonthsDateInput(6))
    else if (next === "1y") setExpiresDate(addMonthsDateInput(12))
    else if (next === "lifetime") setExpiresDate("")
  }

  const activePlans = React.useMemo(
    () => (plans ?? []).filter((p) => p.is_active),
    [plans],
  )

  const planItems = React.useMemo(
    () =>
      activePlans.map((p) => ({
        value: p.slug,
        label: p.is_public ? p.name : `${p.name} (Private)`,
      })),
    [activePlans],
  )

  const activePlanMeta = activePlans.find((p) => p.slug === (currentPlan || "free"))
  const selectedPlanMeta = activePlans.find((p) => p.slug === selectedSlug)
  const isDefaultSelected = Boolean(
    selectedPlanMeta?.is_default || selectedSlug === "free",
  )
  const hasChanges =
    selectedSlug !== (currentPlan || "free") ||
    (!isDefaultSelected && expiresDate !== toDateInputValue(currentExpiresAt))

  async function handleSave() {
    if (!selectedSlug) return
    setSaving(true)
    try {
      const expiresAt =
        isDefaultSelected || duration === "lifetime" || !expiresDate
          ? null
          : new Date(`${expiresDate}T23:59:59.000Z`).toISOString()
      await api.admin.assignUserPlan(userId, {
        plan_slug: selectedSlug,
        expires_at: expiresAt,
      })
      toast.success(`Assigned "${selectedSlug}" plan`)
      await onAssigned()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to assign plan",
      )
    } finally {
      setSaving(false)
    }
  }

  return (
    <Card size="sm">
      <CardHeader className="pb-3">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <CardTitle className="text-sm font-semibold">
              Subscription Plan
            </CardTitle>
            <CardDescription className="text-xs">
              Assign any active plan—including private enterprise plans—with an
              optional expiry date.
            </CardDescription>
          </div>
          <div className="flex items-center gap-2">
            <Badge variant="default" className="font-mono text-[10px] uppercase">
              {currentPlan || "free"}
            </Badge>
            {activePlanMeta && !activePlanMeta.is_public ? (
              <Badge
                variant="muted"
                className="inline-flex items-center gap-1 font-mono text-[10px]"
              >
                <Lock className="h-2.5 w-2.5" />
                Private
              </Badge>
            ) : null}
          </div>
        </div>
      </CardHeader>
      <CardContent>
        {canManage ? (
          <div className="flex flex-col gap-3 sm:flex-row sm:items-end">
            <div className="flex-1 space-y-1.5">
              <label className="text-xs font-medium text-muted-foreground">
                Plan
              </label>
              <Select
                value={selectedSlug || null}
                onValueChange={(value) => setSelectedSlug(value ?? "")}
                disabled={plansLoading || saving || activePlans.length === 0}
                items={planItems}
              >
                <SelectTrigger className="h-9 w-full text-xs">
                  <SelectValue
                    placeholder={
                      plansLoading ? "Loading plans…" : "Select a plan"
                    }
                  />
                </SelectTrigger>
                <SelectContent align="start" className="min-w-[240px]">
                  {activePlans.map((plan) => (
                    <SelectItem
                      key={plan.id}
                      value={plan.slug}
                      className="text-xs"
                    >
                      <span className="flex items-center gap-2">
                        <span>{plan.name}</span>
                        <span className="font-mono text-[10px] text-muted-foreground">
                          ₹{plan.price_monthly_inr}/mo
                        </span>
                        {!plan.is_public ? (
                          <span className="rounded bg-violet-500/15 px-1.5 py-0.5 font-mono text-[9px] text-violet-700 dark:text-violet-300">
                            Private
                          </span>
                        ) : null}
                      </span>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {isDefaultSelected ? (
              <div className="flex h-9 items-center rounded-lg border border-dashed border-border/80 bg-muted/30 px-3 text-xs text-muted-foreground sm:w-48">
                No expiry (default plan)
              </div>
            ) : (
              <>
                <div className="space-y-1.5 sm:w-48">
                  <label className="text-xs font-medium text-muted-foreground">
                    Duration
                  </label>
                  <Select
                    value={duration}
                    onValueChange={(value) =>
                      handleDurationChange((value as DurationPreset) || "lifetime")
                    }
                    disabled={saving}
                    items={DURATION_ITEMS}
                  >
                    <SelectTrigger className="h-9 w-full text-xs">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent align="start">
                      {DURATION_ITEMS.map((item) => (
                        <SelectItem
                          key={item.value}
                          value={item.value}
                          className="text-xs"
                        >
                          {item.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>

                {duration === "custom" ? (
                  <div className="space-y-1.5 sm:w-48">
                    <label className="text-xs font-medium text-muted-foreground">
                      Expires on
                    </label>
                    <DatePicker
                      value={expiresDate}
                      disabled={saving}
                      onChange={setExpiresDate}
                      placeholder="Pick expiry date"
                    />
                  </div>
                ) : null}
              </>
            )}

            <div className="flex items-center gap-2">
              <Button
                type="button"
                size="sm"
                disabled={
                  saving ||
                  !selectedSlug ||
                  !hasChanges ||
                  (!isDefaultSelected && duration === "custom" && !expiresDate)
                }
                onClick={() => void handleSave()}
                className="h-9"
              >
                {saving ? (
                  <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
                ) : null}
                <span>Assign plan</span>
              </Button>
            </div>
          </div>
        ) : (
          <p className="text-xs text-muted-foreground">
            Current plan:{" "}
            <span className="font-mono font-medium text-foreground">
              {currentPlan || "free"}
            </span>
            {currentExpiresAt
              ? ` · expires ${toDateInputValue(currentExpiresAt)}`
              : " · no expiry"}
          </p>
        )}
      </CardContent>
    </Card>
  )
}
