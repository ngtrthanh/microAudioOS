import { mkdir, writeFile } from "node:fs/promises";

// D1 ID is a resource identifier, not a credential. Set in Workers Builds
// environment variables. Dashboard runtime secrets are never used at build time.
const id = (process.env.D1_DATABASE_ID || "").trim();
if (id && !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(id)) {
  throw new Error("D1_DATABASE_ID must be a database UUID");
}
const config = {
  name: "mu-audio-lab",
  main: "./worker.js",
  compatibility_date: "2026-11-29",
  keep_vars: true,
  // Required by `wrangler preview`. Left empty on purpose: previews get no
  // production database or secrets, so /api/* answers 503 there.
  previews: {},
  assets: {
    directory: "./public",
    binding: "ASSETS",
    run_worker_first: ["/api/*"],
    html_handling: "auto-trailing-slash"
  }
};
if (id) config.d1_databases = [{ binding: "DB", database_name: "mu-audio-lab", database_id: id, migrations_dir: "migrations" }];
await writeFile("wrangler.worker.json", JSON.stringify(config, null, 2) + "\n");
// Lets commands without --config (the default preview command) find this file.
await mkdir(".wrangler/deploy", { recursive: true });
await writeFile(".wrangler/deploy/config.json", JSON.stringify({ configPath: "../../wrangler.worker.json" }) + "\n");
console.log(id ? "Workers configuration: D1 bound." : "Workers configuration: static site only; D1 not bound. Set D1_DATABASE_ID before enabling forum.");
