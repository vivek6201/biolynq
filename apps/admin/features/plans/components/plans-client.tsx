"use client"

import * as React from "react"
import useSWR from "swr"
import {
  ApiError,
  type FeatureCatalogItem,
  type PlanRecord,
} from "@workspace/api-client"
import { Button } from "@workspace/ui/components/button"
import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import { Check, Layers, Lock, Pencil, Plus, Sparkles, Trash2 } from "lucide-react"
import { toast } from "sonner"

import { FeatureFormDialog } from "@/features/plans/components/feature-form-dialog"
import { PlanFormDialog } from "@/features/plans/components/plan-form-dialog"
import { api } from "@/lib/api"

export function PlansClient({ canManage }: { canManage: boolean }) {
  const {
    data: plans,
    isLoading: plansLoading,
    mutate: mutatePlans,
  } = useSWR("admin-plans", () => api.admin.listPlans())

  const { data: catalog, mutate: mutateFeatures } = useSWR(
    "admin-features",
    () => api.admin.listFeatures(),
  )

  const [activeTab, setActiveTab] = React.useState<"plans" | "features">("plans")
  const [featureDialogOpen, setFeatureDialogOpen] = React.useState(false)
  const [editingFeature, setEditingFeature] =
    React.useState<FeatureCatalogItem | null>(null)
  const [dialogOpen, setDialogOpen] = React.useState(false)
  const [editing, setEditing] = React.useState<PlanRecord | null>(null)
  const [pendingDelete, setPendingDelete] = React.useState<PlanRecord | null>(
    null,
  )
  const [deletingId, setDeletingId] = React.useState<string | null>(null)

  function openCreate() {
    setEditing(null)
    setDialogOpen(true)
  }

  function openEdit(plan: PlanRecord) {
    setEditing(plan)
    setDialogOpen(true)
  }

  async function confirmDelete() {
    if (!pendingDelete) return
    const target = pendingDelete
    setDeletingId(target.id)
    try {
      await api.admin.deletePlan(target.id)
      toast.success(`Deleted "${target.name}"`)
      setPendingDelete(null)
      await mutatePlans()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to delete plan",
      )
    } finally {
      setDeletingId(null)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Plans &amp; Features</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Manage public tiers, edit feature toggles/limits, and create private
            enterprise plans without redeploying.
          </p>
        </div>
        {canManage ? (
          activeTab === "plans" ? (
            <Button onClick={openCreate} className="w-full sm:w-auto">
              <Plus className="mr-1.5 h-4 w-4" />
              <span>Create plan</span>
            </Button>
          ) : (
            <Button
              onClick={() => {
                setEditingFeature(null)
                setFeatureDialogOpen(true)
              }}
              className="w-full sm:w-auto"
            >
              <Plus className="mr-1.5 h-4 w-4" />
              <span>Add feature</span>
            </Button>
          )
        ) : null}
      </div>

      <Tabs
        value={activeTab}
        onValueChange={(next) => setActiveTab(next as "plans" | "features")}
        className="space-y-5"
      >
        <TabsList className="w-full sm:w-fit">
          <TabsTrigger value="plans" className="sm:flex-initial sm:px-4">
            <Layers className="h-3.5 w-3.5" />
            <span>Plans</span>
            {plans ? (
              <span className="ml-1 rounded-full bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
                {plans.length}
              </span>
            ) : null}
          </TabsTrigger>
          <TabsTrigger value="features" className="sm:flex-initial sm:px-4">
            <Sparkles className="h-3.5 w-3.5" />
            <span>Features</span>
            {catalog ? (
              <span className="ml-1 rounded-full bg-muted px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
                {catalog.length}
              </span>
            ) : null}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="plans" className="mt-0">

      {plansLoading ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {[1, 2, 3].map((i) => (
            <div
              key={i}
              className="h-64 animate-pulse rounded-2xl border border-border/60 bg-card/50"
            />
          ))}
        </div>
      ) : !plans || plans.length === 0 ? (
        <div className="rounded-2xl border border-dashed border-border p-10 text-center text-sm text-muted-foreground">
          No plans found yet.
        </div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {plans.map((plan) => (
            <div
              key={plan.id}
              className="flex flex-col rounded-2xl border border-border/70 bg-card p-5 shadow-xs"
            >
              <div className="flex items-start justify-between gap-2">
                <div>
                  <div className="flex flex-wrap items-center gap-2">
                    <h2 className="text-base font-semibold tracking-tight">
                      {plan.name}
                    </h2>
                    {plan.is_default ? (
                      <span className="rounded-full bg-emerald-500/15 px-2 py-0.5 font-mono text-[10px] font-medium text-emerald-700 dark:text-emerald-300">
                        Default
                      </span>
                    ) : null}
                    {!plan.is_public ? (
                      <span className="inline-flex items-center gap-1 rounded-full bg-violet-500/15 px-2 py-0.5 font-mono text-[10px] font-medium text-violet-700 dark:text-violet-300">
                        <Lock className="h-2.5 w-2.5" />
                        Private
                      </span>
                    ) : null}
                    {!plan.is_active ? (
                      <span className="rounded-full bg-muted px-2 py-0.5 font-mono text-[10px] font-medium text-muted-foreground">
                        Inactive
                      </span>
                    ) : null}
                  </div>
                  <p className="mt-0.5 font-mono text-[11px] text-muted-foreground">
                    {plan.slug}
                  </p>
                </div>

                {canManage ? (
                  <div className="flex items-center gap-1">
                    <Button
                      size="icon-sm"
                      variant="ghost"
                      onClick={() => openEdit(plan)}
                      title="Edit plan"
                    >
                      <Pencil className="h-3.5 w-3.5" />
                    </Button>
                    {!plan.is_default ? (
                      <Button
                        size="icon-sm"
                        variant="ghost"
                        disabled={deletingId === plan.id}
                        onClick={() => setPendingDelete(plan)}
                        title="Delete plan"
                        className="text-muted-foreground hover:text-destructive"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    ) : null}
                  </div>
                ) : null}
              </div>

              {plan.description ? (
                <p className="mt-2 text-xs text-muted-foreground">
                  {plan.description}
                </p>
              ) : null}

              <div className="mt-4 flex flex-wrap items-baseline gap-x-3 gap-y-1 border-y border-border/50 py-3">
                <span className="text-2xl font-bold tracking-tight">
                  ₹{plan.price_monthly_inr}
                  <span className="text-xs font-normal text-muted-foreground">
                    /mo
                  </span>
                </span>
                {plan.price_annual_inr > 0 ? (
                  <span className="font-mono text-xs text-muted-foreground">
                    ₹{plan.price_annual_inr}/mo annual
                  </span>
                ) : null}
              </div>

              <div className="mt-4 flex-1 space-y-1.5">
                {(plan.features ?? []).length === 0 ? (
                  <p className="text-xs text-muted-foreground">No features assigned.</p>
                ) : (
                  plan.features.map((pf) => (
                    <div
                      key={pf.feature_key}
                      className="flex items-center justify-between gap-2 text-xs"
                    >
                      <span
                        className={
                          pf.enabled
                            ? "flex items-center gap-1.5 text-foreground"
                            : "text-muted-foreground line-through"
                        }
                      >
                        <Check className="h-3 w-3 shrink-0 text-emerald-500" />
                        {pf.feature?.name ?? pf.feature_key}
                      </span>
                      {pf.limit_value !== undefined && pf.limit_value !== null ? (
                        <span className="rounded bg-muted px-1.5 py-0.5 font-mono text-[10px]">
                          {pf.limit_value === -1 ? "Unlimited" : pf.limit_value}
                        </span>
                      ) : null}
                    </div>
                  ))
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      </TabsContent>

        <TabsContent value="features" className="mt-0">
          <div className="overflow-hidden rounded-2xl border border-border/70 bg-card">
          {!catalog || catalog.length === 0 ? (
            <p className="p-6 text-center text-xs text-muted-foreground">
              No features registered yet.
            </p>
          ) : (
            <div className="divide-y divide-border/60">
              {catalog.map((feat) => (
                <div
                  key={feat.key}
                  className="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm font-medium">{feat.name}</span>
                      <span className="rounded-full bg-muted px-2 py-0.5 font-mono text-[10px] text-muted-foreground">
                        {feat.key}
                      </span>
                      <span className="rounded-full border border-border px-2 py-0.5 font-mono text-[10px] uppercase text-muted-foreground">
                        {feat.value_type}
                      </span>
                      <span className="rounded-full border border-border px-2 py-0.5 font-mono text-[10px] text-muted-foreground">
                        {feat.category}
                      </span>
                      <span
                        className={
                          feat.is_available
                            ? "rounded-full bg-emerald-500/15 px-2 py-0.5 font-mono text-[10px] font-medium text-emerald-700 dark:text-emerald-300"
                            : "rounded-full bg-amber-500/15 px-2 py-0.5 font-mono text-[10px] font-medium text-amber-700 dark:text-amber-300"
                        }
                      >
                        {feat.is_available ? "Live" : "Soon"}
                      </span>
                    </div>
                    {feat.description ? (
                      <p className="mt-0.5 text-xs text-muted-foreground">
                        {feat.description}
                      </p>
                    ) : null}
                  </div>
                  {canManage ? (
                    <Button
                      size="sm"
                      variant="outline"
                      onClick={() => {
                        setEditingFeature(feat)
                        setFeatureDialogOpen(true)
                      }}
                      className="w-fit shrink-0"
                    >
                      <Pencil className="mr-1.5 h-3.5 w-3.5" />
                      Edit
                    </Button>
                  ) : null}
                </div>
              ))}
            </div>
          )}
        </div>
        </TabsContent>
      </Tabs>

      <FeatureFormDialog
        open={featureDialogOpen}
        feature={editingFeature}
        onOpenChange={setFeatureDialogOpen}
        onSaved={() => {
          void mutateFeatures()
          void mutatePlans()
        }}
      />

      <PlanFormDialog
        open={dialogOpen}
        plan={editing}
        catalog={catalog ?? []}
        onOpenChange={setDialogOpen}
        onSaved={() => void mutatePlans()}
      />

      <ConfirmDialog
        open={Boolean(pendingDelete)}
        onOpenChange={(open) => {
          if (!open && !deletingId) setPendingDelete(null)
        }}
        title={pendingDelete ? `Delete "${pendingDelete.name}"?` : "Delete plan?"}
        description={
          pendingDelete
            ? `Soft-delete the "${pendingDelete.slug}" plan. Plans marked default or assigned to users cannot be deleted.`
            : ""
        }
        confirmLabel="Delete plan"
        variant="destructive"
        loading={Boolean(deletingId)}
        onConfirm={() => void confirmDelete()}
      />
    </div>
  )
}
