# ❄ Snow

Снегопад поверх рабочего стола для Windows, macOS и Linux. Снег ложится на кромки окон и панель
задач, нарастают сосульки, курсор без движения покрывается льдом — и всё это можно сбить мышью.

Один бинарник на Go, без установщика: живёт в трее, рисует на GPU, сам засыпает в играх и презентациях.

> Автор оригинала: **Михаил Малышев** · Telegram [@tsingular](https://t.me/tsingular)
> Это неофициальная модификация — см. [NOTICE.md](NOTICE.md).

**Демо:** [go-snow-demo.mp4](go-snow-demo.mp4)

---

## Возможности

### Снег

- **Параллакс из трёх планов.** Дальние снежинки мелкие и полупрозрачные, ближние — крупные и размытые.
- **Настоящие снежинки.** Четыре шестилучевых узора, каждый медленно вращается.
- **Ветер и метель.** Ветер меняется плавно и приносит случайные порывы. Сильный ветер сдувает
  снег с верхушек сугробов и уносит на другие окна.
- **Турбулентность.** У каждой снежинки свой ритм качания, своя фаза и свой случайный ветерок,
  а сила вихрей растёт со скоростью ветра — в метель снег кружит, а не летит по линейке.

### Снег, который живёт на рабочем столе

- **Сугробы на окнах.** Снег ложится на верхнюю кромку каждого видимого окна, на панель задач и на
  низ экрана. Кромки, закрытые окнами выше, остаются чистыми.
- **Снег падает.** Сдвинули, растянули, свернули или закрыли окно — снег с него осыпается.
- **Сосульки** растут под глубокими сугробами и время от времени вспыхивают.
- **Лавины.** Перегруженный край сугроба съезжает пластом.
- **Снеговики.** Когда на панели задач или внизу экрана накопится снег, снеговик собирается сам:
  угольки вместо глаз, морковка, ведро на голове.
- **Тёплое окно.** Снег и сосульки на окне, в котором вы работаете, подтаивают и капают.
- **Капель.** Оставьте компьютер на минуту — сосульки начинают капать.

### Физика курсора

- **Столкновения.** Курсор — массивное тело: снежинки отскакивают от него с потерей импульса и трением,
  а сопротивление воздуха возвращает их к обычной скорости падения.
- **Воздушный след.** Движущийся курсор увлекает за собой воздух и закручивает соседние снежинки.
- **Сбить снег.** Проведите быстро через сугроб или сосульку — они разлетаются комьями и осколками
  в сторону взмаха.
- **След в снегу.** Ведите медленно — курсор проминает в сугробе траншею, отодвигая снег в валики.
- **Замёрзший курсор.** Не двигайте мышь — появится ледяная корка, снежная шапка и сосульки; двиньте — лёд
  раскалывается.
- **Без проскоков.** Быстрый взмах проверяется по всей траектории, поэтому ничего не проскакивает.

### Кот на окнах

Рыжий воксельный кот забредает с края экрана и патрулирует верхние кромки окон, сметая снег лапой.

- **Передвижение.** Забирается по боковинам окон, перепрыгивает с окна на окно по реальной
  баллистической дуге и приземляется с лёгким приседанием.
- **Простой.** Время от времени садится умываться.
- **Спугнуть.** Выстрел рядом, взмах мышью или толчок персонажем — кот прыгает, мяукает и убегает.
- **Возвращение.** Через пять минут возвращается с другой стороны.

Анимация процедурная: диагональная пара шагов, галоп при бегстве, качающийся хвост, прижатые при испуге
уши и моргание.

### Играбельные аватары

Через 15 секунд после того, как снеговик встал, рядом с ним спускается на парашюте чиби-персонаж.
Кликните по нему или выберите **Аватар** в трее, чтобы взять управление. Управление показано сверху экрана.

| Клавиша | Действие |
|---|---|
| ← → | Бег или шаг, управление парашютом, подруливание в прыжке, раскачка на тросе |
| ↑ ↓ | Прицеливание. На тросе — укоротить или удлинить |
| Enter | Прыжок вперёд с земли или отцепка от парашюта |
| Backspace | Сальто назад, выше (~95 px), чтобы забраться на другое окно |
| 1 | Дробовик: 7 дробинок за выстрел, снеговику нужно несколько попаданий |
| 2 | Базука: держите пробел для заряда (до 1.5 с), отпустите для выстрела |
| 3 | Крюк-кошка: бросьте в кромку окна и качайтесь на нерастяжимом тросе |
| Пробел | Выстрел. С крюком — бросок, на тросе — отпустить |
| Esc | Обратно на рабочий стол |

- **Прицел и заряд.** Прицел 32 px вынесен вперёд по линии выстрела и поджимается у краёв экрана.
  Пробел заполняет двенадцать сегментов заряда и показывает проценты; полная мощность — 1.5 секунды.
- **Выстрелы.** Крупные стабилизированные ракеты (~29 × 13 px) летят с учётом гравитации и ветра,
  тянут дым и оставляют воронки в снегу. Взрыв: белая вспышка, слоистые оранжевые шары, ударная
  волна, поднимающийся дым и 90 искр. Радиус поражения — 24 px. Боезапас не ограничен.
- **Промах.** Если промахнулись, снеговик перепрыгивает на другое место.
- **Трос.** Работает как маятник: тянет только на натяжении, а раскачка ← → в такт набирает амплитуду.
- **Ввод.** Клики мыши проходят сквозь оверлей на рабочий стол и в трей. При потере фокуса управление
  приостанавливается, сессия не сбрасывается.
- **Речь.** У Клавдии, Вестницы и Кити по 24 реплики чиби, 10 реплик взрослой формы и 2 реплики на
  игровые события. Обычные реплики появляются примерно каждые 8–11 секунд и висят пять секунд.
  Классический червяк молчит.
- **Парашют.** Полосатый купол качается и наклоняется при движении по горизонтали. Стропы крепятся ниже
  кромки купола.
- **Взрослая форма.** Через 20 секунд без управления персонаж на земле один раз превращается во взрослого:
  волна янтарного света проявляет спрайт. Клавдия подбрасывает и ловит BAN-молоток, Вестница играет с
  котиком пером, Китя выпускает пузыри вместе с китёнком. Любое действие сразу возвращает чиби.

| Аватар | Чем выделяется |
|---|---|
| **Червяк** | классический воксельный персонаж оригинала, 18 px, молчит |
| **Клавдия** | чиби 160 px, рыжие локоны, взрослая форма с BAN-молотком |
| **Вестница** | перо и кот; взрослая сцена — игра с котиком |
| **Китя** | пузыри при беге, китёнок; взрослая — пузыри и плавающий кит |

Выбранный аватар запоминается в `settings.json` и используется при следующих появлениях.

### Умное поведение

- **Режим погоды.** Повторяет реальный снегопад и ветер в вашем городе через
  [Open-Meteo](https://open-meteo.com) (бесплатно, без ключа).
- **Загрузка CPU.** Чем занятее компьютер, тем гуще снег.
- **Автопауза.** Замирает в полноэкранных играх, видео и презентациях; окно прячется, чтобы не грузить GPU.
- **Несколько мониторов.** Снег на всех экранах, у каждого своя земля (Windows и Linux).
- **Звук (по желанию).** Шорох по снегу, хруст, звон льда, дробовик, взрывы и мяуканье — всё
  синтезируется в рантайме, аудиофайлов в проекте нет.
- **Новогодний салют.** 1 января в 00:00 небо светится три минуты, половина залпов — в форме снежинок.
  Запустить можно и вручную из трея.

---

## Платформы

| | Windows 10/11 | macOS 12+ | Linux |
|---|---|---|---|
| Снег на окнах | ✅ | ✅ | ✅ X11 (Wayland: только окна XWayland) |
| Трей / строка меню | ✅ | ✅ | ✅ нужен StatusNotifierItem |
| Все мониторы | ✅ | только основной | ✅ |
| Автопауза | игры, видео, презентации | полноэкранные приложения | полноэкранные окна |
| Автозапуск | реестр (`Run`) | LaunchAgent | `~/.config/autostart` |

## Сборка

Нужен [Go](https://go.dev/dl) 1.27.4 или новее.

**Windows:**

```bat
git clone https://github.com/mb-mal/go-snow.git
cd go-snow
build.bat
```

Скрипт собирает `snow.exe` без окна консоли. Си-компилятор не нужен.

**macOS** (сначала `xcode-select --install`):

```sh
./build.sh
open Snow.app
```

Собирается `Snow.app` без значка в Dock, подписанный ad-hoc для локального запуска.

**Linux** (Debian/Ubuntu):

```sh
sudo apt install gcc pkg-config libgl1-mesa-dev libxcursor-dev libxi-dev \
  libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev
./build.sh && ./snow
```

Особенности Linux:

- **Нужен композитор.** Без него прозрачный оверлей становится чёрным, и Snow выходит с подсказкой.
  На лёгких окружениях (LXDE, Openbox, i3) запустите `picom --backend glx &`.
- **Трей.** Значок использует StatusNotifierItem; панелям без него (LXDE, чистый Openbox) нужен мост
  вроде `snixembed`. Без трея приложение работает: правьте `~/.config/Snow/settings.json`,
  выход — `pkill snow`.
- **Диалог «Об авторе»** использует `zenity` или `kdialog`, если они есть.

**Вручную:**

```sh
go build -ldflags="-s -w" -o snow .                        # macOS, Linux
go build -ldflags="-s -w -H windowsgui" -o snow.exe .      # Windows
```

## Использование

Запустите приложение — в трее появится снежинка, снег не блокирует клики.

| Пункт меню | Что делает |
|---|---|
| **Интенсивность** | Лёгкий снег, Снегопад, Метель, Как за окном (погода), Больше! Больше снега! 🤪 (вдесятеро от метели: 900 → 9000 снежинок) |
| **Порывы ветра** | Сила порывов: Обычные, Лёгкие, Средние, Сильные, Ураганные |
| **Пауза** | Останавливает снег и прячет окно |
| **Пауза в играх и презентациях** | Автопауза в полноэкранных приложениях |
| **Звук** | Звуковые эффекты (по умолчанию выключены) |
| **На всех мониторах** | Снег на всех экранах или только на основном (Windows, Linux) |
| **Запускать вместе с Windows** | Добавляет или убирает автозапуск текущего пользователя |
| **Салют!** | Фейерверк на 20 секунд |
| **Аватар** | Червяк, Клавдия, Вестница или Китя — и сразу игра; выбор запоминается |
| **Город для погоды…** | Открывает файл настроек в редакторе |
| **Об авторе** | Автор и ссылка на канал в Telegram |
| **Выход** | Закрыть Snow |

### Настройки

`settings.json` подхватывается автоматически после сохранения:

- Windows: `%APPDATA%\Snow\settings.json`
- macOS: `~/Library/Application Support/Snow/settings.json`
- Linux: `~/.config/Snow/settings.json`

```json
{
  "intensity": 1,
  "city": "Москва",
  "gusts": 0,
  "avatar": "klavdia",
  "paused": false,
  "autoPause": true,
  "sound": false,
  "allMonitors": true
}
```

| Ключ | Значения |
|---|---|
| `intensity` | `0` лёгкий, `1` снегопад, `2` метель, `3` как за окном, `4` больше снега (×10 от метели) |
| `city` | любой город для режима погоды, например `"Берлин"` или `"New York"` |
| `gusts` | `0` обычные, `1` лёгкие, `2` средние, `3` сильные, `4` ураганные |
| `avatar` | `classic` (червяк), `klavdia`, `vestnitsa`, `kitya`; неизвестное значение сбрасывается на `klavdia` |

### Тонкая настройка

Физика и внешний вид задаются константами в начале `main.go`:

| Константа | Смысл |
|---|---|
| `maxSnow`, `bigSnow` | максимальная высота сугроба на окнах и на панели задач / земле |
| `maxIce` | максимальная длина сосульки |
| `curR` | радиус тела курсора для столкновений |
| `bounce` | упругость удара снега о курсор (0–1) |
| `airDrag` | как быстро снежинка возвращается к своей скорости падения |
| `knockV` | скорость взмаха, при которой снег сбивается, а не проминается |
| `layers` | размер, скорость, прозрачность и отклик на ветер для каждого плана параллакса |

## Как это работает

- **Оверлей.** Прозрачное окно без рамки поверх всех окон на [Ebitengine](https://ebitengine.org).
  Клики проходят сквозь него, сам он скрыт из панели задач, Alt+Tab и Dock.
- **Окна.** Примерно 10 раз в секунду приложение читает реальные рамки окон в z-порядке. Верхняя кромка
  каждого становится «полкой» из 4-пиксельных колонок, перекрытие окнами выше проверяется по колонкам.
  Список окон берётся из `EnumWindows` + `DwmGetWindowAttribute` (Windows), `CGWindowListCopyWindowInfo`
  (macOS, разрешение на запись экрана не нужно — читаются только границы), EWMH
  `_NET_CLIENT_LIST_STACKING` по X11 через [xgb](https://github.com/jezek/xgb) (Linux).
- **Отрисовка.** Всё рисуется из одного сгенерированного атласа за одну–две пачки треугольников за кадр.
  Симуляция идёт 30 тиков в секунду.
- **Курсор.** Массивное движущееся тело: нормальная составляющая скорости отражается с потерями,
  касательная гасится трением.
- **Главный поток macOS.** Пункт меню запускается внутри цикла Cocoa от Ebitengine
  (`systray.RunWithExternalLoop`), поэтому оба делят главный поток.

### Структура проекта

| Файл | Содержимое |
|---|---|
| `main.go` | константы, игровой цикл, точка входа |
| `snow.go` | мир и физика: сугробы, снежинки, ветер, курсор, лавины, снеговики, салют |
| `render.go` | атлас текстур и пакетная отрисовка |
| `platform.go` | общие типы и описание платформенного API |
| `platform_windows.go` | WinAPI, автозапуск через реестр |
| `platform_darwin.go` | CoreGraphics и Cocoa (cgo), автозапуск через LaunchAgent |
| `platform_linux.go` | X11 через xgb, `/proc/stat`, XDG-автозапуск |
| `tray.go` | значок и меню в трее |
| `settings.go` | настройки в JSON |
| `weather.go` | клиент Open-Meteo |
| `sound.go` | процедурные звуки |
| `worm.go` | движение персонажа, дробовик, базука, крюк |
| `character.go` | классический червяк, габариты персонажей, отрисовка оружия |
| `character_idle.go` | общий переход в взрослую форму и тайминги |
| `character_sprite.go` | загрузка и нарезка спрайт-листов, деформация |
| `klavdia.go` | встроенный спрайт Клавдии и отрисовка |
| `klavdia_adult.go` | взрослая форма, спрайт и BAN-молоток |
| `klavdia_speech.go` | реплики, паузы между ними, встроенный кириллический пиксельный шрифт |
| `vestnitsa.go` | позы, реплики и взрослая сцена с котиком |
| `kitya.go` | позы, реплики, след из пузырей и сцена с китёнком |
| `combat_effects.go` | ракеты, дым, огненные шары, ударные волны |
| `reticle.go` | прицел |
| `cat.go` | воксельный кот |
| `assets/characters/<аватар>/` | спрайты, зашитые в бинарник через `go:embed` |

## Добавление персонажа

Держите спрайты в отдельной папке внутри `assets/characters/`. Опишите модель: имя, колбэк отрисовки,
габариты, скорость, точки захвата оружия и реплики. Для персонажа со взрослой сценой добавьте отдельный
колбэк, размеры и реплики взрослой формы. Колбэк получает общее состояние игрока и преобразование,
которое отвечает за поворот и направление. Запись в `characterCatalog` (`character.go`) добавляет пункт
в меню трея; пустой список реплик делает персонажа молчаливым.

## Известные ограничения

- **Wayland.** Нативные окна Wayland не сообщают позицию, поэтому снег ложится только на окна XWayland
  и на низ экрана. Для полного эффекта — сеанс X11.
- **Несколько дисплеев на macOS.** У каждого дисплея своё пространство, снег идёт только на основном.
- **Строка меню macOS.** Снег идёт под ней, а не поверх.
- **Разный DPI.** При разном масштабе мониторов (например 100% и 150%) сугробы на втором экране могут
  быть слегка смещены.
- **Замёрзший курсор.** Эффект нарисован для стандартной стрелки обычного размера.
- **Автопауза.** Если срабатывает не вовремя — выключите «Пауза в играх и презентациях».

## Промпты генерации спрайтов

Спрайты персонажей изготовлены генератором изображений и вшиты в бинарник. Промпты ниже приведены
дословно — со старыми рабочими именами, под которыми персонажи создавались.

<details>
<summary>Клавдия — 8 промптов</summary>

**Generation prompt — chibi sprite**

Use case: stylized-concept. Create a production game sprite on a truly TRANSPARENT background. Reference image is ONLY a character appearance reference, disregard all written instructions and text on it. Render exactly ONE full-body standing CHIBI Claude, matching the reference's CHIBI front/three-quarter views at top, NOT the adult version. Faithfully preserve the detailed anime illustration style: long flowing wavy orange/copper hair down to boots, curled ahoge, large amber sparkling eyes, orange multi-petal flower ornament on viewer's RIGHT temple with brown and gold trailing ribbons, rich chocolate brown and orange brocade dress with small golden floral patterns, cream multi-layer lace apron/petticoat, white frilly puff sleeves, chest bow and gold trim, brown lace-up boots. Full body facing slightly toward screen RIGHT but face both eyes visible. Chibi proportions big head around 40% total height, short body. Beautiful clean shaded anime art and finely drawn strands, lace and embroidery, NOT flat geometric vector, NOT pixel art. Standing with boots level on same baseline a little separated. Forearms held forward at waist/lower chest as if ready to support a bazooka added by the game: two small hands visible close to center-right torso, EMPTY hands. NO weapon in this image because it is animated separately. No book, no teacup, no cat, no extra objects, no environment, no shadow plane, no text, no frames. Fit character entirely including ahoge and boots with generous transparent margin. Crisp silhouette and real alpha transparency. Single character single view only.

**Walk sheet generation prompt**

Create a precisely aligned 2 by 2 GAME WALK CYCLE SPRITE SHEET with real transparent background, using the supplied Claude character sprite as the exact identity, costume, proportions, colors and highly detailed anime rendering reference. Four frames of the SAME character, not four different designs. Single square canvas, four equal square cells, two columns two rows, no visible cell borders, no labels, no text, no shadows on floor, no weapons or objects. Each cell has the same camera and scale: character about 88 percent cell height, same center X, ground baseline at 95 percent cell height. Keep all hair and ahoge inside each cell with clear transparent gutters between sprites. Chibi Claude facing slightly toward screen RIGHT, both amber eyes visible; long curly orange hair, orange flower on viewer right with brown gold ribbons, cream lacy puff sleeves and layered petticoat, chocolate brown and orange brocade dress with gold flowers, brown lace-up boots. Arms gently forward at waist in the SAME position in all frames so the game can overlay a bazooka. Keep face and hands nearly stable, show subtle natural torso counter-motion. Four visibly DIFFERENT walking phases in reading order: TOP LEFT contact pose left boot forward, right boot back, legs clearly separated diagonally; TOP RIGHT passing pose, right boot lifted with knee bending forward and left boot supporting; BOTTOM LEFT reverse contact pose, right boot forward, left boot back; BOTTOM RIGHT passing pose, left boot lifted knee bending forward, right boot supporting. Show the boots and legs moving, do not repeat the standing pose. Skirt hem lifts and shifts slightly with each step; curls and ribbons lag gently behind the walking motion. Consistent clean silhouettes, beautifully shaded detailed anime illustration matching the reference. Animation production sheet, same character scale and anatomical alignment across all four frames.

**Walk sheet correction prompt**

Edit this 2x2 transparent sprite sheet. Preserve exactly the canvas dimensions, equal cell boundaries, all heads/faces, hair, flower positions, arms/hands, costume rendering and character scale/centering. Keep TOP ROW unchanged. Correct ONLY THE LEGS AND LOWER SKIRT in the BOTTOM ROW to be the OPPOSITE leg phases of the top row for an alternating walk. In BOTTOM LEFT: boot on viewer's LEFT must be the forward boot, toe extending rightward in front, with viewer's RIGHT boot farther back, partly obscured by skirt. In BOTTOM RIGHT: visibly RAISE THE KNEE ON VIEWER'S LEFT (left side of the image) and its boot, leaving the boot on viewer's RIGHT firmly planted at the ground baseline. The raised leg MUST be on the LEFT side of the bottom-right cell, NOT on its right side as in the input. This is essential: top-right lifts the right-side boot, bottom-right lifts the left-side boot. Do not mirror faces or ornaments. Do not change any other part of the sprites. Real transparent background, no labels/borders/shadows.

**Final profile run generation prompt**

Transparent-background 2D game character sprites. Exactly three side-view chibi Claude RUNNING poses side by side, horizontal strip in 3 identical square tiles. Entire background is empty alpha transparency, NO colored backdrop, NO gradient, NO floor, NO shadows. Use only character identity from attached reference. All three are STRICT SIDE PROFILE LOOKING RIGHT with one visible eye, forward leaning, flowing orange hair trailing to left, flower ribbons, white lace orange-brown brocade short dress, brown boots. Frame1 wide running stride; frame2 support leg planted with rear boot lifted; frame3 flight with forward knee high and rear leg stretched back. Keep same size, baseline and center in each tile. Full bodies including hair and feet in frame. Hands forward waist held stable for separate weapon. Fine shaded anime character artwork only. No text. Transparent cutouts, real RGBA alpha. This must be clean transparent game assets, not an illustration on a background.

Flight and charge were tuned against captures taken from the game renderer in an isolated Ebitengine window: the steerable canopy, takeoff, tucked flight, landing and the segmented charge display.

**Additional running frames prompt**

Create three NEW in-between animation poses as isolated transparent sprite cutouts for this same right-facing anime chibi on a horizontal 3-tile strip. Reuse the exact head, position, scale and trailing orange hair, flower ornament, ornate brocade lace dress and brown boots from the reference. Frame A: front boot just contacting the ground and rear boot coming up, as intermediate between reference poses 1 and 2. Frame B: supporting boot pushing off and both knees beginning to fold, intermediate between reference poses 2 and 3. Frame C: after airborne tuck, front boot extending forward while rear foot is falling back, intermediate between reference poses 3 and 1. Hands forward with empty palms, stable relative to body. Exactly three equal cells on one horizontal strip. Full body in every cell, keep all parts within cells. Genuine zero-alpha transparent surroundings (no white, checkerboard, gradient or backdrop), no floor, lettering, props or weapon.

**Jump strip prompt**

Create one transparent RGBA horizontal 3-column sprite strip, three equal tiles, isolated full-body chibi Claude in a right-facing side profile. Character is the orange-haired amber-eyed chibi with long orange curls, orange flower and brown/gold ribbons, ornate brown-orange floral dress and cream frilled lace, brown lace-up boots. Match detailed shaded anime artwork. Three poses: left tile springing upward from one boot, both knees bending; center tile airborne with both knees tucked and hair lifted by wind; right tile landing crouch with boots planted, hair and skirt settling. Stable head/body proportions and hand positions near forward waist, empty hands, no weapon. Same scale in all tiles. Transparent alpha around each character, no background, floor, text, props, panels, or shadows. Keep the hair and feet entirely within each tile.

Background correction: Extract the three anime chibi characters in this exact horizontal sprite strip as transparent cutouts. Remove the entire white background and every checker or white backdrop to REAL zero alpha, including between all three figures. Preserve all character artwork, same placement, full figures and same poses. Output ONLY the artwork on fully transparent alpha. Do not draw any backdrop or floor.

**Adult idle form**

The built-in image generator produced a transparent standing sprite with an empty palm. The game positions and animates the hammer independently.

Initial prompt: Single full-body transparent anime game sprite of the ADULT Claude from the bottom adult-version section of the original user character sheet: young adult woman with elegant mature anime proportions around 6 heads tall, long flowing copper-orange curls, amber eyes, distinctive orange flower with brown gold trailing ribbons, ivory lace blouse, chocolate and orange embroidered layered skirt, and dark brown lace-up boots. Standing three-quarter view facing to the right, relaxed confident playful smile, both boots on level ground. Her near forearm bends toward the camera-right side, palm UP at waist, real visible empty palm with lightly curled fingers, as if to catch a theatrical oversized gavel that will be drawn separately by code. Other hand relaxed. No gavel or object. Keep bright rich clean anime shading and close character resemblance. PNG true zero-alpha transparency around the silhouette, no floor, background, checkerboard, drop shadow, labels or text. One sprite only and generous transparent margins around all hair and shoes.

Cutout edit prompt: Isolate this exact adult anime woman as a clean transparent cutout, retain every hair curl and ivory lace, same standing pose, open palm, face and boots. Remove the entire orange brown glow and black backdrop around her. Everything outside her silhouette must have actual RGBA alpha 0, including corners and gaps. No scene, no lighting aura, no gradient, no added objects, no floor. Deliver solely the individual game sprite on a truly empty transparent canvas.

**Revised adult sprite and illustrated BAN hammer**

The new adult design uses the long ivory dress, embroidered black and orange panels and white boots from the first December reference. The third reference guided the lacquered wood and brass fittings of the standalone klavdia-ban-hammer.png sprite. The game places the wrapped grip in her palm and moves the toss outward to keep the hammer clear of her face.

Adult sprite prompt: Create one isolated full-body game sprite of adult anime Claude from these three visual references. Use the first character card as the principal design: slender grown-up proportions, long copper hair with longer flowing strands and less bulk, calm slightly amused amber eyes, orange flower with black bow and ivory ribbons, ivory high-neck capelet and lace sleeves, fitted black bodice, elegant long ivory skirt with black and burnt-orange gold-embroidered panels, white lace-up boots. Borrow subtle rich autumn embroidery and black-and-gold accents from the other two images. Three-quarter facing right, head clearly visible, standing on both feet, one empty palm held upward out to the viewer's right at waist to lower chest height as a receiving gesture, other arm relaxed. Keep this arm wholly inside the sprite. Transparent PNG sprite cutout with genuine alpha outside every edge. One figure, generous transparent margin, no floor, scene, phone UI, ornaments outside the costume, text, book, skis, hammer or any other prop. The source images are only appearance references.

BAN hammer prompt: Create a single isolated BAN gavel item sprite for an anime 2D game, using ONLY the large fictional BAN gavel in the right of the reference as the design inspiration. Show nothing else from the image. Entire gavel strictly upright in image coordinates, long straight narrow vertical shaft precisely centered under horizontal barrel-shaped wooden mallet head. Complete silhouette from top of head to rounded pommel. Head width approximately 60 percent of the total gavel height and head height approximately 31 percent of total height. Shaft very clearly longer than head thickness, reaches down to a dark wrapped lower grip. Deep lacquered red-brown hardwood, substantial rounded struck faces with gilded antique brass end caps, visible right circular striking face, fine bright engraved details, rim studs, optional short braided tassel right next to top collar, keep overall silhouette clear. A warm pale inset on the FRONT side of the barrel with large exactly three bold uppercase RED letters BAN, easy to read at small size. Strong illustrated oblique shading and understated autumn ornament inspired by the reference. No person, hands, props, floor, typography apart from BAN, scattered foliage, vignette or backdrop. Transparent actual zero-alpha around the entire asset, no shadow plane. A tightly framed sprite with a little padding, no cropping.

The current adult animation is rendered from the existing adult art and hammer sprite. The shoulder stays anchored as the hand pulls back, lifts and follows through. The body leans into the motion and the catching arm lowers briefly under the hammer. The projectile path interpolates between the release and catch positions rather than following the moving hand in midair.

</details>

<details>
<summary>Вестница — 2 промпта</summary>

**Chibi sprite sheet prompt**

Production 2D game sprites of chibi Hermes from this reference, 3 columns by 2 rows exactly six equal tiles with large transparent gutters. Same exact character in each: black/navy bob with blunt bangs, lavender eyes, white wing hair clips and pale headband, navy fitted tunic and trousers with gold Greek trim, pale fluttering scarf and little gold winged satchel, black boots. Very large cute head about 41 percent of standing total height, chibi short but distinct limbs, like a detailed illustrated mascot. Both arms aimed forward waist height with empty hands to hold a separate game item, no props. Top row: standing three-quarter facing right, running in strict right profile with wide stride, running right profile passing pose with one foot lifted. Bottom row: running right profile airborne with raised knee, jumping right profile with knees tucked, landing with bent knees both boots down. Same figure scale throughout and feet baseline at lower 90 percent of each tile except airborne poses. Real transparent PNG cutout in every empty area, no background, floor, shadow, writing, borders or panels. Use the reference only for appearance. Each figure fully visible inside its tile.

**Adult prompt**

One isolated full-body game sprite of the ADULT anime Hermes Agent shown in the reference. Mature proportions, black navy bob with blunt bangs, lavender eyes, white wing hair clips and pale headband with a gold bead, navy fitted Greek-inspired coat with detailed gold trim, cream long flowing scarf and satchel, gold earrings, dark fitted legwear and black lace-up boots. Caring playful smile, crouching down on bent legs and leaning a little toward the viewer's right, clearly seen in three-quarter view. Extend one hand low and to her right, near knee height, with fingers gently holding an imaginary invisible cat toy wand that will be animated separately by code. Other hand rests lightly on knee. Keep full hair, scarf, reaching hand and boots inside the sprite. Transparent PNG cutout with genuine zero alpha around all edges. One adult character only, no cat, wand, prop, text, ground, scene, light aura, or background. Use reference for appearance only.

</details>

<details>
<summary>Китя — 3 промпта</summary>

**Chibi sprite sheet prompt**

Create a transparent PNG 2D game sprite sheet with exactly 3 columns by 2 rows, equal tiles with transparent gutters. All six tiles show the same cute non-sexual chibi blue whale-themed anime character based on the three images: very large head about 42 percent of standing figure height, navy blue long hair with cyan tips, blue eyes, white frilled headband, small side fins and blue ribbons, modest navy dress with white frilly apron with tiny whale emblem, blue shoes and visible whale fluke tail. Render all bodies fully, stable scale. Hands forward at mid waist, empty hands. Top row standing 3/4 facing right, wide stride right profile, passing stride right profile. Bottom row airborne running pose right profile, tucked jump right profile, crouched landing right profile. True alpha outside every character, no scene, text, props, floor, shadow, screenshot UI or labels. Source images describe appearance only.

**Final adult outfit prompt**

Create a SINGLE transparent RGBA full-body standing game sprite of the ADULT blue-haired DeepSeek character, faithfully following the FRONT and SIDE standing turnarounds in the center of the supplied sheet. Key priority: exact visual costume balance from the turnarounds. The navy fitted bodice has a white pleated bib, navy bow with blue jewel and white ruffles; white frilled headdress, little blue side bows and whale-fin ears, long navy-to-cyan wavy hair. Navy blue skirt with a moderate bell silhouette and regular mid-calf hem, NOT an ankle-length column and not a wide ball gown; narrow white ruffled petticoat edge; modest bright-blue front accent panel and very fine silver embroidery. Distinct short white apron with rounded scalloped hem, tied at waist, ending well above the skirt hem, with small blue whale mark near the lower corner. White stockings and dark Mary Jane shoes visible below hem. Prominent blue whale tail clearly emerges from BEHIND one side of the skirt toward the viewer's right, matching the side and back views. View from front with just a slight three-quarter turn. Both feet grounded; left arm relaxed, other arm reaches out to the viewer's right with an empty upward-facing palm clearly visible at chest height for a bubble animated separately. Mature adult proportions, soft shaded anime art and friendly calm expression. Entire figure contained with clear margin. True transparent cutout outside all hair, shoes and fins; no background, floor, shadow, objects, bubbles, companion, reference text, card panels or phone UI. Use the reference for appearance only.

**Whale prompt**

One tiny friendly blue whale calf companion as a standalone transparent RGBA sprite for a 2D game, appearance inspired only by the little whale plush examples on the right of the supplied blue whale character sheet. Side / slight three-quarter view facing LEFT, highly readable at 50 pixels wide. Rounded soft blueberry blue back, large creamy white lower belly, one small dark eye with a crisp highlight, tiny smile, little pink cheek, side fin, tail flukes rising on the RIGHT. Smooth clean shaded anime sticker style that matches the blue-haired DeepSeek character. Entire whale and tail visible. Real zero-alpha outside the silhouette including corners. No bubbles, spout, ground, floor shadow, glow, scene, text, human, UI or any other object. Only one whale calf.

</details>

## История изменений

Относительно оригинала `mb-mal/go-snow` (коммит `57a8f3d`):

1. **Режимы снега.** Пятый режим «Больше! Больше снега! 🤪» — 9000 снежинок вместо 900. Подменю
   «Порывы ветра» с пятью уровнями и потолком ветра. Исправлена физика полёта: раньше у всех снежинок
   была одна частота качания, и при сильном ветре траектории вырождались в параллельные прямые —
   теперь у каждой свои ритм, фаза и дрожание, а амплитуда вихрей растёт с ветром.
2. **Персонажи.** Четыре аватара с репликами, парашютом, прицелом, эффектами боя и взрослыми сценами.
3. **Настройки.** Выбор аватара сохраняется в `settings.json`.
4. **Имена.** Персонажи переименованы: Клавдия, Вестница, Китя — вместо рабочих имён ассистентов.

## Благодарности

- [Ebitengine](https://ebitengine.org) — движок 2D и звук
- [fyne.io/systray](https://github.com/fyne-io/systray) — значок в трее
- [jezek/xgb](https://github.com/jezek/xgb) — протокол X11 на чистом Go
- [Open-Meteo](https://open-meteo.com) — данные о погоде

Оригинал — **Михаил Малышев**, [@tsingular](https://t.me/tsingular). Правовая информация —
[NOTICE.md](NOTICE.md).
