# راهنمای Notification

این ماژول فقط اعلان داخل برنامه را ذخیره می‌کند. مسیرهای کاربر با احراز هویت فعال‌اند. ارسال از سرویس داخلی یا ابزار اپراتور انجام می‌شود؛ مسیرهای مدیریتی پیش‌فرض خاموش‌اند. برای استفاده، وابستگی جدیدی به Docker اضافه نشده: همان PostgreSQL و Redis پروژه کافی‌اند.

## اجرا و امتحان با Docker

اگر قبلاً پروژه را اجرا کرده‌ای، تنظیمات جدید `.env.example` را به `.env` خودت اضافه کن؛ مقدارهای پیش‌فرض هم در کد تعریف شده‌اند. اطلاعات و volumeهای قبلی را نگه دار:

```sh
docker compose --profile monitoring up --build -d
```

سرویس migrate، migration شمارهٔ ۶ را اجرا می‌کند. بعد با کاربر خودت login کن و `access_token` و شناسهٔ UUID کاربر را بردار. در یک ترمینال اتصال SSE را باز کن؛ مقدار `TOKEN` را توکن واقعی بگذار:

```sh
curl -N http://localhost:8000/api/v1/notifications/stream \
  -H "Authorization: Bearer TOKEN"
```

از ترمینال دیگری یک اعلان آزمایشی بفرست؛ UUID واقعی گیرنده را جایگزین کن:

```sh
docker compose exec -T api ./notify <<'JSON'
{
  "target": {"type": "user", "user_id": "USER_UUID"},
  "title": "سلام محسن",
  "body": "سیستم اعلان آماده است.",
  "type": "success",
  "priority": "normal",
  "source": "demo",
  "data": {"action_url": "/notifications"},
  "idempotency_key": "demo:welcome:v1"
}
JSON
```

ابزار `notify` از دسترسی مستقیم اپراتور به محیط سرویس و دیتابیس استفاده می‌کند و endpoint عمومی نیست. نقش یا گروه را بدون resolver محصول نمی‌پذیرد. قبل از ذخیره، کل ورودی محدودشدهٔ stdin را اعتبارسنجی می‌کند. اگر این نمونه را برای گیرندهٔ دیگری تغییر دادی، کلید idempotency جدیدی بده؛ همان کلید با ورودی متفاوت، خطای conflict می‌دهد.

در SSE، ابتدا `connected` و سپس `notification.created` را می‌بینی. دیتای اصلی را از `GET /notifications` و `GET /notifications/unread-count` بخوان. تمام مسیرهای جدول زیر پیشوند `/api/v1` دارند؛ نسخه از `APP_API_VERSION` تنظیم می‌شود.

## قرارداد HTTP

| متد | مسیر | کاربرد |
| --- | --- | --- |
| GET | `/notifications` | فهرست شخصی با cursor، limit، unread، type و source |
| GET | `/notifications/:id` | جزئیات اعلان متعلق به کاربر |
| GET | `/notifications/unread-count` | تعداد خوانده‌نشده، حذف‌نشده و منقضی‌نشده |
| GET | `/notifications/stream` | SSE برای همهٔ اتصال‌های همین کاربر |
| PATCH | `/notifications/:id/read` | خوانده‌شده |
| PATCH | `/notifications/:id/unread` | خوانده‌نشده |
| PATCH | `/notifications/read` | خواندن چند مورد؛ بدنهٔ `{"ids":["UUID", "UUID"]}` |
| PATCH | `/notifications/read-all` | خواندن همهٔ موارد فعلاً قابل مشاهده |
| DELETE | `/notifications/:id` | حذف نرم از صندوق همین کاربر |
| DELETE | `/notifications` | حذف نرم تمام موارد فعلاً قابل مشاهده |
| POST | `/admin/notifications` | ارسال؛ نیازمند فعال‌سازی و authorizer محصول |
| GET | `/admin/notifications` | تاریخچهٔ مشترک ارسال‌ها؛ مدیریتی |
| GET | `/admin/notifications/:id` | محتوای مشترک؛ مدیریتی |
| GET | `/admin/notifications/:id/recipients` | گیرنده‌ها و وضعیت مستقل آن‌ها؛ مدیریتی |

پاسخ‌ها داخل envelope معمول پروژه‌اند. فهرست در `data.items` و ادامه در `data.next_cursor` است؛ `has_more` را بررسی کن. شناسهٔ موجود در پاسخ کاربر همان `notifications.id` است. endpointها به شناسهٔ داخلی recipient نیاز ندارند.

ورود لازم است؛ بدون توکن معتبر پاسخ 401 می‌گیری. دسترسی به اعلان دیگری 404 است. خواندن و حذف مجدد، تا وقتی اعلان منقضی نشده، موفق و بدون رویداد اضافی است؛ خواندن مورد حذف‌شده 404 است. ارسال ناموفق برای حتی یک گیرنده باعث rollback کل ارسال می‌شود. در عملیات خواندن چندتایی، وجود شناسهٔ نامعتبر/متعلق به دیگران جلوی تغییر همهٔ موارد را می‌گیرد.

## دو جدول و ستون‌ها

| جدول | ستون‌ها |
| --- | --- |
| `notifications` | `id UUID`، `title VARCHAR(255)`، `body TEXT`، `type VARCHAR(50)`، `priority VARCHAR(20)`، `data JSONB`، `source VARCHAR(100)`، `created_by UUID NULL`، `created_at TIMESTAMPTZ`، `expires_at TIMESTAMPTZ NULL`، `idempotency_key VARCHAR(200) NULL UNIQUE`، `request_hash TEXT` |
| `notification_recipients` | `id UUID`، `notification_id UUID`، `user_id UUID`، `read_at TIMESTAMPTZ NULL`، `deleted_at TIMESTAMPTZ NULL`، `created_at TIMESTAMPTZ` |

روی `(notification_id,user_id)` قید یکتا وجود دارد. گیرنده‌ها مستقل‌اند؛ خواندن/حذف گیرندهٔ A وضعیت B را تغییر نمی‌دهد. `notification_events`، جدول role/permission و جدول device ساخته نشده است. `created_by` اختیاری و فقط سمت سرویس/سرور تعیین می‌شود.

اعلان منقضی‌شده از صندوق، جزئیات کاربر و count کنار می‌رود؛ تاریخچهٔ مدیریتی آن را نگه می‌دارد. `NOTIFICATION_RETENTION_DAYS=0` پیش‌فرض، حذف سخت خودکار ندارد. مقدار مثبت، حذف محتوای قدیمی و recipientهای وابسته را به‌صورت ساعتی و در batchهای حداکثر ۱۰۰۰تایی فعال می‌کند. از retention برای داده‌ای که باید دائمی بماند استفاده نکن؛ حذف کلید idempotency همراه محتوای قدیمی، پنجرهٔ جلوگیری از تکرار آن کلید را هم تمام می‌کند.

## استفاده از داخل ماژول‌ها

ماژول مصرف‌کننده فقط به قرارداد مستقل وابسته می‌شود:

```go
import (
    "context"
    "github.com/google/uuid"
    notification "github.com/yourorg/my-app/internal/contracts/notification"
)

type Service struct {
    notifications notification.Sender
}

func (s *Service) NotifyOrderReady(ctx context.Context, userID, orderID uuid.UUID) error {
    _, err := s.notifications.Send(ctx, notification.SendInput{
        Target: notification.User(userID),
        Title: "سفارش آماده شد",
        Body: "برای مشاهدهٔ جزئیات وارد سفارش شوید.",
        Type: "success",
        Priority: "normal",
        Source: "orders",
        Data: map[string]any{"order_id": orderID.String(), "action_url": "/orders/" + orderID.String()},
        IdempotencyKey: "orders:ready:" + orderID.String(),
    })
    return err
}
```

در composition root، مقدار `application.Notifications.Service` را به constructor سرویس محصول بده. اگر ماژول خاموش است، سرویس را بدون ارسال‌کننده نساز یا یک پیاده‌سازی صریح جایگزین به قرارداد بده. عنوان/متن را در UI به‌صورت text نمایش بده؛ این سیستم HTML renderer نیست. `data` حداکثر ۱۶KiB است، کلید و متن نامعتبر پذیرفته نمی‌شود و `action_url` فقط مسیر داخلی معتبر است.

| هدف | مقدار Go | مقدار JSON |
| --- | --- | --- |
| تک‌کاربر | `notification.User(id)` | `{"type":"user","user_id":"UUID"}` |
| چندکاربر | `notification.Users(a,b)` | `{"type":"users","user_ids":["UUID","UUID"]}` |
| همهٔ کاربران فعال | `notification.All()` | `{"type":"all"}` |
| گروه محصول | `notification.Group("team:42")` | `{"type":"group","group":"team:42"}` |
| نقش محصول | `notification.Roles("editor")` | `{"type":"role","roles":["editor"]}` |

گروه/نقش فقط نوع هدف‌اند؛ هیچ ماژول دسترسی به بویلرپلیت برنمی‌گردد. محصول باید `RecipientResolver.Resolve(ctx,target)` را پیاده کند و قبل از `app.NewServer(application)` در `application.NotificationResolver` قرار دهد. خروجی resolver باید UUID کاربران فعال باشد. هدف all در لحظهٔ ارسال snapshot می‌شود. سقف پیش‌فرض همهٔ هدف‌ها ۱۰۰۰ گیرنده است؛ بیش از سقف رد می‌شود و ارسال ناقص نداریم. این نسخه job پایدار برای میلیون‌ها گیرنده ندارد.

برای مدیریت HTTP علاوه بر `NOTIFICATION_ADMIN_ENABLED=true`، پیاده‌سازی `AdminAuthorizer.CanManageNotifications(ctx,userID)` را در `application.NotificationAuthorizer` تزریق کن. بدون این پیاده‌سازی حتی با flag روشن، دسترسی 403 است. کاربر seed با نام admin امتیاز خاصی ندارد. مجوز مدیریتی شامل تمام ارسال‌ها و گیرنده‌هاست؛ اگر پروژه چند سازمان دارد باید scope آن را در طراحی محصول اضافه کنی.

## تراکنش و ارسال تکراری

`Send` محتوای مشترک و همهٔ recipientها را اتمیک ذخیره می‌کند. اگر داخل `TxManager.WithinTx` بزرگ‌تری صدا زده شود، همان تراکنش استفاده می‌شود و رویداد بعد از commit بیرونی منتشر می‌شود. خطای Send را به تراکنش بالادستی برگردان؛ تراکنش‌های تو در تو savepoint مستقل ندارند. شناسهٔ برگشتی داخل تراکنش بیرونی تا commit آن قطعی نیست.

`IdempotencyKey` اختیاری و در کل پروژه یکتا است؛ آن را با نام ماژول/عملیات namespace کن. درخواست یکسان همان ID را برمی‌گرداند و recipient یا event جدید نمی‌سازد. ورودی متفاوت با همان کلید conflict است. `created_by` هم در اثرانگشت درخواست لحاظ می‌شود. تکرار هدف all/group همان snapshot ارسال اول را نگه می‌دارد و گیرنده‌های تازه را به آن اضافه نمی‌کند.

## SSE و Redis

هر replica یک Hub محلی دارد. تغییر commitشده اول به اتصال‌های محلی و بعد از Redis Pub/Sub به replicaهای دیگر می‌رود. کانال با `REDIS_KEY_PREFIX` namespace می‌شود؛ شمارهٔ DB در Redis برای جداسازی Pub/Sub کافی نیست. اتصال‌های همان کاربر در تب‌ها/دستگاه‌ها رویدادهای read/unread/delete را هم دریافت می‌کنند.

| رویداد | اقدام فرانت‌اند |
| --- | --- |
| `connected` | دریافت مجدد لیست و count بعد از برقرار شدن stream |
| `notification.created` | refetch لیست و count |
| `notification.read` / `notification.unread` | refetch لیست و count |
| `notification.read_all` | refetch لیست و count |
| `notification.deleted` / `notification.deleted_all` | refetch لیست و count |
| `notification.sync_required` | همگام‌سازی کامل snapshot؛ هنگام اتصال مجدد Redis و دوره‌ای |

رویدادها hint برای refetch هستند؛ از ترتیب رسیدن آن‌ها وضعیت نهایی نساز. TTL توکن، heartbeat پیش‌فرض ۱۵ ثانیه، resync پیش‌فرض ۳۰ ثانیه، timeout مستقل هر write و سقف صف/اتصال مدیریت می‌شوند. stream از timeout معمول درخواست مستثنا است و در انقضای access token بسته می‌شود؛ فرانت‌اند توکن را با مسیر معمول refresh می‌کند و دوباره وصل می‌شود. وضعیت فعال حساب نیز در resync دوره‌ای دوباره بررسی می‌شود.

نمونهٔ قابل استفادهٔ مرورگر در [client.js](client.js) است: fetch با Bearer، decode تدریجی UTF-8، reconnect، دریافت retry، تجمیع refetchها و stop هنگام logout/unmount. `EventSource` استاندارد مرورگر هدر Authorization دلخواه نمی‌پذیرد. توکن را داخل URL نگذار. در React، callback `onSync` می‌تواند queryهای list و unread-count در TanStack Query را invalidate/refetch کند. یک نمونهٔ اتصال در هر تب بساز؛ با بسته شدن صفحه یا logout، `stop()` را صدا بزن.

DB مرجع است. Redis Pub/Sub پیام آفلاین را نگه نمی‌دارد و replay/Last-Event-ID یا تحویل دقیقاً یک‌بار نداریم. crash بین commit و publish ممکن است رویداد را از بین ببرد؛ داده ذخیره شده است و reconnect/resync آن را بازیابی می‌کند. خطای publish پاسخ موفق DB را خراب نمی‌کند. اگر خود Redis برای startup در دسترس نباشد، همان سیاست fail-fast قبلی پروژه برقرار است.

در reverse proxy، buffering را برای stream خاموش کن و idle timeout را بیشتر از heartbeat بگذار؛ مثلاً ۶۰ ثانیه. سقف ۱۰ اتصال برای هر کاربر و ۲۰۰۰ اتصال کل **به‌ازای هر replica** است و محدودیت سراسری خوشه نیست. صف پر، اتصال کند را می‌بندد تا reconnect و refetch کند.

## مانیتورینگ و تست

Grafana در `http://localhost:3001` داشبورد `Go API · Notifications` را خودکار بارگذاری می‌کند. overview قبلی هم حفظ شده و مسیر stream از محاسبهٔ نرخ/latency عادی HTTP کنار گذاشته شده است؛ gauge کل درخواست‌های در حال اجرا همچنان streamها را شامل می‌شود.

| پنل | تفسیر |
| --- | --- |
| Active SSE / by replica | تعداد اتصال؛ زیاد بودن لزوماً بد نیست، با ظرفیت و تعداد کاربران مقایسه کن |
| Notifications / Recipients per sec | نرخ ایجاد محتوا/گیرنده؛ افزایش با ارسال گروهی طبیعی است |
| Redis / Operation errors | کمتر بهتر؛ ideally صفر، افزایش نشانهٔ مشکل است |
| Connections / Disconnects | جهش هم‌زمان می‌تواند reconnect زیاد باشد؛ expired و client عادی‌اند، slow و write_error نیاز به بررسی دارند |
| Events flushed | ارسال موفق از writer سرور؛ تأیید دریافت فرانت‌اند نیست |
| Dropped events | ideally صفر؛ صف پر و کلاینت کند |
| Publish / Write p95 | کمتر بهتر؛ نزدیک timeout شدن نیاز به بررسی Redis، شبکه یا کلاینت دارد |

labelهای متریک شامل user ID، notification ID یا متن نیستند. نداشتن ترافیک می‌تواند پنل percentile را بدون داده نشان دهد.

```sh
# از ریشهٔ پروژه، با سرویس‌های آزمایشی:
TEST_DATABASE_URL='postgres://...' TEST_REDIS_ADDR='localhost:6379' task notifications-test
# بررسی همهٔ داشبوردهای provisionشده و queryها:
python3 scripts/check_monitoring.py
```

تست‌ها شامل استقلال کاربران، هم‌زمانی idempotency، rollback و commit بیرونی، expiry، audience limit، authorizer/resolver، انتقال رویداد بین replicaها، انتشار محلی هنگام خطای Redis، timeout/expiry اتصال SSE و صف/خاموشی Hub هستند. برای تست کامل فایل‌ها، متغیرهای آزمایشی RustFS را هم مثل README اصلی تنظیم کن.
