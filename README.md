### HostPulse Legacy Windows Hardware Agent (Win 7 / Server 2008 R2) 📊

### Choose language / Выберите язык / Тілді таңдаңыз

* 🇷🇺 [Русский](#-русский)
* 🇬🇧 [English](#-english)
* 🇰🇿 [Қазақша](#-қазақша)

---

### 🇷🇺 Русский

Специализированная сборка низкоуровневого аппаратного агента **HostPulse** для старых версий операционных систем (**Windows 7 SP1 / Windows Server 2008 R2 SP1**). Скомпилирована на **Go 1.20.14** с адаптированными вызовами Win32 API и PowerShell 2.0 для стабильной работы на ядре NT 6.1 (без ошибок доступа к памяти `0xc0000005`, возникающих на свежих версиях Go). Предназначена для выявления скрытых аппаратных дефектов на кассовых и бэк-офисных серверах автоматизации (iiko, 1С) до того, как они приведут к критическому сбою бизнес-логики. Работает в фоне как полноценная системная служба.

### ✨ Особенности

* 🕰 **Совместимость с Legacy Windows**: собран на Go 1.20.14 с поддержкой устаревших пространств имён WMI (`Win32_DiskDrive`) и PowerShell 2.0 без зависимости от современных модулей CIM.
* 🦾 **Глубокий аппаратный анализ**: агент не просто считывает загрузку системы, а опрашивает контроллеры дисков, банки оперативной памяти, датчики температур и линии питания.
* 📦 **Автономность и инкапсуляция**: все необходимые бинарные зависимости (`smartctl.exe`, `OpenHardwareMonitorLib.dll`) вшиты напрямую в тело Go-агента через директиву `//go:embed`.
* 🛡 **Отказоустойчивость**: методы сбора имеют дублирующие ветки (WMI, прямой реестр Windows, утилиты SMART), гарантируя стабильную работу как на голом железе (Bare Metal), так и в виртуальных машинах.
* 🔒 **Безопасный скрытый режим**: скомпилирован с флагами отсечения консольного окна (`-H=windowsgui`), работает полностью незаметно для конечного пользователя системы.

### 📊 Собираемые аппаратные метрики

Агент разделяет сбор данных на быстрые и медленные циклы для минимизации нагрузки на хост-машину:

1. **Мониторинг процессора (каждые 5 секунд)**:
   * Поядерный съем реальной температуры в градусах Цельсия (°C).
   * Автоматический расчет и кэширование пикового нагрева для триггеров защиты от перегрева.
2. **Паспорт и здоровье дисков (каждые 5 минут)**:
   * Извлечение SMART-атрибутов: переназначенные сектора (`Reallocated Sectors`), нестабильные сектора (`Bad Sectors Pending`), ошибки кабеля (`CRC Errors`).
   * Полная инвентаризация: серийный номер накопителя (`serial_number`) и версия заводской прошивки (`firmware_version`) для быстрой замены сбойного диска в стойке.
3. **Паспорт оперативной памяти (каждые 5 минут)**:
   * Покомпонентная структура слотов материнской платы (`DIMM 0`, `DIMM 1`).
   * Фиксация производителя чипов и частоты работы шины в МГц.
4. **Резервирование электропитания (каждые 5 минут)**:
   * Опрос статуса активности блоков питания (`DeviceID`).
   * Мгновенный алерт при потере фазы, отключении кабеля или аварии одного из БП в резервированной цепи.
5. **Физическая сеть и линки (каждые 5 минут)**:
   * Контроль физической скорости адаптеров (`speed_mbps`) с отсечением виртуальных VPN-хвостов.
   * Фиксация деградации сети (например, если гигабитный порт из-за поврежденного кабеля зажался в аварийные 100 Mbps).
6. **Статический паспорт инвентаризации (1 раз при старте)**:
   * Модель CPU, объем RAM, модель материнской платы и точная сборка операционной системы через вызов ядра.

### 🛠 Требования и быстрый запуск

Агент разворачивается в систему автоматически с помощью PowerShell скрипта инсталляции HostPulse (`install.ps1`).

* **Поддерживаемые ОС**: Windows 7 SP1 / Windows Server 2008 R2 SP1 (x64) и новее.
* **Зависимости ОС**: установленный **.NET Framework 4.0** или выше (рекомендуется **.NET Framework 4.8**) для работы драйвера температурных датчиков.
* **Права запуска**: строго от имени **Администратора** операционной системы (необходимо для регистрации службы и загрузки драйвера мониторинга чипсета в ядро Windows).

### ⚙️ Переменные окружения

* `HOSTPULSE_HARDWARE_URL` — Целевой API эндпоинт вашей CRM для приема аппаратных JSON-пакетов со слэшем на конце (например, `https://hostpulse.link`).
* `HOSTPULSE_TOKEN` — Уникальный мастер-токен авторизации сервера, сгенерированный в панели управления CRM.
* `HOSTPULSE_LOGS_ENABLE` — Включение или отключение записи локального лог-файла `agent_hardware.log` (`true` / `false`).

---

### 🇬🇧 English

A dedicated legacy build of the **HostPulse** low-level hardware telemetry agent designed for older Windows operating systems (**Windows 7 SP1 / Windows Server 2008 R2 SP1**). Compiled with **Go 1.20.14** using adapted Win32 API and PowerShell 2.0 routines to ensure stable execution on the NT 6.1 kernel (avoiding `0xc0000005` access violation crashes introduced in Go 1.21+). Built to detect hidden hardware degradation on POS and back-office automation servers (such as iiko and 1C) before it results in critical business downtime. Runs seamlessly as a background system service.

### ✨ Features

* 🕰 **Legacy Windows Compatibility**: Built with Go 1.20.14 using classic WMI namespaces (`Win32_DiskDrive`) and PowerShell 2.0-compatible scripts without relying on modern CIM modules.
* 🦾 **Deep Hardware Inspection**: Beyond surface-level OS statistics, the agent queries storage controllers, RAM banks, thermal sensors, and power lines.
* 📦 **Self-Contained Architecture**: Core dependencies (`smartctl.exe`, `OpenHardwareMonitorLib.dll`) are natively compiled inside the Go binary via `//go:embed`.
* 🛡 **Fault-Tolerant Fallbacks**: Telemetry routines use multi-layered extraction paths (WMI, direct Windows Registry access, SMART utilities), ensuring stable operation across both Bare Metal hardware and hypervisor environments.
* 🔒 **Stealth Background Execution**: Built with strict GUI-suppression flags (`-H=windowsgui`) to remain completely invisible to the end-user.

### 📊 Collected Hardware Metrics

Telemetry collection is split into high-frequency and low-frequency pollers to ensure near-zero overhead:

1. **CPU Telemetry (Every 5 seconds)**:
   * Per-core temperature reading in Celsius (°C).
   * Real-time calculation of peak thermal layout to trigger critical overheat alert sequences.
2. **Storage SMART & Inventory (Every 5 minutes)**:
   * Extraction of raw SMART attributes: `Reallocated Sectors`, `Bad Sectors Pending`, and interface `CRC Errors`.
   * Complete inventory profile: drive `serial_number` and factory `firmware_version` to pinpoint the exact failing physical drive in the server rack.
3. **RAM Layout (Every 5 minutes)**:
   * Motherboard memory bank slot mapping (`DIMM 0`, `DIMM 1`).
   * Logging of chip manufacturer and bus clock speed (MHz).
4. **Power Supply Redundancy (Every 5 minutes)**:
   * Health and availability tracking of power units (`DeviceID`).
   * Real-time alerting upon cable disconnection, power line drops, or single PSU failures within a redundant circuit.
5. **Network Interface Link Speed (Every 5 minutes)**:
   * Hard-coded validation of physical link speed (`speed_mbps`) with clean extraction of virtual VPN/TAP adapters.
   * Trapping of link degradation states (e.g., a gigabit interface dropping to 100 Mbps due to a crimping fault or broken RJ-45 latch).
6. **Static Inventory Passport (Once at startup)**:
   * Core CPU model, total RAM, motherboard model, and Windows OS build specification.

### 🛠 Requirements & Quick Start

The executable is deployed autonomously via the HostPulse PowerShell installation script (`install.ps1`).

* **Supported OS**: Windows 7 SP1 / Windows Server 2008 R2 SP1 (x64) and later.
* **OS Prerequisites**: **.NET Framework 4.0** or higher (**.NET Framework 4.8** recommended) is required for the hardware thermal sensor driver.
* **Execution requirement**: Must be executed strictly **As Administrator** to allow the agent to register the Windows service and load ring-0 kernel drivers for chipset communication.

### ⚙️ Environment Variables

* `HOSTPULSE_HARDWARE_URL` — Target API endpoint of your CRM platform with a trailing slash (e.g., `https://hostpulse.link`).
* `HOSTPULSE_TOKEN` — Unique UUID authorization token linked to the server asset inside the CRM.
* `HOSTPULSE_LOGS_ENABLE` — Enables or disables local `agent_hardware.log` file output (`true` / `false`).

---

### 🇰🇿 Қазақша

Ескі операциялық жүйелерге (**Windows 7 SP1 / Windows Server 2008 R2 SP1**) арналған **HostPulse** төмен деңгейлі аппараттық агентінің арнайы нұсқасы. NT 6.1 ядросында тұрақты жұмыс істеуі үшін (жаңа Go нұсқаларында кездесетін `0xc0000005` жадқа қол жеткізу қателерінсіз) бейімделген Win32 API және PowerShell 2.0 шақыруларымен **Go 1.20.14** нұсқасында құрастырылған. Автоматтандыру серверлеріндегі (iiko нүктелері, 1С бэк-офистері) жабдықтың жасырын ақауларын олар бизнес-логиканың критикалық тоқтауына әкеп соқтырғанға дейін анықтауға арналған. Фондық режимде толыққанды жүйелік қызмет ретінде жұмыс істейді.

### ✨ Ерекшеліктері

* 🕰 **Legacy Windows үйлесімділігі**: заманауи CIM модульдеріне тәуелділіксіз, классикалық WMI (`Win32_DiskDrive`) және PowerShell 2.0 қолдауымен Go 1.20.14 негізінде жиналған.
* 🦾 **Терең аппараттық талдау**: агент тек жүйенің жүктелуін оқып қоймайды, сонымен қатар диск контроллерлерін, жедел жад слоттарын, температура датчиктерін және қуат беру желілерін тексереді.
* 📦 **Автономдылық және инкапсуляция**: барлық қажетті бинарлық тәуелділіктер (`smartctl.exe`, `OpenHardwareMonitorLib.dll`) `//go:embed` директивасы арқылы тікелей Go агентінің денесіне енгізілген.
* 🛡 **Ақауларға төзімділік**: мәліметтерді жинау әдістерінің дублирленген тармақтары (WMI, тікелей Windows тізілімі, SMART утилиталары) физикалық серверлерде де, виртуалды машиналарда да тұрақты жұмысты қамтамасыз етеді.
* 🔒 **Қауіпсіз жасырын режим**: консоль терезесін өшіру жалаушаларымен (`-H=windowsgui`) құрастырылған, жүйе пайдаланушысына мүлдем байқалмай жұмыс істейді.

### 📊 Жиналатын аппараттық метрикалар

Хост-машинаға жүктемені азайту үшін деректерді жинау жылдам және баяу циклдерге бөлінген:

