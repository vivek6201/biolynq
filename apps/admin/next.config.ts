import type { NextConfig } from "next"

const API_ORIGIN = process.env.API_URL ?? "http://127.0.0.1:8080"

const nextConfig: NextConfig = {
  transpilePackages: ["@workspace/ui", "@workspace/api-client"],
  async rewrites() {
    return [
      {
        source: "/payments/invoice/:id",
        destination: `${API_ORIGIN}/v1/admin/payments/:id/invoice`,
      },
      { source: "/v1/:path*", destination: `${API_ORIGIN}/v1/:path*` },
      { source: "/healthz", destination: `${API_ORIGIN}/healthz` },
      { source: "/readyz", destination: `${API_ORIGIN}/readyz` },
    ]
  },
}

export default nextConfig
