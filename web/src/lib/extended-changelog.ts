// ARTEX extended: changes added on top of the base ARTEX console.
// Newest entry first. Strings are English keys; Polish comes from the i18n locale.

export type ChangelogEntry = {
  version: string;
  date: string;
  changes: string[];
};

export const EXTENDED_CHANGELOG: ChangelogEntry[] = [
  {
    version: "extended 0.1",
    date: "2026-12",
    changes: [
      "External API keys page (Administration): Shodan.io, Tavily, Brave Search and Keenable keys, stored encrypted in the database.",
      "shodan_host tool: full Shodan API when a key is set, free Shodan InternetDB otherwise.",
      "Task brief editing: change a task's description and goal; the planner re-judges goals and directions on the next round.",
      "Optional regeneration of goals from a changed goal (open goals replaced, met and waived goals kept).",
      "Company selector on a task: change the company a task is scoped to, with the usual operator approval.",
      "Deleting a company can cascade to its tasks (findings, files, traffic and LLM records included).",
      "Target-less analysis tasks via the [targetless] goal marker.",
      "Sandbox: Docker exec creates the task workspace directory before running, so Bash calls in tasks no longer fail on a missing working directory.",
      "Docker Desktop (macOS) support: named volumes replace host bind mounts that the Docker file sharing could not serve.",
      "Network isolation: panel and Postgres on artex-net, runner on an internal runner-net, traffic capture on an internal capture-net.",
      "One-command start and stop: artex-start.sh (installs Docker if missing, builds and starts) and artex-stop.sh (keeps data).",
      "Shared browser can be enabled with ARTEX_SHARED_BROWSER=true.",
      "Polish interface language.",
      "Sidebar shows the extended edition; About page with this changelog; Update page under Administration.",
    ],
  },
];

// Built-in tools and OSINT integrations added on top of upstream.
export const EXTENDED_TOOLS: { key: string; description: string }[] = [
  { key: "shodan_host", description: "Shodan host lookup (full API with a key, InternetDB without)" },
  { key: "dns_lookup", description: "DNS records for a domain" },
  { key: "rdap_whois", description: "RDAP domain registration lookup" },
  { key: "rdap_ripe", description: "RDAP IP allocation lookup at RIPE" },
  { key: "crt_sh_subdomains", description: "Subdomains from certificate transparency logs (crt.sh)" },
  { key: "cve_org_lookup", description: "CVE records from cve.org" },
  { key: "circl_cve_lookup", description: "CVE records from CIRCL" },
  { key: "github_repo_search", description: "GitHub repository search" },
  { key: "exploitdb_search", description: "Exploit-DB search" },
  { key: "web_search", description: "Web search via DuckDuckGo (no key needed)" },
  { key: "ipinfo_lookup", description: "IP geolocation and ownership" },
];
