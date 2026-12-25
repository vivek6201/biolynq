import type { Metadata } from "next"
import { LoginForm } from "@/features/auth/components/login-form"

export const metadata: Metadata = {
  title: "Sign in",
  description:
    "Sign in to your BioLynq Creator Studio to manage your bio page, short links, and real-time analytics.",
}

export default function LoginPage() {
  return <LoginForm />
}
