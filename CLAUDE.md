# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`pm` — консольная утилита на Go для хранения профилей проектов и мгновенного подъёма привычного рабочего окружения в `tmux` (сессия с набором окон, например `claude` + пустой `zsh`, открытых в директории проекта). Работает на любом Linux с tmux ≥ 3.0 (включая WSL2), WSL-специфичного кода нет.

Module path: `github.com/zavu1on/pm`.

## Commands

```bash
make build             # go build -o bin/pm .
make install           # go install .
make test              # go test ./...
make test-integration  # go test -tags integration ./...  (требует реальный tmux)
make cover             # go test -cover ./...
make vet               # go vet ./...
```

Запуск одного теста: `go test ./internal/cli/ -run TestOpen_Existing -v`.

Интеграционные тесты пакета `tmux` (`internal/tmux/integration_test.go`, тег `integration`) поднимают реальный tmux-сервер на изолированном сокете (`-L pm-test-<random>`) и убирают его в `t.Cleanup`; пропускаются, если `tmux` не найден в PATH.

## Architecture

Слоистая структура с внедрением зависимостей через `cli.Deps` — весь пакет `cli` работает только через абстракции и никогда напрямую не обращается к `os.Stdout`, `os.Getenv`, `exec` или huh. Это ключ к тестируемости: у каждой команды CLI есть табличные тесты с fake `SessionManager`, fake `Prompter` и `bytes.Buffer` вместо реальных stdout/stderr.

```
internal/
├── profile/   # Profile, Window, Validate, ValidateName, SanitizeName; Store (Load/Save/Get/Add/Remove, ConfigPath)
├── tmux/      # Client + Runner-интерфейс (реальный exec vs fake в тестах); вся логика работы с tmux CLI
├── prompt/    # интерфейс Prompter + реализация на charmbracelet/huh; pure.go — чистые функции визарда (валидаторы, дефолты)
└── cli/       # App{Deps}.Run(args) int — диспетчер команд, коды выхода, parseInterspersed
```

- `main.go` — единственное место, собирающее реальные зависимости (`defaultDeps()`) и передающее их в `cli.New(deps).Run(os.Args[1:])`.
- `cli.SessionManager` и `cli.Prompter` — интерфейсы, которые `tmux.Client` и `prompt.New()` реализуют; в тестах CLI подменяются фейками.
- Каждая подкоманда — свой `*.go` файл в `internal/cli/` (list.go, add.go, remove.go, start.go, stop.go, help.go, completion.go) со своим `flag.FlagSet` (`flag.ContinueOnError`, вывод в `Deps.Stderr`, а не в глобальный `os.Stderr`).

### tmux-специфичные инварианты (см. `internal/tmux/tmux.go`)

- **Точное совпадение имени сессии**: везде используется target `=<name>` (например, `-t =api`), иначе tmux матчит по префиксу и может задеть `api-v2`.
- **Адресация окон по ID** (`@N` из `-P -F '#{window_id}'`), а не по номеру — у пользователя может быть нестандартный `base-index`.
- **Команда в окне запускается через `send-keys`**, а не как аргумент `new-window` — иначе окно закроется вместе с завершением команды.
- Алгоритм создания сессии (`CreateSession`): `new-session` для первого окна → `new-window` для остальных → `send-keys` для окон с непустой командой → `select-window` на первое окно. При ошибке на любом шаге после `new-session` — откат через `kill-session`.
- `ListSessions`: если tmux-сервер не запущен (`no server running` / `error connecting` в stderr), это пустое множество, а не ошибка.

### Формат `profiles.json`

Путь по приоритету: `$PM_CONFIG` (тесты/CI) → `$XDG_CONFIG_HOME/pm/profiles.json` → `~/.config/pm/profiles.json`. Атомарная запись (temp file + rename) в `internal/profile/store.go`. Имена профилей и окон: `^[A-Za-z0-9_-]{1,32}$` (без `.`/`:`/пробелов — ломают tmux target и автодополнение).

### Флаги после позиционных аргументов

Стандартный `flag` останавливает разбор на первом позиционном аргументе, поэтому `pm rm api -y` без обработки не увидит `-y`. Используется `parseInterspersed` (`internal/cli/app.go`) — гоняет `fs.Parse` в цикле, вытаскивая позиционные аргументы по одному.

### Коды выхода

| Код | Значение |
|---|---|
| 0 | Успех, включая «нечего делать» |
| 1 | Ошибка выполнения (профиль не найден, битый конфиг, ошибка tmux) |
| 2 | Ошибка использования (неизвестная команда, лишний аргумент, неверный флаг) |
| 130 | Отменено пользователем (Ctrl+C в huh → `prompt.ErrCancelled`) |

Все сообщения — на русском; ошибки в stderr в формате `pm: <сообщение>`, всё остальное в stdout.

## Reference docs

- `README.md` — пользовательская документация (установка, команды, формат конфига).
- `PLAN.md` — исходный подробный план реализации (для истории; описывает то же, что уже реализовано в коде).
- `SPEC.md` — исходное ТЗ от пользователя, инструкционный промт; **на него нельзя ссылаться из кода/других файлов** (пометка в самом файле).
