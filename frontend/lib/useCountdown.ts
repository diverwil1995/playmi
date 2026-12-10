"use client";

import { useEffect, useState } from "react";

/** useRemainingMs returns the milliseconds left until deadline (a performance.now() time), updated a few times a
 * second; 0 without a deadline or once it has passed. */
export function useRemainingMs(deadline: number | null): number {
  const [now, setNow] = useState(() => performance.now());
  // The ticker depends on whether a deadline exists, not on its value: every view moves the deadline slightly,
  // and restarting the ticker on each one would stop it from ever firing while views arrive quickly.
  const running = deadline !== null;
  useEffect(() => {
    if (!running) return;
    // The clock is the external system this effect subscribes to; without it the first render shows a stale time.
    // oxlint-disable-next-line react/set-state-in-effect
    setNow(performance.now());
    const timer = setInterval(() => setNow(performance.now()), 200);
    return () => clearInterval(timer);
  }, [running]);
  return deadline === null ? 0 : Math.max(0, deadline - now);
}

/** useCountdown returns the whole seconds left until deadline, rounded up. */
export function useCountdown(deadline: number | null): number {
  return Math.ceil(useRemainingMs(deadline) / 1000);
}
