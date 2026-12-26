import type { Metadata } from "next"

import { ResetPasswordForm } from "@/features/auth/components/reset-password-form"

export const metadata: Metadata = {
  title: "Reset Password",
  description: "Set a new password for your BioLynq account.",
}

export default async function ResetPasswordPage({
  searchParams,
}: {
  searchParams: Promise<{ email?: string; code?: string }>
}) {
  const params = await searchParams
  return (
    <ResetPasswordForm
      initialEmail={params.email ?? ""}
      initialCode={params.code ?? ""}
    />
  )
}
