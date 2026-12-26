import { redirect } from "next/navigation"

import { getServerAdminSession } from "@/features/auth/lib/session"
import { AdminShell } from "@/features/layout/components/admin-shell"

export default async function AdminDashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const admin = await getServerAdminSession()
  if (!admin) {
    redirect("/login")
  }
  if (admin.must_change_password) {
    redirect("/change-password")
  }

  return <AdminShell admin={admin}>{children}</AdminShell>
}
