# Go API Boilerplate

یک بیس مستقل از حوزهٔ کسب‌وکار، شامل احراز هویت (`auth`)، کاربران (`user` با مسیر `/users`) و CRUD نمونهٔ `item`. سیستم نقش، مجوز و منبع دسترسی ندارد. حساب اولیهٔ اختیاری با نام admin، دسترسی ویژه‌ای ندارد. مسیرهای کاربران نیازمند ورود هستند و تمام حساب‌های فعالِ واردشده به CRUD کاربران دسترسی یکسان دارند. item نمونهٔ عمومی و مستقل باقی مانده است.

## اجرای سریع با Docker

نیازمندی: Docker و Docker Compose با پشتیبانی از `service_completed_successfully`.

در PowerShell:

```powershell
Copy-Item .env.example .env
docker compose up --build -d
docker compose ps -a
docker compose logs --tail=100 api migrate
```

در Linux/macOS:

```bash
cp .env.example .env
docker compose up --build -d
```

PostgreSQL، Redis و RustFS ابتدا سالم می‌شوند، سپس سرویس یک‌بارمصرف `migrate` جدول‌ها را ایجاد می‌کند و API بالا می‌آید. خروج موفق `migrate` با کد صفر طبیعی است. اجرای مجدد migration اعمال‌شده تغییری ایجاد نمی‌کند. برای تغییر بعدی schema، migration تازه بسازید و `docker compose run --rm migrate` را اجرا کنید؛ در استقرار واقعی قبل از نسخهٔ وابسته به schema جدید انجام شود.

| کاربرد | نشانی |
| --- | --- |
| Swagger UI | http://localhost:8000/swagger/index.html |
| Swagger JSON | http://localhost:8000/swagger/doc.json |
| فهرست نمونه | http://localhost:8000/api/v1/items |
| سلامت وابستگی‌ها | http://localhost:8000/health |
| آمادگی | http://localhost:8000/ready |
| زنده‌بودن پردازش | http://localhost:8000/live |
| Metrics | http://localhost:8000/metrics |
| Redis Insight | http://localhost:5540 |
| pgAdmin | http://localhost:5050 |
| RustFS console | http://localhost:9001 |
| Grafana — با profile monitoring | http://localhost:3001 |
| Prometheus — با profile monitoring | http://localhost:9090 |

در حالت `APP_ENV=production` مسیر Swagger ثبت نمی‌شود. Docker به‌صورت پیش‌فرض فقط روی loopback میزبان منتشر می‌شود. برای دسترسی بیرونی از reverse proxy و TLS محصول استفاده کنید. دسترسی عمومی به metrics و health را در همان لایه محدود کنید.

پورت‌های میزبان PostgreSQL و Redis به‌ترتیب `55432` و `56379` هستند؛ پورت داخلی آن‌ها `5432` و `6379` باقی می‌ماند. در صورت اشغال‌بودن پورت میزبان، `POSTGRES_HOST_PORT` یا `REDIS_HOST_PORT` را در `.env` تغییر دهید. مقدار نمونهٔ پسورد صرفاً برای اجرای توسعه است.

برای اجرای مانیتورینگ آمادهٔ استفاده با Grafana و Prometheus:

```bash
docker compose --profile monitoring up --build -d
```

Grafana روی `http://localhost:3001` با نام کاربری `admin` و پسورد محلی `change-me-grafana-local-password` در دسترس است. datasource و داشبورد ۲۸ پنلی به‌صورت خودکار آماده می‌شوند. متغیرهای `GRAFANA_ADMIN_USER`، `GRAFANA_ADMIN_PASSWORD` و پورت‌ها در `.env.example` هستند. [راهنمای کامل Grafana](grafana/README.fa.md) شامل ورود، پنل‌ها، تولید ترافیک، بررسی اتصال و نگهداری است.

برای توقف بدون حذف داده:

```bash
docker compose down
```

گزینهٔ `-v` داده‌های volumeها را حذف می‌کند؛ در دستور معمول توقف استفاده نشده است.

## نمونهٔ CRUD

| Method | Endpoint | عملکرد |
| --- | --- | --- |
| POST | `/api/v1/items` | ایجاد؛ پاسخ 201 |
| GET | `/api/v1/items` | فهرست با pagination/search/sort/filter |
| GET | `/api/v1/items/{id}` | دریافت یک رکورد |
| PATCH | `/api/v1/items/{id}` | ویرایش فیلدهای ارسال‌شده |
| DELETE | `/api/v1/items/{id}` | حذف نرم؛ پاسخ 200 با envelope |

Payload ایجاد:

```json
{"name":"Sample item","description":"My first resource","active":true}
```

نمونهٔ PowerShell:

```powershell
$base = 'http://localhost:8000/api/v1/items'
$created = Invoke-RestMethod -Method Post -Uri $base -ContentType 'application/json' -Body '{"name":"Sample item","description":"First record"}'
$id = $created.data.id
Invoke-RestMethod -Uri "$base/$id"
Invoke-RestMethod -Method Patch -Uri "$base/$id" -ContentType 'application/json' -Body '{"active":false,"description":""}'
Invoke-RestMethod -Uri "${base}?active=false&sort_by=name&sort_dir=asc&page=1&limit=20"
Invoke-RestMethod -Method Delete -Uri "$base/$id"
```

نمونهٔ curl:

```bash
curl -X POST http://localhost:8000/api/v1/items \
  -H 'Content-Type: application/json' \
  -d '{"name":"Sample item","description":"First record"}'
curl 'http://localhost:8000/api/v1/items?search=Sample&active=true&sort_by=name&sort_dir=asc&page=1&limit=20'
```

رفتارهای نمونه:

- `name`: پس از trim بین ۱ تا ۱۰۰ کاراکتر؛ بین رکوردهای حذف‌نشده بدون حساسیت به حروف کوچک/بزرگ یکتا است. مبنای تبدیل حروف، collation دیتابیس است.
- `description`: حداکثر ۲۰۰۰ کاراکتر؛ رشتهٔ خالی معتبر است.
- `active`: پیش‌فرض ایجاد `true`؛ مقدار `false` در PATCH حفظ می‌شود.
- در PATCH فیلد حذف‌شده یا `null` بدون تغییر می‌ماند. درخواست بدون هیچ فیلد قابل‌تغییر، از جمله `{}`، رد می‌شود. این مدل ستون nullable ندارد.
- نام تکراری: 409؛ ورودی نامعتبر: 400؛ بدنهٔ بیش‌ازحد: 413؛ شناسهٔ UUID نامعتبر یا رکورد حذف‌شده/ناموجود: 404.
- بدنه باید دقیقاً یک JSON object باشد؛ فیلد ناشناخته و JSON اضافی رد می‌شود.
- جست‌وجو روی نام و توضیحات است؛ `%` و `_` در جست‌وجو معنای wildcard در PostgreSQL دارند.
- فیلتر `active` اختیاری است. مرتب‌سازی فقط با `created_at` و `name` انجام می‌شود؛ پیش‌فرض `created_at desc` است. نام ستون نامعتبر به پیش‌فرض برمی‌گردد.
- صفحهٔ پیش‌فرض ۱، اندازهٔ پیش‌فرض ۲۰، حداکثر اندازه ۱۰۰ است. صفحه‌های بسیار بزرگ برای جلوگیری از overflow آفست SQL محدود می‌شوند.
- پس از حذف نرم، رکورد در دیتابیس باقی می‌ماند و نام آن قابل استفادهٔ دوباره است.

پاسخ استاندارد:

```json
{
  "success": true,
  "message": "success",
  "data": {
    "items": [],
    "meta": {
      "page": 1,
      "limit": 20,
      "total": 0,
      "total_pages": 0,
      "has_next": false,
      "has_previous": false
    }
  },
  "errors": null
}
```

## احراز هویت و کاربران

| Method | مسیر | دسترسی |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | عمومی؛ ایجاد حساب |
| POST | `/api/v1/auth/login` | عمومی؛ access و refresh token |
| POST | `/api/v1/auth/refresh` | refresh token در JSON |
| POST | `/api/v1/auth/logout` | Bearer و refresh token همان کاربر |
| POST | `/api/v1/auth/logout-all` | Bearer |
| GET | `/api/v1/me` | Bearer؛ پروفایل حساب فعلی |
| POST / GET | `/api/v1/users` | ورود با حساب فعال |
| GET / PATCH / DELETE | `/api/v1/users/{id}` | ورود با حساب فعال |

هیچ تمایزی بین کاربران عادی و مدیر وجود ندارد. هر حساب فعال واردشده می‌تواند کاربران را فهرست، ایجاد، دریافت، ویرایش یا حذف کند. ownership یا سیاست دسترسی جداگانه روی CRUD کاربران اعمال نشده است. مسیرهای قدیمی اطلاعات دسترسی و فهرست مدیریتی حذف شده‌اند.

نمونهٔ ثبت‌نام و ورود در PowerShell:

```powershell
$base = 'http://localhost:8000/api/v1'
$payload = '{"name":"Example User","email":"user@example.com","password":"Example-Password-123!"}'
Invoke-RestMethod -Method Post -Uri "$base/auth/register" -ContentType 'application/json' -Body $payload
$login = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType 'application/json' -Body '{"email":"user@example.com","password":"Example-Password-123!"}'
$headers = @{ Authorization = "Bearer $($login.data.access_token)" }
Invoke-RestMethod -Uri "$base/me" -Headers $headers
Invoke-RestMethod -Uri "$base/users" -Headers $headers
$refresh = @{ refresh_token = $login.data.refresh_token } | ConvertTo-Json
$rotated = Invoke-RestMethod -Method Post -Uri "$base/auth/refresh" -ContentType 'application/json' -Body $refresh
```

در Swagger روی Authorize بزنید و `Bearer ACCESS_TOKEN` را وارد کنید.

- پسورد بین ۱۲ تا ۱۲۸ کاراکتر است و hash آن با Argon2id ذخیره می‌شود؛ در پاسخ‌ها برنمی‌گردد.
- ایمیل در ثبت‌نام و CRUD کاربران trim/lowercase می‌شود و در دیتابیس UNIQUE است. نام نمایشی می‌تواند تکراری باشد.
- ایمیل حساب حذف‌شده برای حفظ هویت رزرو می‌ماند.
- POST کاربران شامل name/email/password است؛ PATCH فقط name/email را تغییر می‌دهد. فیلد ناشناخته رد می‌شود.
- JWT دارای issuer/audience/expiry است و به‌صورت پیش‌فرض ۱۰ دقیقه اعتبار دارد. درخواست محافظت‌شده فعال‌بودن حساب را از PostgreSQL هم بررسی می‌کند.
- refresh opaque است و فقط hash آن ذخیره می‌شود. هر توکن یک‌بارمصرف و عمر مطلق خانواده به‌صورت پیش‌فرض ۳۰ روز است. استفادهٔ مجدد، کل خانواده را باطل می‌کند.
- refreshهای یک کلاینت را serialize کنید؛ درخواست هم‌زمان با یک refresh token باعث reuse detection می‌شود.
- logout خانوادهٔ همان refresh و logout-all تمام خانواده‌های کاربر را باطل می‌کند. access token حساب فعال تا انقضای کوتاه خود معتبر می‌ماند.
- حذف کاربر، refreshهای او را در همان تراکنش باطل می‌کند. access token حساب حذف‌شده نیز در درخواست بعدی رد می‌شود، حتی با profile cache گرم.
- تغییر ایمیل refreshهای فعلی را باطل می‌کند؛ access token حساب فعال تا انقضای خودش معتبر می‌ماند.
- محدودسازی IP/ایمیل و قفل موقت ورود با Redis برقرار است؛ خرابی Redis این لایه‌ها را fail-open می‌کند. profile cache فقط اطلاعات عمومی حساب را نگه می‌دارد.
- بازیابی/تغییر پسورد، تأیید ایمیل، MFA و tenancy پیاده نشده‌اند.

## ارتقا از ZIP قبلی

migrationهای قبلی تغییر نکرده‌اند. migration شمارهٔ ۳ جدول‌های سیستم دسترسی قبلی را حذف می‌کند و حساب‌ها، پسوردها، توکن‌ها و itemها را نگه می‌دارد. نصب تازه نیز با اجرای هر سه migration به schema بدون سیستم دسترسی می‌رسد.

```bash
docker compose build api
docker compose run --rm migrate
docker compose up -d api
```

داده‌های انتساب نقش و مجوز با این migration حذف می‌شوند؛ down فقط ساختار قبلی را بازسازی می‌کند و داده‌های حذف‌شده را برنمی‌گرداند. نام جدول‌های قبلی صرفاً در migrationهای تاریخی و حذف/برگردانی آن‌ها باقی مانده است. هیچ کد اجرایی، query، مدل SQLC یا API فعال برای آن‌ها وجود ندارد.

متغیرهای JWT/AUTH نسخهٔ قبل همچنان لازم‌اند. اگر از نسخهٔ فاقد احراز هویت ارتقا می‌دهید، مقادیر تازهٔ `.env.example` را هم به `.env` اضافه کنید؛ JWT_SECRET حداقل ۳۲ کاراکتر باشد و برای هر محیط مقدار تصادفی مستقل داشته باشد.

## ساختار و افزودن ماژول

| مسیر | مسئولیت |
| --- | --- |
| `cmd/api` | اجرای برنامه و shutdown |
| `internal/app` | ساخت و اتصال dependencyها، router و server |
| `internal/modules/item` | نمونهٔ مستقل CRUD برای ماژول‌های جدید |
| `internal/modules/auth` | ثبت‌نام، ورود، JWT، refresh، خروج و پروفایل |
| `internal/modules/user` | CRUD کاربران و ابطال نشست‌ها |
| `internal/platform` | config، database، Redis، middleware، health، HTTP binding و metrics |
| `pkg` | خطا، پاسخ، validation، pagination و logger مشترک |
| `migrations` | schema؛ فایل‌های up/down جفت‌شده |
| `sql/queries` | SQL منبع SQLC |
| `internal/platform/database/sqlc` | کد تولیدشده؛ دستی ویرایش نشود |
| `docs` | Swagger تولیدشده؛ دستی ویرایش نشود |
| `scripts` | تغییر نام module برای شروع پروژه |

مسیر فراخوانی: Route → Handler → Service → Repository → SQLC.

Handler فقط ورودی HTTP را می‌خواند، service را صدا می‌زند و پاسخ می‌سازد. Service اعتبارسنجی، مقدارهای پیش‌فرض و ترجمهٔ خطا را انجام می‌دهد. Repository خطای pgx را به sentinel ماژول تبدیل می‌کند. یکتایی در دیتابیس تضمین شده است؛ پیش‌بررسی وجود نام جای constraint را نمی‌گیرد.

برای ماژول جدید:

1. پوشهٔ `item` را کپی و نام‌ها و DTOها را متناسب با feature عوض کنید.
2. migration جدید و SQL query همان ماژول را اضافه کنید.
3. `task sqlc` را اجرا و repository/mapper را به مدل جدید وصل کنید.
4. repository، service و handler را در `internal/app/container.go` بسازید و routeها را ثبت کنید.
5. annotationها را اصلاح و `task swagger` را اجرا کنید.
6. تست use case، خطا و repository را متناسب با feature بنویسید.
7. اگر نمونه دیگر لازم نیست، ماژول و wiring و SQL آن را حذف کنید. migration اولیه را فقط پیش از ایجاد اولین دیتابیس واقعی بازنویسی کنید.

برای عملیات چندمرحله‌ای، `App.TxManager.WithinTx` را در service استفاده کنید. context همان callback باید به تمام repositoryها داده شود؛ `database.Executor` آن‌ها را به تراکنش متصل می‌کند. تراکنش تو‌در‌تو به تراکنش فعلی می‌پیوندد و savepoint مستقل ایجاد نمی‌کند. CRUD تک‌دستوری نمونه به تراکنش اضافه نیاز ندارد.

## شروع پروژهٔ جدید

پس از کپی قالب و پیش از شروع توسعه:

```bash
python3 scripts/rename_module.py github.com/your-org/your-project
go mod tidy
task sqlc
task swagger
go test ./...
```

در ویندوز در صورت نیاز به‌جای `python3` از `python` استفاده کنید. `APP_NAME`، `POSTGRES_DB` و در صورت نیاز نام Compose را برای هر پروژه تنظیم کنید. ابزار تغییر نام فایل‌های Go و `go.mod` را اصلاح می‌کند؛ `.env` را تغییر نمی‌دهد.

## اجرای محلی بدون Docker برای API

Go 1.27 یا بالاتر لازم است. Go Task اختیاری است؛ تمام فرمان‌های واقعی در `Taskfile.yml` مشخص‌اند. نسخهٔ ابزارهای تولید کد pin شده‌اند.

ابتدا PostgreSQL و Redis را بالا بیاورید:

```bash
docker compose up -d postgres redis rustfs
docker compose run --rm migrate
```

API محلی از `.env` استفاده می‌کند؛ برای اتصال به سرویس‌های Compose مقدارها را به این صورت تنظیم کنید:

```dotenv
POSTGRES_HOST=localhost
POSTGRES_PORT=55432
REDIS_ADDR=localhost:56379
```

سپس:

```bash
go run ./cmd/api
```

برای migration مستقیم خارج از Compose، `DB_URL` را روی URL دیتابیس مقصد بگذارید و `task migrate-up` بزنید. حروف ویژه در user/passwordِ URL باید URL-encode شوند. سرویس migration در Compose از متغیرهای مجزای `PGUSER`، `PGPASSWORD` و `PGDATABASE` استفاده می‌کند.

## فایل‌ها و RustFS

ماژول `file` مدیریت فایل خصوصی هر کاربر را فراهم می‌کند: آپلود multipart، فهرست، metadata، تغییر نام/توضیح، دانلود و حذف. فایل در RustFS و metadata و سهمیه در PostgreSQL ذخیره می‌شود. مالکیت در همهٔ عملیات فایل بررسی می‌شود؛ این ماژول کنترل نقش/مجوز اضافه نمی‌کند.

RustFS همراه Compose اصلی بالا می‌آید. کنسول روی `http://localhost:9001` است و bucket اختصاصی توسط API آماده می‌شود. به‌صورت پیش‌فرض سقف هر فایل ۱۰ MiB و سهمیهٔ هر کاربر ۱۰۰ MiB است. [راهنمای کامل فایل‌ها](docs/files/README.fa.md) شامل credential محلی، APIها، مثال PowerShell/curl، تنظیمات، worker پاک‌سازی و ارتقاست.

## پروفایلینگ pprof

pprof اختیاری و به‌صورت پیش‌فرض خاموش است. برای اجرای Docker با پورت تشخیصی محلی:

```bash
docker compose -f docker-compose.yml -f docker-compose.pprof.yml up --build -d
```

فهرست: `http://127.0.0.1:6060/debug/pprof/`. برای اجرای محلی از `task pprof-run` یا تنظیم `PPROF_ENABLED=true` استفاده کنید. CPU، heap، allocation، goroutine، block، mutex و runtime trace پشتیبانی می‌شوند. [راهنمای کامل pprof](docs/profiling/README.fa.md) شامل دستورهای PowerShell، Go tools، samplerها و خاموش‌کردن است.

## تست و کنترل کیفیت

```bash
go test ./...
go vet ./...
go test -race ./...
go build -buildvcs=false -o bin/api ./cmd/api
```

تست‌های PostgreSQL و Redis بدون متغیرهای زیر skip می‌شوند؛ تست یکپارچهٔ فایل علاوه بر آن‌ها به TEST_S3_ENDPOINT و TEST_S3_ACCESS_KEY و TEST_S3_SECRET_KEY هم نیاز دارد. موفقیت تست‌های واحد به‌تنهایی به معنای اجرای تست‌های یکپارچه نیست.

Linux/macOS:

```bash
export TEST_DATABASE_URL='postgres://postgres:local-development-only@localhost:55432/go_api?sslmode=disable'
export TEST_REDIS_ADDR='localhost:56379'
export TEST_S3_ENDPOINT='http://localhost:9000'
export TEST_S3_ACCESS_KEY='local-rustfs-access'
export TEST_S3_SECRET_KEY='local-rustfs-secret-change-this-32chars'
go test -race -count=1 ./...
```

PowerShell:

```powershell
$env:TEST_DATABASE_URL='postgres://postgres:local-development-only@localhost:55432/go_api?sslmode=disable'
$env:TEST_REDIS_ADDR='localhost:56379'
$env:TEST_S3_ENDPOINT='http://localhost:9000'
$env:TEST_S3_ACCESS_KEY='local-rustfs-access'
$env:TEST_S3_SECRET_KEY='local-rustfs-secret-change-this-32chars'
go test -race -count=1 ./...
```

از سرویس تست استفاده کنید. تست دیتابیس schema تصادفی می‌سازد و فقط همان schema را پس از پایان حذف می‌کند؛ کاربر تست باید مجوز CREATE SCHEMA داشته باشد. تست Redis فقط کلید اختصاصی خود را می‌سازد/حذف می‌کند. تست race نیازمند toolchain مناسب CGO/C compiler است؛ در ویندوز می‌توانید آن را در Linux/CI اجرا کنید.

CI نمونه در `.github/workflows/ci.yml` سرویس‌های PostgreSQL، Redis و RustFS را ایجاد می‌کند و تست، vet، build و به‌روز بودن خروجی generatorها را بررسی می‌کند.

## رفتارهای زیرساختی

- مهلت درخواست cooperative است: context به PostgreSQL و Redis منتقل می‌شود. handler در goroutine دوم اجرا نمی‌شود. عملیات CPU یا کتابخانه‌ای که cancellation را رعایت نکند، با این middleware به‌زور متوقف نمی‌شود.
- محدودیت درخواست با شمارنده و انقضای اتمیک Redis اعمال می‌شود؛ پاسخ 429 دارای `Retry-After` عددی است. هنگام اختلال Redis، limiter درخواست را عبور می‌دهد. readiness به اختلال Redis حساس است.
- مسیرهای health و metrics از limiter عمومی مستثنا هستند.
- forwarded IPها به‌صورت پیش‌فرض trusted نیستند. پشت proxy، فقط CIDRهای واقعی proxy را در router تنظیم کنید؛ اعتماد سراسری به headerهای کاربر مناسب نیست.
- `CORS_ALLOWED_ORIGINS` باید origin دقیق مثل `http://localhost:3000` باشد. برای frontend روی origin متفاوت، همین فهرست مجوز درخواست ناامن در CrossOriginProtection را هم تنظیم می‌کند. wildcard CORS مجوز blanket برای CSRF نمی‌دهد.
- لاگ درخواست شامل query string و body نیست. خطاهای داخلی همراه request ID در لاگ ثبت می‌شوند و متن دیتابیس به پاسخ عمومی نمی‌رود.
- فهرست، count و query داده را جداگانه می‌خواند؛ در نوشتن هم‌زمان ممکن است total و صفحه متعلق به snapshot یکسان نباشند. برای نیاز به snapshot دقیق، use case را با isolation مناسب طراحی کنید.
- جست‌وجوی substring و offset برای نمونهٔ عمومی‌اند؛ برای دادهٔ حجیم، بر اساس نیاز محصول سراغ index جست‌وجو و cursor pagination بروید.

گزارش بررسی نسخهٔ ارسالی و شواهد اعتبارسنجی در `REVIEW.fa.md` آمده است.

## اصلاحات پایداری و استفاده در پروژه‌های مختلف

جزئیات این به‌روزرسانی در `FIXES.fa.md` آمده است. برای پروژهٔ موجود، فایل `.env` و رمزهای فعلی را نگه دارید؛ متغیرهای جدید پیش‌فرض دارند. برای فعال‌کردن تنظیم خاص، همان متغیر را از جدول زیر به `.env` اضافه کنید.

| تنظیم | پیش‌فرض | کاربرد |
| --- | --- | --- |
| `FILES_UPLOAD_TIMEOUT` | `2m` | مهلت کل درخواست آپلود؛ مستقل از timeout کوتاه JSON |
| `FILES_DOWNLOAD_TIMEOUT` | `5m` | مهلت کل درخواست دانلود و انتقال بدنه |
| `HTTP_READ_HEADER_TIMEOUT` | `5s` | محدودیت زمان خواندن header |
| `REDIS_KEY_PREFIX` | از `APP_NAME:APP_ENV` ساخته می‌شود | جداسازی تمام کلیدهای Redis در DB مشترک |
| `HTTP_TRUSTED_PROXIES` | خالی | فقط IP/CIDR واقعی reverse proxy؛ اعتماد سراسری پذیرفته نمی‌شود |
| `CORS_EXPOSED_HEADERS` | Retry-After، شناسه‌های درخواست، Content-Disposition و WWW-Authenticate | قابل خواندن شدن هدرهای پاسخ در fetch از origin مجاز |
| `FILES_DELETED_USER_RETENTION` | `0s` | نگهداری فایل حساب حذف‌شده؛ مقدار مثبت مثل `168h` پاک‌سازی پس از آن مهلت را فعال می‌کند |
| `COMPOSE_PROJECT_NAME` | `go-api-boilerplate` | نام مستقل شبکه‌ها، کانتینرها و volumeهای هر پروژه |

برای ساخت یک پروژهٔ جدید، `COMPOSE_PROJECT_NAME`، `APP_NAME`، نام دیتابیس، bucket، پورت‌ها، JWT secret/issuer/audience و credentialهای سرویس‌ها را برای همان پروژه/محیط تنظیم کنید. تغییر نام Compose روی استقرار موجود، volumeهای با نام جدید می‌سازد؛ برای ارتقا، نام فعلی را نگه دارید. namespace Redis را در همهٔ replicaهای یک پروژه یکسان و بین پروژه‌ها/محیط‌ها متفاوت بگذارید. فرمان‌های خام `Cache.Client()` باید از `Cache.Key()` برای ساخت کلید استفاده کنند.

`S3_REQUEST_TIMEOUT` مهلت عملیات غیرstream و اتصال/دریافت header ذخیره‌ساز است. خواندن بدنهٔ دانلود به context و `FILES_DOWNLOAD_TIMEOUT` متکی است؛ ۱۰ ثانیهٔ پیش‌فرض S3 دیگر کل بدنهٔ دانلود را قطع نمی‌کند. آپلود کند پس از عبور از مهلت خودش 408 می‌گیرد؛ برای آپلود بیش از ۲ دقیقه باید مهلت را متناسب افزایش دهید. `FILES_STALE_AFTER` باید بیش از دو برابر مجموع مهلت آپلود و مهلت S3 باشد؛ config این هماهنگی را کنترل می‌کند. محدودیت حجم و آپلود هم‌زمان همچنان برقرارند.

در دانلود ناقص پس از ارسال header، سرور stream را قطع می‌کند؛ نمی‌توان status ارسال‌شده را به JSON خطا تبدیل کرد. کلاینت باید خطای خواندن بدنه و حجم نهایی را بررسی کند. metrics جدید `file_downloads_total{result}` و `file_download_bytes_total{result}` نتیجهٔ stream را جدا از status اولیه نشان می‌دهند. دو پنل مربوطه به Grafana اضافه شده‌اند. شمارندهٔ بایت، پذیرش توسط writer سرور است و تأیید دریافت نهایی توسط کاربر نیست.

کش پروفایل با generation اتمیک Redis از انتشار مجدد نتیجهٔ قدیمی پس از invalidation جلوگیری می‌کند. کلید generation عمداً بدون TTL است تا انقضای آن، نوشتن دیرهنگام را دوباره معتبر نکند. برای پاک‌سازی این کلیدها در آینده، باید درخواست‌های درحال اجرا و سیاست چرخهٔ عمر حساب نیز در نظر گرفته شوند. قطع Redis همچنان باعث fallback به DB می‌شود؛ شکست invalidation لاگ می‌شود و در اختلالی که فقط نوشتن Redis را مختل کند، TTL داده سقف ماندگاری کش قدیمی است.

حذف حساب به‌صورت پیش‌فرض فایل‌های ready را نگه می‌دارد. اگر `FILES_DELETED_USER_RETENTION=168h` تنظیم شود، worker پس از هفت روز فایل‌ها را در batch محدود به deleting می‌برد و حذف S3 را با retry ادامه می‌دهد. سهمیه فقط پس از حذف موفق محتوا آزاد می‌شود. مقدار مثبت باید حداقل `FILES_STALE_AFTER` باشد. فعال‌کردن این سیاست روی حساب‌های قبلاً حذف‌شده نیز اعمال می‌شود؛ محتوا پس از پاک‌سازی از API قابل بازیابی نیست.

ارتقای Docker روی دیتای موجود:

```bash
docker compose up --build -d
# اگر مانیتورینگ را استفاده می‌کنید:
docker compose --profile monitoring up --build -d
```

migration شمارهٔ ۵ فقط indexهای مورد نیاز retention را اضافه می‌کند؛ Compose migration را پیش از API اجرا می‌کند. داده‌های قبلی حذف نمی‌شوند و نیازی به `down -v` نیست. تست‌های هم‌زمانی کش، متن فارسی/NUL، upload کند/408، دانلود ناقص و جداسازی Redis در تست‌های پروژه موجودند.

## مدیریت دیتابیس با pgAdmin

pgAdmin همراه Compose اصلی بالا می‌آید و روی [http://localhost:5050](http://localhost:5050) در دسترس است. آدرس فقط روی loopback میزبان منتشر می‌شود. اتصال PostgreSQL پروژه در اولین راه‌اندازی از `POSTGRES_USER` و `POSTGRES_DB` در `.env` ساخته می‌شود؛ Host داخلی `postgres` و Port داخلی `5432` است.

| مورد | مقدار پیش‌فرض |
| --- | --- |
| نشانی | `http://localhost:5050` |
| ایمیل ورود | `admin@example.com` |
| رمز ورود pgAdmin | `change-me-pgadmin-local-password` |
| رمز اتصال دیتابیس | مقدار `POSTGRES_PASSWORD` در `.env` |

رمز ورود pgAdmin و رمز PostgreSQL دو رمز جدا هستند. پس از ورود، سرور آماده را زیر **Servers → Project databases** انتخاب کنید و هنگام اتصال، رمز PostgreSQL را وارد کنید. رمز دیتابیس در فایل تعریف سرور ذخیره نمی‌شود.

روی پروژهٔ موجود، `.env` فعلی را نگه دارید؛ متغیرهای تازهٔ زیر اختیاری‌اند و پیش‌فرض دارند:

```dotenv
PGADMIN_PORT=5050
PGADMIN_DEFAULT_EMAIL=admin@example.com
PGADMIN_DEFAULT_PASSWORD=change-me-pgadmin-local-password
```

سپس اجرا کنید:

```bash
docker compose up -d pgadmin
```

یا برای اجرای همهٔ سرویس‌ها `docker compose up --build -d` را اجرا کنید. داده‌های pgAdmin در volume مستقل `pgadmin_data` باقی می‌مانند. اگر پورت اشغال است `PGADMIN_PORT` را تغییر دهید. اطلاعات ورود اولیه و تعریف سرور فقط هنگام ایجاد دیتای pgAdmin اعمال می‌شوند؛ روی volume موجود، تغییر رمز را از مدیریت حساب و تغییر مشخصات اتصال را از Properties همان سرور انجام دهید. برای این کار volume دیتابیس را حذف نکنید.

این تغییر از نظر Compose و ساخت metadata بررسی شده است؛ اجرای خود کانتینر pgAdmin در محیط تحویل انجام نشده است. [مرجع رسمی استقرار کانتینری](https://www.pgadmin.org/docs/pgadmin4/9.18/container_deployment.html).

## مدیریت Redis با Redis Insight

Redis Insight همراه Compose اصلی اجرا می‌شود و روی [http://localhost:5540](http://localhost:5540) در دسترس است. اتصال Redis پروژه به‌صورت خودکار با Host داخلی `redis`، Port داخلی `6379`، شمارهٔ دیتابیس `REDIS_DB` و نام پروژه تنظیم می‌شود. مقدار `REDIS_PASSWORD` نیز در صورت وجود به اتصال منتقل می‌شود؛ باید با تنظیم واقعی سرور Redis سازگار باشد. در Compose پیش‌فرض Redis بدون رمز و روی شبکهٔ داخلی پروژه اجرا می‌شود.

روی پروژهٔ موجود، `.env` فعلی را نگه دارید و اجرا کنید:

```bash
docker compose up -d redisinsight
```

یا برای همهٔ سرویس‌ها `docker compose up --build -d` را اجرا کنید. در اولین مراجعه، مراحل اولیهٔ نمایش‌داده‌شده در UI را تکمیل و اتصال آمادهٔ پروژه را باز کنید. از Browser برای مشاهده و ویرایش keyها و TTL، و از Workbench برای اجرای دستور استفاده کنید.

| مورد | مقدار پیش‌فرض |
| --- | --- |
| نشانی وب | `http://localhost:5540` |
| پورت قابل تغییر در `.env` | `REDISINSIGHT_PORT=5540` |
| اتصال داخلی Redis | `redis:6379` |
| شمارهٔ دیتابیس | مقدار `REDIS_DB`؛ پیش‌فرض `0` |
| اطلاعات پایدار UI | volume مستقل `redisinsight_data` روی `/data` |

پورت وب فقط روی `127.0.0.1` میزبان منتشر می‌شود. برای دیدن keyهای همین برنامه، بر اساس prefix مشخص‌شده در `REDIS_KEY_PREFIX` یا مقدار مشتق‌شدهٔ `APP_NAME:APP_ENV` فیلتر کنید. prefix، keyها را دسته‌بندی می‌کند؛ Redis Insight به تمام keyهای دیتابیس متصل‌شده دسترسی دارد.

تعریف اتصال با env مدیریت می‌شود؛ برای تغییر شمارهٔ DB یا نام پروژه، container را با `docker compose up -d redisinsight` بازسازی کنید. متغیرهای `RI_REDIS_*` را از سرویس حذف نکنید، زیرا اتصال‌های provisionشده با آن‌ها مدیریت می‌شوند.

Compose پایه، monitoring و pprof و override پورت/شمارهٔ DB بررسی شده‌اند؛ اجرای خود کانتینر Redis Insight در محیط تحویل انجام نشده است. [نصب رسمی Docker](https://redis.io/docs/latest/operate/redisinsight/install/install-on-docker/) و [تنظیم اتصال با env](https://redis.io/docs/latest/operate/redisinsight/configuration/).

## کاربر اولیه با Seed

برای ساخت خودکار حساب اولیه، در `.env` این تنظیمات را قرار دهید:

```dotenv
SEED_USER_ENABLED=true
SEED_USER_NAME=admin
SEED_USER_EMAIL=admin@gmail.com
SEED_USER_PASSWORD='YOUR_INITIAL_PASSWORD'
```

به‌جای `YOUR_INITIAL_PASSWORD` رمز دلخواه ۱۲ تا ۱۲۸ کاراکتری قرار دهید. برای حفظ `$` و `#` در رمز، کوتیشن تکی نمونه را نگه دارید. رمز در سورس یا migration قرار نمی‌گیرد و فقط هش Argon2id در PostgreSQL ذخیره می‌شود. فعال‌سازی بدون رمز معتبر، خطای config می‌دهد.

```bash
docker compose up --build -d api
```

پس از migration و آماده‌شدن زیرساخت، API پیش از پذیرش درخواست‌ها حساب را می‌سازد. در اجرای native ابتدا migrationها را اعمال کنید. برای ورود از `POST /api/v1/auth/login` و ایمیل و رمز بالا استفاده کنید؛ `admin` مقدار name است و ورود با email انجام می‌شود.

Seed فقط insert است: اگر همان ایمیل قبلاً وجود داشته باشد، هیچ فیلد یا رمزی تغییر نمی‌کند. اجرای هم‌زمان چند replica فقط یک حساب می‌سازد. حساب soft-deleted نیز بازگردانده نمی‌شود و همان ایمیل رزرو می‌ماند. تغییر رمز seed در env، رمز حساب موجود را reset نمی‌کند. `SEED_USER_ENABLED=false` فقط اجرای seed را متوقف می‌کند و حساب ساخته‌شده را حذف نمی‌کند.

این حساب نقش ویژه‌ای ندارد؛ نام admin به‌تنهایی سطح دسترسی تازه‌ای ایجاد نمی‌کند. برای بیس قابل استفادهٔ مجدد، seed در تنظیم نمونه غیرفعال است و روی محیط مورد نظر با متغیر بالا فعال می‌شود.

## In-app notifications

Two PostgreSQL tables store shared content and independent recipient inbox state. SSE and namespaced Redis Pub/Sub synchronize tabs, devices and API replicas. Send from any module through `internal/contracts/notification.Sender`; the trusted `cmd/notify` CLI is also included in the Docker image.

Ten authenticated user endpoints are enabled by default. Four management endpoints require both `NOTIFICATION_ADMIN_ENABLED=true` and an explicitly injected product authorizer. Groups/roles require a product recipient resolver; no RBAC tables are added. Fan-out is synchronous and bounded (default 1,000 recipients). Retention is disabled by default. Events are refetch hints with periodic reconciliation, not a durable event log.

Start/rebuild normally with `docker compose --profile monitoring up --build -d`; migration 6 and the provisioned **Go API · Notifications** dashboard are included. See [the complete notification guide](docs/notifications/README.fa.md) for all endpoints, table columns, Go examples, Docker sending, idempotency, frontend SSE integration and metric explanations. A [browser fetch client](docs/notifications/client.js) handles Bearer credentials and reconnection.
