import type { Metadata, Viewport } from "next";
import { Fredoka } from "next/font/google";
import "./globals.css";
import { LanguageProvider } from "./language";

// next/font downloads the display font at build time and serves it from playmi's own address, so phones never
// contact a font service (docs/design.md).
const fredoka = Fredoka({ subsets: ["latin"], weight: ["500", "600", "700"], variable: "--font-fredoka" });

export const metadata: Metadata = { title: "playmi" };
export const viewport: Viewport = {
  width: "device-width",
  initialScale: 1,
  viewportFit: "cover",
  themeColor: "#fbf6ee",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    // Some browsers add their own attributes to <html> before React starts, such as Chrome on iOS; this only
    // ignores attribute differences on this one element, everything inside is still checked.
    <html lang="zh-TW" className={fredoka.variable} suppressHydrationWarning>
      <body className="min-h-dvh font-sans antialiased">
        {/* Stickers overhang their cards, and a stamp lands from larger than its final size. A page wider than
            the screen makes phone browsers zoom out so taps land in the wrong place, so main clips sideways. It
            is main and not body or html because the browser hands their overflow to the viewport, which then
            still counts the overhang as page width. */}
        <main className="mx-auto flex min-h-dvh max-w-md flex-col gap-6 overflow-x-clip px-4 pt-[max(1.5rem,env(safe-area-inset-top))] pb-[max(1.5rem,env(safe-area-inset-bottom))]">
          <LanguageProvider>{children}</LanguageProvider>
        </main>
      </body>
    </html>
  );
}
