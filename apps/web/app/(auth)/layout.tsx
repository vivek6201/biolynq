import { BrandLogo } from "@/components/brand-logo"
import { AuraBackground } from "@/components/motion/primitives"
import { ThemeToggle } from "@/components/theme-toggle"

export default function AuthLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <div className="relative flex min-h-screen flex-col bg-background">
      <AuraBackground />
      <header className="relative z-10 flex h-16 items-center justify-between px-4 sm:px-8">
        <BrandLogo />
        <ThemeToggle />
      </header>
      <main className="relative z-10 flex flex-1 items-center justify-center px-4 pb-16 pt-4">
        {children}
      </main>
    </div>
  )
}
