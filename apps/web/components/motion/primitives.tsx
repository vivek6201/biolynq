"use client"

import * as React from "react"
import { motion } from "motion/react"
import { cn } from "@workspace/ui/lib/utils"

/**
 * Aceternity-inspired cursor-tracking spotlight card.
 * Subtle in light mode, luminous in dark mode.
 */
export function SpotlightCard({
  children,
  className,
  spotlightColor = "rgba(99, 102, 241, 0.14)",
}: {
  children: React.ReactNode
  className?: string
  spotlightColor?: string
}) {
  const ref = React.useRef<HTMLDivElement>(null)
  const [pos, setPos] = React.useState({ x: 0, y: 0, opacity: 0 })

  function handleMove(e: React.MouseEvent<HTMLDivElement>) {
    if (!ref.current) return
    const rect = ref.current.getBoundingClientRect()
    setPos({
      x: e.clientX - rect.left,
      y: e.clientY - rect.top,
      opacity: 1,
    })
  }

  return (
    <div
      ref={ref}
      onMouseMove={handleMove}
      onMouseLeave={() => setPos((p) => ({ ...p, opacity: 0 }))}
      className={cn(
        "relative overflow-hidden rounded-2xl border border-border/70 bg-card/80 backdrop-blur-sm transition-colors",
        className,
      )}
    >
      <div
        aria-hidden
        className="pointer-events-none absolute -inset-px transition-opacity duration-300"
        style={{
          opacity: pos.opacity,
          background: `radial-gradient(420px circle at ${pos.x}px ${pos.y}px, ${spotlightColor}, transparent 45%)`,
        }}
      />
      <div className="relative z-10">{children}</div>
    </div>
  )
}

/**
 * Soft animated aurora background mesh for hero, auth, and themed public pages.
 */
export function AuraBackground({
  className,
  blobAClass = "bg-indigo-500/20 dark:bg-indigo-500/20",
  blobBClass = "bg-violet-500/15 dark:bg-fuchsia-500/15",
}: {
  className?: string
  blobAClass?: string
  blobBClass?: string
}) {
  return (
    <div
      aria-hidden
      className={cn(
        "pointer-events-none absolute inset-0 overflow-hidden",
        className,
      )}
    >
      <motion.div
        animate={{
          x: [0, 40, -20, 0],
          y: [0, -30, 20, 0],
          scale: [1, 1.08, 0.96, 1],
        }}
        transition={{ duration: 18, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -top-32 left-1/4 h-112 w-md rounded-full blur-[110px]",
          blobAClass,
        )}
      />
      <motion.div
        animate={{
          x: [0, -35, 25, 0],
          y: [0, 35, -25, 0],
          scale: [1, 0.95, 1.1, 1],
        }}
        transition={{ duration: 22, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -bottom-32 right-1/4 h-104 w-104 rounded-full blur-[120px]",
          blobBClass,
        )}
      />
    </div>
  )
}

/**
 * Clean staggered entrance animation primitive.
 */
export function BlurFade({
  children,
  delay = 0,
  className,
}: {
  children: React.ReactNode
  delay?: number
  className?: string
}) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 12, filter: "blur(6px)" }}
      animate={{ opacity: 1, y: 0, filter: "blur(0px)" }}
      transition={{ duration: 0.42, delay, ease: [0.22, 1, 0.36, 1] }}
      className={className}
    >
      {children}
    </motion.div>
  )
}

/**
 * Smoothly formatted integer counter for KPI cards.
 */
export function AnimatedNumber({ value }: { value: number }) {
  const [display, setDisplay] = React.useState(0)
  const prevRef = React.useRef(0)

  React.useEffect(() => {
    const start = prevRef.current
    const diff = value - start
    if (diff === 0) {
      setDisplay(value)
      return
    }
    const duration = 450
    const startTime = performance.now()
    let raf = 0

    const tick = (now: number) => {
      const progress = Math.min(1, (now - startTime) / duration)
      const eased = 1 - Math.pow(1 - progress, 3)
      const next = Math.round(start + diff * eased)
      prevRef.current = next
      setDisplay(next)
      if (progress < 1) {
        raf = requestAnimationFrame(tick)
      }
    }

    raf = requestAnimationFrame(tick)
    return () => cancelAnimationFrame(raf)
  }, [value])

  return <span>{display.toLocaleString()}</span>
}
