import type { Metadata } from "next"
import { SettingsClient } from "@/features/settings/components/settings-client"

export const metadata: Metadata = {
  title: "Settings",
  description: "Manage active device sessions and account password security.",
}

export default function SettingsPage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Settings
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Manage your active device sessions and account security.
        </p>
      </div>
      <SettingsClient />
    </div>
  )
}
