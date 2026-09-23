# План реализации: консольная утилита `pm` (Project Manager)

Документ самодостаточен: в нём есть всё, что нужно для реализации. Выполняй этапы по порядку. Каждый этап заканчивается зелёными тестами (`go test ./...`) и собранным бинарником.

---

## 1. Цель

`pm` хранит профили проектов и одной командой поднимает для проекта привычное рабочее окружение в tmux: сессию с набором окон (например, окно с `claude` и пустое окно с zsh), открытых в директории проекта. Если сессия уже существует, `pm` подключается к ней.

Окружение: WSL2 (Ubuntu), zsh, tmux ≥ 3.0. Специфичного для WSL кода нет, и проверять, что утилита запущена именно в WSL, **не нужно**: она работает на любом Linux, где есть tmux.

---

## 2. Команды и поведение

| Команда | Алиас | Описание |
|---|---|---|
| `pm list` | `pm ls` | Таблица профилей со статусом сессии |
| `pm add` | — | Интерактивный визард создания профиля |
| `pm remove [-y] [<name>]` | `pm rm` | Удаление профиля |
| `pm open [<name>]` | — | Создать сессию или подключиться к существующей |
| `pm close [<name>]` | — | `tmux kill-session` |
| `pm help [<command>]` | `pm -h`, `pm --help` | Справка |
| `pm completion zsh` | — | Выводит скрипт автодополнения для zsh |
| `pm __complete profiles` | — | Скрытая служебная команда для автодополнения, в help не выводится |

`pm` без аргументов выводит общую справку и завершается с кодом 0.

### 2.1. `pm list`
- Выводит таблицу через `text/tabwriter` с колонками `NAME`, `STATUS`, `PATH`, `WINDOWS`. Профили отсортированы по имени.
  - `STATUS`: `● running` или `○ stopped`. Если tmux не установлен, выводится `?` и одно предупреждение в stderr.
  - `WINDOWS`: имена окон через запятую, например `claude, shell`.
- Статусы получаются **одним** вызовом `tmux list-sessions -F '#{session_name}'`. Если tmux-сервер не запущен (stderr содержит `no server running` или `error connecting`), считается, что запущенных сессий нет, и это не ошибка.
- Если профилей нет: `Профилей пока нет. Создайте первый: pm add`, код 0.

### 2.2. `pm add` (визард)
Требуется интерактивный терминал: проверяй stdin через `golang.org/x/term.IsTerminal`. Если терминала нет, выведи ошибку и заверши работу с кодом 1.

Шаги:
1. **Имя профиля.** По умолчанию подставляется `basename(cwd)`, приведённое к допустимым символам. Проверки: формат (см. §3.2) и уникальность среди существующих профилей.
2. **Путь к проекту.** По умолчанию текущая директория. Поддерживается `~`. Путь должен существовать и быть директорией. Сохраняется абсолютный очищенный путь (`filepath.Abs` + `filepath.Clean`).
3. **Окна**, в цикле:
   - имя окна (обязательно, формат §3.2, уникально внутри профиля);
   - команда запуска (необязательно, placeholder `например: claude`; пустое значение означает просто оболочку);
   - confirm «Добавить ещё окно?».

   Должно быть минимум одно окно.
4. **Сводка** (имя, путь, окна с командами) и confirm «Сохранить профиль?».

`Ctrl+C` на любом шаге выводит `Отменено`, код 130, и ничего не сохраняется.

### 2.3. `pm remove [-y] [<name>]`
- Без `<name>` показывается интерактивный select по профилям. Если профилей нет, выводится сообщение, код 0.
- Профиль не найден: ошибка, код 1.
- **Сессия профиля запущена:** confirm «Сессия `<name>` запущена. Закрыть её и удалить профиль?». При согласии выполняются `kill-session` и удаление профиля, при отказе `Отменено`.
- **Сессия не запущена:** confirm «Удалить профиль `<name>`?».
- `-y` пропускает confirm: если сессия запущена, она закрывается, затем профиль удаляется.
- Нет TTY и нет `-y`: ошибка `требуется подтверждение: используйте -y`, код 1.

### 2.4. `pm open [<name>]`
- Без `<name>`: интерактивный select, в подписи к каждому профилю указан статус.
- Профиль не найден: ошибка, код 1.
- tmux не установлен: ошибка `tmux не найден в PATH`, код 1.
- Директория профиля не существует: ошибка с подсказкой (`pm remove` + `pm add`), код 1.
- Сессия не существует: создать её по алгоритму из §5.2, затем подключиться.
- Сессия существует: сразу подключиться. Если профиль изменился после создания сессии, окна **не** синхронизируются. Этот момент нужно указать в help.
- Подключение:
  - переменная `$TMUX` не пуста (мы внутри tmux): `tmux switch-client -t =<name>`;
  - иначе `syscall.Exec` в `tmux attach-session -t =<name>`. Процесс `pm` полностью заменяется на tmux, поэтому терминал корректно передаётся tmux.

### 2.5. `pm close [<name>]`
- Без `<name>`: интерактивный select **только по запущенным** сессиям профилей. Если запущенных нет: `Нет запущенных сессий`, код 0.
- Профиль не найден: ошибка, код 1.
- Сессия не запущена: `Сессия <name> не запущена`, код 0 (операция идемпотентна).
- Иначе `tmux kill-session -t =<name>` и сообщение `Сессия <name> закрыта`.

### 2.6. `pm help`
- `pm help`, `pm -h`, `pm --help`: общее описание, список команд с однострочным описанием, пути к конфигу, инструкция по включению автодополнения.
- `pm help <cmd>` и `pm <cmd> -h` показывают usage команды и её флаги (`FlagSet.PrintDefaults`).
- Неизвестная команда: `неизвестная команда "<x>". См. pm help`, код 2.

### 2.7. Коды выхода
| Код | Значение |
|---|---|
| 0 | Успех, в том числе «нечего делать» |
| 1 | Ошибка выполнения (профиль не найден, битый конфиг, ошибка tmux и т. д.) |
| 2 | Ошибка использования (неизвестная команда, лишние аргументы, неверный флаг) |
| 130 | Отменено пользователем |

Все ошибки выводятся в **stderr** в формате `pm: <сообщение>`, всё остальное в stdout. Язык сообщений — русский.

---

## 3. Модель данных и хранилище

### 3.1. Файл профилей
- Путь: `$PM_CONFIG`, если переменная задана (используется в тестах). Иначе `$XDG_CONFIG_HOME/pm/profiles.json`, иначе `~/.config/pm/profiles.json`.
- Формат:

```json
{
  "version": 1,
  "profiles": [
    {
      "name": "api",
      "path": "/home/mikhail/projects/api",
      "windows": [
        { "name": "claude", "command": "claude" },
        { "name": "shell",  "command": "" }
      ]
    }
  ]
}
```

- Файл отсутствует: пустой список, это не ошибка. Директория создаётся при первом сохранении (`0o755`), файл пишется с правами `0o644`.
- **Атомарная запись:** сначала во временный файл в той же директории (`os.CreateTemp`), затем `os.Rename`. Файл профилей не должен повреждаться, если запись прервалась.
- Битый JSON или неизвестная `version`: ошибка с путём к файлу. Файл **не перезаписывать**.
- JSON сохраняется с отступами (`json.MarshalIndent`), чтобы его было удобно править руками.

### 3.2. Валидация
- Имя профиля и имя окна: `^[A-Za-z0-9_-]{1,32}$`. Причина ограничения: tmux заменяет `.` и `:` в именах сессий, а пробелы ломают автодополнение.
- Имена профилей уникальны, имена окон уникальны внутри профиля.
- `path` абсолютный.
- `windows` содержит хотя бы одно окно.
- `Profile.Validate()` вызывается при добавлении профиля и при загрузке файла. Если в файле есть невалидный профиль, это ошибка загрузки с указанием имени профиля.

---

## 4. Технический стек

- Go (версия из `go version`, в `go.mod` указывается она же). Module path: `github.com/zavu1on/pm`.
- Разбор CLI: стандартный `flag`, отдельный `flag.FlagSet` на каждую подкоманду с `flag.ContinueOnError`. Вывод FlagSet направляется в stderr приложения, а не в глобальный `os.Stderr`, чтобы его можно было проверять в тестах.
- Интерактивный ввод: [`charmbracelet/huh`](https://github.com/charmbracelet/huh) (Input, Select, Confirm, валидация). **Прежде чем писать код**, проверь актуальный import path и мажорную версию (`go get`, README, `go doc`): у библиотек Charm бывают новые мажорные версии со сменой import path. Нужные возможности: `Validate` на полях, `WithAccessible`/`WithInput`/`WithOutput` у формы для тестов и `huh.ErrUserAborted` для обработки Ctrl+C.
- `golang.org/x/term` для проверки TTY.
- Других зависимостей нет: ни cobra, ни viper.

### 4.1. Флаги после позиционных аргументов
Стандартный `flag` прекращает разбор на первом позиционном аргументе, поэтому `pm rm api -y` без доработки не распознает `-y`. Нужен маленький хелпер:

```go
// parseInterspersed разбирает флаги в любом месте args и возвращает позиционные аргументы.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}
		positional = append(positional, args[0])
		args = args[1:]
	}
}
```
Покрыть тестами: `rm -y api`, `rm api -y`, `rm api`, `rm -- -weird`.

---

## 5. Работа с tmux

### 5.1. Важные детали
- **Точное совпадение имени сессии.** tmux сопоставляет `-t api` с сессией по префиксу, поэтому такой target может найти `api-v2`. Во всех target сессии используй `=<name>`, например `has-session -t =api`.
- **Не полагайся на номера окон:** у пользователя может быть задан `base-index 1`. Окна адресуются по их ID (`@N`), которые tmux возвращает через `-P -F '#{window_id}'`.
- **Команду запускай через `send-keys`, а не аргументом `new-window`.** Когда команда (например, `claude`) завершится, в окне останется живая оболочка. Если передать команду аргументом, окно закроется вместе с ней.

### 5.2. Алгоритм создания сессии
Для профиля `p` с окнами `w0..wn`:

```
id0 = tmux new-session -d -s <p.name> -n <w0.name> -c <p.path> -P -F '#{window_id}'
for i in 1..n:
    idi = tmux new-window -t =<p.name>: -n <wi.name> -c <p.path> -P -F '#{window_id}'
for each window with non-empty command:
    tmux send-keys -t <idi> <command> Enter
tmux select-window -t <id0>
```
Если любой шаг после `new-session` завершился ошибкой, выполни откат через `tmux kill-session -t =<name>` и верни исходную ошибку.

Команда передаётся в `send-keys` одним аргументом, строкой как есть: tmux «напечатает» её в оболочку. Экранировать ничего не нужно, так как `exec.Command` не использует shell.

### 5.3. Интерфейс

```go
package tmux

// Runner выполняет tmux с аргументами; подменяется в тестах.
type Runner interface {
	Run(args ...string) (stdout string, err error) // err содержит stderr tmux
	Exec(args ...string) error                     // syscall.Exec, заменяет процесс
}

type Client struct {
	runner Runner
	socket string // если не пусто — добавлять `-L <socket>` ко всем вызовам (для интеграционных тестов)
	getenv func(string) string
}

func (c *Client) Available() bool                              // exec.LookPath("tmux")
func (c *Client) ListSessions() (map[string]bool, error)       // "no server running" → пустое множество
func (c *Client) HasSession(name string) (bool, error)
func (c *Client) CreateSession(p profile.Profile) error        // §5.2 с откатом
func (c *Client) Attach(name string) error                     // switch-client или Exec attach
func (c *Client) KillSession(name string) error
```

---

## 6. Архитектура проекта

```
pm/
├── main.go                    // os.Exit(cli.New(defaultDeps()).Run(os.Args[1:]))
├── go.mod
├── Makefile
├── README.md
└── internal/
    ├── profile/
    │   ├── profile.go         // Profile, Window, Validate, ValidateName, SanitizeName
    │   ├── profile_test.go
    │   ├── store.go           // Store{path}: Load, Save, Get, Add, Remove; ConfigPath()
    │   └── store_test.go
    ├── tmux/
    │   ├── tmux.go            // Client, Runner, execRunner
    │   ├── tmux_test.go       // fake Runner: проверка последовательности команд
    │   └── integration_test.go// //go:build integration — реальный tmux на изолированном сокете
    ├── prompt/
    │   ├── prompt.go          // интерфейс Prompter + реализация на huh
    │   └── prompt_test.go
    └── cli/
        ├── app.go             // App{deps}, Run(args) int, диспетчер, parseInterspersed, коды выхода
        ├── list.go
        ├── add.go
        ├── remove.go
        ├── open.go
        ├── close.go
        ├── help.go
        ├── completion.go      // zsh-скрипт + __complete
        └── *_test.go
```

### 6.1. Внедрение зависимостей (ключ к тестируемости)

```go
package cli

type SessionManager interface {
	Available() bool
	ListSessions() (map[string]bool, error)
	HasSession(name string) (bool, error)
	CreateSession(p profile.Profile) error
	Attach(name string) error
	KillSession(name string) error
}

type Prompter interface {
	ProfileWizard(defaults profile.Profile, existingNames []string) (profile.Profile, error)
	Confirm(title string) (bool, error)
	Select(title string, options []prompt.Option) (string, error)
}

type Deps struct {
	Store       *profile.Store
	Tmux        SessionManager
	Prompt      Prompter
	Stdout      io.Writer
	Stderr      io.Writer
	Getwd       func() (string, error)
	IsTTY       func() bool
}
```
Код в `cli` не обращается напрямую к `os.Stdout`, `os.Getenv`, `exec` и huh: всё приходит через `Deps`.

Отмена ввода: `prompt` оборачивает `huh.ErrUserAborted` в собственную `prompt.ErrCancelled`. `cli` сопоставляет её с кодом 130.

---

## 7. Автодополнение (zsh)

`pm completion zsh` выводит скрипт. Пользователь подключает его в `~/.zshrc` **после** `compinit` (у oh-my-zsh это место после `source $ZSH/oh-my-zsh.sh`):

```zsh
eval "$(pm completion zsh)"
```

Скрипт:

```zsh
_pm() {
  local -a commands profiles
  commands=(
    'list:показать профили'
    'add:создать профиль'
    'remove:удалить профиль'
    'open:открыть профиль в tmux'
    'close:закрыть сессию профиля'
    'help:справка'
    'completion:скрипт автодополнения'
  )
  if (( CURRENT == 2 )); then
    _describe 'command' commands
    return
  fi
  case $words[2] in
    open|close|remove|rm)
      (( CURRENT == 3 )) || return
      profiles=(${(f)"$(pm __complete profiles 2>/dev/null)"})
      _describe 'profile' profiles
      ;;
    help)
      (( CURRENT == 3 )) && _describe 'command' commands
      ;;
    completion)
      (( CURRENT == 3 )) && compadd zsh
      ;;
  esac
}
compdef _pm pm
```

`pm __complete profiles` выводит по строке на профиль в формате `name:path`. Двоеточия в path экранируются как `\:`, потому что `_describe` использует `:` как разделитель. Команда не должна писать ничего в stderr и должна завершаться с кодом 0 даже при битом конфиге: сломанное автодополнение хуже пустого.

Hidden-команда `__complete` не показывается в help.

---

## 8. Тестирование

Цель: покрытие пакетов `profile`, `tmux`, `cli` ≥ 80% (`go test -cover ./...`). Тесты табличные, используют `t.TempDir()` и `t.Setenv`.

### 8.1. `profile`
- `ValidateName`: допустимые имена, пустое имя, длина 33, `.`, `:`, пробел, кириллица.
- `SanitizeName`: `"My Project.v2"` → `"My-Project-v2"`, пустой результат → `"project"`.
- `Profile.Validate`: нет окон, дубли окон, относительный path.
- Store: отсутствующий файл даёт пустой список; round-trip Save → Load; битый JSON даёт ошибку, и файл не изменяется (сравнить байты); неизвестная version; дубль при `Add`; `Remove` несуществующего профиля; после Save во временной директории не остаётся мусорных файлов; приоритет путей `PM_CONFIG` > `XDG_CONFIG_HOME` > `~/.config`.

### 8.2. `tmux` (fake Runner)
- `CreateSession` для 1 и для 3 окон: точная последовательность аргументов, включая `=name`, `-c path`, `send-keys` только для окон с командой и `select-window` по ID первого окна.
- Ошибка на `new-window` вызывает `kill-session`, наружу возвращается исходная ошибка.
- `ListSessions`: обычный вывод; `no server running` даёт пустое множество без ошибки; прочая ошибка пробрасывается.
- `Attach`: при `TMUX != ""` вызывается `switch-client`, иначе `Exec attach-session`.
- `socket != ""` добавляет `-L <socket>` в начало аргументов каждого вызова.

### 8.3. `tmux` интеграционные (`//go:build integration`)
- Пропускаются (`t.Skip`), если tmux не найден.
- Используют уникальный сокет (`-L pm-test-<random>`); в `t.Cleanup` выполняется `kill-server` на этом сокете. Пользовательские сессии не затрагиваются.
- `CreateSession`: через `list-windows -F '#{window_name} #{pane_current_path}'` проверить имена окон и рабочую директорию. `HasSession` возвращает true; после `KillSession` возвращает false.
- Проверка exact match: при наличии сессии `api-v2` вызов `HasSession("api")` возвращает false.
- Запуск: `go test -tags integration ./internal/tmux/`.

### 8.4. `cli` (fake SessionManager, fake Prompter, `bytes.Buffer`)
Для каждой команды проверяются код выхода, stdout и stderr во всех исходах из §2:
- `list`: пусто; несколько профилей со статусами; tmux недоступен.
- `add`: успех (профиль появился в Store); отмена (код 130, Store не изменился); нет TTY; отказ на шаге «Сохранить?».
- `remove`: не найден; сессия не запущена + подтверждение/отказ; сессия запущена + подтверждение (проверить, что `KillSession` вызван); `-y`; нет TTY без `-y`; без имени, то есть через select.
- `open`: не найден; tmux недоступен; директория удалена; новая сессия (`CreateSession` + `Attach`); существующая сессия (только `Attach`); без имени.
- `close`: не найден; не запущена (код 0); успех; без имени, когда нет запущенных сессий.
- `help`, `-h`, `help <cmd>`, неизвестная команда (код 2), лишние аргументы (код 2).
- `__complete profiles`: формат вывода и экранирование `:`; при битом конфиге пустой вывод и код 0.
- `completion zsh` выводит скрипт с `compdef _pm pm`; `completion bash` даёт код 2.
- `parseInterspersed` (§4.1).

### 8.5. `prompt`
Визард тонкий, поэтому основная логика (валидаторы, дефолты, сборка `Profile`) вынесена в чистые функции и покрыта unit-тестами. Если huh поддерживает accessible-режим с `WithInput`, добавь один smoke-тест визарда со скриптованным вводом. Если это окажется хрупким, ограничься тестами чистых функций и **явно упомяни это в итоговом отчёте**.

---

## 9. Этапы реализации

Каждый этап завершается при выполнении условий: `go vet ./...` без замечаний, `go test ./...` зелёный, `go build` успешен.

1. **Каркас.** `go mod init github.com/zavu1on/pm`, структура директорий, `main.go`, `cli.App` с диспетчером, `help` и обработкой неизвестной команды, `parseInterspersed`, Makefile. Тесты для help и диспетчера.
2. **Профили и хранилище.** Пакет `profile` целиком (§3) с тестами §8.1.
3. **`pm list`** со статусами через fake SessionManager.
4. **Клиент tmux.** Пакет `tmux` (§5) с unit-тестами §8.2 и интеграционными §8.3.
5. **`pm open` / `pm close`**, включая интерактивный select (сначала можно сделать без select, а затем добавить его вместе с этапом 6).
6. **Prompter и `pm add`.** Реализация на huh, визард §2.2, тесты §8.4 и §8.5.
7. **`pm remove`** с подтверждениями и `-y`.
8. **Автодополнение.** `completion zsh` и `__complete`. Проверить руками в zsh: `pm open <Tab>` предлагает профили.
9. **Документация.** README со следующим содержимым: установка (`go install ./...` или `make install`), подключение автодополнения, пример сессии, формат `profiles.json`, коды выхода.
10. **Финальная проверка.** Прогон ручного сценария из §10 и `go test -cover ./...`.

### Makefile
```make
build:            ## go build -o bin/pm .
install:          ## go install .
test:             ## go test ./...
test-integration: ## go test -tags integration ./...
cover:            ## go test -cover ./...
vet:              ## go vet ./...
```

---

## 10. Ручной сценарий приёмки

```bash
make install
eval "$(pm completion zsh)"
pm                       # общая справка
pm list                  # «Профилей пока нет…»
cd ~/projects/some-proj && pm add   # визард: имя по умолчанию some-proj, окна claude(claude) + shell()
pm list                  # some-proj ○ stopped
pm open <Tab>            # дополняется some-proj
pm open some-proj        # попадаем в tmux: 2 окна, активно первое, в нём запущен claude, оба в директории проекта
# внутри tmux, во втором окне:
pm list                  # some-proj ● running
pm open other            # switch-client на другую сессию (если профиль есть)
pm close some-proj
pm rm some-proj -y
pm open nope             # pm: профиль "nope" не найден (код 1)
pm foo                   # неизвестная команда (код 2)
```

---

## 11. Вне рамок (не реализовывать)

- Панели (split) внутри окон, раскладки.
- Отдельная рабочая директория для каждого окна (все окна открываются в `path` профиля).
- Команда `pm edit` (профиль правится через remove + add или вручную в JSON).
- Автодополнение для bash и fish.
- Синхронизация окон уже запущенной сессии с изменённым профилем.
- Неинтерактивный режим `pm add` через флаги.
