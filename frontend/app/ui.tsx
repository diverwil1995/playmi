"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { t } from "@/lib/i18n";
import { useHasUnseenChangelog } from "@/lib/changelog";

// Small building blocks shared by the pages. Not a route: Next.js only treats page.tsx and layout.tsx as routes.

export function Card({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  return <section className={`rounded-2xl border border-line bg-card p-5 ${className}`}>{children}</section>;
}

export function Button({
  children,
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { children: React.ReactNode }) {
  return (
    <button
      {...props}
      className="h-12 w-full rounded-xl bg-accent text-lg font-semibold text-accent-ink transition active:scale-[0.98] disabled:opacity-40"
    >
      {children}
    </button>
  );
}

export function Field({
  label,
  ...props
}: React.InputHTMLAttributes<HTMLInputElement> & { label: string }) {
  return (
    <label className="flex flex-col gap-1.5 text-sm font-medium text-muted">
      {label}
      <input
        {...props}
        className="h-12 rounded-xl border border-line bg-paper px-4 text-lg text-ink outline-none focus:border-accent"
      />
    </label>
  );
}

export function Notice({ children, tone = "muted" }: { children: React.ReactNode; tone?: "muted" | "bad" }) {
  return (
    <p
      role={tone === "bad" ? "alert" : "status"}
      data-testid={tone === "bad" ? "error" : undefined}
      className={tone === "bad" ? "text-bad" : "text-muted"}
    >
      {children}
    </p>
  );
}

export function SecondaryButton({
  children,
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { children: React.ReactNode }) {
  return (
    <button
      {...props}
      className="h-12 w-full rounded-xl border border-line bg-card text-base font-semibold text-ink transition active:scale-[0.98] disabled:opacity-40"
    >
      {children}
    </button>
  );
}

/**
 * ConfirmButton asks for a second tap before an action that cannot be undone, such as leaving or closing the
 * room. The page cannot use confirm(): some in-app browsers block it.
 */
export function ConfirmButton({
  children,
  onConfirm,
  small = false,
  ...props
}: Omit<React.ButtonHTMLAttributes<HTMLButtonElement>, "onClick"> & {
  children: React.ReactNode;
  onConfirm: () => void;
  small?: boolean;
}) {
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const timer = setTimeout(() => setArmed(false), 3000);
    return () => clearTimeout(timer);
  }, [armed]);
  const size = small ? "h-9 px-3 text-sm" : "h-12 w-full text-base";
  return (
    <button
      {...props}
      onClick={() => (armed ? onConfirm() : setArmed(true))}
      className={`${size} rounded-xl border font-semibold transition active:scale-[0.98] ${
        armed ? "border-bad bg-bad text-white" : "border-line bg-card text-bad"
      }`}
    >
      {armed ? t("room.confirm") : children}
    </button>
  );
}

/** Footer links to the changelog and the privacy policy; a dot marks a version the phone has not seen. */
export function Footer() {
  const unseen = useHasUnseenChangelog();
  return (
    <footer className="mt-auto flex justify-center gap-6 pt-6 text-sm text-muted">
      <Link href="/changelog" className="flex items-center gap-1.5 underline-offset-4 hover:underline" data-testid="changelog-link">
        {t("footer.changelog")}
        {unseen && (
          <span className="rounded-full bg-accent px-1.5 text-xs font-bold text-accent-ink" data-testid="changelog-new">
            {t("footer.new")}
          </span>
        )}
      </Link>
      <Link href="/privacy" className="underline-offset-4 hover:underline" data-testid="privacy-link">
        {t("footer.privacy")}
      </Link>
    </footer>
  );
}

export function BackLink({ href = "/" }: { href?: string }) {
  return (
    <Link href={href} className="self-start text-sm font-semibold text-accent">
      {t("page.back")}
    </Link>
  );
}
