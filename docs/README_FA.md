<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26.11-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Version" />
  <img src="https://img.shields.io/badge/Framework-Wails_v2-DF0000?style=for-the-badge&logo=wails&logoColor=white" alt="Wails v2" />
  <img src="https://img.shields.io/badge/Frontend-Vite_%2B_JS-646CFF?style=for-the-badge&logo=vite&logoColor=white" alt="Vite + Vanilla JS" />
  <img src="https://img.shields.io/badge/Database-SQLite3-003B57?style=for-the-badge&logo=sqlite&logoColor=white" alt="SQLite3" />
  <img src="https://img.shields.io/badge/Reports-Excelize_v2-217346?style=for-the-badge&logo=microsoftexcel&logoColor=white" alt="Excelize" />
  <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=for-the-badge&logo=windows&logoColor=white" alt="Platform" />
  <img src="https://img.shields.io/badge/License-MIT-2ea043?style=for-the-badge" alt="License" />
</p>

<p align="center">
  <a href="../README.md"><kbd>&nbsp; 🇬🇧 English &nbsp;</kbd></a>
  &nbsp;&nbsp;
  <a href="README_FA.md"><kbd>&nbsp; 🇮🇷 پارسی &nbsp;</kbd></a>
  &nbsp;&nbsp;
  <a href="README_RU.md"><kbd>&nbsp; 🇷🇺 Русский &nbsp;</kbd></a>
</p>

<h1 align="center" dir="rtl">🌐 واینداسکرایب اولترا آنالایزر پرو (Windscribe Ultra Analyzer Pro)</h1>

<p align="center" dir="rtl">
  <b>مجموعه پیشرفته بنچمارک خودکار، تست دور زدن فیلترینگ و سنجش کیفیت سرورهای واینداسکرایب</b>
</p>

<div dir="rtl">

برنامه **Windscribe Ultra Analyzer Pro** یک نرم‌افزار دسکتاپ مدرن و پرسرعت است که به طور اختصاصی برای تست سیستماتیک، عیب‌یابی و سنجش عملکرد سرورهای Windscribe VPN در شرایط فیلترینگ شدید و سیستم‌های بازرسی عمیق بسته‌ها (DPI) طراحی شده است. این ابزار بهینه‌سازی ویژه‌ای برای شبکه‌های **ایران** (فیلترینگ شبکه ملی اطلاعات و اختلالات پروتکل‌ها) و **روسیه** (سیستم‌های TSPU / RKN) دارد.

این نرم‌افزار با زبان **Go** و فریم‌ورک **Wails v2** توسعه یافته و با کنترل مستقیم هسته و رابط خط فرمان بومی واینداسکرایب (`windscribe-cli`)، مقاومت پروتکل‌ها را می‌سنجد، اطلاعات تلمتری زنده (پینگ، جیتر، سرعت دانلود و آپلود) را ثبت می‌کند و به صورت خودکار گزارش‌های دقیق و رنگ‌بندی‌شده در قالب اکسل تولید می‌نماید.

---

## 🏗️ معماری نرم‌افزار

```mermaid
flowchart TD
    subgraph Frontend["رابط کاربری دسکتاپ (Vite + Vanilla JS)"]
        UI["داشبورد تلمتری زنده<br/>(پینگ • جیتر • دانلود • آپلود)"]
        LocTree["درخت دسته‌بندی سرورها<br/>(قاره / کشور / شهر)"]
        ProtoMatrix["ماتریس انتخاب پروتکل‌ها و پورت‌ها"]
        AntiCensorship["تنظیمات ضدسانسور و امنزیا"]
    end

    subgraph Backend["موتور پردازش Go (Wails v2 IPC)"]
        Orchestrator["مدیریت صف تست<br/>(توقف و ادامه هوشمند)"]
        CLIWorker["درایور پروسه Windscribe CLI<br/>(سیستم دیسکانکت و بازیابی خودکار)"]
        Telemetry["موتور تست سرعت و پینگ<br/>(speedtest-go)"]
        ExcelReporter["گزارش‌گیر خودکار اکسل<br/>(ماتریس رنگی کیفیت شبکه)"]
    end

    subgraph Storage["ذخیره‌سازی و خروجی‌ها"]
        DB[("دیتابیس SQLite<br/>windscribe_results.db")]
        ExcelFile["فایل‌های گزارش اکسل<br/>Cache/Reports/session-*/*.xlsx"]
    end

    Frontend <-->|"رویدادهای دوطرفه"| Backend
    Orchestrator --> CLIWorker
    Orchestrator --> Telemetry
    Orchestrator --> DB
    Orchestrator --> ExcelReporter
    ExcelReporter --> ExcelFile
```

---

## ✨ امکانات و قابلیت‌های کلیدی

### ۱. تزریق زنده تنظیمات ضدسانسور به انجین واینداسکرایب

برخلاف ابزارهای نمایشی، این تستر تنظیمات را مستقیماً به انجین و حافظه رجیستری واینداسکرایب تزریق می‌کند:

- **پریست‌های امنزیا (Amnezia Presets A تا J):** تزریق مستقیم به تنظیمات رمزنگاری‌شده `SimpleCrypt` واینداسکرایب:
  - **پروفایل‌های مخصوص ایران:** `J - Iran Junk Packets`، `I - UAE and Iran Legacy`، `H - Iran 26 May 2026`.
  - **پروفایل‌های مخصوص روسیه:** `A - No Junk Russia Primary`، `B - No Junk Russia Alt`، `C - With Junk Russia Primary`، `D - With Junk Russia Alt`، `G - Popular Russia Website with Junk`.
  - **پروفایل‌های عمومی:** `E - Baseline No Junk`، `F - Baseline With Junk`.
- **آدرس دامنه اختصاصی (Custom SNI Domain):** تنظیم و تزریق مستقیم آدرس‌های سفارشی SNI برای پروتکل‌های Stealth و WStunnel جهت تغییر هدرهای TLS و دور زدن فیلترینگ.
- **مسیریابی سرورها (Server Routing):** سوئیچ هوشمند بین حالت‌های `Auto` (خودکار)، `Regular` (عادی) و `Alternate` (جایگزین).
- **پدینگ سایز بزرگ (Large TLS Padding):** فعال‌سازی یا غیرفعال‌سازی پارامتر `ws-stealth-extra-tls-padding` در فایل تنظیمات واینداسکرایب با اعمال لحظه‌ای.
- **تزریق DNS داخلی (App Internal DNS):** امکان ست کردن DNS دلخواه (Cloudflare, Google, ControlD, OpenDNS, OS Default) بر روی کلاینت واینداسکرایب.

> روی مک، Analyzer هنگام اجرا تنظیمات موتور نسخهٔ ۱۳ کلاینت رسمی را می‌خواند. اعمال تغییرات ممکن است Windscribe را دوباره راه‌اندازی کند.

### ۲. پایش و اسکن جامع پورت‌ها و پروتکل‌ها

پشتیبانی کامل از تمامی پروتکل‌های واینداسکرایب همراه با پورت‌های متعدد:

- **WireGuard:** پورت‌های `443`, `80`, `53`, `123`, `1194`, `65142`
- **OpenVPN UDP:** پورت‌های `443`, `80`, `53`, `123`, `1194`, `54783`
- **OpenVPN TCP:** پورت‌های `443`, `587`, `21`, `22`, `80`, `123`, `143`, `3306`, `8080`, `54783`, `1194`
- **Stealth (Stunnel):** پورت‌های `443`, `587`, `21`, `22`, `80`, `123`, `143`, `3306`, `8080`, `54783`, `8443`
- **WStunnel (WebSocket):** پورت `443`
- **IKEv2:** پورت `500` (در ویندوز و مک؛ با پنهان‌سازی خودکار در لینوکس به دلیل عدم پشتیبانی بومی)

### ۳. سیستم بازیابی ۲ مرحله‌ای و واچ‌داگ ضد قفل (Anti-Freeze Watchdog)

- مجهز به تایم‌اوت ۱۰ ثانیه‌ای قطعی روی تمامی ارتباطات CLI تا هیچ دستوری برنامه را معلق نکند.
- **آزادسازی خودکار پروسه‌های زامبی:** در صورت بروز تایم‌اوت، پروسه‌های پس‌زمینه گیرکرده (مثل `windscribewstunnel.exe` یا OpenVPN) به طور خودکار بسته می‌شوند تا سوکت و آداپتور Wintun قفل نمانند.
- **سوپاپ اطمینان ریستارت خودکار:** در صورتی که کلاینت دچار بن‌بست داخلی شود، تستر کلاینت را در ۲ ثانیه ریستارت تمیز می‌کند تا بدون نیاز به تسک‌منیجر، تست لوکیشن بعدی آغاز شود.

### ۴. تفکیک و برچسب‌گذاری بر اساس کشور و اپراتور (ISP)

- برچسب‌گذاری صف تست با نام اپراتور اینترنت جهت شناسایی دقیق رفتار DPI هر ارائه‌دهنده:
  - **اپراتورهای ایران:** همراه اول (MCI)، ایرانسل (Irancell)، رایتل (Rightel)، مخابرات (TCI)، شاتل، آسیاتک، مبین‌نت، زیتل، های‌وب، پارس‌آنلاین، پیشگامان، فن‌آوا و ...
  - **اپراتورهای روسیه:** Rostelecom, MTS, Beeline, MegaFon, Tele2, Dom.ru و ...
  - **قابلیت افزودن اپراتور و کشور دلخواه:** امکان تایپ و ذخیره اپراتورهای جدید مستقیماً از داخل برنامه.

### ۵. گزارش‌گیری خودکار در قالب اکسل (Excel Reports)

- تولید خودکار فایل گزارش `.xlsx` در پایان تست یا هنگام توقف موقت.
- **رنگ‌بندی هوشمند بر اساس چراغ راهنما:**
  - 🟢 **سبز (سالم و پایدار):** سرعت بالای ۱۰ مگابیت و پینگ کمتر از ۱۵۰ میلی‌ثانیه.
  - 🟡 **زرد (نیمه‌مختل یا کند):** اتصال برقرار شده با سرعت پایین یا جیتر بالا.
  - 🔴 **قرمز (مسدود یا ناموفق):** تایم‌اوت، عدم اتصال، یا پهنای باند صفر.

---

## 💻 پیش‌نیازهای سیستم

- **سیستم‌های عامل پشتیبانی‌شده:**
  - **ویندوز:** Windows 10 / 11 (نسخه ۶۴ بیتی)
  - **مک:** macOS 11+ (پشتیبانی یکپارچه Universal از پردازنده‌های اینتل و اپل سیلیکون M1/M2/M3/M4)
  - **لینوکس:** Ubuntu 20.04+, Debian 11+, Fedora, Arch Linux و سایر توزیع‌ها
- **کلاینت واینداسکرایب:** نسخه رسمی دسکتاپ واینداسکرایب باید روی سیستم نصب باشد.

---

## 🚀 راهنمای نصب و اجرای سریع

### 🪟 نصب مستقیم با ابزار رسمی ویندوز (Winget) — _(به‌زودی)_

> [!NOTE]
> _(به‌زودی)_ پکیج رسمی برنامه به مخزن مایکروسافت ارسال شده و در صف تایید نهایی قرار دارد. پس از تایید نهایی، می‌توانید مستقیماً با دستور زیر آن را نصب و آپدیت کنید:

```powershell
winget install AminDenizer.WindscribeUltraAnalyzer
```

---

### 📦 دانلود دستی بسته‌ها

پس از انتشار موفق Buildهای جدید، از بخش [Releases](../../releases) بسته متناسب با معماری سیستم را انتخاب و SHA-256 آن را با `checksums.txt` بررسی کنید. پیشوند نام بسته‌ها `windscribe-ultra-tester-` است.

- **ویندوز (x64 / ARM64):** `windows-{amd64,arm64}-setup.exe` یا `windows-{amd64,arm64}.zip`؛ نصب‌کننده را اجرا کنید یا فایل زیپ را استخراج کنید. WebView2 لازم است.
- **مک (Apple Silicon / Intel):** `macos-{arm64,amd64}.dmg` یا `macos-universal.dmg`؛ برنامه را به Applications منتقل کنید. بسته `macos-universal.zip` نیز در نظر گرفته شده است.
- **لینوکس (x64 / ARM64):** `linux-{amd64,arm64}.deb` یا `linux-{amd64,arm64}.tar.gz`؛ بسته DEB برای محیط سازگار با Ubuntu 24.04 و GTK3/WebKitGTK 4.1 است.

کلاینت رسمی Windscribe و CLI آن باید جداگانه نصب شده و آماده استفاده باشند. بسته‌ها امضای تجاری یا Notarization ندارند؛ قبل از اجرا منشأ و صحت فایل را بررسی کنید. Build موفق به معنی تأیید عملکرد VPN روی همه معماری‌ها نیست.

اطلاعات کاربر و Cache از مسیر نصب جدا هستند. دکمه‌های اصلی Open Excel و Save PNG محل ذخیره را از کاربر می‌پرسند. مسیرهای دقیق، انتقال داده‌های نسخه قبلی و دستورهای Build در [README انگلیسی](../README.md) توضیح داده شده‌اند.

---

## 📂 داده‌های محلی و گزارش‌ها

| داده | macOS | Windows | Linux |
| --- | --- | --- | --- |
| دیتابیس SQLite | `~/Library/Application Support/Windscribe Analyzer` | `%LOCALAPPDATA%/Windscribe Analyzer` | `$XDG_DATA_HOME/windscribe-analyzer` (پیش‌فرض `~/.local/share`) |
| تنظیمات رابط کاربری (`settings.json`) | همان مسیر دیتابیس | `%APPDATA%/Windscribe Analyzer` | `$XDG_CONFIG_HOME/windscribe-analyzer` (پیش‌فرض `~/.config`) |
| کش (Cache) | `~/Library/Caches/Windscribe Analyzer` | `%LOCALAPPDATA%/Windscribe Analyzer/Cache` | `$XDG_CACHE_HOME/windscribe-analyzer` (پیش‌فرض `~/.cache`) |
| گزارش‌های موقت جلسه | پوشه `Reports` داخل Cache | پوشه `Reports` داخل Cache | پوشه `Reports` داخل Cache |
| گزارش‌های ذخیره‌شده اکسل | مسیر انتخابی کاربر (پیشنهاد: Documents) | مسیر انتخابی کاربر (پیشنهاد: Documents) | مسیر انتخابی کاربر (پیشنهاد: Documents) |

با دکمه **Open Excel** یا **Open File** در اعلان، می‌توانید محل ذخیره فایل اکسل جلسه را انتخاب و نسخه ذخیره‌شده را باز کنید. نام پیش‌فرض `Windscribe_Results_YYYY-MM-DD_HH-MM-SS.xlsx` است. در صورت لغو (Cancel)، گزارش فقط در Cache می‌ماند و فایل‌های موجود بازنویسی نمی‌شوند.

---

## 📖 مراحل انجام تست

۱. **کشور و اپراتور** اینترنت خود را انتخاب کنید (مثلاً ایران - همراه اول).
۲. **تنظیمات دور زدن فیلترینگ** را در صورت تمایل فعال کنید (مثلاً تیک Protocol Tweaks و پریست `J - Iran Junk Packets` یا تغییر دامنه SNI).
۳. **پروتکل‌ها و پورت‌ها** را علامت بزنید (مثلاً فقط WStunnel روی پورت ۴۴۳).
۴. **سرورها** را از روی لیست درختی انتخاب کنید.
۵. روی دکمه **START ANALYZING** کلیک کنید.
۶. روند تست زنده را مشاهده کنید و در صورت نیاز با زدن **STOP** آن را متوقف و سپس **CONTINUE** کنید.
۷. در پایان فایل اکسل گزارش را با زدن دکمه اکسل باز کرده و وضعیت سرورها را مشاهده کنید.

---

## 📊 ساختار گزارش اکسل

فایل‌های خروجی شامل اندازه‌گیری‌های جلسه و تنظیمات انتخاب‌شده هستند:

- **ستون‌ها**: Timestamp, Country, ISP / Operator, Location, Protocol, Port, SNI Domain, Amnezia Config, Server Routing, Large TLS, Connect Time (s), Ping (ms), Jitter (ms), Download (Mbps), Upload (Mbps), Status.
- **وضعیت‌های اتصال**: `SUCCESS` یعنی اتصال تاییدشده. `UNVERIFIED` یعنی پس از برقراری تونل، تایید نهایی کامل نشده. `TIMEOUT` یعنی زمان اتصال به پایان رسیده. برای اتصال‌های ناموفق، سلول‌های پینگ، جیتر، دانلود و آپلود خالی می‌مانند.
- **رنگ‌بندی خودکار**: ردیف‌ها بر اساس تاخیر و سرعت با رنگ‌های سبز، زرد و قرمز مشخص می‌شوند.

---

## 🛠️ بیلد از سورس

### پیش‌نیازهای نسخه پین‌شده
- Go **1.26.11**، Wails CLI **v2.13.0**، Node.js **24.17.0**
- macOS: Xcode Command Line Tools؛ ویندوز (نصاب): NSIS؛ لینوکس: `build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`

```bash
git clone https://github.com/AminDenizer/Windscribe-Analyzer.git
cd Windscribe-Analyzer
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
go mod download && go mod verify
npm --prefix frontend ci
npm --prefix frontend run build
```

- اجرای تست‌ها: `go test ./...` (در لینوکس با WebKitGTK 4.1: `go test -tags webkit2_41 ./...`)
- بیلد ویندوز: `wails build -clean -platform windows/amd64 -nsis`
- بیلد مک: `wails build -platform darwin/arm64`
- بیلد لینوکس: `wails build -clean -platform linux/amd64 -tags webkit2_41`

---

## ❓ سوالات متداول (FAQ)

- **ابزار چگونه با Windscribe ارتباط برقرار می‌کند؟**  
  از طریق اجرای CLI رسمی در پس‌زمینه (`windscribe-cli` در مک و لینوکس، و `windscribe-cli.exe` در ویندوز).
- **چرا Custom SNI فقط برای Stealth و WStunnel فعال است؟**  
  تکنیک SNI Domain Fronting مخصوص پروتکل‌های مبتنی بر TLS (یعنی Stealth و WStunnel) است.
- **آیا نیاز به دسترسی ادمین (Administrator) دارد؟**  
  در حالت عادی خیر؛ اما اگر درایور TAP/Wintun ویندوز روی سیستم شما دسترسی بخواهد، برنامه را با Run as Administrator اجرا کنید.

---

## ⚠️ سلب مسئولیت قانونی و شرایط استفاده

**لطفاً قبل از استفاده از این نرم‌افزار متن زیر را با دقت مطالعه فرمایید:**

۱. **پروژه مستقل و غیررسمی:** این نرم‌افزار یک ابزار **کاملاً مستقل، جامعه‌محور و متن‌باز** است و به هیچ عنوان به شرکت **Windscribe Limited** یا شرکت‌های وابسته به آن وابسته نبوده و توسط آن‌ها تایید یا پشتیبانی نمی‌شود.
۲. **ارائه به صورت "همان‌گونه که هست" (AS IS):** این نرم‌افزار بدون هیچ‌گونه ضمانت صریح، ضمنی یا قانونی ارائه می‌گردد و هیچ تعهدی در خصوص عدم وقفه، پایداری دائم یا تناسب با هدف خاص داده نمی‌شود.
۳. **مسئولیت کامل کاربر (Assumption of Risk):**

- استفاده از این نرم‌افزار کاملاً با تصمیم و مسئولیت شخصی خود کاربر صورت می‌پذیرد.
- کاربر موظف است قوانین محلی، شرایط استفاده از خدمات واینداسکرایب و سیاست‌های ارائه‌دهنده اینترنت خود را رعایت نماید.
- توسعه‌دهندگان، مشارکت‌کنندگان و مدیران این پروژه **هیچ‌گونه مسئولیتی** در قبال محدودیت حساب کاربری، مسدودی، مصرف حجم دیتا، هزینه‌های اینترنت، مسدودسازی آی‌پی توسط اپراتورها، یا هرگونه خسارت مستقیم و غیرمستقیم ناشی از استفاده از این نرم‌افزار بر عهده نخواهند داشت.

---

## 📄 مجوز انتشار (License)

این پروژه تحت مجوز **MIT License** منتشر شده است. برای اطلاعات بیشتر فایل [LICENSE](../LICENSE) را مطالعه کنید.

</div>
