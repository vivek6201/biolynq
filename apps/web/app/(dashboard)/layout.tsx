import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { getServerSession } from "@/features/auth/lib/session"
import { DashboardShell } from "@/features/dashboard/components/dashboard-shell"

export const metadata: Metadata = {
  title: {
    default: "Dashboard",
    template: "%s | BioLynq Studio",
  },
  robots: {
    index: false,
    follow: false,
  },
}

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
