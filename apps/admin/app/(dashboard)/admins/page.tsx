import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { AdminsClient } from "@/features/admins/components/admins-client"
import { getServerAdminSession } from "@/features/auth/lib/session"

export const metadata: Metadata = {
  title: "Admins & Roles · BioLynq Admin",
}

export default async function AdminTeamPage() {
  const admin = await getServerAdminSession()
  if (!admin) {
    redirect("/login")
  }
  if (admin.role !== "admin" && admin.role !== "super_admin") {
    redirect("/")
  }
  return <AdminsClient currentAdmin={admin} />
}
