import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { AdminLoginForm } from "@/features/auth/components/admin-login-form"
import { getServerAdminSession } from "@/features/auth/lib/session"

export const metadata: Metadata = {
  title: "Sign In",
}

export default async function AdminLoginPage() {
  const admin = await getServerAdminSession()
  if (admin) {
    redirect("/")
  }

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-background px-4 py-12">
      <AdminLoginForm />
      <p className="mt-6 text-[11px] text-muted-foreground">
        Restricted internal portal · All admin actions are logged
      </p>
    </div>
  )
}
