import Link from "next/link"
import { cn } from "@workspace/ui/lib/utils"

export function BrandLogo({
  href = "/",
  size = 32,
  showWordmark = true,
  className,
}: {
  href?: string
  size?: number
  showWordmark?: boolean
  className?: string
}) {
  return (
    <Link
      href={href}
      className={cn(
        "inline-flex items-center gap-2.5 font-semibold tracking-tight text-foreground",
        className,
      )}
    >
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src="/brand/logo-mark.svg"
        alt="BioLynq logo"
        width={size}
        height={size}
        className="shrink-0 rounded-lg ring-1 ring-black/10 shadow-sm dark:hidden"
        style={{ width: size, height: size }}
      />
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src="/brand/logo-mark-dark.svg"
        alt="BioLynq logo"
        width={size}
        height={size}
        className="hidden shrink-0 rounded-lg ring-1 ring-white/15 shadow-sm dark:block"
        style={{ width: size, height: size }}
      />
      {showWordmark ? (
        <span className="text-[16px] font-bold tracking-tight">
          Bio
          <span className="text-violet-600 dark:text-violet-400">Lynq</span>
        </span>
      ) : null}
    </Link>
  )
}
