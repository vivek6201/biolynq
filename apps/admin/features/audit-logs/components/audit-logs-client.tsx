"use client"

import * as React from "react"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"
import { Skeleton } from "@workspace/ui/components/skeleton"
import useSWR from "swr"

import { FilterPills } from "@/components/filter-pills"
import { PaginationBar } from "@/components/pagination-bar"
import { AuditLogsTable } from "@/features/audit-logs/components/audit-logs-table"
import { api } from "@/lib/api"

const TARGET_OPTIONS = [
  { label: "All", value: "" },
  { label: "Users", value: "user" },
  { label: "Bio Links", value: "bio_link" },
  { label: "Short Links", value: "short_link" },
] as const

const PAGE_LIMIT = 25

export function AuditLogsClient() {
  const [page, setPage] = React.useState(1)
  const [targetType, setTargetType] = React.useState("")

  const { data, isLoading } = useSWR(
    ["admin-audit-logs", page, targetType] as const,
    () =>
      api.admin.listAuditLogs({
        page,
        limit: PAGE_LIMIT,
        target_type: targetType,
      }),
    { keepPreviousData: true },
  )

  const items = data?.items ?? []

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Audit Logs</h1>
          <p className="text-sm text-muted-foreground">
            Immutable trail of every privileged admin action on BioLynq.
          </p>
        </div>

        <FilterPills
          options={TARGET_OPTIONS}
          value={targetType}
          onChange={(val) => {
            setTargetType(val)
            setPage(1)
          }}
        />
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm font-semibold">
            Recent Admin Activity
          </CardTitle>
          <CardDescription className="text-xs">
            {data ? `${data.total.toLocaleString()} total events` : "Loading…"}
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
              No audit log entries recorded yet.
            </p>
          ) : (
            <AuditLogsTable items={items} />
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
    </div>
  )
}
