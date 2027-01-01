import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { getServerAdminSession } from "@/features/auth/lib/session"
import { PlansClient } from "@/features/plans/components/plans-client"

export const metadata: Metadata = {
  title: "Plans & Features · BioLynq Admin",
}

export default async function AdminPlansPage() {
  const admin = await getServerAdminSession()
  if (!admin) {
    redirect("/login")
  }
  const canManage = admin.role === "admin" || admin.role === "super_admin"
  return <PlansClient canManage={canManage} />
}
