# راهنمای مانیتورینگ آمادهٔ استفاده

این پوشه datasource و داشبورد را هنگام راه‌اندازی Grafana خودکار provision می‌کند. نیازی به Import JSON، انتخاب datasource یا ساخت پنل دستی ندارید.

## اجرا

برای اولین اجرا در PowerShell:

```powershell
Copy-Item .env.example .env
docker compose --profile monitoring up --build -d
```

اگر `.env` از قبل دارید، آن را overwrite نکنید؛ متغیرهای Monitoring انتهای `.env.example` را به تنظیمات موجود اضافه کنید و همان فرمان Compose را اجرا کنید. معادل فرمان با Task: `task monitoring-up`.

| مورد | مقدار پیش‌فرض |
| --- | --- |
| Grafana | http://localhost:3001 |
| داشبورد | http://localhost:3001/d/go-api-overview/go-api-overview |
| نام کاربری Grafana | `admin` |
| پسورد محلی Grafana | `change-me-grafana-local-password` |
| Prometheus | http://localhost:9090 |
| وضعیت targetها | http://localhost:9090/targets |
| مسیر متریک API | http://localhost:8000/metrics |

نام کاربری و پسورد از `GRAFANA_ADMIN_USER` و `GRAFANA_ADMIN_PASSWORD` می‌آیند؛ پورت‌ها با `GRAFANA_PORT` و `PROMETHEUS_PORT` قابل تغییرند. Grafana و Prometheus به loopback میزبان متصل‌اند. برای انتشار بیرونی، reverse proxy/TLS و credential مناسب همان محیط را تنظیم کنید. حساب Grafana مستقل از حساب‌های برنامه است.

Grafana پس از سالم‌شدن Prometheus بالا می‌آید. اتصال datasource داخل شبکهٔ Docker به `http://prometheus:9090` است؛ تغییر پورت میزبان نیازی به تغییر آن ندارد. Prometheus با job به نام `go-api` هر ۱۰ ثانیه API را scrape می‌کند. جمع‌آوری متریک خود Prometheus نیز فعال است.

## داشبورد

۲۸ پنل در پنج بخش قرار دارند:

- نمای کلی: وضعیت scrape، درخواست در ثانیه، درصد 5xx، p95، حافظهٔ RSS و uptime.
- HTTP: توزیع status، p50/p95/p99، خطاهای 4xx/5xx، درخواست‌های هم‌زمان و تعداد درخواست در بازهٔ انتخابی.
- مسیرها و ورود: پرترافیک‌ترین/کندترین endpointها، پاسخ‌های endpointهای احراز هویت و محدودسازی 429.
- Go/process: CPU برحسب core، RSS و virtual memory، heap، stack، goroutine، thread، allocation/free، GC و file descriptor.
- جمع‌آوری: مدت scrape، تعداد sample و درصد scrape موفق در بازه.

فیلترهای بالای داشبورد: Job، Instance، HTTP method و HTTP route. فیلتر Job/Instance روی همهٔ پنل‌ها اثر دارد. پنل‌های HTTP عمومی از Method/Route استفاده می‌کنند؛ نمودار اختصاصی auth فقط متد را فیلتر می‌کند و مسیرهای auth خودش را انتخاب می‌کند. In-flight یک gauge سراسری است و Route/Method را تفکیک نمی‌کند.

درخواست‌های `/health`، `/ready`، `/live` و Swagger از آمار ترافیک کاری/latency حذف شده‌اند. `/metrics` خودش شمارش نمی‌شود. پانل In-flight می‌تواند نمونهٔ لحظه‌ای probeها را شامل شود. statusها و routeها از درخواست واقعی می‌آیند؛ route شامل الگوی Gin مثل `/api/v1/users/:id` است، نه شناسهٔ هر کاربر.

رنگ آستانه‌های 5xx و p95 برای جهت‌دهی اولیه است و SLA محصول محسوب نمی‌شود. پنل‌ها از datasource با UID ثابت `prometheus` استفاده می‌کنند. UID داشبورد `go-api-overview` است. پنل‌ها با افزونه‌های داخلی Grafana ساخته شده‌اند و نصب پلاگین اضافی لازم نیست.

## دیدن داده و بررسی اتصال

در اجرای اول، حدود ۳۰ تا ۶۰ ثانیه برای چند scrape و محاسبهٔ rate صبر کنید. بدون ترافیک کاری، پنل‌های HTTP ممکن است No data باشند. حافظه و goroutine باید پس از اولین scrape داده داشته باشند.

برای تولید ترافیک فقط‌خواندنی:

```powershell
python scripts/monitoring_traffic.py --duration 60
```

در Linux در صورت نیاز از `python3` استفاده کنید. اسکریپت GET می‌فرستد و هیچ حساب یا item جدیدی نمی‌سازد. پاسخ‌های 401 برای پروفایل بدون توکن و 404 مسیر ناموجود، نمونه‌های عمدی‌اند و نشانهٔ خرابی سرور نیستند.

برای بررسی datasource، provisioning و تمام PromQLها:

```powershell
$env:GRAFANA_ADMIN_USER='admin'
$env:GRAFANA_ADMIN_PASSWORD='change-me-grafana-local-password'
python scripts/check_monitoring.py
```

این اسکریپت `.env` را خودکار بارگذاری نمی‌کند؛ اگر پسورد را تغییر داده‌اید مقدار واقعی را در env بگذارید. در صورت تغییر پورت:

```powershell
python scripts/check_monitoring.py --grafana-url http://localhost:3005 --prometheus-url http://localhost:9095
```

متغیرهای واقعی Job/Instance در داشبورد از Prometheus خوانده می‌شوند. اگر job API را تغییر دادید، job تازه را از فهرست داشبورد انتخاب و در اسکریپت بررسی `--job NEW_JOB` بدهید.

## نگهداری و تغییرات

| فایل | مسئولیت |
| --- | --- |
| `grafana/provisioning/datasources/prometheus.yml` | اتصال Prometheus با UID ثابت |
| `grafana/provisioning/dashboards/default.yml` | بارگذاری داشبورد در پوشهٔ Go API |
| `grafana/dashboards/go-api-overview.json` | پنل‌ها، PromQL و فیلترها |
| `prometheus/prometheus.yml` | scrape targetها و فاصلهٔ نمونه‌برداری |

داشبورد فایل‌محور و غیرقابل ویرایش مستقیم است. برای تغییر دائمی JSON را ویرایش کنید؛ provider هر ۳۰ ثانیه فایل را بررسی می‌کند. برای تغییر آزمایشی در UI یک کپی با UID تازه بسازید. پس از تغییر datasource provisioning، Grafana را restart کنید؛ پس از تغییر scrape config، Prometheus را restart کنید.

```bash
docker compose --profile monitoring restart grafana prometheus
docker compose --profile monitoring logs --tail=100 grafana prometheus
```

دادهٔ Prometheus و دیتابیس Grafana در volumeهای مجزا نگه‌داری می‌شوند. retention پرومتئوس ۱۵ روز است. `docker compose down` داده‌ها را حفظ می‌کند؛ `down -v` تمام volumeهای همین stack، از جمله دادهٔ برنامه، را حذف می‌کند.

تنظیم پسورد اولیهٔ Grafana فقط هنگام ساخت دیتابیس خالی اعمال می‌شود. برای تغییر پسورد پس از راه‌اندازی، از رابط Grafana یا فرمان زیر استفاده کنید؛ تغییر `.env` به‌تنهایی پسورد ذخیره‌شده را عوض نمی‌کند:

```bash
docker compose exec grafana grafana cli --homepath /usr/share/grafana admin reset-admin-password NEW_PASSWORD
```

پشتیبانی dashboard export/import و provisioning بر اساس مستندات رسمی [Grafana provisioning](https://grafana.com/docs/grafana/latest/administration/provisioning/) است.

## معنای داده‌ها و حدود آن‌ها

- UP در داشبورد یعنی Prometheus توانسته `/metrics` را scrape کند؛ سلامت PostgreSQL/Redis را تأیید نمی‌کند. آمادگی برنامه را از `/ready` بررسی کنید.
- RSS/CPU مربوط به پردازش Go هستند؛ مصرف کل node یا container نیستند. متریک عمیق PostgreSQL/Redis، exporter زیرساخت و log aggregation اضافه نشده است.
- p95 از histogram bucket تخمین زده می‌شود؛ latency دقیق تک‌درخواست نیست. برای endpoint بدون درخواست ممکن است مقدار ناموجود/NaN باشد.
- 4xx شامل درخواست نامعتبر یا بدون توکن است و جدا از 5xx نشان داده می‌شود. نبود سری 5xx در حضور ترافیک، صفر نمایش داده می‌شود؛ نبود target با عدد سلامت ساختگی پنهان نمی‌شود.
- CPU برحسب تعداد core مصرفی است؛ `1` تقریباً یعنی مصرف کامل یک core.
- درصد scrape موفق، دسترس‌پذیری جمع‌آوری در بازه است؛ با SLA کاربر یا درصد پاسخ 2xx یکی نیست.
- file descriptor روی برخی سیستم‌عامل‌ها در دسترس نیست. این داشبورد برای اجرای Linux/Docker آماده شده است.
- ارسال اعلان، Alertmanager و rule هشدار در این تغییر اضافه نشده‌اند.
