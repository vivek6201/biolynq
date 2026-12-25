import { redirect } from "next/navigation"

import { getServerSession } from "@/features/auth/lib/session"
import { DashboardShell } from "@/features/dashboard/components/dashboard-shell"

export default async function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const user = await getServerSession()
  if (!user) {
    redirect("/login")
  }

  return <DashboardShell initialUser={user}>{children}</DashboardShell>
}
