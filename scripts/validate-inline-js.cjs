#!/usr/bin/env node
"use strict";

const fs = require("node:fs");
const vm = require("node:vm");

const files = [
  "web/html/nodes.html",
  "web/html/clients.html",
  "web/html/settings/panel/subscription/subpage.html",
];

let checked = 0;
for (const file of files) {
  const html = fs.readFileSync(file, "utf8");
  const tags = /<script\\b([^>]*)>([\\s\\S]*?)<\\/script\\s*>/gi;
  let match;
  let index = 0;
  while ((match = tags.exec(html)) !== null) {
    const attrs = match[1] || "";
    const type = (attrs.match(/\\btype\\s*=\\s*["']([^"']+)["']/i) || [])[1] || "";
    if (/\\bsrc\\s*=/i.test(attrs)) continue;
    if (type && !/(?:java|ecma)script|module/i.test(type)) continue;
    const source = (match[2] || "").trim();
    if (!source) continue;
    try {
      new vm.Script(source, { filename: file + "#inline-" + index });
      checked++;
    } catch (error) {
      console.error(file + " inline script " + index + ": " + error.message);
      process.exitCode = 1;
    }
    index++;
  }
}
if (process.exitCode) process.exit(process.exitCode);
console.log("Syntax-checked " + checked + " inline scripts across " + files.length + " pages.");
