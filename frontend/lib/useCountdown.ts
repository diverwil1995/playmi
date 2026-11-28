"use client";

import { useEffect, useState } from "react";

/** useCountdown returns the whole seconds left until deadline (a performance.now() time), rounded up. */
export function useCountdown(deadline: number | null): number {
  const [now, setNow] = useState(() => performance.now());
  useEffect(() => {
    if (deadline === null) return;
    const timer = setInterval(() => setNow(performance.now()), 200);
    return () => clearInterval(timer);
  }, [deadline]);
  return deadline === null ? 0 : Math.max(0, Math.ceil((deadline - now) / 1000));
}
