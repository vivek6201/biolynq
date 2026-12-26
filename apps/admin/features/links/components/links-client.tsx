"use client"

import * as React from "react"
import type { AdminLinkRow, AdminLinkType } from "@workspace/api-client"
import { ApiError } from "@workspace/api-client"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import { toast } from "sonner"
import useSWR from "swr"

import { ConfirmDialog } from "@workspace/ui/components/confirm-dialog"
import { FilterPills } from "@/components/filter-pills"
import { PaginationBar } from "@/components/pagination-bar"
import { ReasonDialog } from "@/components/reason-dialog"
import { SearchInput } from "@/components/search-input"
import { LinksTable } from "@/features/links/components/links-table"
import { api } from "@/lib/api"

const TYPE_OPTIONS = [
  { label: "All", value: "all" },
  { label: "Bio Links", value: "bio_link" },
  { label: "Short Links", value: "short_link" },
] as const

const STATUS_OPTIONS = [
  { label: "All", value: "all" },
  { label: "Active", value: "active" },
  { label: "Disabled", value: "disabled" },
] as const

const PAGE_LIMIT = 20

export function LinksClient() {
  const [page, setPage] = React.useState(1)
  const [linkType, setLinkType] = React.useState<"all" | AdminLinkType>("all")
  const [status, setStatus] = React.useState<"all" | "active" | "disabled">(
    "all",
  )
  const [query, setQuery] = React.useState("")
  const [debouncedQuery, setDebouncedQuery] = React.useState("")
  const [busyKey, setBusyKey] = React.useState<string | null>(null)
  const [pendingDisable, setPendingDisable] =
    React.useState<AdminLinkRow | null>(null)
  const [pendingEnable, setPendingEnable] =
    React.useState<AdminLinkRow | null>(null)

  React.useEffect(() => {
    const id = window.setTimeout(() => {
      setDebouncedQuery(query.trim())
      setPage(1)
    }, 250)
    return () => window.clearTimeout(id)
  }, [query])

  const { data, isLoading, mutate } = useSWR(
    ["admin-links", page, linkType, status, debouncedQuery] as const,
    () =>
      api.admin.listLinks({
        page,
        limit: PAGE_LIMIT,
        type: linkType,
        status,
        q: debouncedQuery,
      }),
    { keepPreviousData: true },
  )

  async function commitActive(
    link: AdminLinkRow,
    nextActive: boolean,
    reason?: string,
  ) {
    const key = `${link.link_type}:${link.id}`
    setBusyKey(key)
    try {
      await api.admin.setLinkStatus(link.link_type, link.id, {
        is_active: nextActive,
        reason,
      })
      toast.success(
        nextActive
          ? "Link re-enabled and cache invalidated"
          : "Link disabled and cache invalidated",
      )
      setPendingDisable(null)
      setPendingEnable(null)
      await mutate()
    } catch (err) {
      toast.error(
        err instanceof ApiError ? err.message : "Failed to update link status",
      )
    } finally {
      setBusyKey(null)
    }
  }

  function handleToggleActive(link: AdminLinkRow, nextActive: boolean) {
    if (!nextActive) {
      setPendingDisable(link)
      return
    }
    setPendingEnable(link)
  }

  const items = data?.items ?? []

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Link Moderation</h1>
        <p className="text-sm text-muted-foreground">
          Review, disable, or re-enable bio links and short links across the
          platform.
        </p>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <SearchInput
          value={query}
          onChange={setQuery}
          placeholder="Search title, code, URL, or owner…"
        />
        <div className="flex flex-wrap items-center gap-2">
          <FilterPills
            options={TYPE_OPTIONS}
            value={linkType}
            onChange={(val) => {
              setLinkType(val)
              setPage(1)
            }}
          />
          <FilterPills
            options={STATUS_OPTIONS}
            value={status}
            onChange={(val) => {
              setStatus(val)
              setPage(1)
            }}
          />
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">
            Platform Links
          </CardTitle>
          <CardDescription className="text-xs">
            {data ? `${data.total.toLocaleString()} total links` : "Loading…"}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {isLoading ? (
            <div className="space-y-2.5">
              {Array.from({ length: 6 }).map((_, i) => (
                <Skeleton key={i} className="h-12 w-full" />
              ))}
            </div>
          ) : items.length === 0 ? (
            <p className="py-10 text-center text-xs text-muted-foreground">
              No links match your filters.
            </p>
          ) : (
            <LinksTable
              items={items}
              busyKey={busyKey}
              onToggleActive={handleToggleActive}
            />
          )}

          {data && data.total > 0 ? (
            <PaginationBar
              page={data.page}
              limit={data.limit}
              total={data.total}
              onPageChange={setPage}
            />
          ) : null}
        </CardContent>
      </Card>

      <ReasonDialog
        open={Boolean(pendingDisable)}
        onOpenChange={(open) => {
          if (!open) setPendingDisable(null)
        }}
        title="Disable link"
        description={
          pendingDisable
            ? `Disable ${pendingDisable.title || pendingDisable.code || pendingDisable.url} and invalidate its redirect cache.`
            : ""
        }
        confirmLabel="Disable link"
        submitting={
          pendingDisable
            ? busyKey === `${pendingDisable.link_type}:${pendingDisable.id}`
            : false
        }
        onConfirm={(reason) => {
          if (pendingDisable) {
            void commitActive(pendingDisable, false, reason)
          }
        }}
      />

      <ConfirmDialog
        open={Boolean(pendingEnable)}
        onOpenChange={(open) => {
          if (!open) setPendingEnable(null)
        }}
        title="Re-enable link"
        description={
          pendingEnable
            ? `Re-enable ${pendingEnable.title || pendingEnable.code || pendingEnable.url} and invalidate its redirect cache.`
            : ""
        }
        confirmLabel="Enable link"
        loading={
          pendingEnable
            ? busyKey === `${pendingEnable.link_type}:${pendingEnable.id}`
            : false
        }
        onConfirm={() => {
          if (pendingEnable) {
            return commitActive(pendingEnable, true)
          }
        }}
      />
    </div>
  )
}
