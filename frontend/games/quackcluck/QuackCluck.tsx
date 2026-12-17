"use client";

import { useState } from "react";
import { Avatar } from "@/app/avatar";
import type { Pose } from "@/app/mascots";
import { Button, Mascot, Notice, SectionLabel } from "@/app/ui";
import { ChoiceSettings } from "@/games/ChoiceSettings";
import { RankLine } from "@/games/RankLine";
import { ReadButton } from "@/games/ReadButton";
import type { ScreenProps, SettingsProps } from "@/games/registry";
import { t } from "@/lib/i18n";
import { useRemainingMs } from "@/lib/useCountdown";
import { clearDraft, draftKey, loadDraft, saveDraft } from "./draft";
import { CHOICES, MAX_ANSWER_LEN, answerText, type Group, type Prompt, type QuackCluckView } from "./views";

/** QuackCluckSettings shows the owner's choices in the lobby. */
export function QuackCluckSettings(props: SettingsProps) {
  const seconds = (s: number) => t("quackcluck.seconds", { s });
  const rows = [
    { key: "answer", label: t("quackcluck.settings.answer"), values: CHOICES.answer, show: seconds },
    { key: "rounds", label: t("quackcluck.settings.rounds"), values: CHOICES.rounds, show: (n: number) => t("quackcluck.settings.roundCount", { n }) },
    { key: "reveal", label: t("quackcluck.settings.reveal"), values: CHOICES.reveal, show: seconds },
    {
      key: "spicy",
      label: t("quackcluck.settings.spicy"),
      values: [false, true],
      show: (on: boolean) => (on ? t("quackcluck.settings.on") : t("quackcluck.settings.off")),
    },
  ];
  return <ChoiceSettings {...props} rows={rows} />;
}

/** QuackCluckScreen is Quack & Cluck as the room page shows it: everything comes from the server's view. */
export function QuackCluckScreen({ view, you, avatars, deadline, send }: ScreenProps) {
  const v = view as QuackCluckView;
  if (v.phase === "finished") return <Final view={v} you={you} avatars={avatars} />;
  return (
    <section className="flex flex-1 flex-col gap-4" data-testid={`quackcluck-${v.phase}`}>
      <Header view={v} deadline={deadline} />
      {v.spectator && <Notice>{t("quackcluck.spectating")}</Notice>}
      {/* Each round mounts afresh, so the draft and the reveal's animation start over. */}
      {v.phase === "answer" && <Answer key={v.round} view={v} send={send} />}
      {v.phase === "reveal" && <Reveal key={v.round} view={v} you={you} avatars={avatars} send={send} />}
    </section>
  );
}

function Header({ view, deadline }: { view: QuackCluckView; deadline: number | null }) {
  const seconds = Math.ceil(useRemainingMs(deadline) / 1000);
  return (
    <div className="flex items-center gap-2.5">
      <span className="ink-text-sm shrink-0 rounded-full border-4 border-ink bg-sun px-3.5 py-1 font-display text-xl font-bold tabular-nums" data-testid="round">
        {t("quackcluck.round", { n: view.round, total: view.rounds })}
      </span>
      <span className="min-w-0 flex-1 truncate font-bold text-muted">{t("game.quackcluck")}</span>
      {deadline !== null && (
        <span
          className="grid size-12 shrink-0 place-items-center rounded-full border-4 border-ink bg-card font-display text-xl font-bold tabular-nums"
          data-testid="seconds"
        >
          {seconds}
        </span>
      )}
    </div>
  );
}

/** PromptCard shows the word and its blank, which is drawn like an input box: children fill it. */
function PromptCard({ prompt, children }: { prompt: Prompt; children: React.ReactNode }) {
  return (
    <div className="sticker flex flex-wrap items-center justify-center gap-2 rounded-[28px] bg-card px-4 py-6" data-testid="prompt">
      {prompt.before && <span className="font-display text-4xl font-bold">{prompt.before}</span>}
      <span className="flex min-w-32 flex-1 basis-40">{children}</span>
      {prompt.after && <span className="font-display text-4xl font-bold">{prompt.after}</span>}
    </div>
  );
}

const BLANK = "h-16 w-full min-w-0 rounded-2xl border-4 border-dashed border-ink bg-lilac px-3 text-center font-display text-3xl font-bold";

/** Answer is the answer phase: a player types into the blank and submits once. The text stays on the phone until
 * then, so a reload keeps it, and an answer never submitted is never sent. */
function Answer({ view, send }: { view: QuackCluckView; send: ScreenProps["send"] }) {
  const prompt = view.prompt ?? { before: "", after: "" };
  // The screen only renders with a view from the server, never in the static export, so location exists.
  const key = draftKey(new URLSearchParams(location.search).get("code") ?? "", view.round, prompt.before, prompt.after);
  const [draft, setDraft] = useState(() => loadDraft(key));
  const playing = !view.spectator;
  const submitted = view.yourAnswer !== "";
  const answer = answerText(draft);
  const submit = () => {
    if (answer === null) return;
    send({ type: "submit", answer });
    clearDraft();
  };
  return (
    <>
      <PromptCard prompt={prompt}>
        {playing && !submitted ? (
          <input
            value={draft}
            onChange={(e) => {
              setDraft(e.target.value);
              saveDraft(key, e.target.value);
            }}
            onKeyDown={(e) => {
              // Enter also confirms a word in an input method; only a plain Enter submits.
              if (e.key === "Enter" && !e.nativeEvent.isComposing) submit();
            }}
            enterKeyHint="send"
            autoComplete="off"
            aria-label={t("quackcluck.placeholder")}
            placeholder={t("quackcluck.placeholder")}
            className={`${BLANK} outline-none placeholder:text-lg placeholder:font-medium placeholder:text-lilac-deep focus:border-solid focus:border-pop focus:bg-card`}
            data-testid="answer"
          />
        ) : (
          <span className={`${BLANK} grid place-items-center truncate`} data-testid="your-answer">
            {view.yourAnswer}
          </span>
        )}
      </PromptCard>
      {playing && !submitted && (
        <>
          <p className="text-center font-bold">{t("quackcluck.fill")}</p>
          <p className={`text-center text-sm font-bold tabular-nums ${[...draft.trim()].length > MAX_ANSWER_LEN ? "text-bad" : "text-muted"}`}>
            {t("quackcluck.length", { n: [...draft.trim()].length, max: MAX_ANSWER_LEN })}
          </p>
          <Button onClick={submit} disabled={answer === null} data-testid="submit">
            {t("quackcluck.submit")}
          </Button>
        </>
      )}
      {playing && submitted && <p className="text-center font-bold" data-testid="sent">{t("quackcluck.sent")}</p>}
      <Mascot pose="pair-peek" width={150} className="self-center" />
      <p className="text-center font-bold text-muted tabular-nums" data-testid="submitted-count">
        {t("quackcluck.submitted", { n: view.submitted?.length ?? 0, online: view.online })}
      </p>
      <ul className="flex flex-wrap justify-center gap-2" data-testid="submitted">
        {(view.submitted ?? []).map((p) => (
          <li key={p.player} className="max-w-full truncate rounded-full border-[3px] border-ink bg-mint px-3 py-0.5 text-sm font-bold">
            {p.name}
          </li>
        ))}
      </ul>
    </>
  );
}

/** How long the groups take to appear one by one, and how long each one's entrance lasts (--animate-pop-in). */
const APPEAR_MS = 3000;
const POP_MS = 320;

function Reveal({ view, you, avatars, send }: { view: QuackCluckView; you: string; avatars: Record<string, string>; send: ScreenProps["send"] }) {
  const groups = view.groups ?? [];
  const missing = view.missing ?? [];
  // The view lists pairs first and lone answers last, and the screen keeps that order, but they appear from the
  // bottom up: the missing names and lone answers first, the pairs last.
  const items = groups.length + (missing.length > 0 ? 1 : 0);
  const step = items > 1 ? Math.min(600, (APPEAR_MS - POP_MS) / items) : 0;
  const delay = (i: number) => ({ animationDelay: `${(items - 1 - i) * step}ms` });
  const yours = groups.find((g) => g.players.some((p) => p.player === you));
  return (
    <>
      {view.prompt && (
        <PromptCard prompt={view.prompt}>
          <span className={`${BLANK} grid place-items-center truncate`}>{view.yourAnswer}</span>
        </PromptCard>
      )}
      {!view.spectator && (
        <div className="animate-pop-in motion-reduce:animate-none" style={{ animationDelay: `${items * step}ms` }}>
          <Outcome group={yours} you={you} />
        </div>
      )}
      <ul className="flex flex-col gap-3" data-testid="groups">
        {groups.map((g, i) => (
          <GroupCard key={i} group={g} prompt={view.prompt ?? { before: "", after: "" }} you={you} avatars={avatars} style={delay(i)} />
        ))}
        {missing.length > 0 && (
          <li
            className="animate-pop-in rounded-2xl border-[3px] border-dashed border-ink/40 bg-card px-4 py-2 text-center font-bold text-muted motion-reduce:animate-none"
            style={delay(groups.length)}
            data-testid="missing"
          >
            {t("quackcluck.missing", { names: missing.map((p) => p.name).join(t("quackcluck.nameSeparator")) })}
          </li>
        )}
      </ul>
      <SectionLabel>
        <h3>{t("quackcluck.standings")}</h3>
      </SectionLabel>
      <ol className="flex flex-col gap-2" data-testid="standings">
        {(view.standings ?? []).map((s) => (
          <RankLine key={s.player} place={s.place} player={s.player} name={s.name} you={you} avatars={avatars}>
            {t("quackcluck.standing", { round: s.round, total: s.total })}
          </RankLine>
        ))}
      </ol>
      <ReadButton read={view.read} online={view.online} youRead={view.youRead} canRead={!view.spectator} send={send} />
    </>
  );
}

/** Outcome tells a player how their answer did, with the picture for it. */
function Outcome({ group, you }: { group: Group | undefined; you: string }) {
  let pose: Pose = "pair-dizzy";
  let text = t("quackcluck.outcome.none");
  let color = "bg-card";
  if (group && group.players.length === 2) {
    const partner = group.players.find((p) => p.player !== you)?.name ?? "";
    [pose, text, color] = ["pair-cheer", t("quackcluck.outcome.pair", { name: partner, points: group.points }), "bg-sun"];
  } else if (group && group.players.length > 2) {
    [pose, text, color] = ["pair-crowd", t("quackcluck.outcome.crowd", { n: group.players.length, points: group.points }), "bg-mint"];
  } else if (group) {
    [pose, text, color] = ["pair-dizzy", t("quackcluck.outcome.lone"), "bg-silver"];
  }
  return (
    <div className={`sticker flex items-center gap-3 rounded-[28px] px-4 py-3 ${color}`} data-testid="outcome">
      <Mascot pose={pose} width={96} className="shrink-0" />
      <p className="min-w-0 flex-1 font-display text-xl font-bold">{text}</p>
    </div>
  );
}

/** A group's color says how it scored: exactly two in sun, three or more in mint, a lone answer in silver. The answer
 * is shown inside the prompt, in a quieter color, so the whole word reads at a glance. */
function GroupCard({
  group,
  prompt,
  you,
  avatars,
  style,
}: {
  group: Group;
  prompt: Prompt;
  you: string;
  avatars: Record<string, string>;
  style: React.CSSProperties;
}) {
  const mine = group.players.some((p) => p.player === you);
  const color = group.players.length === 2 ? "bg-sun" : group.players.length > 2 ? "bg-mint" : "bg-silver";
  return (
    <li
      className={`animate-pop-in flex flex-col gap-2 rounded-2xl border-[3px] border-ink px-4 py-2.5 motion-reduce:animate-none ${color} ${
        mine ? "outline-4 outline-offset-2 outline-grape" : ""
      }`}
      style={style}
      data-testid="group"
      data-size={group.players.length}
      data-mine={mine}
    >
      <div className="flex items-center gap-3">
        <span className="min-w-0 flex-1 font-display text-2xl font-bold break-words" data-testid="group-word">
          {prompt.before && <span className="text-muted">{prompt.before}</span>}
          {group.answer}
          {prompt.after && <span className="text-muted">{prompt.after}</span>}
        </span>
        <span className="shrink-0 rounded-full border-[3px] border-ink bg-card px-2.5 py-0.5 text-sm font-bold tabular-nums">
          {t("quackcluck.points", { n: group.points })}
        </span>
      </div>
      <ul className="flex flex-wrap gap-x-3 gap-y-1">
        {group.players.map((p) => (
          <li key={p.player} className="flex min-w-0 items-center gap-1.5 text-sm font-bold">
            <Avatar id={avatars[p.player] ?? ""} size={22} />
            <span className="truncate">{p.player === you ? t("room.you") : p.name}</span>
          </li>
        ))}
      </ul>
    </li>
  );
}

function Final({ view, you, avatars }: { view: QuackCluckView; you: string; avatars: Record<string, string> }) {
  const standings = view.standings ?? [];
  const mine = standings.find((s) => s.player === you);
  const partners = view.bestPartners ?? [];
  return (
    <section className="flex flex-col gap-5" data-testid="quackcluck-finished">
      <Mascot pose="crown" width={120} className="self-center" />
      <h2 className="ink-text-lg -rotate-2 text-center font-display text-5xl font-bold" style={{ color: "var(--color-sun)" }}>
        {t("quackcluck.final")}
      </h2>
      {mine && (
        <p className="text-center font-display text-2xl font-bold" data-testid="your-place">
          {t("quackcluck.yourPlace", { n: mine.place })}
        </p>
      )}
      <ol className="flex flex-col gap-2" data-testid="final">
        {standings.map((s) => (
          <RankLine key={s.player} place={s.place} player={s.player} name={s.name} you={you} avatars={avatars}>
            {t("quackcluck.total", { n: s.total })}
          </RankLine>
        ))}
      </ol>
      <SectionLabel>
        <h3>{t("quackcluck.bestPartners")}</h3>
      </SectionLabel>
      {partners.length > 0 ? (
        <div className="sticker flex flex-col items-center gap-2 rounded-[28px] bg-sun px-4 py-4 text-center" data-testid="best-partners">
          <Mascot pose="pair-hug" width={150} />
          {partners.map((p) => (
            <p key={`${p.players[0].player}-${p.players[1].player}`} className="font-bold">
              {t("quackcluck.bestPartners.pair", { a: p.players[0].name, b: p.players[1].name, n: p.times })}
            </p>
          ))}
        </div>
      ) : (
        <Notice>
          <span data-testid="no-partners">{t("quackcluck.bestPartners.none")}</span>
        </Notice>
      )}
    </section>
  );
}
