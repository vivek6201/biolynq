import { ImageResponse } from "next/og"

export const alt = "BioLynq — Link in Bio, Short Links & Real-Time Analytics"
export const size = {
  width: 1200,
  height: 630,
}
export const contentType = "image/png"

const FEATURES = [
  "14 Designer Themes",
  "Inline Short Links",
  "Privacy-First Analytics",
]

export default function OpenGraphImage() {
  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          backgroundColor: "#09090B",
          backgroundImage:
            "radial-gradient(circle at 82% 22%, rgba(124, 58, 237, 0.32) 0%, rgba(9, 9, 11, 0) 48%), radial-gradient(circle at 18% 88%, rgba(99, 102, 241, 0.16) 0%, rgba(9, 9, 11, 0) 45%)",
          color: "#FAFAFA",
          padding: "64px 72px",
          fontFamily: "sans-serif",
          position: "relative",
        }}
      >
        {/* Subtle top highlight line */}
        <div
          style={{
            position: "absolute",
            top: 0,
            left: 72,
            right: 72,
            height: 2,
            backgroundImage:
              "linear-gradient(90deg, rgba(124,58,237,0) 0%, rgba(139,92,246,0.75) 50%, rgba(124,58,237,0) 100%)",
          }}
        />

        {/* Top Bar: Brand Mark + Pill */}
        <div
          style={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            width: "100%",
          }}
        >
          <div style={{ display: "flex", alignItems: "center", gap: 18 }}>
            <svg
              width="52"
              height="52"
              viewBox="0 0 512 512"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <rect
                x="8"
                y="8"
                width="496"
                height="496"
                rx="112"
                fill="#FFFFFF"
                stroke="#27272A"
                strokeWidth="16"
              />
              <g transform="translate(116 140)">
                <rect x="0" y="0" width="48" height="232" rx="4" fill="#0A0A0A" />
                <path
                  d="M68 0 H148 C184 0 212 24 212 54 C212 84 184 106 148 106 H68 V0 Z"
                  fill="#0A0A0A"
                />
                <path
                  d="M68 126 H214 C250 126 278 149 278 179 C278 209 250 232 214 232 H68 V126 Z"
                  fill="#0A0A0A"
                />
                <circle cx="250" cy="52" r="24" fill="#7C3AED" />
              </g>
            </svg>
            <div
              style={{
                fontSize: 34,
                fontWeight: 700,
                letterSpacing: "-0.03em",
                color: "#FFFFFF",
              }}
            >
              BioLynq
            </div>
          </div>

          <div
            style={{
              display: "flex",
              alignItems: "center",
              gap: 10,
              border: "1px solid rgba(255,255,255,0.14)",
              backgroundColor: "rgba(255,255,255,0.06)",
              borderRadius: 9999,
              padding: "10px 20px",
              fontSize: 18,
              color: "#D4D4D8",
              letterSpacing: "0.02em",
            }}
          >
            <div
              style={{
                width: 9,
                height: 9,
                borderRadius: 9999,
                backgroundColor: "#10B981",
              }}
            />
            biolynq.in
          </div>
        </div>

        {/* Center Headline */}
        <div
          style={{
            display: "flex",
            flexDirection: "column",
            gap: 20,
            maxWidth: 960,
          }}
        >
          <div
            style={{
              fontSize: 74,
              fontWeight: 700,
              lineHeight: 1.06,
              letterSpacing: "-0.04em",
              color: "#FFFFFF",
              display: "flex",
              flexDirection: "column",
            }}
          >
            <span>Your entire world,</span>
            <span style={{ color: "#A1A1AA" }}>one studio link.</span>
          </div>

          <div
            style={{
              fontSize: 28,
              lineHeight: 1.4,
              color: "#A1A1AA",
              maxWidth: 820,
            }}
          >
            Link in bio, custom short URLs, QR sharing, and fast privacy-first
            click analytics — built for creators.
          </div>
        </div>

        {/* Bottom Feature Pills */}
        <div
          style={{
            display: "flex",
            alignItems: "center",
            gap: 16,
          }}
        >
          {FEATURES.map((label) => (
            <div
              key={label}
              style={{
                display: "flex",
                alignItems: "center",
                gap: 10,
                padding: "12px 22px",
                borderRadius: 9999,
                border: "1px solid rgba(255,255,255,0.12)",
                backgroundColor: "rgba(255,255,255,0.05)",
                fontSize: 20,
                color: "#E4E4E7",
              }}
            >
              <div
                style={{
                  width: 8,
                  height: 8,
                  borderRadius: 9999,
                  backgroundColor: "#8B5CF6",
                }}
              />
              {label}
            </div>
          ))}
        </div>
      </div>
    ),
    {
      ...size,
    },
  )
}
