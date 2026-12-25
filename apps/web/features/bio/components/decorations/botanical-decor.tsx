"use client"

import { motion } from "motion/react"
import { cn } from "@workspace/ui/lib/utils"
import { BotanicalLeafSvg, SparkleSvg, SplashSvg } from "./svgs"

export function BotanicalDecor({ compact }: { compact: boolean }) {
  return (
    <>
      <motion.div
        animate={{ rotate: [0, 5, -3, 0] }}
        transition={{ duration: 10, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -left-6 top-8 origin-bottom-left text-emerald-600/45",
          compact ? "h-20 w-20" : "h-36 w-36 sm:h-44 sm:w-44",
        )}
      >
        <BotanicalLeafSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ rotate: [0, -6, 4, 0] }}
        transition={{ duration: 12, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute -right-6 bottom-12 origin-top-right rotate-180 text-teal-600/40",
          compact ? "h-20 w-20" : "h-36 w-36 sm:h-48 sm:w-48",
        )}
      >
        <BotanicalLeafSvg className="h-full w-full" />
      </motion.div>

      <motion.div
        animate={{ y: [0, -6, 0] }}
        transition={{ duration: 5.5, repeat: Infinity, ease: "easeInOut" }}
        className={cn(
          "absolute right-[14%] top-[18%] text-emerald-500/45",
          compact ? "h-4 w-4" : "h-6 w-6",
        )}
      >
        <SparkleSvg className="h-full w-full" />
      </motion.div>

      <div
        className={cn(
          "absolute -left-16 bottom-10 text-emerald-200/55",
          compact ? "h-28 w-28" : "h-56 w-56",
        )}
      >
        <SplashSvg className="h-full w-full" />
      </div>
    </>
  )
}
