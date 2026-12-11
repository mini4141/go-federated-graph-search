// Composes the supergraph from the three subgraph schemas.
// `node compose.mjs` writes ../supergraph.graphql, `node compose.mjs --check` fails when it is out of date.
import { readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { composeServices } from "@apollo/composition";
import { parse } from "graphql";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const link = 'extend schema @link(url: "https://specs.apollo.dev/federation/v2.5", import: ["@key"])\n';

const services = ["catalogue", "inventory", "pricing"].map((name) => ({
  name,
  url: `http://${name}:8080/query`,
  typeDefs: parse(link + readFileSync(join(root, "services", name, "graph", "schema.graphqls"), "utf8")),
}));

const result = composeServices(services);
if (result.errors?.length) {
  for (const e of result.errors) console.error(e.message);
  process.exit(1);
}

const out = join(root, "supergraph.graphql");
if (process.argv.includes("--check")) {
  const current = readFileSync(out, "utf8");
  if (current !== result.supergraphSdl) {
    console.error("supergraph.graphql is out of date: run `node gateway/compose.mjs`");
    process.exit(1);
  }
  console.log("supergraph composition ok, supergraph.graphql is up to date");
} else {
  writeFileSync(out, result.supergraphSdl);
  console.log("wrote supergraph.graphql");
}
