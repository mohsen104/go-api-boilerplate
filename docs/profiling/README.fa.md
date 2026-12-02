# راهنمای pprof

pprof برای یافتن توابع پرمصرف، محل تخصیص حافظه و انتظار goroutineهاست. روی listener مستقل از API اجرا می‌شود و به‌صورت پیش‌فرض خاموش است. مسیر آن در Swagger یا router اصلی برنامه ثبت نمی‌شود.

## اجرای محلی

در `.env`:

```dotenv
PPROF_ENABLED=true
PPROF_ADDR=127.0.0.1:6060
PPROF_BLOCK_PROFILE_RATE=0
PPROF_MUTEX_PROFILE_FRACTION=0
```

سپس `go run ./cmd/api` را اجرا کنید. با Task می‌توانید `task pprof-run` بزنید که listener محلی را برای همان اجرا روشن می‌کند.

فهرست پروفایل‌ها: http://127.0.0.1:6060/debug/pprof/

## اجرا با Docker

فایل اختیاری pprof را همراه Compose اصلی اجرا کنید:

```bash
docker compose -f docker-compose.yml -f docker-compose.pprof.yml up --build -d
```

معادل: `task pprof-up`.

برای استفادهٔ هم‌زمان از Grafana:

```bash
docker compose -f docker-compose.yml -f docker-compose.pprof.yml --profile monitoring up --build -d
```

overlay داخل کانتینر روی `0.0.0.0:6060` bind می‌کند، ولی فقط پورت loopback میزبان را منتشر می‌کند: `127.0.0.1:6060`. اگر پورت اشغال است، `PPROF_HOST_PORT` را در `.env` عوض کنید و در URLهای زیر همان پورت را به کار ببرید. پورت داخلی این overlay ثابت 6060 است.

فعال‌کردن صرف `PPROF_ENABLED=true` بدون overlay، پورت Docker را روی میزبان منتشر نمی‌کند. فایل Compose اصلی هیچ پورت pprof ندارد. سرویس‌های دیگری که به شبکه‌های مشترک کانتینر API متصل‌اند، در حالت overlay می‌توانند به listener داخلی دسترسی داشته باشند.

برای خاموش‌کردن، `PPROF_ENABLED=false` را در `.env` نگه دارید و API را با Compose اصلی بازسازی کنید تا تنظیمات overlay و mapping پورت حذف شوند:

```bash
docker compose -f docker-compose.yml up -d --force-recreate api
```

معادل: `task pprof-down`. فایل override را در این دستور نیاورید؛ صرف تغییر `.env` بدون بازسازی کانتینر کافی نیست.

## پروفایل‌ها

| مسیر بعد از `/debug/pprof/` | کاربرد |
| --- | --- |
| `profile?seconds=10` | نمونه‌برداری CPU برای ۱۰ ثانیه |
| `heap` | حافظهٔ زنده؛ نمونه‌برداری runtime از heap |
| `heap?gc=1` | heap بعد از اجرای GC اجباری |
| `allocs` | تخصیص‌های حافظه؛ معمولاً با `-alloc_space` تحلیل شود |
| `goroutine` | stackهای goroutineها در قالب پروفایل |
| `goroutine?debug=2` | stack متنی تمام goroutineها |
| `block` | انتظار روی primitiveهای هم‌زمانی؛ نیازمند فعال‌کردن sampler |
| `mutex` | contention قفل‌ها؛ نیازمند فعال‌کردن sampler |
| `threadcreate` | stackهای ایجاد thread |
| `trace?seconds=5` | runtime execution trace برای تحلیل scheduler و رویدادها |
| `cmdline` و `symbol` | endpointهای استاندارد تشخیصی Go |

تمام endpointها GET هستند. listener تشخیصی، timeout پانزده‌ثانیه‌ای API را ندارد؛ جمع‌آوری CPU طولانی‌تر مجاز است. در هر پردازش یک CPU profile و یک runtime trace هم‌زمان قابل جمع‌آوری است؛ درخواست CPU دوم هنگام اجرای اول رد می‌شود.

## CPU

هنگام جمع‌آوری، سناریوی واقعی یا بار موردنظر را روی API اجرا کنید؛ پردازش بیکار نمونهٔ CPU چندانی تولید نمی‌کند.

```bash
go tool pprof -top "http://127.0.0.1:6060/debug/pprof/profile?seconds=10"
```

ذخیره در PowerShell:

```powershell
Invoke-WebRequest 'http://127.0.0.1:6060/debug/pprof/profile?seconds=10' -OutFile cpu.pprof
go tool pprof -top cpu.pprof
go tool pprof -http=127.0.0.1:8081 cpu.pprof
```

در Linux/macOS می‌توانید از `curl -o cpu.pprof 'URL'` استفاده کنید. برای `-top` نیازی به Graphviz نیست؛ بعضی نماهای گرافیکی به نصب Graphviz و در دسترس بودن `dot` نیاز دارند.

## حافظه و goroutine

```bash
go tool pprof -top "http://127.0.0.1:6060/debug/pprof/heap"
go tool pprof -alloc_space -top "http://127.0.0.1:6060/debug/pprof/allocs"
go tool pprof -top "http://127.0.0.1:6060/debug/pprof/goroutine"
```

برای دیدن stack متنی:

```powershell
Invoke-WebRequest 'http://127.0.0.1:6060/debug/pprof/goroutine?debug=2' -OutFile goroutines.txt
```

heap یک ابزار نمونه‌برداری برای تخصیص‌های Go است و معادل RSS کل پردازش نیست. `gc=1` برنامه را وادار به GC می‌کند؛ فقط هنگام بررسی لازم استفاده کنید.

## Block و mutex

به‌صورت پیش‌فرض sampler این دو خاموش است. برای بررسی کوتاه‌مدت در `.env` قرار دهید و برنامه/کانتینر API را دوباره اجرا کنید:

```dotenv
PPROF_BLOCK_PROFILE_RATE=1
PPROF_MUTEX_PROFILE_FRACTION=1
```

مقدار ۱ برای block تمام رویدادهای blocking و برای mutex تمام رویدادهای contention را نمونه‌برداری می‌کند؛ سربار آن از حالت پیش‌فرض بیشتر است. مقادیر بزرگ‌تر block تقریباً فاصلهٔ نمونه‌برداری برحسب نانوثانیهٔ blocking هستند. مقدار N برای mutex تقریباً یک رویداد از N رویداد را نمونه می‌گیرد. صفر هر sampler را غیرفعال می‌کند.

پس از ایجاد بار هم‌زمانی:

```bash
go tool pprof -top "http://127.0.0.1:6060/debug/pprof/block"
go tool pprof -top "http://127.0.0.1:6060/debug/pprof/mutex"
```

این متغیرها از ابتدای اجرای فرآیند اعمال می‌شوند؛ تغییر فایل env روی برنامهٔ در حال اجرا اثری ندارد. نرخ نمونه‌برداری پیش‌فرض heap تغییر نکرده است.

## Runtime trace

```powershell
Invoke-WebRequest 'http://127.0.0.1:6060/debug/pprof/trace?seconds=5' -OutFile trace.out
go tool trace -http=127.0.0.1:8082 trace.out
```

trace را با `go tool trace` و پروفایل‌های دیگر را با `go tool pprof` تحلیل کنید.

## رفتار عملیاتی

- اگر هنگام فعال‌بودن pprof پورت آن اشغال باشد، startup خطا می‌دهد و API نیمه‌راه‌اندازی‌شده باقی نمی‌ماند.
- API و listener تشخیصی هر دو graceful shutdown دارند. مهلت کلی `HTTP_SHUTDOWN_TIMEOUT` رعایت می‌شود؛ پروفایل فعال می‌تواند هنگام خاموش‌شدن قطع شود.
- pprof احراز هویت برنامه را استفاده نمی‌کند و به‌عنوان ابزار خصوصی اپراتور در نظر گرفته شده است. port-forward یا SSH tunnel برای دسترسی از ماشین دیگر مناسب است؛ آن را در ingress عمومی نگذارید.
- پروفایل‌ها و stackها می‌توانند اطلاعات داخلی و آرگومان‌های فرآیند را نمایش دهند؛ فایل‌های حاصل را مانند دادهٔ تشخیصی خصوصی نگه دارید. پسوندهای pprof و خروجی trace در gitignore قرار گرفته‌اند.
- این قابلیت جمع‌آوری دستی است. ذخیره‌سازی پیوستهٔ پروفایل یا اتصال به Pyroscope اضافه نشده؛ Grafana/Prometheus همچنان برای دیدن متریک‌ها هستند.

مرجع رسمی: [net/http/pprof](https://pkg.go.dev/net/http/pprof) و [runtime sampling](https://pkg.go.dev/runtime#SetBlockProfileRate).
