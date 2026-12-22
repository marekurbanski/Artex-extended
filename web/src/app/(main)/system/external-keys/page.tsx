"use client";

import * as React from "react";

import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { t } from "@/i18n";
import { api } from "@/lib/api";
import type { Settings } from "@/lib/types";

// Each key is a write-only secret: the server stores it encrypted in the database
// and returns only "<name>_key_set". Saving an empty value clears the key.
type KeyField = "shodan_api_key" | "tavily_search_api_key" | "brave_search_api_key" | "keenable_search_api_key";

type KeyDef = {
  field: KeyField;
  setFlag: "shodan_key_set" | "tavily_key_set" | "brave_key_set" | "keenable_key_set";
  id: string;
  title: string;
  description: string;
  placeholder: string;
};

const KEYS: KeyDef[] = [
  {
    field: "shodan_api_key",
    setFlag: "shodan_key_set",
    id: "shodan",
    title: "Shodan.io",
    description:
      "Used by the shodan_host OSINT tool. With a key the tool calls the full Shodan API (ports, banners, services, vulns, org, location). Without a key it falls back to the free Shodan InternetDB (open ports, CPEs, hostnames, tags, known vulns, no banners). Get a key at shodan.io.",
    placeholder: "Enter Shodan API key",
  },
  {
    field: "tavily_search_api_key",
    setFlag: "tavily_key_set",
    id: "tavily",
    title: "Tavily",
    description: "Web search backend, used when Web search is set to Tavily. Get a key at tavily.com.",
    placeholder: "Enter Tavily API key (tvly-…)",
  },
  {
    field: "brave_search_api_key",
    setFlag: "brave_key_set",
    id: "brave",
    title: "Brave Search",
    description: "Web search backend, used when Web search is set to Brave (free tier).",
    placeholder: "Enter Brave Search API key",
  },
  {
    field: "keenable_search_api_key",
    setFlag: "keenable_key_set",
    id: "keenable",
    title: "Keenable",
    description: "Web search backend. Optional: without a key the keyless public endpoint is used.",
    placeholder: "Enter Keenable API key",
  },
];

function KeyCard({ def, isSet, onSaved }: { def: KeyDef; isSet: boolean; onSaved: (s: Settings) => void }) {
  const [value, setValue] = React.useState("");
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState("");

  const save = async (next: string) => {
    setBusy(true);
    setError("");
    try {
      const s = await api.setSettings({ [def.field]: next } as Partial<Settings>);
      onSaved(s);
      setValue("");
      toast.success(next === "" ? t("Key removed") : t("Saved"));
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card data-testid={`external-key-${def.id}`}>
      <CardHeader>
        <CardTitle className="flex items-center gap-2">
          {def.title}
          {isSet ? (
            <span className="text-xs font-normal text-emerald-500">{t("Configured")}</span>
          ) : (
            <span className="text-xs font-normal text-muted-foreground">{t("Not configured")}</span>
          )}
        </CardTitle>
        <CardDescription>{t(def.description)}</CardDescription>
      </CardHeader>
      <CardContent className="space-y-3">
        <Label htmlFor={`${def.id}-key`}>{t("API key")}</Label>
        <div className="flex gap-2">
          <Input
            id={`${def.id}-key`}
            type="password"
            autoComplete="off"
            value={value}
            disabled={busy}
            placeholder={isSet ? t("Configured (leave empty to keep)") : t(def.placeholder)}
            onChange={(e) => setValue(e.target.value)}
          />
          <Button onClick={() => save(value.trim())} disabled={busy || value.trim() === ""}>
            {t("Save")}
          </Button>
          {isSet && (
            <Button variant="outline" onClick={() => save("")} disabled={busy}>
              {t("Remove")}
            </Button>
          )}
        </div>
        {error && <p className="text-sm text-destructive">{error}</p>}
      </CardContent>
    </Card>
  );
}

export default function ExternalAPIKeysPage() {
  const [settings, setSettings] = React.useState<Settings | null>(null);
  const [loadError, setLoadError] = React.useState("");

  React.useEffect(() => {
    api
      .settings()
      .then(setSettings)
      .catch((e: Error) => setLoadError(e.message));
  }, []);

  return (
    <div className="mx-auto w-full max-w-3xl space-y-6 p-6">
      <div>
        <h1 className="text-2xl font-semibold">{t("External API keys")}</h1>
        <p className="text-sm text-muted-foreground">
          {t(
            "Keys for external services used by ARTEX tools. They are stored encrypted in the database and never shown again after saving.",
          )}
        </p>
      </div>
      {loadError && <p className="text-sm text-destructive">{loadError}</p>}
      {KEYS.map((def) => (
        <KeyCard
          key={def.field}
          def={def}
          isSet={settings ? Boolean(settings[def.setFlag]) : false}
          onSaved={setSettings}
        />
      ))}
    </div>
  );
}
