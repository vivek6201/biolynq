import { redirect } from "next/navigation"

import { BrandLogo } from "@/components/brand-logo"
import { ThemeToggle } from "@/components/theme-toggle"
import { AuthShowcase } from "@/features/auth/components/auth-showcase"
import { getServerSession } from "@/features/auth/lib/session"

export default async function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const user = await getServerSession()
  if (user) {
    redirect("/dashboard")
  }

  return (
    <div className="grid min-h-screen bg-background lg:grid-cols-12">
      {/* Left: Form Column */}
      <div className="flex flex-col lg:col-span-6 xl:col-span-5">
        <header className="flex h-16 items-center justify-between px-6 sm:px-10">
          <BrandLogo />
          <ThemeToggle />
        </header>
        <main className="flex flex-1 items-center justify-center px-6 pb-12 pt-4 sm:px-10">
          <div className="w-full max-w-sm">{children}</div>
        </main>
        <footer className="px-6 pb-6 text-center text-[11px] text-muted-foreground sm:px-10 lg:text-left">
          © {new Date().getFullYear()} BioLynq · Built for creators
        </footer>
      </div>

      {/* Right: Interactive Showcase */}
      <div className="hidden p-4 lg:col-span-6 lg:block xl:col-span-7">
        <AuthShowcase />
      </div>
    </div>
  )
}
