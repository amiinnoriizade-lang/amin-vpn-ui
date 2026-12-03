# نصب آزمایشی AMIN-UI 3.2.40

> این دستور فقط نسخهٔ آزمایشی را در `/opt/amin-ui-test` به‌روزرسانی می‌کند. سرویس اصلی `vpn-ui.service`، فایل اجرایی `/opt/vpn-ui/vpn-ui-amd64) و دیتابیس اصلی `/opt/vpn-ui/vpn-ui.db) دست‌نخورده می‌مانند.

## پیش‌نیاز

روی سرور Ubuntu، ابزار GitHub CLI باید نصب و به حسابی که به مخزن دسترسی دارد وارد شده باشد:

```bash
gh auth login
```

## دریافت و آماده‌سازی نسخهٔ آزمایشی

این Build مربوط به commit آزمایشی 3.2.40 است. دستور زیر Artifact همان Build را می‌گیرد، نسخهٔ فعلی آزمایشی را پشتیبان می‌گیرد و فایل اجرایی جدید را در پوشهٔ جداگانه قرار می‌دهد:

```bash
set -euo pipefail

REPO="amiinnoriizade-lang/amin-vpn-ui"
RUN_ID="47042803345"
ARTIFACT="amin-ui-linux-amd64-bb9de3c2cf73f0beadb2894a429612deaeebe5cb"
ROOT="/opt/amin-ui-test"
WORK="/tmp/amin-ui-3.2.40-artifact"
TARGET="$ROOT/3.2.40"

command -v gh >/dev/null || { echo "ERROR: GitHub CLI (gh) is required."; exit 1; }
gh auth status >/dev/null 2>&1 || { echo "ERROR: Run 'gh auth login' first."; exit 1; }

if pgrep -af "^$ROOT/.*/vpn-ui-amd64" >/dev/null; then
  echo "ERROR: An AMIN test binary is already running. Stop the test instance first; production service will not be touched."
  exit 1
fi

mkdir -p "$ROOT/data" "$ROOT/bin" "$ROOT/logs" "$TARGET"
if [ -f "$ROOT/data/vpn-ui.db" ]; then
  cp -a "$ROOT/data/vpn-ui.db" "$ROOT/data/vpn-ui.db.before-3.2.40"
fi

rm -rf "$WORK"
mkdir -p "$WORK"
gh run download "$RUN_ID" --repo "$REPO" --name "$ARTIFACT" --dir "$WORK"

SOURCE="$(find "$WORK" -type f -name 'vpn-ui-amd64' -print -quit)"
if [ -z "$SOURCE" ]; then
  echo "ERROR: vpn-ui-amd64 was not found in the downloaded artifact."
  find "$WORK" -maxdepth 3 -type f -print
  exit 1
fi

install -m 0755 "$SOURCE" "$TARGET/vpn-ui-amd64"
"$TARGET/vpn-ui-amd64" -v
echo
echo "Prepared: $TARGET/vpn-ui-amd64"
echo "Test database: $ROOT/data/vpn-ui.db"
echo "Production service and database were not modified."
```

## اجرای نسخهٔ آزمایشی

پس از آماده‌سازی، در همان سرور این دستور را اجرا کنید. این اجرا از دیتابیس آزمایشی قبلی در `/opt/amin-ui-test/data` و پورت تنظیم‌شدهٔ همان دیتابیس استفاده می‌کند؛ دیتابیس اصلی پنل استفاده نمی‌شود:

```bash
ROOT="/opt/amin-ui-test"
BIN="$ROOT/3.2.40/vpn-ui-amd64"
mkdir -p "$ROOT/bin" "$ROOT/logs"
cd "$ROOT"
export VPNUI_DB_FOLDER="$ROOT/data"
export VPNUI_BIN_FOLDER="$ROOT/bin"
export VPNUI_LOG_FOLDER="$ROOT/logs"
nohup "$BIN" > "$ROOT/logs/3.2.40.log" 2>&1 &
echo "Test PID: $!"
sleep 3
tail -n 40 "$ROOT/logs/3.2.40.log"
```

اگر پنل آزمایشی بالا آمد، آدرس آن همان پورتی است که در تنظیمات دیتابیس آزمایشی قبلاً ثبت شده (در پیکربندی آزمایشی قبلی: `2083`). برای بررسی لاگ زنده:

```bash
tail -f /opt/amin-ui-test/logs/3.2.40.log
```

برای توقف فقط نسخهٔ آزمایشی، PID چاپ‌شده هنگام اجرا را با `kill PID` متوقف کنید. به `vpn-ui.service` دست نزنید.

**توجه:** این Build هنوز یک انتشار رسمیِ Merge‌شده نیست؛ قبل از جایگزینی نسخهٔ اصلی، ظاهر دسکتاپ و موبایل را بررسی و اسکرین‌شات‌ها را ارسال کنید.
