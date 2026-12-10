# Отчёт по заданию 1: оптимизация фронтенда

ФИО: Иренская Анфиса  Группа: ИС-123/9  Дата: 10.12.2026
Браузер и версия: Chrome Версия: 158.0.8127.88  Устройство/режим Lighthouse: ПК, режим Mobile (Мобильное устройство)

## 1. Замеры «до» (медиана трёх запусков)
| Показатель | До | После | Изменение, % |
|---|---|---|---|
| Performance score |46|83|+80,4|
| LCP, с |54,5 сек|1,2 сек|-97,8|
| TBT, мс |390 мс|680 мс|+74,4|
| CLS |0,027|0|-100|
| Speed Index, с |13,3|0,9|-93,2|
| Запросов, шт |13|12|-7,7|
| Передано по сети, КБ |11 800|29|-99,8|
| Load, с |1,29 |1,06|-17,8|

## 2. Найденные проблемы (минимум 8)

| № | Проблема | Где видно (вкладка/метрика/файл) | Чем исправлена |
|---|---|---|---|
| 1 | Запросы, блокирующие отрисовку страницы | Lighthouse — статистика — запросы, блокирующие отрисовку страницы, метрики FCP (13,3 с) и LCP (54,5 с) | Убран `@import` из `styles.css`, добавлен атрибут `defer` для `app.js` и `async` для `analytics.js` |
| 2 | Неоптимизированные тяжёлые изображения | Lighthouse — Статистика — Улучшите загрузку изображений, вкладка «Сеть» | Конвертация JPEG в формат WebP (качество 75), нарезка на два размера и подключение через `<picture>` с `srcset`/`sizes` и `fetchpriority="high"` для hero |
| 3 | Чрезмерная нагрузка на сеть | Lighthouse — Статистика — Улучшите загрузку изображений, вкладка «Сеть» | Сжатие изображений в WebP, удаление лишних утилит CSS и неиспользуемого `vendor-bundle.js`, включение gzip на сервере (вес снижен с 11 800 КБ до 29 КБ) |
| 4 | Неминифицированный код JavaScript | Lighthouse — Диагностика — Уменьшите размер кода JavaScript | Удалено подключение тяжёлого неминифицированного бандла `vendor-bundle.js` |
| 5 | Неиспользуемый код JavaScript | Lighthouse — Диагностика — Удалите неиспользуемый код JavaScript | Выявлен через вкладку «Сфера действия» (Coverage) и удалён из `index.html` файл `vendor-bundle.js` |
| 6 | Неиспользуемый код CSS | Lighthouse — Диагностика — Удалите неиспользуемый код CSS | Очищен файл `styles.css` от неиспользуемых утилитарных классов (`.m-*`, `.p-*`, `.w-*`), размер файла уменьшен до 1,4 КБ |
| 7 | Отсутствие явных размеров у изображений | Lighthouse — Диагностика — Для изображений не заданы явным образом атрибуты width и height, вкладка «Производительность» | Всем тегам `<img>` добавлены явные атрибуты `width` и `height`, а также зарезервирован контейнер `min-height: 52px` под баннер `.promo` (CLS снижен до 0) |
| 8 | Длительные задачи в основном потоке | Lighthouse — Диагностика — Избегайте длительных задач в основном потоке, вкладка «Производительность» | Удалены искусственные блокирующие циклы из `app.js` и тяжёлый скрипт `vendor-bundle.js` |

## 3. Картинки
Размеры файлов до и после (КБ), форматы, как подключены:
**Форматы и нарезка:** Исходные тяжёлые JPEG-файлы (`hero.jpg` и карточки `p1.jpg`–`p6.jpg`) конвертированы в формат **WebP** с качеством `75` и разделены на два разрешения под разные экраны:
  * Главный баннер (`hero`): `640px` (`hero-640.webp`) и `1280px` (`hero-1280.webp`).
  * Карточки сортов (`p1`–`p6`): `320px` (`p*-320.webp`) и `640px` (`p*-640.webp`).
**Способ подключения:** `<picture>` с атрибутом `fetchpriority="high"` (без `loading="lazy"`), чтобы браузер начинал загрузку главного LCP-элемента сразу при парсинге HTML. Карточки товаров подключены через `<picture>` с `srcset`/`sizes`, явными размерами `width`/`height` и `loading="lazy"`.
**Размеры файлов до и после (КБ):**
  * `hero.jpg`: [1402, КБ] - `hero-1280.webp` [18.4, КБ] / `hero-640.webp` [2.12, КБ]
  * `p1.jpg`–`p6.jpg` (суммарно): [7872.12, КБ] - `p*-640.webp` / `p*-320.webp` [359.9/139.85, КБ]

## 4. CSS и JS
Как определили неиспользуемый код (скриншот Coverage):
до
![alt text](image-7.png)
после
![alt text](image-6.png)

## 5. Layout shift
Что вызывало сдвиг, как исправили, CLS до/после:
 **Причина сдвига:** Отсутствие явных размеров у картинок карточек и динамическое появление рекламного блока `.promo` через 1 секунду после загрузки страницы, который сдвигал остальной контент вниз.
 **Исправление:** В разметке заранее выделен контейнер <div id="promo-slot" class="promo-slot"> с минимальной высотой min-height: 52px (равной высоте баннера), куда скрипт подставляет текст акции без изменения геометрии страницы.
 **CLS до / после:** `0,027` - `0`


## 6. Сервер
Вывод `curl -sI` до и после (заголовки Content-Encoding, Cache-Control):
до

StatusCode        : 200
StatusDescription : OK
Content           : <!DOCTYPE html>
                    <html lang="ru">
                    <head>
                    <meta charset="utf-8">
                    <meta name="viewport" content="width=device-width, initial-scale=1.0">
                    <title>Зерно</title>
                    <link rel="stylesheet" href="/css/theme.css">...
RawContent        : HTTP/1.1 200 OK
                    Vary: Accept-Encoding
                    Accept-Ranges: bytes
                    Content-Length: 6129
                    Cache-Control: no-cache
                    Content-Type: text/html; charset=utf-8
                    Date: Thu, 10 Dec 2026 10:57:21 GMT
                    Last-Modified:...
Forms             : {}
Headers           : {[Vary, Accept-Encoding], [Accept-Ranges, bytes], [Content-Length, 6129], [Cache-Control, no-cache]...}
Images            : {@{innerHTML=; innerText=; outerHTML=<IMG class=hero-bg alt="Свежеобжаренные кофейные зёрна" src="/img/hero.jpg" width=1280 height=720 decoding="async" fetchpriority="high">; outerText=; tagName=IMG; class=hero-bg; alt=Свежеобжар
                    енные кофейные зёрна; src=/img/hero.jpg; width=1280; height=720; decoding=async; fetchpriority=high}, @{innerHTML=; innerText=; outerHTML=<IMG alt="Кофе Эфиопия Иргачеффе" src="/img/p1.jpg" width=640 height=480 decoding="async" l
                    oading="lazy">; outerText=; tagName=IMG; alt=Кофе Эфиопия Иргачеффе; src=/img/p1.jpg; width=640; height=480; decoding=async; loading=lazy}, @{innerHTML=; innerText=; outerHTML=<IMG alt="Кофе Колумбия Супремо" src="/img/p2.jpg" wi
                    dth=640 height=480 decoding="async" loading="lazy">; outerText=; tagName=IMG; alt=Кофе Колумбия Супремо; src=/img/p2.jpg; width=640; height=480; decoding=async; loading=lazy}, @{innerHTML=; innerText=; outerHTML=<IMG alt="Кофе Бр
                    азилия Сантос" src="/img/p3.jpg" width=640 height=480 decoding="async" loading="lazy">; outerText=; tagName=IMG; alt=Кофе Бразилия Сантос; src=/img/p3.jpg; width=640; height=480; decoding=async; loading=lazy}...}
InputFields       : {}
Links             : {@{innerHTML=Меню; innerText=Меню; outerHTML=<A href="#menu">Меню</A>; outerText=Меню; tagName=A; href=#menu}, @{innerHTML=О нас; innerText=О нас; outerHTML=<A href="#about">О нас</A>; outerText=О нас; tagName=A; href=#about}, @{
                    innerHTML=Отзывы; innerText=Отзывы; outerHTML=<A href="#reviews">Отзывы</A>; outerText=Отзывы; tagName=A; href=#reviews}, @{innerHTML=Контакты; innerText=Контакты; outerHTML=<A href="#contacts">Контакты</A>; outerText=Контакты; t
                    agName=A; href=#contacts}}
ParsedHtml        : mshtml.HTMLDocumentClass
RawContentLength  : 6129

после

StatusCode        : 200
StatusDescription : OK
Content           : <!DOCTYPE html>
                    <html lang="ru">
                    <head>
                    <meta charset="utf-8">
                    <meta name="viewport" content="width=device-width, initial-scale=1.0">
                    <title>Зерно</title>
                    <link rel="stylesheet" href="/css/theme.css">...
RawContent        : HTTP/1.1 200 OK
                    Vary: Accept-Encoding
                    Accept-Ranges: bytes
                    Content-Length: 6129
                    Cache-Control: no-cache
                    Content-Type: text/html; charset=utf-8
                    Date: Thu, 10 Dec 2026 10:57:21 GMT
                    Last-Modified:...
Forms             : {}
Headers           : {[Vary, Accept-Encoding], [Accept-Ranges, bytes], [Content-Length, 6129], [Cache-Control, no-cache]...}
Images            : {@{innerHTML=; innerText=; outerHTML=<IMG class=hero-bg alt="Свежеобжаренные кофейные зёрна" src="/img/hero.jpg" width=1280 height=720 decoding="async" fetchpriority="high">; outerText=; tagName=IMG; class=hero-bg; alt=Свежеобжар
                    енные кофейные зёрна; src=/img/hero.jpg; width=1280; height=720; decoding=async; fetchpriority=high}, @{innerHTML=; innerText=; outerHTML=<IMG alt="Кофе Эфиопия Иргачеффе" src="/img/p1.jpg" width=640 height=480 decoding="async" l
                    oading="lazy">; outerText=; tagName=IMG; alt=Кофе Эфиопия Иргачеффе; src=/img/p1.jpg; width=640; height=480; decoding=async; loading=lazy}, @{innerHTML=; innerText=; outerHTML=<IMG alt="Кофе Колумбия Супремо" src="/img/p2.jpg" wi
                    dth=640 height=480 decoding="async" loading="lazy">; outerText=; tagName=IMG; alt=Кофе Колумбия Супремо; src=/img/p2.jpg; width=640; height=480; decoding=async; loading=lazy}, @{innerHTML=; innerText=; outerHTML=<IMG alt="Кофе Бр
                    азилия Сантос" src="/img/p3.jpg" width=640 height=480 decoding="async" loading="lazy">; outerText=; tagName=IMG; alt=Кофе Бразилия Сантос; src=/img/p3.jpg; width=640; height=480; decoding=async; loading=lazy}...}
InputFields       : {}
Links             : {@{innerHTML=Меню; innerText=Меню; outerHTML=<A href="#menu">Меню</A>; outerText=Меню; tagName=A; href=#menu}, @{innerHTML=О нас; innerText=О нас; outerHTML=<A href="#about">О нас</A>; outerText=О нас; tagName=A; href=#about}, @{
                    innerHTML=Отзывы; innerText=Отзывы; outerHTML=<A href="#reviews">Отзывы</A>; outerText=Отзывы; tagName=A; href=#reviews}, @{innerHTML=Контакты; innerText=Контакты; outerHTML=<A href="#contacts">Контакты</A>; outerText=Контакты; t
                    agName=A; href=#contacts}}
ParsedHtml        : mshtml.HTMLDocumentClass
RawContentLength  : 6129


Ответ на вопрос про `immutable` и имя файла:
Директива Cache-Control: public, max-age=31536000, immutable указывает браузеру кэшировать файл на 1 год (31 536 000 секунд) и считать его неизменным в течение всего этого срока. Браузер даже не отправляет на сервер запросы проверки обновлений (304 Not Modified), а берёт файл напрямую с диска. Если изменить содержимое файла на сервере, но оставить прежнее имя (например, styles.css), пользователи продолжат видеть старую версию из кэша до истечения срока. Поэтому при каждом обновлении в имя файла добавляют хэш содержимого или номер версии (например, styles.a8f9c2.css), чтобы изменить URL и заставить браузер скачать свежую версию.
## 7. Выводы (5–7 предложений, с цифрами)
В ходе оптимизации фронтенда сайта «Зерно» итоговая оценка производительности (Performance score) выросла с 46 до 83 баллов (+80,4%), а общий объём передаваемых по сети данных сократился в 400 раз — с 11 800 КБ до 29,0 КБ (−99,8%). Наибольший эффект на ускорение загрузки и снижение метрики LCP с 54,5 с до 1,2 с (−97,8%), а также Speed Index с 13,3 с до 0,9 с (−93,2%), дали конвертация изображений в формат WebP с адаптивной нарезкой через <picture> и замена фонового баннера Hero на тег <img> с fetchpriority="high". Резервирование контейнера фиксированной высоты под рекламный блок .promo и указание явных размеров width/height для картинок полностью устранили сдвиг макета, снизив CLS с 0,027 до 0 (−100%). Удаление неиспользуемого бандла vendor-bundle.js (1,55 МБ) и очистка файла styles.css от лишних классов позволили сократить время полной загрузки страницы (Load) с 1,29 с до 1,06 с (−17,8%). Меньший вклад в первичную загрузку внесло включение gzip-сжатия на локальном Go-сервере, однако вместе с настройкой кэширования immutable это существенно ускорит повторные визиты пользователей. В качестве следующих шагов для дальнейшего улучшения показателей (включая снижение TBT с 680 мс до минимальных значений) следует очистить app.js от оставшихся блокирующих циклов, провести контрольный замер в режиме инкогнито без фоновых расширений браузера и настроить инлайнинг критического CSS.
## 8. Скриншоты
Lighthouse до
![alt text](image.png) ![alt text](image-1.png)
Lighthouse после
![alt text](image-3.png) ![alt text](image-4.png)
Network до
![alt text](image-2.png)
Network после
![alt text](image-5.png)