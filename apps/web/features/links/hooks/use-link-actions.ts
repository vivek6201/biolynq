"use client"

import { ApiError, type BioLink, type ShortLink } from "@workspace/api-client"
import { toast } from "sonner"
import { useBioLinks, useShortLinks } from "@/hooks/use-biolynq-data"
import { api } from "@/lib/api"

export function useBioLinkActions() {
  const { data: links = [], isLoading, mutate } = useBioLinks()

  async function createLink(input: Parameters<typeof api.links.create>[0]) {
    const created = await api.links.create(input)
    await mutate([...links, created], { revalidate: false })
    toast.success("Link added!")
    return created
  }

  async function updateLink(
    id: string,
    input: Parameters<typeof api.links.update>[1],
  ) {
    const updated = await api.links.update(id, input)
    const next = links
      .map((l) => (l.id === id ? updated : l))
      .sort((a, b) => Number(b.is_pinned) - Number(a.is_pinned))
    await mutate(next, { revalidate: false })
    toast.success("Link updated!")
    return updated
  }

  async function toggleActive(link: BioLink) {
    try {
      const updated = await api.links.update(link.id, {
        is_active: !link.is_active,
      })
      await mutate(
        links.map((l) => (l.id === link.id ? updated : l)),
        { revalidate: false },
      )
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Update failed")
    }
  }

  async function togglePinned(link: BioLink) {
    try {
      const updated = await api.links.update(link.id, {
        is_pinned: !link.is_pinned,
      })
      const next = links
        .map((l) => (l.id === link.id ? updated : l))
        .sort((a, b) => Number(b.is_pinned) - Number(a.is_pinned))
      await mutate(next, { revalidate: false })
      toast.success(
        updated.is_pinned
          ? "Pinned below username on your bio page"
          : "Unpinned",
      )
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Pin update failed")
    }
  }

  async function removeLink(id: string) {
    try {
      await api.links.remove(id)
      await mutate(
        links.filter((l) => l.id !== id),
        { revalidate: false },
      )
      toast.success("Link removed")
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Delete failed")
    }
  }

  async function moveLink(index: number, direction: -1 | 1) {
    const target = index + direction
    if (target < 0 || target >= links.length) return
    const next = [...links]
    const [moved] = next.splice(index, 1)
    if (!moved) return
    next.splice(target, 0, moved)
    await mutate(next, { revalidate: false })
    try {
      await api.links.reorder({ link_ids: next.map((l) => l.id) })
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Reorder failed")
      await mutate()
    }
  }

  return {
    links,
    isLoading,
    createLink,
    updateLink,
    toggleActive,
    togglePinned,
    removeLink,
    moveLink,
  }
}

export function useShortLinkActions() {
  const { data: links = [], isLoading, mutate } = useShortLinks()

  async function createShortLink(
    input: Parameters<typeof api.shortener.create>[0],
  ) {
    const created = await api.shortener.create(input)
    await mutate([created, ...links], { revalidate: false })
    toast.success(`Short link /s/${created.code} created!`)
    return created
  }

  async function updateShortLink(
    id: string,
    input: Parameters<typeof api.shortener.update>[1],
  ) {
    const updated = await api.shortener.update(id, input)
    await mutate(
      links.map((x) => (x.id === id ? updated : x)),
      { revalidate: false },
    )
    toast.success(`Short link /s/${updated.code} updated!`)
    return updated
  }

  async function toggleActive(sl: ShortLink) {
    try {
      const updated = await api.shortener.update(sl.id, {
        is_active: !sl.is_active,
      })
      await mutate(
        links.map((x) => (x.id === sl.id ? updated : x)),
        { revalidate: false },
      )
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Update failed")
    }
  }

  async function removeShortLink(id: string) {
    try {
      await api.shortener.remove(id)
      await mutate(
        links.filter((x) => x.id !== id),
        { revalidate: false },
      )
      toast.success("Short link deleted")
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : "Delete failed")
    }
  }

  return {
    links,
    isLoading,
    createShortLink,
    updateShortLink,
    toggleActive,
    removeShortLink,
  }
}
