import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { getServerAdminSession } from "@/features/auth/lib/session"
import { UserDetailClient } from "@/features/users/components/user-detail-client"

export const metadata: Metadata = {
  title: "User Detail · BioLynq Admin",
}

export default async function AdminUserDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const admin = await getServerAdminSession()
  if (!admin) {
    redirect("/login")
  }
  const canManagePlan = admin.role === "admin" || admin.role === "super_admin"
  const { id } = await params
  return <UserDetailClient userId={id} canManagePlan={canManagePlan} />
}
