"use client"

import Link from "next/link"

import { cn } from "@workspace/ui/lib/utils"

function GoogleLogo({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" className={className} aria-hidden="true">
      <path
        fill="#4285F4"
        d="M23.49 12.27c0-.79-.07-1.54-.19-2.27H12v4.51h6.47c-.29 1.48-1.14 2.73-2.4 3.58v3h3.86c2.26-2.09 3.56-5.17 3.56-8.82z"
      />
      <path
        fill="#34A853"
        d="M12 24c3.24 0 5.95-1.08 7.93-2.91l-3.86-3c-1.08.72-2.45 1.16-4.07 1.16-3.13 0-5.78-2.11-6.73-4.96H1.29v3.09C3.26 21.3 7.31 24 12 24z"
      />
      <path
        fill="#FBBC05"
        d="M5.27 14.29c-.25-.72-.38-1.49-.38-2.29s.14-1.57.38-2.29V6.62H1.29C.47 8.24 0 10.06 0 12s.47 3.76 1.29 5.38l3.98-3.09z"
      />
      <path
        fill="#EA4335"
        d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.42-3.42C17.95 1.19 15.24 0 12 0 7.31 0 3.26 2.7 1.29 6.62l3.98 3.09c.95-2.85 3.6-4.96 6.73-4.96z"
      />
    </svg>
  )
}

export function SocialAuthButtons({
  className,
  next,
}: {
  className?: string
  next?: string
}) {
  const googleHref =
    next && next !== "/dashboard" && next.startsWith("/") && !next.startsWith("//")
      ? `/v1/auth/oauth/google?next=${encodeURIComponent(next)}`
      : "/v1/auth/oauth/google"

  return (
    <div className={cn("space-y-4", className)}>
      <div className="relative flex items-center py-0.5">
        <div className="flex-1 border-t border-border/70" />
        <span className="px-3 text-[11px] font-medium uppercase tracking-wider text-muted-foreground">
          or
        </span>
        <div className="flex-1 border-t border-border/70" />
      </div>

      <a
        href={googleHref}
        className="inline-flex h-11 w-full items-center justify-center gap-2.5 rounded-xl border border-border bg-background px-4 text-sm font-medium text-foreground shadow-xs transition hover:bg-accent"
      >
        <GoogleLogo className="h-4 w-4 shrink-0" />
        <span>Continue with Google</span>
      </a>

      <p className="text-center text-[11px] leading-relaxed text-muted-foreground">
        By continuing with Google, you agree to our{" "}
        <Link
          href="/terms"
          target="_blank"
          rel="noopener noreferrer"
          className="underline underline-offset-2 hover:text-foreground"
        >
          Terms
        </Link>
        ,{" "}
        <Link
          href="/privacy"
          target="_blank"
          rel="noopener noreferrer"
          className="underline underline-offset-2 hover:text-foreground"
        >
          Privacy Policy
        </Link>
        , and{" "}
        <Link
          href="/abuse"
          target="_blank"
          rel="noopener noreferrer"
          className="underline underline-offset-2 hover:text-foreground"
        >
          Acceptable Use Policy
        </Link>
        .
      </p>
    </div>
  )
}
