"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { ArrowRight } from "lucide-react"
import { AvailabilityStatus } from "@/components/shared/availability-status"
import { useUsernameAvailability } from "@/hooks/use-availability"

export function ClaimHandleBar() {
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
    <div className="w-full max-w-md">
      <form
        onSubmit={handleSubmit}
        className="flex items-center gap-1.5 rounded-full border border-border bg-card/90 p-1.5 pl-5 shadow-lg shadow-indigo-500/5 backdrop-blur-md transition focus-within:border-indigo-500/60 focus-within:ring-4 focus-within:ring-indigo-500/10"
      >
        <span className="select-none text-sm font-medium text-muted-foreground">
          biolynq.app/
        </span>
        <input
          type="text"
          value={username}
          onChange={(e) =>
            setUsername(e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, ""))
          }
          placeholder="yourname"
          aria-label="Claim your username"
          className="min-w-0 flex-1 bg-transparent py-2 text-sm font-medium text-foreground placeholder:text-muted-foreground/60 focus:outline-none"
        />
        <button
          type="submit"
          className="inline-flex h-10 shrink-0 items-center gap-1.5 rounded-full bg-foreground px-5 text-sm font-medium text-background transition hover:opacity-90"
        >
          Claim
          <ArrowRight className="h-3.5 w-3.5" />
        </button>
      </form>

      <div className="mt-2.5 flex h-4 items-center px-4 text-xs">
        {username.length >= 3 ? (
          <AvailabilityStatus
            checking={check.checking}
            available={check.available}
            reason={check.reason}
            availableLabel={`biolynq.app/${username} is available!`}
          />
        ) : (
          <span className="text-muted-foreground">
            Free forever · No credit card required
          </span>
        )}
      </div>
    </div>
  )
}
