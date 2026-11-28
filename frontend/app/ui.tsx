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
