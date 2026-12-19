<h1 align="center">Overdrive 🚀</h1>

<p align="center">
  <a href="README.md">English</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh.md">中文</a> ·
  <strong>العربية</strong>
</p>


<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue"></a>
  <a href="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml"><img alt="Continuous integration" src="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml/badge.svg?branch=main"></a>
  <img alt="macOS" src="https://img.shields.io/badge/macOS-supported-000000?logo=apple&logoColor=white">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-supported-FCC624?logo=linux&logoColor=black">
  <img alt="Windows" src="https://img.shields.io/badge/Windows-supported-0078D4">
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film"><img alt="نافذة Overdrive: المشاريع ومهامها، ومحادثة مع وكيل، وطلب الدمج مع فحوصه" src="docs/assets/overdrive-4.png"></a>
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film">شاهد الجولة المصوّرة مع الصوت (45 ثانية)</a>
</p>

<div dir="rtl">

قمرة قيادة مكتبية خفيفة، محلية أولًا، لوكلاء البرمجة.

شغّل Claude Code أو Codex أو OpenCode أو Pi أو أي وكيل سطر أوامر جنبًا إلى جنب، كلٌّ في
شجرة عمل git خاصة به وطرفية حقيقية خاصة به. راجع الفروقات، وجهّز التغييرات
وأودعها، وأعطِ كل مهمة سياقًا مخصصًا، واستأنف الجلسات بعد إعادة التشغيل، وتلقَّ
إشعارًا عندما يطرح وكيل سؤالًا أو ينتهي.

- **أصيل وخفيف**: ‏Go + Wails، ملف تنفيذي واحد، دون Chromium مضمّن.
- **محلي أولًا**: لا حساب، ولا وسيط، ولا قياس عن بُعد.
- **تكامل عميق مع الوكلاء**: خطافات لحالة موثوقة، واستئناف دقيق للجلسات.
- **سياق متخصص**: ملفات سياق قابلة لإعادة الاستخدام، إضافةً إلى ملاحظات كل مهمة
  وملفاتها المثبّتة ووصف المشكلة، تُقدَّم إلى كل وكيل.
- **السمات والإضافات**: سمات JSON وإضافات تصريحية.

## الميزات

- **أشجار العمل**: لكل مهمة فرعها وشجرة عملها، انطلاقًا من الفرع الأساسي أو أي
  مراجعة أو فرع موجود. تُنسخ الملفات المشتركة مثل `.env` ويُشغَّل سكربت إعداد
  أولًا ([الإعدادات](docs/configuration.md)).
- **الطرفية أولًا**: يعرض الوكلاء واجهتهم الحقيقية في طرفية وهمية مرسومة بواسطة
  xterm.js، مع صدفات أوامر بجانبها وتخطيط محفوظ لكل مهمة.
- **الوكلاء**: ‏Claude Code وCodex وOpenCode وPi وKimi Code مدمجة، إضافةً إلى أي وكيل سطر أوامر
  معرَّف في الإعدادات أو في إضافة.
- **المراجعة والإيداع**: الفروقات مقارنةً بالفرع الأساسي، والتجهيز والتجاهل لكل
  ملف أو مقطع، والإيداعات والدفع.
- **متابعة طلبات الدمج**: على GitHub أو GitLab أو Gitea، يفحص Overdrive طلب دمج
  المهمة كل بضع دقائق، ويعيد تأسيسه على فرعه الأساسي، ويطلب من الوكيل حل التعارضات
  وإصلاح الفحوص الفاشلة والرد على ملاحظات المراجعة.
- **حدود الاستخدام**: اعرف متى ستبلغ حدود خطة Claude بالوتيرة الحالية.
- **نقل العمل بين الوكلاء**: سلّم عمل جلسة إلى وكيل آخر، مع ملاحظاتك والمحادثة
  السابقة.
- **استئناف الجلسات**: تستأنف كل مهمة آخر محادثة لوكيلها، حتى بعد إعادة التشغيل.
- **سطر الأوامر**: ينشئ الوكلاء أشجار العمل ويبدؤون المهام ويجدولونها ويغيّرون
  خطافات أشجار العمل ([سطر الأوامر](docs/command-line.md)).
- **الإشعارات**: إشعارات النظام عندما يطرح وكيل سؤالًا أو ينهي دوره أو يفشل.
- **لوحة المفاتيح**: لوحة أوامر (`Cmd+K`) واختصارات للمهام والأقسام واللوحات.
- **السمات والإضافات**: سمات فاتحة وداكنة ومضمّنة وخاصة بالمستخدم، وإضافات
  تصريحية ([السمات والإضافات](docs/plugins.md)).

</div>

<p align="center">
  <img alt="وكيل، وصدفة أوامر تحته، ولوحة التحكم بالمصدر مع فحوص الفرع" src="docs/assets/overdrive-2.png">
</p>

<p align="center">
  <img alt="لوحة طلبات الدمج: ما يحتاج إلى إعادة عمل، وما ينتظر المراجعة، والمعتمد، والمسودات" src="docs/assets/overdrive-3.png">
</p>

<div dir="rtl">

## التثبيت

‏macOS وLinux:

<div dir="ltr">

```sh
curl -fsSL https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.sh | sh
```

</div>

‏Windows ‏(PowerShell):

<div dir="ltr">

```powershell
irm https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.ps1 | iex
```

</div>

يوفّر كل [إصدار](https://github.com/on-overdrive/overdrive/releases) أيضًا مثبّتًا
لنظام Windows، وصورة قرص لنظام macOS، والأرشيفات التي تثبّتها السكربتات. يعرض
`install.sh --help` الخيارات، مثل `--version` و`--uninstall`، ويقبل `install.ps1`
الخيارين `-Version` و`-Uninstall`.

يتحقق overdrive من وجود تحديثات كل بضع ساعات ويعرض ما يقدّمه الإصدار الجديد.
يُنزَّل التحديث في الخلفية ويُطبَّق عند إعادة التشغيل. على macOS تستمر الطرفيات
والوكلاء والسكربتات في العمل أثناءها؛ أما على المنصات الأخرى فقد تنتظر إعادة
التشغيل انتهاء جلسات الوكلاء والسكربتات الجارية. يحتاج Linux إلى
GTK 4 وWebKitGTK 6.0، وتحتاج كل المنصات إلى git.

## التطوير

المتطلبات: ‏Go 1.26 و‏Node 24 وأداة سطر أوامر Wails v3 ‏(`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`).

<div dir="ltr">

```sh
wails3 task dev    # run with hot reload
wails3 task test   # Go and frontend tests
wails3 task build  # production build in bin/
```

</div>

لنشر إصدار، صِفه تحت `Unreleased` في `CHANGELOG.md`، ثم شغّل
`wails3 task release VERSION=x.y.z`: يبني الوسم المثبّتات والأرشيفات وينشر
الإصدار، مع ذلك القسم بوصفه ملاحظات الإصدار.

تأتي إصدارات التطوير من الفرع `develop`: شغّل فيه
`wails3 task release VERSION=x.y.z-dev`. ينشر الوسم إصدارًا أوليًا يُعرض فقط على من
اختار قناة التطوير في الإعدادات، وتبقى التغييرات تحت `Unreleased` للإصدار المستقر.

اطّلع على [docs/conventions.md](docs/conventions.md) قبل المساهمة.

## الرخصة

MIT

</div>
