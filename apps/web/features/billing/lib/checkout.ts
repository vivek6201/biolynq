"use client"

import type { CheckoutResult, PaymentSummary } from "@workspace/api-client"

import { api } from "@/lib/api"

declare global {
  interface Window {
    Razorpay?: new (options: Record<string, unknown>) => {
      open: () => void
      on: (event: string, handler: (res: unknown) => void) => void
    }
  }
}

function loadRazorpayScript(): Promise<boolean> {
  if (typeof window === "undefined") return Promise.resolve(false)
  if (window.Razorpay) return Promise.resolve(true)

  return new Promise((resolve) => {
    const existing = document.querySelector<HTMLScriptElement>(
      'script[src="https://checkout.razorpay.com/v1/checkout.js"]',
    )
    if (existing) {
      existing.addEventListener("load", () => resolve(true), { once: true })
      existing.addEventListener("error", () => resolve(false), { once: true })
      return
    }
    const script = document.createElement("script")
    script.src = "https://checkout.razorpay.com/v1/checkout.js"
    script.async = true
    script.onload = () => resolve(true)
    script.onerror = () => resolve(false)
    document.body.appendChild(script)
  })
}

export type CheckoutLaunchOutcome =
  | { kind: "completed"; providerOrderId: string }
  | { kind: "dismissed" }
  | { kind: "failed"; message: string }
  | { kind: "mock"; checkout: CheckoutResult }

/**
 * Launches the provider-specific checkout UI returned by /v1/billing/checkout.
 * Browser completion is only a UI hint; plan upgrades happen via verified webhooks.
 */
export async function launchProviderCheckout(
  checkout: CheckoutResult,
): Promise<CheckoutLaunchOutcome> {
  if (checkout.provider === "mock") {
    return { kind: "mock", checkout }
  }

  if (checkout.provider === "razorpay") {
    const loaded = await loadRazorpayScript()
    if (!loaded || !window.Razorpay) {
      return {
        kind: "failed",
        message: "Could not load Razorpay Checkout. Please check your connection and retry.",
      }
    }

    return new Promise<CheckoutLaunchOutcome>((resolve) => {
      let settled = false
      const finish = (outcome: CheckoutLaunchOutcome) => {
        if (settled) return
        settled = true
        resolve(outcome)
      }

      const rzp = new window.Razorpay!({
        ...checkout.client_payload,
        handler: () => {
          finish({ kind: "completed", providerOrderId: checkout.provider_order_id })
        },
        modal: {
          ondismiss: () => finish({ kind: "dismissed" }),
        },
      })
      rzp.on("payment.failed", (resp: unknown) => {
        const err = (resp as { error?: { description?: string } } | null)?.error
        finish({
          kind: "failed",
          message: err?.description || "Payment failed. No charge was completed.",
        })
      })
      rzp.open()
    })
  }

  return {
    kind: "failed",
    message: `Unsupported payment provider: ${checkout.provider}`,
  }
}

/**
 * Polls GET /v1/billing/orders/:id until the verified webhook (or pull reconciliation)
 * flips the order out of "pending", or times out after maxAttempts.
 */
export async function pollOrderUntilSettled(
  orderId: string,
  maxAttempts = 10,
  intervalMs = 1500,
): Promise<PaymentSummary | null> {
  for (let i = 0; i < maxAttempts; i++) {
    try {
      const order = await api.billing.getOrder(orderId)
      if (order.status !== "pending") {
        return order
      }
    } catch {
      // Keep polling briefly in case of a transient network blip.
    }
    if (i < maxAttempts - 1) {
      await new Promise((r) => setTimeout(r, intervalMs))
    }
  }
  return null
}
