import type { Metadata } from "next"

import { ForgotPasswordForm } from "@/features/auth/components/forgot-password-form"

export const metadata: Metadata = {
  title: "Forgot Password",
  description: "Request a reset code to recover your BioLynq account password.",
}

export default function ForgotPasswordPage() {
  return <ForgotPasswordForm />
}
