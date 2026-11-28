"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { t } from "@/lib/i18n";
import { useHasUnseenChangelog } from "@/lib/changelog";

// Small building blocks shared by the pages, in the sticker style of docs/design.md. Not a route: Next.js only
// treats page.tsx and layout.tsx as routes.

export function Card({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  return <section className={`sticker rounded-[28px] bg-card p-5 ${className}`}>{children}</section>;
}

export function Button({
  children,
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { children: React.ReactNode }) {
  return (
    <button
      {...props}
      className="sticker pressable shine ink-text h-16 w-full rounded-full bg-pop font-display text-3xl font-bold disabled:bg-lilac-deep disabled:before:hidden"
    >
      {children}
    </button>
  );
}

export function SecondaryButton({
  children,
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { children: React.ReactNode }) {
  return (
    <button
      {...props}
      className="sticker pressable h-14 w-full rounded-full bg-card font-display text-lg font-bold text-ink disabled:opacity-50"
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
    <label className="flex flex-col gap-1.5 text-sm font-bold text-muted">
      {label}
      <input
        {...props}
        className="h-14 rounded-2xl border-4 border-ink bg-card px-4 text-xl font-bold text-ink outline-none placeholder:font-medium placeholder:text-lilac-deep focus:border-pop"
      />
    </label>
  );
}

export function Notice({ children, tone = "muted" }: { children: React.ReactNode; tone?: "muted" | "bad" }) {
  return (
    <p
      role={tone === "bad" ? "alert" : "status"}
      data-testid={tone === "bad" ? "error" : undefined}
      className={`text-center font-bold ${tone === "bad" ? "text-bad" : "text-muted"}`}
    >
      {children}
    </p>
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
  const size = small ? "h-9 shrink-0 border-[3px] px-3 text-sm" : "h-12 w-full min-w-0 border-4 text-base";
  return (
    <button
      {...props}
      onClick={() => (armed ? onConfirm() : setArmed(true))}
      className={`${size} rounded-full border-ink font-bold transition active:translate-y-0.5 ${
        armed ? "bg-bad text-white" : "bg-card text-bad"
      }`}
    >
      {armed ? t("room.confirm") : children}
    </button>
  );
}

/** SectionLabel is a small heading between two rules, used to divide a card without more boxes. */
export function SectionLabel({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex items-center gap-3 text-sm font-bold tracking-wider text-muted">
      <span className="h-1 flex-1 rounded-full bg-lilac-deep" />
      {children}
      <span className="h-1 flex-1 rounded-full bg-lilac-deep" />
    </div>
  );
}

export type Pose = "wave" | "stand" | "peek" | "cheer" | "dizzy" | "crown";

// Pixel sizes of the pictures in public/mascot, so the browser reserves the space before they load.
const POSES: Record<Pose, [number, number]> = {
  wave: [398, 380],
  stand: [260, 248],
  peek: [252, 208],
  cheer: [268, 247],
  dizzy: [284, 224],
  crown: [262, 269],
};

/** Mascot draws the duck in one of its poses at the given width; it is decoration, so screen readers skip it. */
export function Mascot({ pose, width, className = "" }: { pose: Pose; width: number; className?: string }) {
  const [w, h] = POSES[pose];
  return (
    // A plain img: the static export has no image optimizer, and the pictures are already small.
    <img
      src={`/mascot/duck-${pose}.png`}
      alt=""
      width={width}
      height={Math.round((width * h) / w)}
      className={`pointer-events-none select-none ${className}`}
      draggable={false}
    />
  );
}

/** Logo is the playmi name on a pink pill. */
export function Logo() {
  return (
    <div className="sticker shine relative flex items-center gap-2 rounded-full bg-pop py-1.5 pr-7 pl-6">
      <Star className="mt-1 size-6" />
      <span className="ink-text-lg font-display text-5xl leading-none font-bold">playmi</span>
    </div>
  );
}

export function Star({ className = "" }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true" className={className}>
      <path
        d="M12 2 L14.8 8.6 L22 9.3 L16.5 14 L18.2 21 L12 17.3 L5.8 21 L7.5 14 L2 9.3 L9.2 8.6 Z"
        className="fill-sun stroke-ink"
        strokeWidth="2.4"
        strokeLinejoin="round"
      />
    </svg>
  );
}

/** Footer links to the changelog and the privacy policy; a dot marks a version the phone has not seen. */
export function Footer() {
  const unseen = useHasUnseenChangelog();
  return (
    <footer className="mt-auto flex justify-center gap-6 pt-6 text-sm font-bold text-muted">
      <Link href="/changelog" className="flex items-center gap-1.5 underline-offset-4 hover:underline" data-testid="changelog-link">
        {t("footer.changelog")}
        {unseen && (
          <span className="rounded-full border-2 border-ink bg-pop px-1.5 text-xs font-bold text-white" data-testid="changelog-new">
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
    <Link href={href} className="self-start text-sm font-bold text-grape">
      {t("page.back")}
    </Link>
  );
}
