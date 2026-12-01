#!/usr/bin/env node
"use strict";

// Static visual-contract checks for the AMIN redesign. These deliberately inspect
// the shipped templates and stylesheet (not copied fixtures), catching a future
// template edit that silently drops a reference-design element or mobile treatment.
const fs = require("fs");
const path = require("path");
const root = path.resolve(__dirname, "..", "..");
const read = (p) => fs.readFileSync(path.join(root, p), "utf8");
const dashboard = read("web/html/index.html");
const sharedHead = read("web/html/common/page.html");
const neon = read("web/assets/css/amin-neon.css");
const login = read("web/html/login.html");
const subscription = read("web/html/settings/panel/subscription/subpage.html");
const checks = [];
const check = (name, pass, detail = "") => {
  checks.push({ name, pass: !!pass, detail });
  console.log(`  [${pass ? "PASS" : "FAIL"}] ${name}${detail ? " — " + detail : ""}`);
};

// Shared theme is loaded by the actual shell used by panel pages.
check("shared shell loads versioned AMIN neon stylesheet",
  /assets\\/css\\/amin-neon\\.css\\?\\{\\{\\s*\\.asset_ver\\s*\\}\\}/.test(sharedHead));

// Reference dashboard: guardian, illuminated map, traffic and live user indicators.
check("dashboard contains custom cyber guardian vector",
  /class="amin-ident-guardian"[\\s\\S]*?<svg viewBox="0 0 220 270"/.test(dashboard));
check("dashboard contains the world map and animated route layer",
  /class="bo-world-stage"[\\s\\S]*?class="bo-world-svg"/.test(dashboard) &&
  /class="amin-world-routes"/.test(dashboard));
check("dashboard labels illustrative routes honestly",
  /ILLUSTRATIVE GLOBAL ROUTES/.test(dashboard));
check("live upload and download metrics remain bound to interface rates",
  /ifaceRate\\('up'\\)/.test(dashboard) && /ifaceRate\\('down'\\)/.test(dashboard));
check("online user metric remains connected to live stats",
  /userStats\\.online/.test(dashboard));
check("guardian and server facts have a non-overlapping text gutter at desktop, tablet and phone widths",
  /\\.bo-t-ident \\.bo-spec \\{ padding-left:148px; \}/.test(neon) &&
  /\\.bo-t-ident \\.bo-spec \\{ padding-left:124px; \}/.test(neon) &&
  /\\.bo-t-ident \\.bo-spec \\{ padding-left:106px; \}/.test(neon));

// Country flag and landmark must come from the panel egress lookup, never a
// hard-coded flag/city. The image fallback is country-wide by design.
check("egress country flag is derived from detected ISO country code",
  /countryFlag\\(panelLoc\\.countryCode\\)/.test(dashboard) &&
  /countryFlag\\(countryCode\\)/.test(dashboard));
check("country landmark lookup has two search passes and HTTPS image validation",
  /filetype:bitmap landmark /.test(dashboard) &&
  /filetype:bitmap .* architecture /.test(dashboard) &&
  /imageUrl\\s*=\\s*String/.test(dashboard) && dashboard.includes('https:') && dashboard.includes('info.mime'));
check("country photo exposes title, attribution and source/license",
  /panelLandmark\\.attribution/.test(dashboard) &&
  /panelLandmark\\.sourceUrl/.test(dashboard) && dashboard.includes("encodeURIComponent('File:'"));
check("Commons search uses an English country name without a flag emoji",
  /new Intl\\.DisplayNames\\(\\['en'\\], \\{ type: 'region' \\}\\)/.test(dashboard) &&
  !/const country = GeoUtil\\.label\\(code\\)/.test(dashboard));

// Login: preserve its functional controls while applying the shared neon treatment.
check("login keeps AMIN branding and username, password and 2FA controls",
  login.includes("[AMIN-UI]") && login.includes('id="lgt-user"') &&
  login.includes('id="lgt-pass"') && login.includes('id="lgt-code"'));
check("login neon styles cover the card, form fields, submit and settings popover",
  /#app\\.login-app \\.lgt-card/.test(neon) &&
  /#app\\.login-app \\.lgt-control/.test(neon) &&
  /#app\\.login-app \\.lgt-submit/.test(neon) &&
  /#app\\.login-app \\.lgt-pop/.test(neon));

// Subscription remains a real customer page with its QR/config controls intact.
check("subscription wrapper and neon main/connection cards remain present",
  /subscription-page/.test(subscription) && /class="subscription-card"/.test(subscription) &&
  /class="subscription-connection-card"/.test(subscription));
check("subscription QR custom element selector matches the actual markup",
  /tr-qr-box\\.qr-box/.test(subscription) &&
  /<tr-qr-box class="qr-box">/.test(subscription));
check("subscription connection fields, copy actions and link area are styled",
  /class="connection-field"/.test(subscription) &&
  /class="connection-copy"/.test(subscription) &&
  /class="subscription-link-box"/.test(subscription) &&
  /\\.subscription-page \\.connection-field/.test(subscription) &&
  /\\.subscription-page \\.connection-copy/.test(subscription));

// Mobile and accessibility rules are part of the design contract.
check("dashboard has tablet and phone layout breakpoints",
  /@media\\s*\\(max-width:\\s*1100px\\)/.test(neon) &&
  /@media\\s*\\(max-width:\\s*680px\\)/.test(neon));
check("reduced-motion preference is respected",
  /prefers-reduced-motion:\\s*reduce/.test(neon) &&
  /amin-ident-guardian svg/.test(neon));

const failed = checks.filter((x) => !x.pass);
console.log(`\\nAMIN visual contract: ${checks.length - failed.length}/${checks.length} passed`);
if (failed.length) process.exit(1);
