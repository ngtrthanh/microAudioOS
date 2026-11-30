import { mkdir, writeFile } from "node:fs/promises";
const config = {
  name: "mu-audio-lab",
  main: "./worker.js",
  compatibility_date: "2026-11-29",
  keep_vars: true,
  previews: {},
  assets: {
    directory: "./public",
    binding: "ASSETS",
    run_worker_first: true,
    html_handling: "auto-trailing-slash"
  }
};
// No D1 binding, credentials, or public write route in research archive mode.
// Existing database is not deleted.
await writeFile("wrangler.worker.json", JSON.stringify(config, null, 2) + "\n");
await mkdir(".wrangler/deploy", { recursive: true });
await writeFile(".wrangler/deploy/config.json", JSON.stringify({configPath:"../../wrangler.worker.json"}) + "\n");
console.log("Research archive: static only, API retired.");
