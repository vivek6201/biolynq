import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { AdminChangePasswordForm } from "@/features/auth/components/admin-change-password-form"
import { getServerAdminSession } from "@/features/auth/lib/session"

export const metadata: Metadata = {
  title: "Update Password · BioLynq Admin",
}

export default async function AdminChangePasswordPage() {
  const admin = await getServerAdminSession()
  if (!admin) {
    redirect("/login")
  }
  if (!admin.must_change_password) {
    redirect("/")
  }

  return (
    <main className="flex min-h-screen items-center justify-center bg-background p-4">
      <AdminChangePasswordForm email={admin.email} />
    </main>
  )
}
