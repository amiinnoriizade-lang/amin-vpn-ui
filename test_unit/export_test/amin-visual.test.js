#!/usr/bin/env node
"use strict";

// Static visual-contract checks inspect the shipped templates and stylesheet,
// not copied fixtures, to catch regressions in the actual AMIN UI source.
const fs = require("fs");
const path = require("path");
const root = path.resolve(__dirname, "..", "..");
const read = (p) => fs.readFileSync(path.join(root, p), "utf8");
const dashboard = read("web/html/index.html");
const sidebar = read("web/html/component/aSidebar.html");
const sharedHead = read("web/html/common/page.html");
const neon = read("web/assets/css/amin-neon.css");
const cyberstorm = read("web/assets/css/amin-cyberstorm.css");
const login = read("web/html/login.html");
const subscription = read("web/html/settings/panel/subscription/subpage.html");
const version = read("config/version").trim();
const checks = [];
const check = (name, pass, detail = "") => {
  checks.push({ name, pass: !!pass, detail });
  console.log("  [" + (pass ? "PASS" : "FAIL") + "] " + name + (detail ? " — " + detail : ""));
};

check("panel source version is a valid semantic release", /^\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?$/.test(version));

check("shared shell loads Cyberstorm styling on every panel page",
  sharedHead.includes('assets/css/amin-cyberstorm.css?{{ .asset_ver }}'));

check("Cyberstorm palette is applied to every authenticated page through the shared shell",
  sharedHead.includes('assets/css/amin-cyberstorm.css?{{ .asset_ver }}') &&
  cyberstorm.includes(".bo-shell {") &&
  cyberstorm.includes("--bg:#050b18!important") &&
  cyberstorm.includes(".bo-shell .ant-card") &&
  cyberstorm.includes(".bo-shell .ant-table-thead>tr>th") &&
  cyberstorm.includes(".bo-shell .ant-tabs-nav") &&
  cyberstorm.includes(".bo-shell .ant-form-item"));
check("Cyberstorm skin reaches modal, drawer, select and notification portals outside the app shell",
  cyberstorm.includes("body :is(.ant-modal-root,.ant-drawer,.ant-select-dropdown") &&
  cyberstorm.includes("body :is(.ant-modal-root,.ant-drawer) .ant-btn-primary") &&
  cyberstorm.includes("body :is(.ant-modal-root,.ant-drawer) .ant-form-item-label>label"));

check("Ant Design Vue 1.x body-mounted overlays use Cyberstorm styling",
  cyberstorm.includes("body :is(.ant-modal-wrap,.ant-calendar-picker-container,.ant-time-picker-panel") &&
  cyberstorm.includes("body .ant-modal-wrap .ant-btn-primary") &&
  cyberstorm.includes(".ant-calendar-selected-day .ant-calendar-date") &&
  cyberstorm.includes(".ant-cascader-menu-item:hover"));

check("subscription page keeps its layout but uses the AMIN Cyberstorm palette",
  read("web/html/settings/panel/subscription/subpage.html").includes('id="amin-subscription-cyberstorm"') &&
  read("web/html/settings/panel/subscription/subpage.html").includes('rgba(13,25,47,.97)') &&
  read("web/html/settings/panel/subscription/subpage.html").includes('QR codes remain on a white field'));
check("dashboard inherits the additive Cyberstorm layer from the shared panel shell",
  sharedHead.includes('assets/css/amin-cyberstorm.css?{{ .asset_ver }}') &&
  !dashboard.includes('@import url("{{ .base_path }}assets/css/amin-cyberstorm.css");'));
check("Cyberstorm styling supports the new location/users and map/guardian dashboard rows",
  cyberstorm.includes(".amin-dashboard-overview{") &&
  cyberstorm.includes(".amin-dashboard-visual{") &&
  cyberstorm.includes(".amin-location-card") &&
  cyberstorm.includes(".amin-global-map") &&
  cyberstorm.includes(".amin-character-rack") &&
  cyberstorm.includes(".bo-rail-brand-crest"));
check("location card and global map show verified egress state and country flag without fabricated location",
  dashboard.includes('v-if="panelLoc.found && panelLocationText"') &&
  dashboard.includes('PANEL EGRESS · [[ panelLocationText ]]') &&
  dashboard.includes('v-else-if="panelLoc.checked">EGRESS LOCATION UNAVAILABLE') &&
  dashboard.includes('CHECKING PANEL EGRESS') &&
  dashboard.includes('v-if="panelLoc.found && panelLoc.countryCode"') &&
  dashboard.includes('Waiting for verified location') &&
  dashboard.includes('ILLUSTRATIVE GLOBAL ROUTES') &&
  !dashboard.includes('NETWORK VISUALIZATION'));

check("Cyberstorm styling retains the bundled AMIN artwork",
  dashboard.includes('assets/img/amin-character.png') &&
  dashboard.includes('assets/img/amin-world-map.png') &&
  dashboard.includes('assets/img/amin-server-rack.png'));

check("shared shell loads versioned AMIN neon stylesheet",
  /assets\/css\/amin-neon\.css\?\{\{\s*\.asset_ver\s*\}\}/.test(sharedHead));

check("dashboard renders the bundled AMIN guardian character artwork in the new guardian panel",
  dashboard.includes("amin-guardian-art") &&
  dashboard.includes('assets/img/amin-character.png') && /src="\{\{\s*\.base_path\s*\}\}assets\/img\/amin-character\.png"/.test(dashboard));
check("dashboard grid places the guardian identity tile on the left while preserving RTL tile content",
  neon.includes(".bo-bento {\n  direction:ltr;") &&
  neon.includes(".bo-bento > .bo-tile {\n  direction:rtl;"));

check("dashboard recent-connections tile uses caller-scoped live endpoints and is permission-gated",
  dashboard.includes('v-for="connection in recentConnections"') &&
  dashboard.includes("HttpUtil.post('/panel/api/inbounds/onlines')") &&
  dashboard.includes("HttpUtil.post('/panel/api/inbounds/lastOnline')") &&
  dashboard.includes("{{ if .perms.accessInbounds }}") &&
  dashboard.includes(".filter(connection => connection.online || connection.lastOnlineMs > 0)") &&
  dashboard.includes('<section class="amin-dashboard-overview"') &&
  dashboard.indexOf('<section class="amin-dashboard-overview"') < dashboard.indexOf('<article class="bo-tile bo-t-recent"') &&
  neon.includes(".amin-dashboard-activity > .bo-t-recent { grid-column:span 6; }"));

check("recent-connections labels are localized and online clients never receive a fabricated last-seen time",
  dashboard.includes('{{ i18n "pages.index.recentConnections" }}') &&
  dashboard.includes('{{ i18n "pages.index.connectionHistoryEmpty" }}') &&
  dashboard.includes('{{ i18n "online" }}') &&
  dashboard.includes('v-if="!connection.online && connection.lastOnlineMs > 0"') &&
  dashboard.includes("rows.push({ email, online: true, lastOnlineMs: 0 });") &&
  dashboard.includes("rawLastOnline < 10000000000") &&
  dashboard.includes("rawLastOnline * 1000"));

check("dashboard uses the bundled world map and places the rack beneath the guardian",
  dashboard.includes('class="bo-world-stage"') &&
  /class="bo-world-image" src="\{\{\s*\.base_path\s*\}\}assets\/img\/amin-world-map\.png"/.test(dashboard) &&
  /class="amin-guardian-stage"><img class="amin-guardian-art" src="\{\{\s*\.base_path\s*\}\}assets\/img\/amin-character\.png"/.test(dashboard) &&
  /class="amin-rack-stage"><img class="amin-rack-art" src="\{\{\s*\.base_path\s*\}\}assets\/img\/amin-server-rack\.png"/.test(dashboard));
check("live upload and download metrics remain bound to interface rates",
  /ifaceRate\('up'\)/.test(dashboard) && /ifaceRate\('down'\)/.test(dashboard));
check("online user metric remains connected to live stats",
  /userStats\.online/.test(dashboard));
check("guardian illustration has a clear text gutter at desktop, tablet and phone widths",
  neon.includes(".bo-t-ident .bo-spec { padding-left:148px; }") &&
  neon.includes(".bo-t-ident .bo-spec { padding-left:124px; }") &&
  neon.includes(".bo-t-ident .bo-spec { padding-left:106px; }"));

check("egress country flag is derived from detected ISO country code",
  /countryFlag\(panelLoc\.countryCode\)/.test(dashboard) &&
  /countryFlag\(countryCode\)/.test(dashboard));
check("country name is separated from the dedicated flag tile to avoid duplicate flags",
  /panelLocationText\(\)[\s\S]*?GeoUtil\.countryName\(this\.panelLoc\.countryCode\)/.test(dashboard) &&
  !/panelLocationText\(\)[\s\S]*?GeoUtil\.label\(this\.panelLoc\.countryCode\)/.test(dashboard));
check("country landmark uses the bundled ISO-code image directory",
  dashboard.includes("assets/img/countries/") &&
  /basePath\s*\+\s*'assets\/img\/countries\/'/.test(dashboard) &&
  dashboard.includes("panelLandmark.url") &&
  dashboard.includes("countryCode"));
check("login keeps AMIN branding and username, password and 2FA controls",
  login.includes("[AMIN-UI]") && login.includes('id="lgt-user"') &&
  login.includes('id="lgt-pass"') && login.includes('id="lgt-code"'));
check("login neon styles cover the card, form fields, submit and settings popover",
  neon.includes("#app.login-app .lgt-card") &&
  neon.includes("#app.login-app .lgt-control") &&
  neon.includes("#app.login-app .lgt-submit") &&
  neon.includes("#app.login-app .lgt-pop") &&
  neon.includes("#app.login-app .lgt-submit { background:linear-gradient(105deg,#20cde5,#548bff 60%,#a66bff)!important") &&
  neon.includes("#app.login-app .lgt-card { background:linear-gradient(145deg,rgba(12,27,48,.98),rgba(5,14,28,.98))!important"));

check("subscription page uses a wide responsive content column instead of a narrow half-width desktop card",
  /class="subscription-main-col" :xs="24" :sm="24" :md="22" :lg="20" :xl="18"/.test(subscription) &&
  neon.includes(".subscription-page .subscription-main-col") &&
  neon.includes("max-width:1320px"));

check("subscription QR panels and connection section receive dedicated neon card styling",
  neon.includes(".subscription-page tr-qr-box.qr-box") &&
  neon.includes(".subscription-page .subscription-connection-section") &&
  neon.includes(".subscription-page .subscription-link-box"));

check("dashboard shows an IPv6 egress address when IPv4 is unavailable",
  /panelLoc\.ipv4\s*\|\|\s*panelLoc\.ipv6/.test(dashboard));

check("subscription usage and expiry details use two columns on desktop and one on mobile",
  /<a-descriptions bordered :column="isMobile \? 1 : 2" size="small">/.test(subscription));

check("subscription uses the dark AMIN Cyberstorm palette while preserving scan-safe QR surfaces",
  subscription.includes('id="amin-subscription-cyberstorm"') &&
  subscription.includes("rgba(13,25,47,.97)") &&
  subscription.includes("linear-gradient(145deg,#040812 0%,#071226 52%,#09091b 100%)") &&
  subscription.includes("QR codes remain on a white field") &&
  !subscription.includes("AMIN LIGHT CUSTOMER SUBSCRIPTION") &&
  !subscription.includes('id="amin-subscription-light-rgb"') &&
  !subscription.includes("color-scheme:light") &&
  !subscription.includes("linear-gradient(135deg,#f7fbff"));
check("subscription wrapper and neon main/connection cards remain present",
  subscription.includes("subscription-page") && subscription.includes('class="subscription-card"') &&
  subscription.includes('class="subscription-connection-card"'));
check("subscription QR selector matches the actual custom-element markup",
  subscription.includes(".qr-box") &&
  /<tr-qr-box class="qr-box">/.test(subscription));
check("subscription connection fields, copy actions and link area are styled",
  subscription.includes('class="connection-field"') &&
  subscription.includes('class="connection-copy"') &&
  subscription.includes('class="subscription-link-box"') &&
  subscription.includes(".subscription-page .connection-field") &&
  subscription.includes(".subscription-page .connection-copy"));

check("dashboard has tablet and phone layout breakpoints",
  /@media\s*\(max-width:\s*1100px\)/.test(neon) &&
  /@media\s*\(max-width:\s*680px\)/.test(neon));

check("mobile dashboard stacks the new location/users and map/guardian compositions",
  cyberstorm.includes(".amin-dashboard-overview{") &&
  cyberstorm.includes(".amin-dashboard-visual{") &&
  cyberstorm.includes("@media(max-width:900px)") &&
  cyberstorm.includes("@media(max-width:600px)"));
check("phone dashboard rail is narrowed so content is not squeezed by desktop navigation",
  neon.includes("flex: 0 0 54px !important") &&
  neon.includes(".bo-main { min-width:0 !important; width:calc(100% - 54px) !important; }"));
check("old empty identity tile is removed from the dashboard markup",
  !dashboard.includes('class="bo-tile bo-t-ident"') &&
  dashboard.includes('class="amin-guardian-stage"'));
check("dashboard loads the bundled AMIN character image asset",
  dashboard.includes("assets/img/amin-character.png") && /src="\{\{\s*\.base_path\s*\}\}assets\/img\/amin-character\.png"/.test(dashboard));

check("guardian artwork is beside the global map and server rack is below the guardian",
  dashboard.includes("amin-global-map") &&
  dashboard.includes("amin-character-rack") &&
  dashboard.includes("amin-guardian-art") &&
  dashboard.includes("amin-rack-art") &&
  dashboard.indexOf("amin-guardian-art") < dashboard.indexOf("amin-rack-art"));
check("phone world map uses a bounded responsive viewport instead of stretching with desktop grid rows",
  neon.includes("height:clamp(220px, 62vw, 300px) !important;") &&
  neon.includes(".bo-bento > .bo-t-world {") &&
  neon.includes("grid-row:auto !important;"));
check("very narrow phones have a dedicated 380px layout correction",
  neon.includes("@media (max-width:380px)") &&
  neon.includes("flex-basis:48px !important"));

check("reduced-motion preference is respected",
  /prefers-reduced-motion:\s*reduce/.test(neon) &&
  /amin-ident-guardian img/.test(neon));

check("reference dashboard replaces four floating KPI tiles with one unified live command card",
  dashboard.includes('class="bo-tile amin-command-card"') &&
  dashboard.includes('class="amin-dashboard-metrics"') &&
  dashboard.includes('class="amin-metric amin-metric--online"') &&
  dashboard.includes('class="amin-metric amin-metric--users"') &&
  dashboard.includes('class="amin-metric amin-metric--upload"') &&
  dashboard.includes('class="amin-metric amin-metric--download"') &&
  dashboard.includes('panelLandmark.url') && dashboard.includes('countryFlag(panelLoc.countryCode)') &&
  dashboard.includes('userStats.online') && dashboard.includes('userStats.total') &&
  dashboard.includes('userStats.depleted') && dashboard.includes("ifaceRate('up')") &&
  dashboard.includes("ifaceRate('down')") &&
  !dashboard.includes('class="bo-tile amin-metric'));
check("server landmark uses only country images bundled in the repository",
  dashboard.includes("localCountryAssets.includes(code)") &&
  dashboard.includes("'ae', 'br', 'cn', 'de', 'fi', 'jp', 'nl', 'ru', 'ua', 'us'") &&
  dashboard.includes("assets/img/countries/"));

check("reference visual row places the world map beside the guardian and rack beneath the character",
  dashboard.includes('class="bo-tile amin-global-map"') &&
  dashboard.includes('assets/img/amin-world-map.png') &&
  dashboard.includes('class="bo-tile amin-character-rack"') &&
  dashboard.includes('assets/img/amin-character.png') &&
  dashboard.includes('assets/img/amin-server-rack.png') &&
  dashboard.indexOf('class="amin-guardian-stage"') < dashboard.indexOf('class="amin-rack-stage"') &&
  !dashboard.includes('class="bo-world-rack"'));
check("recent connections and permission-gated VPN services remain in the activity section",
  /<section class="amin-dashboard-activity"[^>]*>[\s\S]*?<article class="bo-tile bo-t-recent"/.test(dashboard) &&
  /v-if="recentConnections\.length"/.test(dashboard) &&
  /<article class="bo-tile bo-t-svc"/.test(dashboard) &&
  dashboard.indexOf('class="amin-dashboard-activity"') > dashboard.indexOf('class="amin-server-specs"'));
check("new dashboard composition has desktop, tablet and phone layouts",
  cyberstorm.includes(".amin-dashboard-overview {") &&
  cyberstorm.includes(".amin-dashboard-visual {") &&
  cyberstorm.includes(".amin-dashboard-metrics {") &&
  cyberstorm.includes("@media (min-width:768px) and (max-width:1100px)") &&
  cyberstorm.includes("@media (max-width:767px)") &&
  cyberstorm.includes(".amin-rack-stage {"));

check("dashboard contains the two new composition rows alongside the retained live-data sections",
  dashboard.includes('<div class="bo-bento amin-dashboard-layout" v-else>') &&
  dashboard.includes('<section class="amin-dashboard-overview"') &&
  dashboard.includes('<section class="amin-dashboard-visual"') &&
  dashboard.includes('<section class="amin-dashboard-live"') &&
  dashboard.indexOf('<section class="amin-dashboard-overview"') < dashboard.indexOf('<section class="amin-dashboard-visual"') &&
  dashboard.indexOf('<section class="amin-dashboard-visual"') < dashboard.indexOf('<article class="bo-tile amin-server-specs"'));
check("desktop dashboard orders location/users, map/guardian, server specs, then live traffic",
  dashboard.indexOf('<section class="amin-dashboard-overview"') < dashboard.indexOf('<section class="amin-dashboard-visual"') &&
  dashboard.indexOf('<section class="amin-dashboard-visual"') < dashboard.indexOf('<article class="bo-tile amin-server-specs"') &&
  dashboard.indexOf('<article class="bo-tile amin-server-specs"') < dashboard.indexOf('<section class="amin-dashboard-live"') &&
  cyberstorm.includes("grid-template-columns:minmax(260px,.78fr) minmax(0,1.22fr)") &&
  cyberstorm.includes("grid-template-columns:minmax(0,1.35fr) minmax(250px,.65fr)"));
check("mobile layout has dedicated responsive rules for each new dashboard row",
  cyberstorm.includes("@media(max-width:900px)") &&
  cyberstorm.includes("@media(max-width:600px)") &&
  cyberstorm.includes(".amin-location-card .bo-country-landmark img"));
check("live metrics remain inside their semantic live section",
  dashboard.includes('<section class="amin-dashboard-live"') &&
  dashboard.includes("userStats.online") && dashboard.includes("ifaceRate(\'up\')") &&
  dashboard.includes("ifaceRate(\'down\')"));
check("narrow phones preserve the three live user counters in a compact row",
  neon.includes("grid-template-columns:repeat(3,minmax(0,1fr))!important;gap:6px!important") &&
  neon.includes("font-size:9px!important;line-height:1.25!important"));

check("sidebar displays the dedicated crowned AMIN brand artwork",
  sidebar.includes('class="bo-rail-brand-crest"') &&
  sidebar.includes('assets/img/amin-brand-crown-logo-dedicated.png') &&
  neon.includes(".bo-rail-brand .bo-rail-brand-crest"));

check("server specifications are moved out of the identity card into a dedicated dashboard region",
  !dashboard.slice(dashboard.indexOf('<article class="bo-tile bo-t-ident"'), dashboard.indexOf('</article>', dashboard.indexOf('<article class="bo-tile bo-t-ident"'))).includes('<dl class="bo-spec">') &&
  dashboard.includes('<article class="bo-tile amin-server-specs"') &&
  dashboard.includes('amin-server-specs-head') &&
  dashboard.includes('<dl class="bo-spec">') &&
  cyberstorm.includes(".amin-server-specs .bo-spec-row"));
check("server profile uses responsive multi-column specification cards",
  cyberstorm.includes(".amin-server-specs .bo-spec {") &&
  cyberstorm.includes("grid-template-columns:repeat(4,minmax(0,1fr))") &&
  cyberstorm.includes("@media screen and (max-width:767px)") &&
  cyberstorm.includes(".amin-server-specs .bo-spec { grid-template-columns:repeat(2,minmax(0,1fr))"));
check("sidebar brand includes a readable AMIN wordmark and cyber panel caption",
  sidebar.includes('class="bo-rail-brand-name">AMIN</span>') &&
  sidebar.includes('class="bo-rail-brand-caption">CYBER PANEL</span>') &&
  cyberstorm.includes(".bo-shell .bo-rail-brand-name") &&
  cyberstorm.includes(".bo-shell .bo-rail-brand-caption"));
check("mobile sidebar receives a wider branded rail with a matching content offset",
  cyberstorm.includes("width:84px!important;min-width:84px!important") &&
  cyberstorm.includes("margin-inline-end:84px!important"));
check("dashboard guardian and rack use the bundled AMIN artwork",
  dashboard.includes('assets/img/amin-character.png') &&
  dashboard.includes('assets/img/amin-server-rack.png') &&
  dashboard.includes('class="amin-guardian-stage"') &&
  dashboard.includes('class="amin-rack-stage"'));
check("Xray operations tile includes the bundled security shield artwork",
  dashboard.includes('class="amin-tile-art amin-tile-art--shield"') &&
  dashboard.includes('assets/img/amin-security-shield.png') &&
  neon.includes(".amin-tile-art--shield"));
check("AMIN-UI operations tile includes the dashboard widgets artwork",
  dashboard.includes('class="amin-tile-art amin-tile-art--widgets"') &&
  dashboard.includes('assets/img/amin-dashboard-widgets.png') &&
  neon.includes(".amin-tile-art--widgets"));
check("decorative artwork does not intercept dashboard controls",
  neon.includes(".amin-tile-art {") && neon.includes("pointer-events:none;"));

check("sidebar logo is a standalone crowned AMIN lockup without invalid nested anchors",
  sidebar.includes('class="bo-rail-brand-link"') &&
  sidebar.includes('amin-brand-crown-logo-dedicated.png') &&
  sidebar.includes('class="bo-rail-brand-name">AMIN</span>') &&
  sidebar.includes('class="bo-rail-brand-caption">CYBER PANEL</span>') &&
  !/<a[^>]*>[\\s\\S]*?<a[^>]*>/.test(sidebar));
check("every permission-gated sidebar destination renders a dedicated icon tile and readable label",
  sidebar.includes('class="bo-rail-icon-wrap"') &&
  sidebar.includes('class="bo-rail-svg"') &&
  sidebar.includes("tab.icon === 'dashboard'") &&
  sidebar.includes('class="bo-rail-label" v-text="tab.title"') &&
  cyberstorm.includes(".bo-rail-icon-wrap") &&
  cyberstorm.includes(".bo-rail-label") &&
  cyberstorm.includes(".bo-rail-item:nth-child(6n+1)") &&
  cyberstorm.includes(".bo-rail-item:nth-child(6n+5)"));
check("theme picker exposes Cyberstorm and Nebula presets and persists the selection",
  read("web/html/component/aThemeSwitch.html").includes("AMIN COLOR SYSTEM") &&
  read("web/html/component/aThemeSwitch.html").includes("themeSwitcher.setSkin('nebula')") &&
  read("web/html/component/aThemeSwitch.html").includes("localStorage.setItem('amin-ui-skin', skin)"));
check("Nebula skin changes the shared shell, rail, cards, controls and overlays",
  cyberstorm.includes('html[data-amin-skin="nebula"] .bo-shell') &&
  cyberstorm.includes('html[data-amin-skin="nebula"] .bo-rail') &&
  cyberstorm.includes('html[data-amin-skin="nebula"] .bo-bento .bo-tile') &&
  cyberstorm.includes('html[data-amin-skin="nebula"] .bo-shell .ant-btn-primary') &&
  cyberstorm.includes('html[data-amin-skin="nebula"] body :is(.ant-modal-wrap'));

check("sidebar keeps the full crowned logo and menu labels in expanded and collapsed desktop states",
  cyberstorm.includes(".bo-rail-brand-crest") &&
  cyberstorm.includes(".bo-rail--collapsed .bo-rail-brand-name") &&
  cyberstorm.includes(".bo-rail--collapsed .bo-rail-label") &&
  cyberstorm.includes(".bo-rail-brand-crest { width:94px!important;height:94px!important; }"));
check("sidebar logo, colored icon tiles and labels have a compact mobile layout",
  cyberstorm.includes("@media (max-width:760px)") &&
  cyberstorm.includes(".bo-rail-brand-crest { width:68px!important;height:68px!important; }") &&
  cyberstorm.includes(".bo-rail-icon-wrap { width:29px!important;height:29px!important; }") ||
  (cyberstorm.includes("@media(max-width:760px)") &&
   cyberstorm.includes("width:68px!important;height:68px!important") &&
   cyberstorm.includes("width:29px!important;height:29px!important")));

const failed = checks.filter((x) => !x.pass);
console.log("\nAMIN visual contract: " + (checks.length - failed.length) + "/" + checks.length + " passed");
if (failed.length) process.exit(1);
