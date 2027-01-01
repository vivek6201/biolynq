"use client"

import Link from "next/link"
import { create } from "zustand"
import { Button } from "@workspace/ui/components/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@workspace/ui/components/dialog"
import { ArrowRight, Sparkles } from "lucide-react"

import { useAuthStore } from "@/features/auth/store/auth-store"

interface UpgradeDialogState {
  open: boolean
  title: string
  message: string
  show: (message: string, title?: string) => void
  close: () => void
}

export const useUpgradeDialogStore = create<UpgradeDialogState>((set) => ({
  open: false,
  title: "Upgrade your plan",
  message: "",
  show: (message, title = "Upgrade your plan") =>
    set({ open: true, title, message }),
  close: () => set({ open: false }),
}))

export function openUpgradeDialog(message: string, title?: string) {
  useUpgradeDialogStore.getState().show(message, title)
}

export function UpgradeDialog() {
  const open = useUpgradeDialogStore((s) => s.open)
  const title = useUpgradeDialogStore((s) => s.title)
  const message = useUpgradeDialogStore((s) => s.message)
  const close = useUpgradeDialogStore((s) => s.close)
  const currentPlan = useAuthStore((s) => s.user?.plan || "free")

  return (
    <Dialog open={open} onOpenChange={(next) => !next && close()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <div className="mb-1 flex h-10 w-10 items-center justify-center rounded-2xl bg-violet-500/15 text-violet-600 dark:text-violet-300">
            <Sparkles className="h-5 w-5" />
          </div>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription className="text-xs leading-relaxed">
            {message || "This feature requires a higher BioLynq plan."}
          </DialogDescription>
        </DialogHeader>

        <div className="rounded-xl border border-border/70 bg-muted/40 px-3.5 py-2.5 text-xs text-muted-foreground">
          Current plan:{" "}
          <span className="font-mono font-semibold uppercase text-foreground">
            {currentPlan}
          </span>
        </div>

        <DialogFooter className="gap-2 sm:justify-end">
          <Button type="button" variant="outline" onClick={close}>
            Maybe later
          </Button>
          <Link
            href="/pricing"
            onClick={close}
            className="inline-flex h-9 items-center justify-center gap-1.5 rounded-lg bg-foreground px-4 text-xs font-medium text-background transition hover:opacity-90"
          >
            <span>View plans</span>
            <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
