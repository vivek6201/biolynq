import type { Metadata } from "next"
import { ProfileEditor } from "@/features/profile/components/profile-editor"

export const metadata: Metadata = {
  title: "Profile & Appearance",
  description: "Customize your public bio page, photo, and theme.",
}

export default function ProfileAppearancePage() {
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
          Profile &amp; Appearance
        </h1>
        <p className="mt-1 text-sm text-muted-foreground">
          Customize your public bio page and pick a signature theme.
        </p>
      </div>
      <ProfileEditor />
    </div>
  )
}
