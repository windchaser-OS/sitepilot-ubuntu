<div dir="rtl" lang="ar">

# استضافة عدة نطاقات على خادم واحد

</div>

[简体中文](../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · **العربية**

<div dir="rtl" lang="ar">

← [العودة إلى دليل SitePilot](../../docs/i18n/README.ar.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> يضبط هذا المثال Caddy يدويًا على خادم جديد. إذا كان SitePilot مثبّتًا فأضف المواقع عبر اللوحة أو الطرفية لتجنب تنافس خدمتين من Caddy على المنفذين 80 و443.

هذا المثال لمواقع تديرها بنفسك. يفترض Ubuntu أو Debian وsystemd وعنوان IPv4 عامًا ثابتًا وأن Caddy يستقبل الطلبات العامة مباشرة. إذا كان aaPanel أو 1Panel أو Nginx أو Apache يشغل 80 و443 فأضف المواقع حسب النطاق في المدخل الحالي. خطوات التثبيت التالية خاصة بخادم جديد.

## 1. تخطيط النطاقات وسجلات DNS

| النطاق | منطقة DNS والمضيف | الإجراء |
|---|---|---|
| example.com | example.com · <span dir="ltr">`@`</span> | تقديم الموقع الرئيسي من مجلد الملفات الثابتة |
| www.example.com | example.com · <span dir="ltr">`www`</span> | إعادة توجيه دائمة بالحالة 308 نحو الموقع الرئيسي مع حفظ المسار ومعلمات الاستعلام |
| example.org | example.org · <span dir="ltr">`@`</span> | تقديم موقع ثانٍ مستقل |
| api.example.com | example.com · <span dir="ltr">`api`</span> | التحويل إلى المنفذ المحلي 3001 |

أضف لدى مزود DNS سجل A لكل اسم وضع عنوان IPv4 العام الحقيقي نفسه للجميع. تترك بعض اللوحات اسم المضيف فارغًا لجذر النطاق. أضف AAAA فقط لعنوان IPv6 يمكن الوصول إليه. قبل النقل سجّل القيم السابقة ومدة TTL. غيّر الوجهة بعد تجهيز الموقع الجديد. ابدأ الاختبار بحل مباشر للأسماء.

اسمح بالوصول العام عبر TCP إلى 80 و443 في مجموعة الأمان السحابية وجدار حماية الخادم. احتفظ بوصول SSH وقيّد مصادره. اضبط التطبيق الخلفي ليستمع على <span dir="ltr">`127.0.0.1:3001`</span> وأبقِ قواعد البيانات وواجهات الإدارة خاصة. باستخدام Docker انشر <span dir="ltr">`127.0.0.1:3001:8080`</span> على المضيف إذا كان التطبيق داخل الحاوية يستمع على <span dir="ltr">`0.0.0.0:8080`</span>.

## 2. تجهيز الملفات

اتبع [دليل تثبيت Caddy الرسمي](https://caddyserver.com/docs/install#debian-ubuntu-raspbian) لتثبيت Caddy 2 مع خدمة systemd. فك المثال على الخادم أو انتقل إلى مجلد <span dir="ltr">`examples`</span> في المستودع. نفّذ الأوامر في المجلد الذي يحتوي على <span dir="ltr">`Caddyfile`</span> و<span dir="ltr">`sites`</span>. افحص المنافذ المشغولة أولًا.

<div dir="ltr">

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

</div>

استبدل النطاقات التجريبية ووجهات إعادة التوجيه والمجلدات في <span dir="ltr">`sites`</span> بقيمك. يمكنك تغيير أسماء الملفات أيضًا. أزل إعداد API عند عدم وجود تطبيق خلفي واحذف كتلة www إن لم تحتجها. لعرض المحتوى نفسه مع بقاء كل اسم في شريط العنوان، اجمع الأسماء في بداية كتلة واحدة وافصلها بفاصلة إنجليزية ومسافة واحذف التعريفات المكررة. اختبر أولًا باستخدام 302 ثم انتقل إلى 308 لتجنب تخزين وجهة خاطئة طويلًا.

استبدل كذلك النطاقات في الأوامر. ارفع إلى كل مجلد <span dir="ltr">`public`</span> ناتج البناء العام فقط مثل محتويات <span dir="ltr">`dist`</span>. ضع <span dir="ltr">`index.html`</span> مباشرة داخله. استبعد <span dir="ltr">`.env`</span> ومستودعات المصدر والنسخ الاحتياطية والروابط الرمزية التي تشير إلى خارج المجلد. يحتاج مستخدم Caddy فقط إلى عبور المجلدات وقراءة الملفات.

<div dir="ltr">

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# الفحص بعد الرفع
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

</div>

لتوجيه المتصفح في Vue أو React أضف <span dir="ltr">`try_files {path} /index.html`</span> قبل <span dir="ltr">`file_server`</span> في الكتلة المعنية. اترك استجابة 404 المعتادة للمواقع الثابتة البسيطة. يختلف أصل النطاق الفرعي لواجهة API عن أصل الموقع الرئيسي. لاستدعائها من المتصفح اسمح في التطبيق الخلفي بأصل الموقع الرئيسي المحدد عند الحاجة.

## 3. التحميل الأول

يستورد الإعداد الرئيسي <span dir="ltr">`sites/*.caddy`</span> بمسار نسبي. استخدم الأوامر التالية للتثبيت الجديد فقط. تحفظ نسخة من الإعداد الافتراضي ولا تعيد التحميل إلا بعد نجاح الفحص. إذا كان Caddy يخدم مواقع قائمة فادمج سطر <span dir="ltr">`import`</span> واحتفظ بكتل المواقع وتحقق من عدم تكرار النطاقات.

<div dir="ltr">

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

</div>

يطلب Caddy الشهادات للنطاقات المؤهلة ويجددها ويعيد توجيه HTTP إلى HTTPS. يتطلب الإصدار إعداد DNS صحيحًا وإمكانية الوصول عبر الشبكة وتخزينًا دائمًا قابلًا للكتابة. نجاح الفحص يعني فقط إمكانية تحميل الإعدادات. عند الفشل استعد النسخة أو أصلح الملفات قبل إعادة التحميل. تجنب إعادة التشغيل بإعداد غير صالح.

## 4. الاختبار من الخارج

<div dir="ltr">

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

</div>

افحص إعادة التوجيه إلى HTTPS ووجهة www وهي <span dir="ltr">`https://example.com/a?q=9`</span> ومحتوى الصفحتين الرئيسيتين ونتيجة API. استبدل <span dir="ltr">`/health`</span> بمسار فعلي. عند 502 نفّذ أولًا <span dir="ltr">`curl -i http://127.0.0.1:3001/health`</span> على الخادم. عند 403 افحص صلاحيات المجلدات. لمشكلات الشهادات راجع A وAAAA والمنافذ وسجلات الخدمة.

## 5. الإدارة اليومية

- عند إضافة موقع أنشئ سجل DNS ومجلدًا أو منفذ تطبيق مستقلًا ثم ملف <span dir="ltr">`.caddy`</span>. قبل أي تغيير انسخ الملفات الأصلية خارج <span dir="ltr">`sites`</span>، وتحقق وأعد التحميل كما في القسم 3، ثم اختبر المواقع القديمة والجديدة. تحديث ملفات الويب وحدها لا يتطلب إعادة تحميل الإعدادات.
- للتراجع استعد الإعداد الأصلي أو أخرج الملف المضاف ثم تحقق وأعد التحميل. احتفظ بإصدار الموقع السابق منفصلًا. عند إيقاف موقع احذف سجل DNS أولًا وانتظر انتهاء صلاحية الإجابات المخزنة ثم أزل الموقع.
- اقرأ السجلات عبر <span dir="ltr">`sudo journalctl -u caddy -f`</span> وميّز المواقع باسم المضيف في الطلب. أبقِ الأسرار خارج الروابط. راقب HTTPS ورموز الحالة والكلمات المهمة لكل نطاق، وراقب القرص والذاكرة.
- خصص لكل موقع ديناميكي مستخدم نظام أو حاوية وحساب قاعدة بيانات وحدود موارد مستقلة. تسهّل المجلدات المنفصلة إدارة المواقع الثابتة، لكن العملية المشتركة تستطيع قراءة عدة مواقع. افصل العملاء الذين لا يثقون ببعضهم في أجهزة افتراضية مستقلة.
- احفظ خارج الخادم نسخًا يومية مشفرة من <span dir="ltr">`/etc/caddy`</span> وملفات المواقع والمرفوعات وتصديرات متسقة لقواعد البيانات ومجلد بيانات Caddy. يحتوي المسار الافتراضي لخدمة systemd الرسمية <span dir="ltr">`/var/lib/caddy/.local/share/caddy`</span> على مفاتيح خاصة. تدرّب على الاستعادة بانتظام. يؤثر تعطل الخادم في كل المواقع.

راجع [HTTPS التلقائي](https://caddyserver.com/docs/automatic-https) · [إدارة الخدمة](https://caddyserver.com/docs/running) · [استيراد الإعدادات](https://caddyserver.com/docs/caddyfile/directives/import) · [الملفات الثابتة](https://caddyserver.com/docs/caddyfile/directives/file_server) · [الوكيل العكسي](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)

</div>
