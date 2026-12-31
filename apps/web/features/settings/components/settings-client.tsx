"use client"

import dynamic from "next/dynamic"
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from "@workspace/ui/components/tabs"
import { KeyRound, MonitorSmartphone } from "lucide-react"

import { Skeleton } from "@/components/ui/primitives"
import { SessionsCard } from "@/features/settings/components/sessions-card"

const PasswordCard = dynamic(
  () =>
    import("@/features/settings/components/password-card").then(
      (m) => m.PasswordCard,
    ),
  {
    loading: () => <Skeleton className="h-72 w-full rounded-2xl" />,
  },
)

const DeleteAccountCard = dynamic(
  () =>
    import("@/features/settings/components/delete-account-card").then(
      (m) => m.DeleteAccountCard,
    ),
  {
    loading: () => <Skeleton className="h-28 w-full rounded-2xl" />,
  },
)

export function SettingsClient() {
  return (
    <Tabs defaultValue="sessions" className="space-y-5">
      <TabsList className="w-full sm:w-fit">
        <TabsTrigger value="sessions" className="sm:flex-initial sm:px-4">
          <MonitorSmartphone />
          <span>Active Sessions</span>
        </TabsTrigger>
        <TabsTrigger value="security" className="sm:flex-initial sm:px-4">
          <KeyRound />
          <span>Password &amp; Security</span>
        </TabsTrigger>
      </TabsList>

      <TabsContent value="sessions">
        <SessionsCard />
      </TabsContent>
      <TabsContent value="security" className="space-y-5">
        <PasswordCard />
        <DeleteAccountCard />
      </TabsContent>
    </Tabs>
  )
}
