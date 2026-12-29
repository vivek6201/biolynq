"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { ArrowRight } from "lucide-react"

import { AvailabilityStatus } from "@/components/shared/availability-status"
import { useUsernameAvailability } from "@/hooks/use-availability"

export function ClaimHandleBar({ centered = false }: { centered?: boolean }) {
  const router = useRouter()
  const [username, setUsername] = React.useState("")
  const check = useUsernameAvailability(username)

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    const clean = username.trim().toLowerCase()
    if (!clean) {
      router.push("/register")
      return
    }
    router.push(`/register?username=${encodeURIComponent(clean)}`)
  }

  return (
    <div className={centered ? "mx-auto w-full max-w-md" : "w-full max-w-md"}>
      <form
        onSubmit={handleSubmit}
        className="flex min-w-0 items-center gap-1.5 rounded-full border border-border/80 bg-card/90 p-1.5 pl-3.5 shadow-xl shadow-black/5 backdrop-blur-xl transition focus-within:border-violet-500/60 focus-within:ring-4 focus-within:ring-violet-500/10 sm:pl-5 dark:bg-white/[0.04] dark:shadow-none"
      >
        <span className="shrink-0 select-none font-mono text-xs font-medium text-muted-foreground sm:text-sm">
          biolynq.in/
        </span>
        <input
          type="text"
          value={username}
          onChange={(e) =>
            setUsername(e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, ""))
          }
          placeholder="yourname"
          aria-label="Claim your username"
          className="min-w-0 flex-1 bg-transparent py-2 text-xs font-medium text-foreground placeholder:text-muted-foreground/60 focus:outline-none sm:text-sm"
        />
        <button
          type="submit"
          className="inline-flex h-9 shrink-0 cursor-pointer items-center gap-1.5 whitespace-nowrap rounded-full bg-foreground px-4 text-xs font-semibold text-background transition hover:opacity-90 sm:h-10 sm:px-5 sm:text-sm"
        >
          <span>Claim</span>
          <ArrowRight className="h-3.5 w-3.5" />
        </button>
      </form>

      <div
        className={`mt-2.5 flex h-4 items-center px-4 text-xs ${centered ? "justify-center" : ""}`}
      >
        {username.length >= 3 ? (
          <AvailabilityStatus
            checking={check.checking}
            available={check.available}
            reason={check.reason}
            availableLabel={`biolynq.in/${username} is available!`}
          />
        ) : (
          <span className="text-muted-foreground">
            Free to start · No credit card required
          </span>
        )}
      </div>
    </div>
  )
}
