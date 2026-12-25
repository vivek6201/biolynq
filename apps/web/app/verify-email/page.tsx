import type { Metadata } from "next"
import { redirect } from "next/navigation"

import { BrandLogo } from "@/components/brand-logo"
import { VerifyEmailCard } from "@/features/auth/components/verify-email-card"
import { getServerSession } from "@/features/auth/lib/session"

export const metadata: Metadata = {
  title: "Verify Email",
  description: "Confirm your email address to unlock your BioLynq account.",
}

export default async function VerifyEmailPage({
  searchParams,
}: {
  searchParams: Promise<{ code?: string }>
}) {
  const user = await getServerSession()
  if (!user) {
    redirect("/login")
  }
  if (user.email_verified) {
    redirect("/dashboard")
  }

  const params = await searchParams

  return (
    <div className="flex min-h-screen flex-col items-center justify-center bg-background px-4 py-12">
      <div className="mb-8">
        <BrandLogo href="/dashboard" />
      </div>
      <VerifyEmailCard email={user.email} initialCode={params.code ?? ""} />
    </div>
  )
}
