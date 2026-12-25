import type { Metadata } from "next"
import { Suspense } from "react"
import { RegisterForm } from "@/features/auth/components/register-form"

export const metadata: Metadata = {
  title: "Create account",
  description:
    "Claim your free BioLynq handle, pick from 14 animated themes, and start tracking every click in seconds.",
}

export default function RegisterPage() {
  return (
    <Suspense>
      <RegisterForm />
    </Suspense>
  )
}
