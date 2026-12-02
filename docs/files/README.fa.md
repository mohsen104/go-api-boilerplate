# مدیریت فایل خصوصی با RustFS

ماژول `internal/modules/file` مستقل از محصول است. فایل در RustFS و metadata در PostgreSQL ذخیره می‌شود. کلید object و owner ورودی کاربر نیستند؛ owner از JWT معتبر گرفته می‌شود. تمام عملیات فایل، مالکیت همان حساب را بررسی می‌کنند. این بررسی مستقل از CRUD عمومی کاربران است و سیستم نقش/مجوز اضافه نشده است.

## راه‌اندازی

برای نصب تازه، `.env.example` را به `.env` کپی کنید و اجرا کنید:

```bash
docker compose up --build -d
```

RustFS بخشی از Compose اصلی است؛ API پس از سالم‌شدن آن و اتمام migration بالا می‌آید. bucket اختصاصی هنگام startup API ساخته می‌شود. هیچ ACL یا policy عمومی برای آن ایجاد نمی‌شود. از bucket اختصاصیِ بدون versioning استفاده کنید؛ فعال یا معلق بودن versioning در startup رد می‌شود تا حذف یک object باعث باقی‌ماندن نسخه‌های قدیمی نشود.

| مورد | نشانی/تنظیم پیش‌فرض |
| --- | --- |
| API فایل‌ها | http://localhost:8000/api/v1/files |
| Swagger | http://localhost:8000/swagger/index.html |
| RustFS S3 | http://localhost:9000 |
| کنسول RustFS | http://localhost:9001 |
| Access key محلی | `local-rustfs-access` |
| Secret key محلی | `local-rustfs-secret-change-this-32chars` |
| bucket | `app-files` |

اطلاعات ورود کنسول همان access/secret تنظیم‌شده برای RustFS است و با کاربران برنامه ارتباطی ندارد. مقادیر نمونه مخصوص توسعه‌اند؛ credential واقعی محیط را در env تنظیم کنید. پورت‌های S3 و کنسول در Compose فقط روی loopback میزبان منتشر می‌شوند.

در Docker اتصال داخلی API به `http://rustfs:9000` است. مقدارهای S3_ACCESS_KEY/S3_SECRET_KEY کانتینر از RUSTFS_ACCESS_KEY/RUSTFS_SECRET_KEY گرفته می‌شوند تا اختلاف credential ایجاد نشود. در اجرای محلیِ بدون کانتینر، S3_ENDPOINT و S3_ACCESS_KEY/S3_SECRET_KEY را مستقیماً تنظیم کنید.

برای API محلی در کنار سرویس‌های Compose:

```bash
docker compose up -d postgres redis rustfs
docker compose run --rm migrate
go run ./cmd/api
```

در `.env` محلی، پورت PostgreSQL را روی پورت میزبان Compose، مثلاً `55432`، و REDIS_ADDR را روی `localhost:56379` بگذارید؛ S3_ENDPOINT برابر `http://localhost:9000` است. `STORAGE_ENABLED=true` نیز لازم است. اگر RustFS را روی پورت میزبان متفاوت منتشر می‌کنید، endpoint محلی را با همان پورت هماهنگ کنید.

هنگام `STORAGE_ENABLED=false` در اجرای محلی، اتصال S3 برقرار نمی‌شود و مسیرهای فایل ثبت نمی‌شوند. Compose اصلی عمداً ذخیره‌ساز را فعال می‌کند؛ برای استقرار بدون فایل باید این override و وابستگی سرویس را متناسب با همان استقرار حذف کنید.

## API

همهٔ مسیرهای زیر Bearer access token لازم دارند:

| Method | Endpoint | نتیجه |
| --- | --- | --- |
| POST | `/api/v1/files` | آپلود یک فایل؛ 201 و metadata |
| GET | `/api/v1/files` | فهرست فایل‌های خود کاربر |
| GET | `/api/v1/files/usage` | مصرف، سهمیه، فضای باقی‌مانده و سقف هر فایل |
| GET | `/api/v1/files/{id}` | metadata فایل خود کاربر |
| PATCH | `/api/v1/files/{id}` | تغییر name و description |
| GET | `/api/v1/files/{id}/download` | دانلود خصوصی به‌صورت attachment |
| DELETE | `/api/v1/files/{id}` | حذف محتوا و حذف نرم metadata؛ 200 |

شناسهٔ کاربر دیگر و شناسهٔ ناموجود هر دو 404 می‌دهند. owner_id، object_key و مسیر bucket در DTO عمومی نمایش داده نمی‌شوند و قابل تعیین در payload نیستند. نام فایل ورودی نیز به‌عنوان مسیر ذخیره‌سازی استفاده نمی‌شود؛ کلید object از شناسه‌های تولیدشده تشکیل می‌شود.

### ورود و آپلود در PowerShell

ابتدا یک حساب ثبت‌نام کنید یا با حساب فعلی وارد شوید:

```powershell
$base = 'http://localhost:8000/api/v1'
$login = Invoke-RestMethod -Method Post -Uri "$base/auth/login" -ContentType 'application/json' -Body '{"email":"user@example.com","password":"Example-Password-123!"}'
$token = $login.data.access_token
$headers = @{ Authorization = "Bearer $token" }
$uploaded = curl.exe --silent --show-error -X POST "$base/files" -H "Authorization: Bearer $token" -F "file=@C:\path\example.pdf" -F "description=My document" | ConvertFrom-Json
$id = $uploaded.data.id
Invoke-RestMethod -Uri "$base/files/$id" -Headers $headers
Invoke-WebRequest -Uri "$base/files/$id/download" -Headers $headers -OutFile downloaded.pdf
Invoke-RestMethod -Uri "$base/files/usage" -Headers $headers
```

در Linux/macOS:

```bash
curl -X POST http://localhost:8000/api/v1/files \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -F 'file=@./example.pdf' \
  -F 'description=My document'
```

آپلود `multipart/form-data` با دقیقاً یک فیلد `file` و یک فیلد اختیاری `description` است. فیلد اضافی، چند فایل، فایل خالی، فایل بیش‌ازحد و نوع نامجاز رد می‌شوند.

### ویرایش، فهرست و حذف

```powershell
Invoke-RestMethod -Method Patch -Uri "$base/files/$id" -Headers $headers -ContentType 'application/json' -Body '{"name":"report.pdf","description":""}'
Invoke-RestMethod -Uri "$base/files?search=report&mime=application/pdf&status=ready&sort_by=size_bytes&sort_dir=desc&page=1&limit=20" -Headers $headers
Invoke-RestMethod -Method Delete -Uri "$base/files/$id" -Headers $headers
```

sort_by از `created_at`، `name` و `size_bytes` پشتیبانی می‌کند. search روی نام نمایشی و توضیح است و `%`/`_` معنای wildcard PostgreSQL دارند. status می‌تواند pending، ready یا deleting باشد. pagination همان قرارداد سایر ماژول‌هاست.

PATCH فقط metadata نمایشی را تغییر می‌دهد؛ original_name، محتوا، MIME، checksum و اندازه ثابت‌اند. برای محتوای جدید یک فایل تازه آپلود کنید. دانلود stream می‌شود و بدنهٔ binary، Content-Disposition attachment، Content-Length، nosniff و Cache-Control خصوصی/no-store دارد. دانلود موفق envelope JSON ندارد.

پاسخ metadata شامل id، original_name، name، description، size_bytes، detected_mime، sha256، status و زمان‌هاست. نام اصلی بعد از حذف مسیرهای فایل و کنترل ورودی نگهداری می‌شود. description حداکثر ۲۰۰۰ کاراکتر و نام حداکثر ۲۵۵ کاراکتر است.

## محدودیت‌ها و تنظیمات

| متغیر | پیش‌فرض | معنا |
| --- | --- | --- |
| `FILES_MAX_BYTES` | 10485760 | سقف هر فایل؛ ۱۰ MiB |
| `FILES_QUOTA_BYTES` | 104857600 | سهمیهٔ هر حساب؛ ۱۰۰ MiB |
| `FILES_MAX_CONCURRENT_UPLOADS` | 4 | آپلود هم‌زمان در هر replica |
| `FILES_ALLOWED_MIMES` | JPEG/PNG/GIF/WebP/PDF/plain text/ZIP | allow-list نوع واقعی محتوا |
| `FILES_CLEANUP_INTERVAL` | 1m | فاصلهٔ تلاش پاک‌سازی |
| `FILES_STALE_AFTER` | 15m | مهلت stale شدن pending |
| `S3_REQUEST_TIMEOUT` | 10s | مهلت هر درخواست S3، شامل stream دانلود |

تغییر تنظیمات به restart/recreate نیاز دارد. quota رزروهای pending و deleting را هم حساب می‌کند؛ فضای آن‌ها بعد از حذف تأییدشده آزاد می‌شود. بنابراین فضای مصرفی همیشه برابر فقط مجموع فایل‌های ready نیست.

محدودیت عمومی JSON همچنان مستقل است. فقط مسیر POST فایل اجازهٔ `FILES_MAX_BYTES + 1MiB` برای multipart دارد؛ خود محتوای فایل جداگانه با سقف دقیق بررسی می‌شود. برای جلوگیری از spool ناخواسته روی دیسک، فایل پیش از ذخیره با buffer محدود در حافظه بررسی می‌شود. سقف قابل تنظیم این روش ۱۰۰ MiB است؛ مصرف تقریبی bufferها متناسب با اندازهٔ فایل و تعداد uploadهای هم‌زمان است.

مدل فعلی برای فایل‌های کوچک/متوسط و آپلود از طریق backend است. timeoutهای HTTP و S3 برقرارند؛ برای ارتباط کند، حجم بیشتر یا پردازش طولانی، تنظیم timeoutهای read/write/request را هماهنگ تغییر دهید. آپلود مستقیم presigned، multipart/resume فایل‌های حجیم و Range download در این نسخه پیاده نشده‌اند.

MIME از محتوای اولیه تشخیص داده می‌شود و به نام، پسوند یا Content-Type ارسالی اعتماد نمی‌شود. این بررسی جای اسکن ویروس، اعتبارسنجی کامل فرمت یا پردازش امن تصویر را نمی‌گیرد. فایل HTML و SVG به‌صورت پیش‌فرض مجاز نیستند و فایل‌های مجاز نیز inline ارائه نمی‌شوند.

## سازگاری و بازیابی خطا

چرخهٔ فایل:

1. پس از خواندن و اعتبارسنجی کامل درخواست، quota در دیتابیس به‌صورت اتمیک رزرو و metadata در حالت pending ثبت می‌شود.
2. محتوا با کلید یکتای غیرقابل تعیین از سمت کاربر در RustFS نوشته می‌شود.
3. metadata پس از موفقیت ذخیره به ready می‌رود.
4. حذف ابتدا deleting را در دیتابیس ثبت می‌کند، سپس object را حذف می‌کند و در یک تراکنش، metadata را deleted و سهمیه را آزاد می‌کند.

خرابی شبکه بین PostgreSQL و RustFS تراکنش توزیع‌شدهٔ اتمیک ندارد؛ این طرح از metadata بادوام، جبران و reconciliation استفاده می‌کند. شکست آپلود برای حذف احتمالی object تلاش می‌کند. اگر حذف ممکن نباشد، رکورد و سهمیه نگه داشته می‌شوند و worker دوباره تلاش می‌کند. خطای حذف 503 می‌دهد؛ DELETE را می‌توان تکرار کرد یا منتظر worker ماند. حذف تکراریِ فایل قبلاً حذف‌شده توسط صاحب آن موفق است.

DELETE روی pending تازه 409 می‌دهد تا حذف با PUT در حال اجرا رقابت نکند. worker فقط pending قدیمی‌تر از FILES_STALE_AFTER و حذف‌های ناتمام را می‌گیرد؛ در هر batch حداکثر ۱۰۰ رکورد پردازش می‌شود. چند worker نیز سهمیه را دوبار آزاد نمی‌کنند. این worker در چرخهٔ سرور شروع و با خاموش‌شدن متوقف می‌شود.

خطای مبهمِ ثبت نهایی metadata ممکن است به معنی موفق‌شدن فایل با وجود پاسخ خطا باشد؛ پیش از تکرار آپلود، فهرست فایل‌ها را بررسی کنید. کلید idempotency برای آپلود در این نسخه وجود ندارد؛ آپلود تکراری می‌تواند فایل جداگانه بسازد.

پاک‌کردن metadata، تغییر bucket policy، فعال‌کردن versioning یا حذف مستقیم object از کنسول خارج از قرارداد ماژول است. bucket را برای همین ماژول اختصاص دهید. حذف نرم کاربر نیز به‌صورت خودکار فایل‌های ready او را purge نمی‌کند؛ نگهداری/پاک‌سازی دادهٔ حساب حذف‌شده تابع سیاست محصول است. حذف فایل در این API محتوا را واقعاً حذف می‌کند؛ باقی‌ماندن metadata حذف‌شده به معنی قابلیت بازیابی محتوا نیست.

## ارتقا از ZIP قبلی

فایل‌های پروژه را به‌روز کنید؛ تنظیمات RustFS/S3/FILES تازه را از `.env.example` به `.env` فعلی اضافه کنید و اجرا کنید:

```bash
docker compose up --build -d
```

migration شمارهٔ ۴ جدول‌های stored_files و file_storage_usage را ایجاد می‌کند؛ migrationهای قبلی تغییر نکرده‌اند. هیچ حساب، item یا توکن فعلی حذف نمی‌شود. API در startup bucket را آماده می‌کند و `/ready` و `/health` دسترسی به object storage را هم بررسی می‌کنند.

دادهٔ RustFS در volume مستقل rustfs_data و لاگ‌هایش در rustfs_logs باقی می‌مانند. `docker compose down` داده را حذف نمی‌کند. برای backup، metadata PostgreSQL و محتوای bucket را هماهنگ نگه دارید. `down -v` تمام volumeهای این stack را پاک می‌کند.

## تست

علاوه بر سرویس‌های تست PostgreSQL و Redis، این متغیرها لازم‌اند:

```powershell
$env:TEST_S3_ENDPOINT='http://localhost:9000'
$env:TEST_S3_ACCESS_KEY='local-rustfs-access'
$env:TEST_S3_SECRET_KEY='local-rustfs-secret-change-this-32chars'
go test -race -count=1 ./...
```

از ذخیره‌ساز تست جدا استفاده کنید. تست‌ها bucket و schema تصادفی خود را می‌سازند و در پایان داده‌های همان تست را حذف می‌کنند. بدون متغیرهای لازم، integration testها skip می‌شوند. fixtureها با RustFS واقعی اجرا شده‌اند و شامل مالکیت، دانلود بایت‌به‌بایت، MIME/size، سهمیهٔ هم‌زمان و شکست‌های مبهم upload/delete/finalize و cleanup هم‌زمان هستند.

مرجع‌های رسمی: [نصب RustFS](https://docs.rustfs.com/en/installation/container/docker) و [AWS SDK for Go v2 S3](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3).
