"use client";

import { Suspense, useEffect, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { ApiFailure, createRoom } from "@/lib/api";
import { t } from "@/lib/i18n";
import { Button, Card, Field, Footer, Logo, Mascot, Notice, SecondaryButton } from "./ui";

// The home page only gets the phone into a room; the nickname and avatar are asked for in the room itself, so
// a scanned QR code and a typed room code lead to the same place.
export default function Home() {
  return (
    <Suspense>
      <HomeForms />
    </Suspense>
  );
}

function HomeForms() {
  const router = useRouter();
  const legacyCode = useSearchParams().get("code"); // links from before the QR code pointed at /play
  const [code, setCode] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (legacyCode) router.replace(`/play?code=${encodeURIComponent(legacyCode)}`);
  }, [legacyCode, router]);

  async function create() {
    setBusy(true);
    setError("");
    try {
      router.push(`/play?code=${await createRoom()}`);
    } catch (e) {
      setError(e instanceof ApiFailure ? e.message : t("error.network"));
      setBusy(false);
    }
  }

  return (
    <>
      <header className="flex flex-col items-center pt-2">
        <Mascot pose="wave" width={150} className="mb-1" />
        <h1>
          <Logo />
        </h1>
        <p className="mt-3 font-bold text-muted">{t("app.tagline")}</p>
      </header>

      <Card className="flex flex-col gap-4">
        <h2 className="text-xl font-black">{t("home.join.title")}</h2>
        <form
          className="flex flex-col gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            router.push(`/play?code=${code}`);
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
          <Button type="submit" disabled={code.length !== 4} data-testid="enter">
            {t("home.join.button")}
          </Button>
        </form>
      </Card>

      <Card className="flex flex-col gap-4">
        <h2 className="text-xl font-black">{t("home.create.title")}</h2>
        <SecondaryButton disabled={busy} onClick={() => void create()} data-testid="create">
          {t("home.create.button")}
        </SecondaryButton>
      </Card>

      {error && <Notice tone="bad">{error}</Notice>}
      <Footer />
    </>
  );
}
