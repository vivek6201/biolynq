"use client"

import * as React from "react"
import {
  ApiError,
  type FeatureCatalogItem,
  type PlanFeatureInput,
  type PlanRecord,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { Input } from "@workspace/ui/components/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select"
import { Switch } from "@workspace/ui/components/switch"
import { Textarea } from "@workspace/ui/components/textarea"
import { Loader2, Plus, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { api } from "@/lib/api"

interface PlanFormDialogProps {
  open: boolean
  plan: PlanRecord | null
  catalog: FeatureCatalogItem[]
  onOpenChange: (open: boolean) => void
  onSaved: () => void
}

export function PlanFormDialog({
  open,
  plan,
  catalog,
  onOpenChange,
  onSaved,
}: PlanFormDialogProps) {
  const isEditing = Boolean(plan)

  const [slug, setSlug] = React.useState("")
  const [name, setName] = React.useState("")
  const [description, setDescription] = React.useState("")
  const [badge, setBadge] = React.useState("")
  const [monthlyINR, setMonthlyINR] = React.useState("0")
  const [annualINR, setAnnualINR] = React.useState("0")
  const [isPublic, setIsPublic] = React.useState(true)
  const [isActive, setIsActive] = React.useState(true)
  const [sortOrder, setSortOrder] = React.useState("0")
  const [features, setFeatures] = React.useState<PlanFeatureInput[]>([])
  const [selectedKey, setSelectedKey] = React.useState("")
  const [submitting, setSubmitting] = React.useState(false)

  const catalogMap = React.useMemo(
    () => new Map(catalog.map((f) => [f.key, f])),
    [catalog],
  )

  React.useEffect(() => {
    if (!open) return
    if (plan) {
      setSlug(plan.slug)
      setName(plan.name)
      setDescription(plan.description ?? "")
      setBadge(plan.badge ?? "")
      setMonthlyINR(String(plan.price_monthly_inr))
      setAnnualINR(String(plan.price_annual_inr))
      setIsPublic(plan.is_public)
      setIsActive(plan.is_active)
      setSortOrder(String(plan.sort_order))
      setFeatures(
        (plan.features ?? []).map((pf) => ({
          feature_key: pf.feature_key,
          enabled: pf.enabled,
          limit_value: pf.limit_value ?? null,
        })),
      )
    } else {
      setSlug("")
      setName("")
      setDescription("")
      setBadge("")
      setMonthlyINR("0")
      setAnnualINR("0")
      setIsPublic(false)
      setIsActive(true)
      setSortOrder("10")
      setFeatures([])
    }
    setSelectedKey("")
  }, [open, plan])

  const attachedKeys = new Set(features.map((f) => f.feature_key))
  const availableFeatures = catalog.filter((f) => !attachedKeys.has(f.key))

  function addFeature() {
    if (!selectedKey) return
    const meta = catalogMap.get(selectedKey)
    if (!meta) return
    setFeatures((prev) => [
      ...prev,
      {
        feature_key: meta.key,
        enabled: true,
        limit_value: meta.value_type === "limit" ? 10 : null,
      },
    ])
    setSelectedKey("")
  }

  function removeFeature(key: string) {
    setFeatures((prev) => prev.filter((f) => f.feature_key !== key))
  }

  function updateFeature(
    key: string,
    patch: Partial<Pick<PlanFeatureInput, "enabled" | "limit_value">>,
  ) {
    setFeatures((prev) =>
      prev.map((f) => (f.feature_key === key ? { ...f, ...patch } : f)),
    )
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    if (!name.trim()) {
      toast.error("Plan name is required")
      return
    }
    if (!isEditing && !slug.trim()) {
      toast.error("Plan slug is required")
      return
    }

    const toInt = (v: string) => Math.max(0, Math.round(Number(v || 0)))

    setSubmitting(true)
    try {
      if (isEditing && plan) {
        await api.admin.updatePlan(plan.id, {
          name: name.trim(),
          description: description.trim(),
          badge: badge.trim(),
          price_monthly_inr: toInt(monthlyINR),
          price_annual_inr: toInt(annualINR),
          is_public: isPublic,
          is_active: isActive,
          sort_order: Number(sortOrder || 0),
          features,
        })
        toast.success(`Updated "${name.trim()}"`)
      } else {
        await api.admin.createPlan({
          slug: slug.trim().toLowerCase(),
          name: name.trim(),
          description: description.trim(),
          badge: badge.trim(),
          price_monthly_usd: 0,
          price_annual_usd: 0,
          price_monthly_inr: toInt(monthlyINR),
          price_annual_inr: toInt(annualINR),
          is_public: isPublic,
          is_active: isActive,
          sort_order: Number(sortOrder || 0),
          features,
        })
        toast.success(`Created plan "${name.trim()}"`)
      }
      onOpenChange(false)
      onSaved()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to save plan",
      )
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={(next) => !submitting && onOpenChange(next)}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>
            {isEditing ? `Edit plan: ${plan?.name}` : "Create plan"}
          </DialogTitle>
          <DialogDescription className="text-xs">
            Configure pricing, visibility, and select features from the catalog
            dropdown. Private plans stay hidden from <code>/pricing</code> for
            custom/enterprise deals.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-5">
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Slug</label>
              <Input
                value={slug}
                disabled={isEditing}
                onChange={(e) =>
                  setSlug(
                    e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, ""),
                  )
                }
                placeholder="enterprise-acme"
                className="font-mono text-xs"
              />
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Plan name</label>
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Enterprise Acme"
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <label className="text-xs font-medium">Description</label>
            <Textarea
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              rows={2}
              placeholder="Custom plan for partner teams"
              className="resize-none"
            />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Badge (optional)</label>
              <Input
                value={badge}
                onChange={(e) => setBadge(e.target.value)}
                placeholder="Enterprise / Most popular"
              />
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Sort order</label>
              <Input
                type="number"
                value={sortOrder}
                onChange={(e) => setSortOrder(e.target.value)}
              />
            </div>
          </div>

          {/* Pricing (INR) */}
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <label className="text-xs font-medium">Price (₹ / mo)</label>
              <Input
                type="number"
                min="0"
                value={monthlyINR}
                onChange={(e) => setMonthlyINR(e.target.value)}
              />
            </div>
            <div className="space-y-1.5">
              <label className="text-xs font-medium">
                Price (₹ / mo, billed annually)
              </label>
              <Input
                type="number"
                min="0"
                value={annualINR}
                onChange={(e) => setAnnualINR(e.target.value)}
              />
            </div>
          </div>

          {/* Visibility toggles */}
          <div className="flex flex-wrap items-center gap-6 rounded-xl border border-border/70 bg-muted/30 px-4 py-3">
            <label className="flex items-center gap-2.5 text-xs font-medium">
              <Switch checked={isPublic} onCheckedChange={setIsPublic} />
              <span>Public (show on /pricing)</span>
            </label>
            <label className="flex items-center gap-2.5 text-xs font-medium">
              <Switch checked={isActive} onCheckedChange={setIsActive} />
              <span>Active</span>
            </label>
          </div>

          {/* Dynamic Feature Dropdown */}
          <div className="space-y-3 rounded-xl border border-border/70 p-4">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <h3 className="text-sm font-semibold">Plan Features</h3>
                <p className="text-[11px] text-muted-foreground">
                  Pick from the catalog dropdown. Use <code>-1</code> for
                  unlimited limits.
                </p>
              </div>
              <div className="flex items-center gap-2">
                <Select
                  value={selectedKey || null}
                  onValueChange={(value) => setSelectedKey(value ?? "")}
                  disabled={availableFeatures.length === 0}
                  items={availableFeatures.map((f) => ({
                    value: f.key,
                    label: `${f.name} (${f.value_type})`,
                  }))}
                >
                  <SelectTrigger className="h-9 min-w-[210px] text-xs">
                    <SelectValue placeholder="Select a feature…" />
                  </SelectTrigger>
                  <SelectContent align="end" className="min-w-[240px]">
                    {availableFeatures.map((f) => (
                      <SelectItem key={f.key} value={f.key} className="text-xs">
                        {f.name} ({f.value_type})
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={!selectedKey}
                  onClick={addFeature}
                >
                  <Plus className="mr-1 h-3.5 w-3.5" />
                  Add
                </Button>
              </div>
            </div>

            {features.length === 0 ? (
              <p className="rounded-lg border border-dashed border-border px-3 py-4 text-center text-xs text-muted-foreground">
                No features attached yet. Use the dropdown above to add features.
              </p>
            ) : (
              <div className="space-y-2">
                {features.map((pf) => {
                  const meta = catalogMap.get(pf.feature_key)
                  const isLimit = meta?.value_type === "limit"
                  return (
                    <div
                      key={pf.feature_key}
                      className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border/60 bg-card/60 px-3 py-2"
                    >
                      <div className="min-w-0 flex-1">
                        <p className="text-xs font-medium">
                          {meta?.name ?? pf.feature_key}
                        </p>
                        <p className="font-mono text-[10px] text-muted-foreground">
                          {pf.feature_key}
                          {meta && !meta.is_available ? " · coming soon" : ""}
                        </p>
                      </div>

                      <div className="flex items-center gap-3">
                        {isLimit ? (
                          <Input
                            type="number"
                            value={pf.limit_value ?? 0}
                            onChange={(e) =>
                              updateFeature(pf.feature_key, {
                                limit_value: Number(e.target.value),
                              })
                            }
                            className="h-8 w-24 font-mono text-xs"
                          />
                        ) : null}
                        <Switch
                          checked={pf.enabled}
                          onCheckedChange={(checked) =>
                            updateFeature(pf.feature_key, { enabled: checked })
                          }
                        />
                        <Button
                          type="button"
                          size="icon-sm"
                          variant="ghost"
                          onClick={() => removeFeature(pf.feature_key)}
                          className="text-muted-foreground hover:text-destructive"
                        >
                          <Trash2 className="h-3.5 w-3.5" />
                        </Button>
                      </div>
                    </div>
                  )
                })}
              </div>
            )}
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              disabled={submitting}
              onClick={() => onOpenChange(false)}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={submitting}>
              {submitting ? (
                <Loader2 className="mr-1.5 h-4 w-4 animate-spin" />
              ) : null}
              <span>{isEditing ? "Save changes" : "Create plan"}</span>
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
