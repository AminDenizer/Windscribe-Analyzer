<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26.11-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Версия Go" />
  <img src="https://img.shields.io/badge/Фреймворк-Wails_v2-DF0000?style=for-the-badge&logo=wails&logoColor=white" alt="Wails v2" />
  <img src="https://img.shields.io/badge/Фронтенд-Vite_%2B_JS-646CFF?style=for-the-badge&logo=vite&logoColor=white" alt="Vite + Vanilla JS" />
  <img src="https://img.shields.io/badge/База_данных-SQLite3-003B57?style=for-the-badge&logo=sqlite&logoColor=white" alt="SQLite3" />
  <img src="https://img.shields.io/badge/Отчеты-Excelize_v2-217346?style=for-the-badge&logo=microsoftexcel&logoColor=white" alt="Excelize" />
  <img src="https://img.shields.io/badge/Платформы-Windows%20%7C%20macOS%20%7C%20Linux-0078D6?style=for-the-badge&logo=windows&logoColor=white" alt="Платформы" />
  <img src="https://img.shields.io/badge/Лицензия-MIT-2ea043?style=for-the-badge" alt="Лицензия" />
</p>

<p align="center">
  <a href="../README.md"><kbd>&nbsp; 🇬🇧 English &nbsp;</kbd></a>
  &nbsp;&nbsp;
  <a href="README_FA.md"><kbd>&nbsp; 🇮🇷 پارسی &nbsp;</kbd></a>
  &nbsp;&nbsp;
  <a href="README_RU.md"><kbd>&nbsp; 🇷🇺 Русский &nbsp;</kbd></a>
</p>

<h1 align="center">🌐 Windscribe Ultra Analyzer Pro</h1>

<p align="center">
  <b>Профессиональный комплекс автоматизированного тестирования, обхода цензуры и аудита качества Windscribe VPN</b>
</p>

<p align="center">
  <b>Windscribe Ultra Analyzer Pro</b> — это высокопроизводительное настольное приложение, созданное для систематического бенчмаркинга, диагностики и проверки доступности серверных локаций Windscribe VPN в условиях жесткой цензуры и глубокого анализа пакетов (DPI). Программа содержит специализированные оптимизации для сетей <b>России</b> (блокировки РКН и фильтрация ТСПУ) и <b>Ирана</b> (ограничения Национальной информационной сети). Разработанный на <b>Go</b> и <b>Wails v2</b>, анализатор управляет нативным CLI-движком Windscribe, тестирует устойчивость протоколов, собирает детальную телеметрию в реальном времени (Ping, Jitter, Download, Upload) и автоматически формирует наглядные таблицы аудита в формате Excel.
</p>

---

## 🏗️ Архитектура

```mermaid
flowchart TD
    subgraph Frontend["Десктопный интерфейс (Vite + Vanilla JS)"]
        UI["Дашборд телеметрии онлайн<br/>(Ping • Jitter • Download • Upload)"]
        LocTree["Иерархическое дерево серверов<br/>(Континент / Страна / Город)"]
        ProtoMatrix["Матрица протоколов и портов"]
        AntiCensorship["Управление обходом блокировок и Amnezia"]
    end

    subgraph Backend["Движок на Go (Wails v2 IPC)"]
        Orchestrator["Оркестратор тестирования<br/>(Очередь и сохранение прогресса)"]
        CLIWorker["Драйвер Windscribe CLI<br/>(Управление и автоматический разрыв)"]
        Telemetry["Движок измерения скорости<br/>(speedtest-go)"]
        ExcelReporter["Генератор отчетов Excelize<br/>(Цветовая градация качества)"]
    end

    subgraph Storage["Хранилище и артефакты"]
        DB[("База данных SQLite<br/>windscribe_results.db")]
        ExcelFile["Таблицы аудита Excel<br/>Cache/Reports/session-*/*.xlsx"]
    end

    Frontend <-->|"Двунаправленные события"| Backend
    Orchestrator --> CLIWorker
    Orchestrator --> Telemetry
    Orchestrator --> DB
    Orchestrator --> ExcelReporter
    ExcelReporter --> ExcelFile
```

---

## ✨ Ключевые возможности

### 1. Прямая инъекция параметров обхода блокировок в движок Windscribe

В отличие от простых средств логирования, утилита синхронизирует и напрямую внедряет выбранные настройки в конфигурацию движка Windscribe:

- **Пресеты Amnezia (от A до J):** Дешифрует и инжектирует значение `AmneziawgPreset` напрямую в защищенное хранилище настроек Windscribe (`SimpleCrypt`):
  - **Профили для России:** `A - No Junk Russia Primary`, `B - No Junk Russia Alt`, `C - With Junk Russia Primary`, `D - With Junk Russia Alt`, `G - Popular Russia Website with Junk`.
  - **Профили для Ирана:** `J - Iran Junk Packets`, `I - UAE and Iran Legacy`, `H - Iran 26 May 2026`.
  - **Базовые универсальные профили:** `E - Baseline No Junk`, `F - Baseline With Junk`.
- **Пользовательский домен SNI (Custom SNI Domain):** Задание собственного SNI для протоколов Stealth и WStunnel для гибкой настройки TLS-заголовков и обхода DPI.
- **Маршрутизация серверов (Server Routing):** Переключение режимов маршрутизации между `Auto` (0), `Regular` (1) и `Alternate` (2).
- **Увеличенный TLS-паддинг (Large TLS Padding):** Динамическое управление параметром `ws-stealth-extra-tls-padding` в `windscribe_extra.conf`.
- **Внутренний DNS (App Internal DNS):** Установка политики DNS (Cloudflare, Google, ControlD, OpenDNS, OS Default) непосредственно в приложении Windscribe.

> В macOS Analyzer при запуске считывает настройки движка официального клиента формата v13. Применение изменений может перезапустить Windscribe.

### 2. Полное сканирование протоколов и портов

Поддержка исчерпывающей матрицы протоколов и портов:

- **WireGuard:** `443`, `80`, `53`, `123`, `1194`, `65142`
- **OpenVPN UDP:** `443`, `80`, `53`, `123`, `1194`, `54783`
- **OpenVPN TCP:** `443`, `587`, `21`, `22`, `80`, `123`, `143`, `3306`, `8080`, `54783`, `1194`
- **Stealth (Stunnel):** `443`, `587`, `21`, `22`, `80`, `123`, `143`, `3306`, `8080`, `54783`, `8443`
- **WStunnel (WebSocket):** `443`
- **IKEv2:** `500` (для Windows и macOS; в Linux скрывается автоматически ввиду отсутствия нативной поддержки в CLI).

### 3. Двухуровневая система защиты от зависаний (2-Tier Anti-Freeze Watchdog)

- Установлен строгий 10-секундный лимит ожидания для каждой команды CLI — интерфейс никогда не зависает.
- **Очистка зомби-процессов:** Если при разрыве соединения туннель завис, утилита принудительно завершает зависшие дочерние процессы (`windscribewstunnel.exe`, `windscribeopenvpn.exe`), мгновенно освобождая виртуальный сетевой адаптер Wintun и порты.
- **Автоматический мягкий перезапуск:** В случае внутреннего сбоя стейт-машины Windscribe, приложение автоматически перезапускает клиент за 2 секунды, исключая необходимость завершать задачи через Диспетчер задач вручную.

### 4. Тегирование по странам и интернет-провайдерам (ISP)

- Анализ поведения DPI под конкретного оператора связи:
  - **Провайдеры РФ:** Ростелеком, МТС, Билайн, МегаФон, Tele2, ЭР-Телеком (Дом.ру), NetByNet и др.
  - **Провайдеры Ирана:** MCI, Irancell, Rightel, TCI, Shatel, Asiatech, Mobinnet и др.
  - **Возможность добавления:** Пользователь может прямо в интерфейсе вписать любого нового провайдера или страну.

### 5. Автоматические отчеты Excel с цветовой градацией

- Генерация файла `.xlsx` по окончании теста или при нажатии кнопки паузы.
- **Цветовая схема «Светофор»:**
  - 🟢 **Зеленый (Отлично):** Скорость выше 10 Мбит/с и пинг менее 150 мс.
  - 🟡 **Желтый (Замедление):** Соединение установлено, но скорость ограничена или высокий джиттер.
  - 🔴 **Красный (Блокировка / Ошибка):** Таймаут рукопожатия, потеря пакетов или нулевая пропускная способность.

---

## 💻 Системные требования

- **Операционные системы:**
  - **Windows:** Windows 10 / 11 (64-бит)
  - **macOS:** macOS 11+ Big Sur, Monterey, Ventura, Sonoma, Sequoia (Universal: Intel и Apple Silicon M1/M2/M3/M4)
  - **Linux:** Ubuntu 20.04+, Debian 11+, Fedora, Arch Linux и др.
- **Клиент Windscribe:** Установленный официальный десктопный клиент Windscribe (используется встроенный `windscribe-cli`).

---

## 🚀 Установка и быстрый старт

### 🪟 Установка через Windows Package Manager (Winget) — _(Скоро)_

> [!NOTE]
> _(Скоро)_ Официальный пакет отправлен в репозиторий Microsoft и ожидает завершения финальной модерации. После одобрения будет доступна прямая установка и обновление:

```powershell
winget install AminDenizer.WindscribeUltraAnalyzer
```

---

### 📦 Ручная загрузка

После успешной публикации новых сборок выберите пакет для своей архитектуры в разделе [Releases](../../releases) и проверьте SHA-256 по `checksums.txt`. Префикс имён пакетов — `windscribe-ultra-tester-`.

- **Windows (x64 / ARM64):** `windows-{amd64,arm64}-setup.exe` или `windows-{amd64,arm64}.zip`; запустите установщик или распакуйте ZIP. Требуется WebView2.
- **macOS (Apple Silicon / Intel):** `macos-{arm64,amd64}.dmg` или `macos-universal.dmg`; перенесите приложение в Applications. Также предусмотрен `macos-universal.zip`.
- **Linux (x64 / ARM64):** `linux-{amd64,arm64}.deb` или `linux-{amd64,arm64}.tar.gz`; DEB рассчитан на совместимое окружение Ubuntu 24.04 с GTK3/WebKitGTK 4.1.

Официальный клиент Windscribe и CLI устанавливаются отдельно. Пакеты не имеют коммерческой подписи издателя или нотаризации; проверьте происхождение и целостность файлов. Успешная сборка не подтверждает работу VPN на всех архитектурах.

Данные пользователя и кэш отделены от каталога установки. Существующие кнопки Open Excel и Save PNG позволяют выбрать место сохранения. Точные пути, перенос данных и команды сборки описаны в [английском README](../README.md).

---

## 📂 Локальные данные и отчёты

| Данные | macOS | Windows | Linux |
| --- | --- | --- | --- |
| База данных SQLite | `~/Library/Application Support/Windscribe Analyzer` | `%LOCALAPPDATA%/Windscribe Analyzer` | `$XDG_DATA_HOME/windscribe-analyzer` (по умолчанию `~/.local/share`) |
| Настройки UI (`settings.json`) | там же, где база данных | `%APPDATA%/Windscribe Analyzer` | `$XDG_CONFIG_HOME/windscribe-analyzer` (по умолчанию `~/.config`) |
| Кэш (Cache) | `~/Library/Caches/Windscribe Analyzer` | `%LOCALAPPDATA%/Windscribe Analyzer/Cache` | `$XDG_CACHE_HOME/windscribe-analyzer` (по умолчанию `~/.cache`) |
| Временные отчёты сессии | `Reports` внутри Cache | `Reports` внутри Cache | `Reports` внутри Cache |
| Сохранённые отчёты Excel | Путь пользователя (рекомендуется Documents) | Путь пользователя (рекомендуется Documents) | Путь пользователя (рекомендуется Documents) |

Используйте кнопку **Open Excel** или **Open File** в уведомлении, чтобы выбрать папку для сохранения отчёта сессии и открыть сохранённую копию. Имя по умолчанию: `Windscribe_Results_YYYY-MM-DD_HH-MM-SS.xlsx`. При отмене отчёт остаётся только в Cache, а существующие файлы не перезаписываются.

---

## 📖 Порядок использования

1. **Выберите страну и провайдера** (например, Россия — Ростелеком или МТС).
2. **Включите параметры обхода блокировок** (например, галочка `Protocol Tweaks`, пресет Amnezia `A` или `G`, либо укажите свой SNI).
3. **Отметьте протоколы и порты** (например, WStunnel:443 или WireGuard).
4. **Выберите интересующие локации** в дереве серверов.
5. Нажмите кнопку **START ANALYZING**.
6. Следите за процессом в онлайн-дашборде (в любой момент можно нажать **STOP**, а затем **CONTINUE**).
7. По окончании откройте сгенерированный Excel-файл и выберите наиболее быстрые и стабильные серверы.

---

## 📊 Структура отчёта Excel

Экспортируемые файлы содержат результаты замеров и выбранные настройки:

- **Столбцы**: Timestamp, Country, ISP / Operator, Location, Protocol, Port, SNI Domain, Amnezia Config, Server Routing, Large TLS, Connect Time (s), Ping (ms), Jitter (ms), Download (Mbps), Upload (Mbps), Status.
- **Статусы подключения**: `SUCCESS` — подтверждённое подключение; `UNVERIFIED` — туннель установлен, но проверка не завершилась успешно; `TIMEOUT` — истекло время ожидания. Для неуспешных подключений ячейки пинга, джиттера, загрузки и отдачи остаются пустыми.
- **Цветовая подсветка**: строки выделяются зелёным, жёлтым и красным цветами в зависимости от задержки и скорости.

---

## 🛠️ Сборка из исходного кода

### Зафиксированные версии инструментов
- Go **1.26.11**, Wails CLI **v2.13.0**, Node.js **24.17.0**
- macOS: Xcode Command Line Tools; установщик Windows: NSIS; Linux: `build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev`

```bash
git clone https://github.com/AminDenizer/Windscribe-Analyzer.git
cd Windscribe-Analyzer
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
go mod download && go mod verify
npm --prefix frontend ci
npm --prefix frontend run build
```

- Запуск тестов: `go test ./...` (на Linux с WebKitGTK 4.1: `go test -tags webkit2_41 ./...`)
- Сборка Windows: `wails build -clean -platform windows/amd64 -nsis`
- Сборка macOS: `wails build -platform darwin/arm64`
- Сборка Linux: `wails build -clean -platform linux/amd64 -tags webkit2_41`

---

## ❓ Частые вопросы (FAQ)

- **Как программа взаимодействует с Windscribe?**  
  Она запускает официальный CLI в фоновых процессах (`windscribe-cli` на macOS и Linux, `windscribe-cli.exe` на Windows).
- **Почему Custom SNI доступен только для Stealth и WStunnel?**  
  Подмена SNI (Domain Fronting) работает только в протоколах с TLS-обёрткой (Stealth и WStunnel).
- **Нужны ли права администратора?**  
  Обычно нет. Если драйвер TAP/Wintun на Windows требует повышенных прав, запустите программу от имени администратора.

---

## ⚠️ Юридический дисклеймер (Отказ от ответственности)

**Пожалуйста, внимательно ознакомьтесь с данным отказом от ответственности перед использованием программы:**

1. **Независимый проект:** Данное программное обеспечение является **неофициальной, общественной утилитой с открытым исходным кодом**. Оно **НЕ** связано, не одобрено, не спонсируется и не сертифицировано компанией **Windscribe Limited**, её материнской компанией или дочерними структурами.
2. **Предоставление «КАК ЕСТЬ» (AS IS):** Программа предоставляется на условиях «как есть» и «по мере доступности», без каких-либо явных, подразумеваемых или предусмотренных законом гарантий, включая гарантии коммерческой ценности, пригодности для конкретных целей, стабильности или бесперебойной работы.
3. **Ответственность пользователя и принятие рисков:**
   - Использование данного ПО осуществляется исключительно на ваш собственный страх и риск.
   - Пользователь несет единоличную ответственность за соблюдение Условий обслуживания Windscribe, правил оператора связи и законодательства своей юрисдикции.
   - Разработчики, участники и мейнтейнеры проекта **не несут ответственности** за любые блокировки аккаунтов, ограничения провайдеров, расход интернет-трафика, сбои в сети или любой прямой, косвенный, случайный или непредвиденный ущерб, возникший в результате использования данной программы.

---

## 📄 Лицензия

Проект распространяется под свободной лицензией **MIT License** — подробнее см. в файле [LICENSE](../LICENSE).
