import type { Metadata } from "next"
import Link from "next/link"

import { LegalShell } from "@/components/legal/legal-shell"

export const metadata: Metadata = {
  title: "Privacy & Cookie Notice",
  description:
    "How BioLynq handles your account data, privacy-first click analytics, cookies, and data rights.",
  alternates: { canonical: "/privacy" },
}

export default function PrivacyPage() {
  return (
    <LegalShell
      activeHref="/privacy"
      title="Privacy & Cookie Notice"
      subtitle="We built BioLynq to be privacy-first by default—no ad trackers, no selling personal data, and no raw IP addresses stored in analytics."
      lastUpdated="December 31, 2026"
    >
      <section>
        <h2>1. Information we collect</h2>
        <ul>
          <li>
            <strong>Account information:</strong> email address, display name,
            chosen username, password (stored as an Argon2id hash), or Google
            OAuth profile details when you choose to sign in with Google.
          </li>
          <li>
            <strong>Profile &amp; link content:</strong> bio text, links, short
            URLs, custom aliases, themes, and images you upload (avatars, link
            thumbnails, and custom backgrounds).
          </li>
          <li>
            <strong>Session metadata:</strong> device name, browser user-agent,
            and login timestamps so you can view and revoke active sessions in
            your dashboard.
          </li>
        </ul>
      </section>

      <section>
        <h2>2. Privacy-first link analytics</h2>
        <p>
          When someone visits a public BioLynq page or clicks a short link, we
          record aggregate analytics such as timestamp, referrer domain, device
          type, OS, browser, coarse geolocation (country/region/city), and UTM
          parameters.
        </p>
        <p className="mt-3">
          <strong>Raw IP addresses are never stored in our analytics
          database.</strong> Visitor IPs are combined with a daily rotating
          server-side secret salt and hashed with SHA-256 solely to count
          approximate unique visitors.
        </p>
      </section>

      <section>
        <h2>3. Cookies</h2>
        <p>
          BioLynq only uses strictly necessary first-party HttpOnly session
          cookies (such as <code>biolynq_sid</code>) to keep you signed in and
          protect your account. We do not use advertising cookies, cross-site
          tracking pixels, or third-party ad networks.
        </p>
      </section>

      <section>
        <h2>4. Infrastructure &amp; service providers</h2>
        <p>
          We rely on trusted infrastructure providers to operate BioLynq,
          including cloud hosting and PostgreSQL databases, Cloudflare R2 for
          user-uploaded media, Resend for transactional emails (verification,
          OTP, and password resets), and Google OAuth if you choose social
          sign-in. Geolocation lookups run locally using an embedded IP
          database—visitor IPs are not sent to external GeoIP APIs.
        </p>
      </section>

      <section>
        <h2>5. Your rights &amp; data deletion</h2>
        <p>
          Depending on your region (including GDPR, CCPA, and India&apos;s
          Digital Personal Data Protection Act, 2023), you may request access
          to, correction of, export of, or deletion of your personal data.
        </p>
        <p className="mt-3">
          To exercise these rights or report a privacy concern, contact us at{" "}
          <a
            href="mailto:support@biolynq.in"
            className="font-medium text-foreground underline underline-offset-4"
          >
            support@biolynq.in
          </a>
          . You can also review our{" "}
          <Link
            href="/terms"
            className="font-medium text-foreground underline underline-offset-4"
          >
            Terms of Service
          </Link>{" "}
          and{" "}
          <Link
            href="/abuse"
            className="font-medium text-foreground underline underline-offset-4"
          >
            Acceptable Use Policy
          </Link>
          .
        </p>
      </section>
    </LegalShell>
  )
}
