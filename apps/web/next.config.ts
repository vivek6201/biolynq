import type { NextConfig } from "next"

const API_ORIGIN = process.env.API_URL ?? "http://127.0.0.1:8080"

const nextConfig: NextConfig = {
  transpilePackages: ["@workspace/ui", "@workspace/api-client"],
  async rewrites() {
    return [
      {
        source: "/dashboard/billing/invoice/:id",
        destination: `${API_ORIGIN}/v1/billing/payments/:id/invoice`,
      },
      {
        source: "/dashboard/billing/voucher/:id",
        destination: `${API_ORIGIN}/v1/billing/vouchers/:id/receipt`,
      },
      { source: "/v1/:path*", destination: `${API_ORIGIN}/v1/:path*` },
      { source: "/s/:code", destination: `${API_ORIGIN}/s/:code` },
      { source: "/l/:linkId", destination: `${API_ORIGIN}/l/:linkId` },
      { source: "/healthz", destination: `${API_ORIGIN}/healthz` },
      { source: "/readyz", destination: `${API_ORIGIN}/readyz` },
    ]
  },
}

export default nextConfig
