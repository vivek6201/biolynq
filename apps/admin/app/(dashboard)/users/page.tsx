import type { Metadata } from "next"

import { UsersClient } from "@/features/users/components/users-client"

export const metadata: Metadata = {
  title: "Users · BioLynq Admin",
}

export default function AdminUsersPage() {
  return <UsersClient />
}
