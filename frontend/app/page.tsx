"use client";

import { Suspense, useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ApiFailure, createRoom, joinRoom } from "@/lib/api";
import { t } from "@/lib/i18n";
import { Button, Card, Field, Notice } from "./ui";

const NAME_KEY = "playmi.name";

export default function Home() {
  return (
    <Suspense>
      <HomeForms />
    </Suspense>
  );
}

function HomeForms() {
  const router = useRouter();
  const invitedTo = useSearchParams().get("code") ?? ""; // set by the QR code a room shows
  const [name, setName] = useState("");
  const [code, setCode] = useState(invitedTo);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    try {
      setName(localStorage.getItem(NAME_KEY) ?? "");
    } catch {
      // Private browsing may refuse storage; the field simply starts empty.
    }
  }, []);

  async function enter(getCode: () => Promise<string>) {
    setBusy(true);
    setError("");
    try {
      const room = await getCode();
      await joinRoom(room, name);
      try {
        localStorage.setItem(NAME_KEY, name.trim());
      } catch {
        // Remembering the name is only a convenience.
      }
      router.push(`/play?code=${room}`);
    } catch (e) {
      setError(e instanceof ApiFailure ? e.message : t("error.network"));
      setBusy(false);
    }
  }

  const nameField = (
    <Field
      label={t("home.name")}
      placeholder={t("home.name.placeholder")}
      value={name}
      onChange={(e) => setName(e.target.value)}
      maxLength={24}
      autoComplete="nickname"
      autoFocus={invitedTo !== ""}
      data-testid="name"
    />
  );

  return (
    <>
      <header className="pt-6">
        <h1 className="text-4xl font-black tracking-tight">playmi</h1>
        <p className="text-muted">{t("app.tagline")}</p>
      </header>

      {nameField}

      <Card className="flex flex-col gap-4">
        <h2 className="text-xl font-bold">{t("home.join.title")}</h2>
        <form
          className="flex flex-col gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            void enter(async () => code.trim());
          }}
        >
          <Field
            label={t("home.code")}
            placeholder={t("home.code.placeholder")}
            value={code}
            onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
            inputMode="numeric"
            maxLength={4}
            data-testid="code"
          />
          <Button type="submit" disabled={busy || code.length !== 4 || !name.trim()} data-testid="join">
            {t("home.join.button")}
          </Button>
        </form>
      </Card>

      {invitedTo === "" && (
        <Card className="flex flex-col gap-4">
          <h2 className="text-xl font-bold">{t("home.create.title")}</h2>
          <Button disabled={busy || !name.trim()} onClick={() => void enter(createRoom)} data-testid="create">
            {t("home.create.button")}
          </Button>
        </Card>
      )}

      {error && <Notice tone="bad">{error}</Notice>}
    </>
  );
}
