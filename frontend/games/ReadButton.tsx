"use client";

import { SecondaryButton } from "@/app/ui";
import type { ScreenProps } from "@/games/registry";
import { t } from "@/lib/i18n";

/** ReadButton ends a reveal early: once every online player of the hand or round has tapped it, the server moves
 * on before the owner's reveal time runs out. Players who did not play only see the count. */
export function ReadButton({
  read,
  online,
  youRead,
  canRead,
  send,
}: {
  read: number;
  online: number;
  youRead: boolean;
  canRead: boolean;
  send: ScreenProps["send"];
}) {
  return (
    <div className="flex flex-col gap-2">
      {canRead && !youRead && (
        <SecondaryButton onClick={() => send({ type: "read" })} data-testid="read">
          {t("reveal.read")}
        </SecondaryButton>
      )}
      <p className="text-center font-bold text-muted tabular-nums" data-testid="read-count">
        {t("reveal.readCount", { read, online })}
      </p>
    </div>
  );
}
