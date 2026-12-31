import type { Metadata } from "next"

import { LegalShell } from "@/components/legal/legal-shell"

export const metadata: Metadata = {
  title: "Acceptable Use & Abuse Policy",
  description:
    "Rules against phishing, malware, spam, and impersonation on BioLynq—and how to report abusive links.",
  alternates: { canonical: "/abuse" },
}

export default function AbusePage() {
  return (
    <LegalShell
      activeHref="/abuse"
      title="Acceptable Use & Abuse"
      subtitle="BioLynq exists to help creators share legitimate work. We take swift action against phishing, malware, spam, and impersonation."
      lastUpdated="December 31, 2026"
    >
      <section>
        <h2>1. Prohibited content &amp; behavior</h2>
        <p>You may not use BioLynq bio pages or short links to host, promote, or redirect to:</p>
        <ul>
          <li>
            <strong>Phishing &amp; credential harvesting:</strong> fake login
            pages, deceptive redirects, or social-engineering links.
          </li>
          <li>
            <strong>Malware &amp; harmful software:</strong> viruses, trojans,
            spyware, or drive-by downloads.
          </li>
          <li>
            <strong>Scams &amp; fraud:</strong> deceptive giveaways,
            impersonation of brands/individuals, or financial scams.
          </li>
          <li>
            <strong>Spam &amp; automated abuse:</strong> mass unsolicited
            messaging, link farming, or attempts to bypass rate limits.
          </li>
          <li>
            <strong>Illegal or infringing content:</strong> unlawful material,
            exploitation, or unauthorized copyrighted/trademarked content.
          </li>
        </ul>
      </section>

      <section>
        <h2>2. How to report abuse</h2>
        <p>
          If you encounter a BioLynq profile (<code>biolynq.in/&lt;username&gt;</code>)
          or short link (<code>biolynq.in/s/&lt;code&gt;</code>) that violates
          this policy, email us at:
        </p>
        <p className="mt-3">
          <a
            href="mailto:abuse@biolynq.in?subject=Abuse%20Report%20-%20BioLynq"
            className="inline-flex items-center rounded-full border border-border bg-card px-4 py-2 font-mono text-xs font-semibold text-foreground transition hover:border-foreground"
          >
            abuse@biolynq.in
          </a>
        </p>
        <p className="mt-3">
          Please include the exact BioLynq URL, a brief description of the
          issue, and (for copyright/trademark claims) proof of ownership.
        </p>
      </section>

      <section>
        <h2>3. Enforcement</h2>
        <p>
          Verified violations may result in immediate link deactivation,
          temporary suspension, or permanent account termination without prior
          notice. If you believe your account or link was disabled in error,
          contact{" "}
          <a
            href="mailto:support@biolynq.in"
            className="font-medium text-foreground underline underline-offset-4"
          >
            support@biolynq.in
          </a>
          .
        </p>
      </section>
    </LegalShell>
  )
}
