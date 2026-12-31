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
import { Input } from "@workspace/ui/components/input"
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
  const [expiresDate, setExpiresDate] = React.useState(() =>
    toDateInputValue(currentExpiresAt),
  )
  const [saving, setSaving] = React.useState(false)

  React.useEffect(() => {
    setSelectedSlug(currentPlan || "free")
  }, [currentPlan])

  React.useEffect(() => {
    setExpiresDate(toDateInputValue(currentExpiresAt))
  }, [currentExpiresAt])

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
  const hasChanges =
    selectedSlug !== (currentPlan || "free") ||
    expiresDate !== toDateInputValue(currentExpiresAt)

  async function handleSave() {
    if (!selectedSlug) return
    setSaving(true)
    try {
      const expiresAt = expiresDate
        ? new Date(`${expiresDate}T23:59:59.000Z`).toISOString()
        : null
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

            <div className="space-y-1.5 sm:w-48">
              <label className="text-xs font-medium text-muted-foreground">
                Expires on (optional)
              </label>
              <Input
                type="date"
                value={expiresDate}
                disabled={saving}
                onChange={(e) => setExpiresDate(e.target.value)}
                className="h-9 text-xs"
              />
            </div>

            <div className="flex items-center gap-2">
              {expiresDate ? (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  disabled={saving}
                  onClick={() => setExpiresDate("")}
                  className="h-9 text-xs"
                >
                  Clear date
                </Button>
              ) : null}
              <Button
                type="button"
                size="sm"
                disabled={saving || !selectedSlug || !hasChanges}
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
