"use client"

import { motion } from "motion/react"
import { Palette, ShieldCheck, Sparkles, Zap } from "lucide-react"

const STATS = [
  {
    value: "<10ms",
    label: "Redirect latency",
    detail: "Redis cache-aside + async queue",
    icon: Zap,
  },
  {
    value: "10+",
    label: "Designer themes",
    detail: "SVG art & smooth motion presets",
    icon: Palette,
  },
  {
    value: "99.9%",
    label: "Human accuracy",
    detail: "One-click bot & crawler filtering",
    icon: Sparkles,
  },
  {
    value: "0",
    label: "Raw IPs stored",
    detail: "Daily salted hashes & HyperLogLog",
    icon: ShieldCheck,
  },
]

export function LandingStats() {
  return (
    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
      {STATS.map((stat, idx) => {
        const Icon = stat.icon
        return (
          <motion.div
            key={stat.label}
            initial={{ opacity: 0, y: 18 }}
            whileInView={{ opacity: 1, y: 0 }}
            viewport={{ once: true, amount: 0.3 }}
            transition={{
              duration: 0.45,
              delay: idx * 0.08,
              ease: "easeOut",
            }}
            className="group relative overflow-hidden rounded-3xl border border-border/70 bg-card/70 p-6 backdrop-blur-md transition hover:-translate-y-0.5 hover:border-foreground/20 hover:shadow-lg"
          >
            <div className="flex items-center justify-between">
              <span className="flex h-9 w-9 items-center justify-center rounded-xl border border-border/70 bg-background text-foreground transition group-hover:scale-105">
                <Icon className="h-4 w-4" />
              </span>
              <span className="h-1.5 w-1.5 rounded-full bg-violet-500" />
            </div>
            <p className="mt-5 text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
              {stat.value}
            </p>
            <p className="mt-1 text-sm font-medium text-foreground/90">
              {stat.label}
            </p>
            <p className="mt-0.5 text-xs text-muted-foreground">{stat.detail}</p>
          </motion.div>
        )
      })}
    </div>
  )
}
