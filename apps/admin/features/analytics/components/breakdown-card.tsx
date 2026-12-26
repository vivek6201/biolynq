import type { BreakdownItem } from "@workspace/api-client"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@workspace/ui/components/card"

export function BreakdownCard({
  title,
  items,
}: {
  title: string
  items: BreakdownItem[]
}) {
  const max = Math.max(1, ...items.map((i) => i.count))

  return (
    <Card>
      <CardHeader className="pb-3">
        <CardTitle className="text-sm font-semibold">{title}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-2.5">
        {items.length === 0 ? (
          <p className="py-4 text-center text-xs text-muted-foreground">
            No data yet
          </p>
        ) : (
          items.map((item) => {
            const pct = Math.round((item.count / max) * 100)
            return (
              <div key={item.value || "direct"} className="space-y-1">
                <div className="flex items-center justify-between gap-2 text-xs">
                  <span className="truncate font-medium">
                    {item.value || "Direct / Unknown"}
                  </span>
                  <span className="shrink-0 font-mono text-muted-foreground">
                    {item.count.toLocaleString()}
                  </span>
                </div>
                <div className="h-1.5 overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full rounded-full bg-linear-to-r from-indigo-500 to-violet-500 transition-all"
                    style={{ width: `${pct}%` }}
                  />
                </div>
              </div>
            )
          })
        )}
      </CardContent>
    </Card>
  )
}
