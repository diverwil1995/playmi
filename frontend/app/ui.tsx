"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { chooseLanguage, language, t } from "@/lib/i18n";
import { useHasUnseenChangelog } from "@/lib/changelog";
import { chooseTheme, THEMES, useTheme } from "@/lib/theme";
import { Avatar } from "./avatar";
import { picture, type Pose } from "./mascots";

// Small building blocks shared by the pages, in the sticker style of docs/design.md. Not a route: Next.js only
// treats page.tsx and layout.tsx as routes.

export function Card({ children, className = "" }: { children: React.ReactNode; className?: string }) {
  return <section className={`sticker rounded-[28px] bg-card p-5 ${className}`}>{children}</section>;
}

// Every big button looks the same apart from its color: pink for the main action on a screen, yellow for the
// others. A disabled button turns lilac and loses its shine.
const BIG_BUTTON =
  "sticker pressable shine ink-text grid h-16 w-full place-items-center rounded-full font-display text-3xl font-bold disabled:bg-lilac-deep disabled:before:hidden";

export function Button({
  children,
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { children: React.ReactNode }) {
  return (
    <button {...props} className={`${BIG_BUTTON} bg-pop`}>
      {children}
    </button>
  );
}

export function SecondaryButton({
  children,
  ...props
}: React.ButtonHTMLAttributes<HTMLButtonElement> & { children: React.ReactNode }) {
  return (
    <button {...props} className={`${BIG_BUTTON} bg-sun`}>
      {children}
    </button>
  );
}

/** ButtonLink is a link that looks like the main button, for actions that only go to another page. */
export function ButtonLink({ href, children, ...props }: React.ComponentProps<typeof Link>) {
  return (
    <Link href={href} {...props} className={`${BIG_BUTTON} bg-pop`}>
      {children}
    </Link>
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
  // The big one is a half-width version of the other big buttons; the small one sits inside a list line, where
  // an outlined font would be too thick to read.
  const look = small
    ? "h-9 shrink-0 rounded-full border-[3px] border-ink px-3 text-sm font-bold text-white transition active:translate-y-0.5"
    : "sticker pressable shine ink-text-sm grid h-14 w-full min-w-0 place-items-center rounded-full px-2 font-display text-xl leading-tight font-bold";
  return (
    <button {...props} onClick={() => (armed ? onConfirm() : setArmed(true))} className={`${look} ${armed ? "bg-bad" : "bg-coral"}`}>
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

/** Mascot draws the phone's theme animal, or it with its partner, in one of their poses at the given width; it is
 * decoration, so screen readers skip it. */
export function Mascot({ pose, width, className = "" }: { pose: Pose; width: number; className?: string }) {
  const p = picture(useTheme(), pose);
  return (
    // A plain img: the static export has no image optimizer, and the pictures are already small.
    <img
      src={p.src}
      alt=""
      width={width}
      height={Math.round((width * p.height) / p.width)}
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

/** Footer links to the changelog, the privacy policy and the game rules, and switches the language and the mascot
 * theme; a dot marks a version the phone has not seen. Like the language switch, which is named in the language it
 * switches to, the theme switch shows the animal it switches to. */
export function Footer() {
  const unseen = useHasUnseenChangelog();
  const theme = useTheme();
  const nextTheme = THEMES[(THEMES.indexOf(theme) + 1) % THEMES.length]!;
  return (
    <footer className="mt-auto flex flex-wrap items-center justify-center gap-x-5 gap-y-2 pt-6 text-sm font-bold text-muted">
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
      <Link href="/rules" className="underline-offset-4 hover:underline" data-testid="rules-link">
        {t("footer.rules")}
      </Link>
      <button
        type="button"
        onClick={() => chooseLanguage(language() === "en" ? "zh-TW" : "en")}
        lang={language() === "en" ? "zh-TW" : "en"}
        className="font-bold underline-offset-4 hover:underline"
        data-testid="language"
      >
        {t("footer.language")}
      </button>
      <button
        type="button"
        onClick={() => chooseTheme(nextTheme)}
        aria-label={t(`footer.theme.${nextTheme}`)}
        className="-m-2 p-2 transition active:translate-y-0.5"
        data-testid="theme"
        data-theme={nextTheme}
      >
        <Avatar id={nextTheme} size={24} />
      </button>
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
