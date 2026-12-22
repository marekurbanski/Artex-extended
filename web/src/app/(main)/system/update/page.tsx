"use client";

import * as React from "react";

import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { t } from "@/i18n";
import { api } from "@/lib/api";

type Status = Awaited<ReturnType<typeof api.updateStatus>>;
type Job = Awaited<ReturnType<typeof api.updateJob>>;

export default function UpdatePage() {
  const [status, setStatus] = React.useState<Status | null>(null);
  const [job, setJob] = React.useState<Job | null>(null);
  const [busy, setBusy] = React.useState(false);

  const load = React.useCallback(async (force: boolean) => {
    setBusy(true);
    try {
      const s = force ? await api.checkForUpdates() : await api.updateStatus();
      setStatus(s);
      if (force) toast.success(t("Update check finished"));
    } catch (e) {
      toast.error(e instanceof Error ? e.message : t("Update check failed"));
    } finally {
      setBusy(false);
    }
  }, []);

  const loadJob = React.useCallback(async () => {
    try {
      setJob(await api.updateJob());
    } catch {
      // the panel is restarting during an update; keep the last known state
    }
  }, []);

  React.useEffect(() => {
    void load(false);
    void loadJob();
  }, [load, loadJob]);

  // While an update runs the panel itself is restarted, so poll until it settles.
  const active = job?.state === "queued" || job?.state === "running";
  React.useEffect(() => {
    if (!active) return;
    const id = window.setInterval(() => void loadJob(), 3000);
    return () => window.clearInterval(id);
  }, [active, loadJob]);

  const install = async () => {
    if (!window.confirm(t("Install the new version now? The panel will be unavailable for a short while, and a database backup is taken first."))) return;
    try {
      await api.applyUpdate();
      toast.success(t("Update queued"));
      void loadJob();
    } catch (e) {
      toast.error(e instanceof Error ? e.message : t("Could not start the update"));
    }
  };

  const canInstall = !!status?.update_available && !!job?.updater_alive && !active && job?.enabled !== false;

  return (
    <div className="mx-auto w-full max-w-3xl space-y-6 p-6">
      <div>
        <h1 className="text-2xl font-semibold">{t("Update")}</h1>
        <p className="text-sm text-muted-foreground">
          {t("ARTEX checks for a new release when it starts. Nothing is downloaded or installed automatically.")}
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{t("Version")}</CardTitle>
          <CardDescription>
            {status?.enabled === false
              ? t("Update checks are turned off (ARTEX_UPDATE_CHECK=0).")
              : t("Source: {repo}", { repo: status?.repo_url ?? "" })}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <dl className="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-2 text-sm">
            <dt className="text-muted-foreground">{t("Installed")}</dt>
            <dd className="font-mono">{status?.current ?? "—"}</dd>
            <dt className="text-muted-foreground">{t("Latest release")}</dt>
            <dd className="font-mono">{status?.latest || t("none published yet")}</dd>
            <dt className="text-muted-foreground">{t("Last checked")}</dt>
            <dd>{status?.checked_at ? new Date(status.checked_at).toLocaleString() : t("not yet")}</dd>
          </dl>

          {status?.error && <p className="text-sm text-amber-600">{t("Could not reach the release server: {error}", { error: status.error })}</p>}

          {status?.update_available ? (
            <div className="space-y-2 rounded-md border border-emerald-500/40 bg-emerald-500/5 p-3 text-sm">
              <p className="font-medium">{t("A new version is available: {version}", { version: status.latest })}</p>
              {job?.enabled && !job.updater_alive && (
                <p className="text-amber-600">
                  {t("The update helper is not running on the host. Start the stack with ./artex-start.sh to enable one-click updates.")}
                </p>
              )}
              {job?.enabled === false && (
                <p className="text-muted-foreground">
                  {t("One-click updates are not available here. Run ./artex-start.sh in the project folder to pull and rebuild.")}
                </p>
              )}
            </div>
          ) : (
            status?.latest && <p className="text-sm text-muted-foreground">{t("You are on the latest version.")}</p>
          )}

          {job && job.state !== "idle" && (
            <div
              className={
                job.state === "error"
                  ? "rounded-md border border-red-500/40 bg-red-500/5 p-3 text-sm"
                  : "rounded-md border p-3 text-sm"
              }
            >
              <p className="font-medium">
                {job.state === "done"
                  ? t("Update finished")
                  : job.state === "error"
                    ? t("Update failed")
                    : t("Update in progress")}
              </p>
              {job.message && <p className="mt-1 text-muted-foreground">{job.message}</p>}
            </div>
          )}

          <div className="flex flex-wrap gap-2">
            <Button variant="outline" onClick={() => void load(true)} disabled={busy || status?.enabled === false || active}>
              {busy ? t("Checking…") : t("Check for new updates")}
            </Button>
            <Button onClick={() => void install()} disabled={!canInstall}>
              {t("Install update")}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
