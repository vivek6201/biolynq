import type { Metadata } from "next"

import { AuditLogsClient } from "@/features/audit-logs/components/audit-logs-client"

export const metadata: Metadata = {
  title: "Audit Logs · BioLynq Admin",
}

export default function AdminAuditLogsPage() {
  return <AuditLogsClient />
}
