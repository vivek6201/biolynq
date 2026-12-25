import type { Metadata } from "next"
import Link from "next/link"
import { BrandLogo } from "@/components/brand-logo"
import { AuraBackground } from "@/components/motion/primitives"

export const metadata: Metadata = {
  title: "Page not found",
  description: "This bio page doesn't exist or isn't published yet.",
  robots: { index: false, follow: false },
}

export default function NotFound() {
  return (
    <div className="relative flex min-h-screen flex-col items-center justify-center bg-background px-4 text-center">
      <AuraBackground />
      <div className="relative z-10 flex flex-col items-center">
        <BrandLogo />
        <h1 className="mt-8 text-5xl font-semibold tracking-tight">404</h1>
        <p className="mt-2 max-w-sm text-sm text-muted-foreground">
          This bio page doesn&apos;t exist or isn&apos;t published yet.
        </p>
        <Link
          href="/"
          className="mt-6 inline-flex h-10 items-center rounded-xl bg-foreground px-5 text-sm font-medium text-background transition hover:opacity-90"
        >
          Back to home
        </Link>
      </div>
    </div>
  )
}
