import type { Metadata } from "next"

import { UserDetailClient } from "@/features/users/components/user-detail-client"

export const metadata: Metadata = {
  title: "User Detail · BioLynq Admin",
}

export default async function AdminUserDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = await params
  return <UserDetailClient userId={id} />
}
