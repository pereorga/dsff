import { existsSync, readFileSync, writeFileSync } from "node:fs";
import process from "node:process";
import { gunzipSync } from "node:zlib";

// Only concepts with at least one phrase have a page in the Go application.
const entries = JSON.parse(gunzipSync(readFileSync("data.json.gz")));
const titles = new Set();
for (const { concepte } of entries) {
  if (concepte?.trim()) {
    titles.add(concepte);
  }
}
if (!titles.size) {
  throw new Error("No concepts found in data.json.gz");
}

// Write next to the search source in either the CMS or the public checkout.
const dir = existsSync("assets/js/search.js") ? "assets/js" : "public/js";
const output = process.argv[2] ?? `${dir}/conceptes.json`;
writeFileSync(output, JSON.stringify([...titles].sort()) + "\n");
