"use client";

import { useState } from "react";
import type { SettingsProps } from "@/games/registry";

/** A setting's value: a number such as seconds, or a switch. */
export type Choice = number | boolean;

/** One setting: the key in the game's settings, its label, its allowed values and how to show a value. show is a
 * method so that a row of numbers can pass a function that takes only numbers. */
export type ChoiceRow = {
  key: string;
  label: string;
  values: readonly Choice[];
  show(value: Choice): string;
};

/** ChoiceSettings shows a game's settings in the lobby as rows of fixed choices. Every change sends the whole
 * settings, built on the owner's latest taps rather than the last view: two quick taps would otherwise both
 * start from the same view, and the second would undo the first. */
export function ChoiceSettings({ settings, canChange, change, rows }: SettingsProps & { rows: readonly ChoiceRow[] }) {
  const [current, setCurrent] = useState(settings as Record<string, Choice>);
  // A new view from the server replaces the taps; compared as JSON because every view carries a new object.
  const fromServer = JSON.stringify(settings);
  const [synced, setSynced] = useState(fromServer);
  if (synced !== fromServer) {
    setSynced(fromServer);
    setCurrent(settings as Record<string, Choice>);
  }
  return (
    <div className="flex flex-col gap-3" data-testid="settings">
      {rows.map((row) => (
        <fieldset key={row.key} className="flex flex-col gap-1.5">
          <legend className="mb-1 text-sm font-bold text-muted">{row.label}</legend>
          <div className="flex flex-wrap gap-2">
            {row.values.map((value) => {
              const chosen = current[row.key] === value;
              if (!canChange && !chosen) return null; // the others only need to see the choice
              return (
                <button
                  key={String(value)}
                  type="button"
                  disabled={!canChange}
                  aria-pressed={chosen}
                  onClick={() => {
                    const next = { ...current, [row.key]: value };
                    setCurrent(next);
                    change(next);
                  }}
                  data-testid={`setting-${row.key}-${value}`}
                  className={`rounded-full border-[3px] px-3 py-1 font-bold tabular-nums transition ${
                    chosen ? "border-ink bg-lilac shadow-[0_3px_0_var(--color-ink)]" : "border-ink/30 bg-card"
                  }`}
                >
                  {row.show(value)}
                </button>
              );
            })}
          </div>
        </fieldset>
      ))}
    </div>
  );
}
