"use client";

import * as React from "react";

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { t } from "@/i18n";
import { APP_CONFIG } from "@/config/app-config";
import { EXTENDED_CHANGELOG, EXTENDED_TOOLS } from "@/lib/extended-changelog";

export default function AboutPage() {
  return (
    <div className="mx-auto w-full max-w-3xl space-y-6 p-6">
      <div>
        <h1 className="text-2xl font-semibold">
          {APP_CONFIG.name} <span className="text-sm font-medium tracking-[0.18em] text-muted-foreground uppercase">extended</span>
        </h1>
        <p className="text-sm text-muted-foreground">
          {t("Autonomous penetration testing console, extended.")}
        </p>
        <p className="mt-2 text-xs text-muted-foreground">
          {t("For use on your own networks, for testing and hardening your defences.")}
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{t("Changelog")}</CardTitle>
          <CardDescription>{t("What was added on top of the upstream project.")}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          {EXTENDED_CHANGELOG.map((entry) => (
            <div key={entry.version} className="space-y-2">
              <div className="flex items-baseline gap-2">
                <span className="font-semibold">{entry.version}</span>
                <span className="text-xs text-muted-foreground">{entry.date}</span>
              </div>
              <ul className="list-disc space-y-1 pl-5 text-sm">
                {entry.changes.map((c) => (
                  <li key={c}>{t(c)}</li>
                ))}
              </ul>
            </div>
          ))}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{t("Tools added in this edition")}</CardTitle>
          <CardDescription>{t("Built-in and custom tools that are not in the upstream release.")}</CardDescription>
        </CardHeader>
        <CardContent>
          <table className="w-full text-sm">
            <tbody>
              {EXTENDED_TOOLS.map((tool) => (
                <tr key={tool.key} className="border-t">
                  <td className="py-1.5 pr-4 font-mono text-xs">{tool.key}</td>
                  <td className="py-1.5 text-muted-foreground">{t(tool.description)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>
    </div>
  );
}
