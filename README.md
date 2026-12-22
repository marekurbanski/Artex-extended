<div align="center">

# ARTEX extended

**An autonomous penetration testing console with OSINT tools, external API keys, task editing and a Docker plug-and-play setup.**

![ARTEX extended: tasks view](screenshots/tasks.png)

</div>

---

## What this is

ARTEX extended is an autonomous pentest console packaged to run with one command on macOS or Linux
with Docker (on Windows, use WSL2). It runs a planner and workers that work through a task's goals,
records network traffic, asks for operator approval where needed, and collects findings with evidence.

It is intended for **use on your own networks and systems**, for testing and for hardening your
own defences. Only test targets you own or are explicitly authorised to assess.

## Quick start (Docker, plug and play)

Requirements: Docker (the start script installs Docker Desktop on macOS if it is missing).

```bash
git clone https://github.com/marekurbanski/Artex-extended.git
cd Artex-extended
./artex-start.sh        # installs Docker if needed, builds the images, starts the stack
```

Then open **http://127.0.0.1:8787**. On first run the console asks for a setup token, which is
printed in the server log, and then for a login password.

To stop the stack without deleting data:

```bash
./artex-stop.sh
```

Data lives in Docker named volumes (`artex_pgdata`, `artex_data`, `artex_keys`, …) and survives
restarts and rebuilds.

## What was added

**Interface**
- Polish language in addition to the existing languages.
- *Administration → Update*: checks for a new release on startup and on demand, and can install it (see below).
- *About*: a change log of this edition and the list of tools added on top of the base console.

**External API keys** (*Administration → External API keys*)
- Keys for Shodan.io, Tavily, Brave Search and Keenable, stored encrypted in the database and never shown back in full.
- `shodan_host` uses the full Shodan API when a key is set, and the free Shodan InternetDB otherwise.

**Task and scope management**
- Edit a task's description and goal after creation. The planner re-judges goals and directions on the next round.
- Optional regeneration of goals from a changed goal. Open goals are replaced; met and waived goals are kept.
- Change the company a task belongs to, with the usual operator approval.
- Deleting a company can cascade to its tasks, including their findings, files, traffic and LLM records.
- Target-less analysis tasks through the `[targetless]` goal marker.

**Operations**
- `artex-start.sh` and `artex-stop.sh` handle installation, build and start in one command.
- Docker Desktop (macOS) support with named volumes instead of host bind mounts.
- Network isolation: the panel and PostgreSQL on `artex-net`, the runner on an internal `runner-net`, traffic capture on an internal `capture-net`.
- Sandbox fix: the task workspace directory is created before commands run.

**Tools added**

| Tool | What it does |
| --- | --- |
| `shodan_host` | Shodan host lookup (full API with a key, InternetDB without) |
| `dns_lookup` | DNS records for a domain |
| `rdap_whois` | RDAP domain registration lookup |
| `rdap_ripe` | RDAP IP allocation lookup at RIPE |
| `crt_sh_subdomains` | Subdomains from certificate transparency logs (crt.sh) |
| `cve_org_lookup` | CVE records from cve.org |
| `circl_cve_lookup` | CVE records from CIRCL |
| `github_repo_search` | GitHub repository search |
| `exploitdb_search` | Exploit-DB search |
| `web_search` | Web search via DuckDuckGo (no key needed) |
| `ipinfo_lookup` | IP geolocation and ownership |

## Updating

Open *Administration → Update*. When a newer release is published, the page shows it and enables
**Install update**. The update runs on the host, not inside the panel container: the start script
starts a small helper that pulls the new code, builds the image, backs up the database, checks the
new version on a test port and only then switches over. If the check fails, the previous version is
restored. The panel shows a maintenance page with progress while this runs.

If the helper is not running (for example after a reboot), start it again with `./artex-start.sh`.

## License

Released under the GNU Affero General Public License v3.0. See [LICENSE](LICENSE).
