#!/usr/bin/env node

"use strict";

const path = require("node:path");
const { spawnSync } = require("node:child_process");
const { defaultBinaryName, resolveBundledBinary } = require("./platform");

function resolveCli() {
  if (process.env.PORT_DETECTIVE_BIN) return process.env.PORT_DETECTIVE_BIN;
  return resolveBundledBinary() || defaultBinaryName();
}

function detectInvokedName(argv1 = process.argv[1]) {
  if (!argv1) return null;
  const base = path
    .basename(argv1)
    .replace(/\.(?:cmd|bat|exe|ps1|js|cjs|mjs)$/i, "")
    .toLowerCase();
  return base === "pdv" ? "pdv" : null;
}

function runCli(options = {}) {
  const args = options.args || process.argv.slice(2);
  const invokedAs = options.invokedAs || detectInvokedName();
  const env = invokedAs
    ? { ...process.env, PORT_DETECTIVE_INVOKED_AS: invokedAs }
    : process.env;

  const result = spawnSync(resolveCli(), args, {
    stdio: "inherit",
    windowsHide: true,
    env,
  });

  if (result.error) {
    console.error(`failed to execute port-detective: ${result.error.message}`);
    process.exit(1);
  }
  process.exit(result.status === null ? 1 : result.status);
}

if (require.main === module) {
  runCli();
}

module.exports = {
  resolveCli,
  detectInvokedName,
  runCli,
};
