import type { Metadata } from "next"
import Link from "next/link"

import { LegalShell } from "@/components/legal/legal-shell"

export const metadata: Metadata = {
  title: "Terms of Service",
  description:
    "Terms and conditions for creating a BioLynq account, bio page, or short link.",
  alternates: { canonical: "/terms" },
}

export default function TermsPage() {
  return (
    <LegalShell
      activeHref="/terms"
      title="Terms of Service"
      subtitle="Clear, straightforward terms for using BioLynq's link-in-bio pages, URL shortener, and analytics."
      lastUpdated="January 1, 2027"
    >
      <section>
        <h2>1. Your account</h2>
        <p>
          You are responsible for keeping your account credentials secure and
          for all activity performed under your account. Usernames and custom
          short-link aliases are assigned on a first-come, first-served basis,
          and we may reclaim reserved or impersonating handles.
        </p>
      </section>

      <section>
        <h2>2. Your content</h2>
        <p>
          You retain full ownership of the links, text, and images you upload to
          BioLynq. By posting content on a public profile or short link, you
          grant BioLynq a limited license to host, cache, optimize, and display
          that content as needed to operate the service (including generating
          social preview cards).
        </p>
      </section>

      <section>
        <h2>3. Acceptable use &amp; enforcement</h2>
        <p>
          You agree not to use BioLynq for phishing, malware, spam, fraud,
          impersonation, or illegal content as outlined in our{" "}
          <Link
            href="/abuse"
            className="font-medium text-foreground underline underline-offset-4"
          >
            Acceptable Use Policy
          </Link>
          . We reserve the right to disable any short link or suspend any
          account that violates these terms or poses a security risk.
        </p>
      </section>

      <section>
        <h2>4. Payments, billing &amp; refunds</h2>
        <p>
          Paid BioLynq plans are billed in Indian Rupees (INR) as one-time
          purchases for the selected duration (1, 6, or 12 months) through our
          payment partner (such as Razorpay). There is no silent
          auto-renewal—when your paid period ends, your account automatically
          reverts to the Free plan with your saved links intact.
        </p>
        <p>
          If a payment is deducted without activating your plan, or you are
          charged more than once for the same order, please email{" "}
          <a
            href="mailto:support@biolynq.in"
            className="font-medium text-foreground underline underline-offset-4"
          >
            support@biolynq.in
          </a>{" "}
          with your order ID. Verified duplicate or failed-activation charges
          are refunded to the original payment method within 5–7 business days.
          Because paid plans are prepaid digital access, partial-period refunds
          are generally not issued once a plan is activated. You may stop using
          a paid plan at any time—access continues until the end of the paid
          term with no further charges.
        </p>
      </section>

      <section>
        <h2>5. Availability &amp; liability</h2>
        <p>
          BioLynq is provided on an &ldquo;as is&rdquo; and &ldquo;as
          available&rdquo; basis without warranties of uninterrupted uptime or
          fitness for a particular purpose. To the fullest extent permitted by
          law, BioLynq is not liable for indirect, incidental, or consequential
          damages arising from your use of the service or third-party websites
          linked by users.
        </p>
      </section>

      <section>
        <h2>6. Changes &amp; governing law</h2>
        <p>
          We may update these terms as BioLynq evolves; continued use after
          updates constitutes acceptance. These terms are governed by the laws
          of India. Questions? Contact{" "}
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
