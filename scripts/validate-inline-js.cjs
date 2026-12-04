#!/usr/bin/env node
"use strict";

const fs = require("node:fs");
const vm = require("node:vm");

const files = [
  "web/html/nodes.html",
  "web/html/clients.html",
  "web/html/settings/panel/subscription/subpage.html",
];

function findTagStart(html, name, from, closing = false) {
  const lower = html.toLowerCase();
  const prefix = closing ? "</" : "<";
  const needle = prefix + name.toLowerCase();
  let position = from;

  while ((position = lower.indexOf(needle, position)) !== -1) {
    const boundary = lower[position + needle.length];
    if (boundary === ">" || boundary === "/" || boundary === undefined || boundary.trim() === "") {
      return position;
    }
    position += needle.length;
  }
  return -1;
}

function findTagEnd(html, start) {
  let quote = "";
  for (let position = start; position < html.length; position++) {
    const character = html[position];
    if (quote) {
      if (character === quote) quote = "";
    } else if (character === '"' || character === "'") {
      quote = character;
    } else if (character === ">") {
      return position;
    }
  }
  return -1;
}

function parseAttributes(source) {
  const attributes = Object.create(null);
  let position = 0;

  while (position < source.length) {
    while (position < source.length && (source[position].trim() === "" || source[position] === "/")) {
      position++;
    }
    const nameStart = position;
    while (position < source.length && !/[\\s=/>]/.test(source[position])) {
      position++;
    }
    if (position === nameStart) {
      position++;
      continue;
    }

    const name = source.slice(nameStart, position).toLowerCase();
    while (position < source.length && source[position].trim() === "") position++;

    let value = "";
    if (source[position] === "=") {
      position++;
      while (position < source.length && source[position].trim() === "") position++;
      const quote = source[position] === '"' || source[position] === "'" ? source[position++] : "";
      const valueStart = position;
      if (quote) {
        while (position < source.length && source[position] !== quote) position++;
        value = source.slice(valueStart, position);
        if (source[position] === quote) position++;
      } else {
        while (position < source.length && !/[\\s>]/.test(source[position])) position++;
        value = source.slice(valueStart, position);
      }
    }
    attributes[name] = value;
  }

  return attributes;
}

function extractInlineScripts(html) {
  const scripts = [];
  let cursor = 0;

  while (cursor < html.length) {
    const opening = findTagStart(html, "script", cursor);
    const comment = html.indexOf("<!--", cursor);

    if (comment !== -1 && (opening === -1 || comment < opening)) {
      const commentEnd = html.indexOf("-->", comment + 4);
      if (commentEnd === -1) break;
      cursor = commentEnd + 3;
      continue;
    }
    if (opening === -1) break;

    const openingEnd = findTagEnd(html, opening);
    if (openingEnd === -1) break;

    const attributes = parseAttributes(html.slice(opening + 7, openingEnd));
    const closing = findTagStart(html, "script", openingEnd + 1, true);
    if (closing === -1) break;
    const closingEnd = findTagEnd(html, closing);
    if (closingEnd === -1) break;

    scripts.push({
      attributes,
      source: html.slice(openingEnd + 1, closing),
    });
    cursor = closingEnd + 1;
  }

  return scripts;
}

// Regression: HTML parsers treat a script end tag with trailing attributes as
// the end of the element too (even though those attributes are parse errors).
const regression = extractInlineScripts("<script>const ok = true;</script" + String.fromCharCode(9, 10) + " bar>");
if (regression.length !== 1 || regression[0].source !== "const ok = true;") {
  throw new Error("Script end-tag parsing regression");
}

let checked = 0;
for (const file of files) {
  const html = fs.readFileSync(file, "utf8");
  let index = 0;
  for (const script of extractInlineScripts(html)) {
    const attributes = script.attributes;
    const type = attributes.type || "";
    if (Object.prototype.hasOwnProperty.call(attributes, "src")) {
      index++;
      continue;
    }
    if (type && !/(?:java|ecma)script|module/i.test(type)) {
      index++;
      continue;
    }
    const source = script.source.trim();
    if (!source) {
      index++;
      continue;
    }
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
