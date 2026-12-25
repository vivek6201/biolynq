import type { Metadata } from "next"
import { Geist, Geist_Mono } from "next/font/google"
import { Toaster } from "sonner"

import "@workspace/ui/globals.css"
import { ThemeProvider } from "@/components/theme-provider"
import { cn } from "@workspace/ui/lib/utils"

const geist = Geist({ subsets: ["latin"], variable: "--font-sans" })

const fontMono = Geist_Mono({
  subsets: ["latin"],
  variable: "--font-mono",
})

const SITE_URL =
  process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000"

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  applicationName: "BioLynq",
  title: {
    default: "BioLynq — Link in Bio, Short Links & Real-Time Analytics",
    template: "%s | BioLynq",
  },
  description:
    "Create a stunning bio page with 14 designer themes, shorten URLs with custom aliases, and track every click with fast privacy-first analytics.",
  keywords: [
    "link in bio",
    "bio link",
    "url shortener",
    "short links",
    "link analytics",
    "creator studio",
    "BioLynq",
  ],
  openGraph: {
    type: "website",
    siteName: "BioLynq",
    title: "BioLynq — Link in Bio, Short Links & Real-Time Analytics",
    description:
      "One stunning link for everything you share. 14 animated themes, inline URL shortening, and privacy-first analytics.",
    images: [{ url: "/brand/logo-512.png", width: 512, height: 512, alt: "BioLynq" }],
  },
  twitter: {
    card: "summary",
    title: "BioLynq — Link in Bio, Short Links & Real-Time Analytics",
    description:
      "One stunning link for everything you share. 14 animated themes, inline URL shortening, and privacy-first analytics.",
    images: ["/brand/logo-512.png"],
  },
  robots: {
    index: true,
    follow: true,
  },
}

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={cn(
        "antialiased",
        fontMono.variable,
        "font-sans",
        geist.variable,
      )}
    >
      <body className="min-h-screen bg-background text-foreground selection:bg-indigo-500/20">
        <ThemeProvider>
          {children}
          <Toaster richColors position="bottom-right" />
        </ThemeProvider>
      </body>
    </html>
  )
}
