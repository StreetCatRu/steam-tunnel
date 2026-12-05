\# steam-tunnel



> Split-tunnel для Steam: только трафик Steam — через прокси или с фрагментацией TLS, остальное — напрямую.



\[!\[License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

\[!\[Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)



\## Что это



`steam-tunnel` — кроссплатформенный клиентский оркестратор, который направляет

\*\*только трафик Steam\*\* через один из двух режимов обхода:



\- \*\*`fragment`\*\* — фрагментация TLS ClientHello. Работает \*\*без сервера\*\*, бесплатно.

&#x20; Помогает против пассивной SNI-фильтрации и DNS-подмены. Не помогает против

&#x20; блокировки по IP и активного зондирования.

\- \*\*`split`\*\* — VLESS + Reality через ваш VPS. Надёжно, но требует сервер

&#x20; (3–5 €/мес). Помогает и против активного DPI.

\- \*\*`cloudflare`\*\* — бесплатный proxy через Cloudflare Workers. Не требует

&#x20; своего сервера, развёртывается за 5 минут. Помогает против DPI.



Остальной трафик (браузер, банки, локалка, другие игры) идёт \*\*напрямую\*\* —

пинг в других приложениях не страдает.



\## Важно: проект не предоставляет серверов



`steam-tunnel` — это \*\*клиент\*\*. Он не даёт серверы, подписки и не является

VPN-сервисом. Для режима `split` вам нужен \*\*свой\*\* VPS (или подписка VLESS).

Для режима `fragment` сервер не нужен вообще.



Автор не несёт ответственности за использование. Инструмент — для личного

применения.



\## Возможности



\- Split tunneling по доменам Steam и процессам `steam.exe` / `steamwebhelper.exe`.

\- Два режима: `fragment` (без сервера) и `split` (VLESS+Reality).

\- Честный `status`: проверяет живой процесс, а не только pid-файл.

\- `explain` — покажет, какое правило сработает для домена или процесса.

\- `up` / `down` / `status` — простой жизненный цикл.

\- `install` / `uninstall` — установка одной командой (Windows).

\- Конфиг в одном файле `config.toml`, секреты не попадают в git.



\## Требования



\- \*\*Go 1.23+\*\* (для сборки из исходников) или готовый бинарник из релизов.

\- \*\*sing-box\*\* — скачайте с \[официального релиза](https://github.com/SagerNet/sing-box/releases)

&#x20; (`sing-box-\*-windows-amd64.zip` для Windows), положите `sing-box.exe` рядом

&#x20; с `steam-tunnel.exe`.

\- Для режима `split` — свой VPS с Xray+Reality \*\*или\*\* подписка VLESS.



\## Быстрый старт (режим `fragment`, без сервера)



```cmd

:: 1. Скачайте sing-box.exe и положите в папку проекта

:: 2. Соберите (или возьмите бинарник из релизов)

go build -o steam-tunnel.exe ./cmd/steam-tunnel



:: 3. Создайте конфиг

steam-tunnel.exe init



:: 4. Включите режим fragment (откройте config.toml, поставьте mode = "fragment")

:: 5. Запустите

steam-tunnel.exe up



:: 6. Проверьте

steam-tunnel.exe status

```



Остановить:

```cmd

steam-tunnel.exe down

```



\## Быстрый старт (режим `split`, через VPS)



1\. Арендуйте VPS (Hetzner, Vultr, Aeza и т.п.), поднимите Xray+Reality

&#x20;  (инструкция — в `docs/SERVER.md`, появится в v0.2).

2\. Получите `uuid`, `public\_key`, `short\_id`, `sni`.

3\. Откройте `config.toml` и заполните:

&#x20;  ```toml

&#x20;  server = "your.server.example"

&#x20;  port = 443

&#x20;  protocol = "vless-reality"

&#x20;  mode = "split"

&#x20;  uuid = "d3a5b8e1-..."

&#x20;  public\_key = "..."

&#x20;  short\_id = "..."

&#x20;  sni = "www.microsoft.com"

&#x20;  ```

4\. Запустите:

&#x20;  ```cmd

&#x20;  steam-tunnel.exe up

&#x20;  steam-tunnel.exe status

&#x20;  ```



\## Команды



| Команда | Что делает |

|---|---|

| `init` | Создать `config.toml` с настройками по умолчанию |

| `up` | Сгенерировать конфиг sing-box и запустить туннель |

| `down` | Остановить туннель |

| `status` | Показать состояние: запущен ли, какой режим, сервер |

| `status --check` | Проверить доступность Steam API через туннель |

| `explain <domain-or-process>` | Показать, какое правило сработает |

| `install` | Установить steam-tunnel в LOCALAPPDATA и добавить в PATH |

| `uninstall` | Удалить steam-tunnel из системы |

| `version` | Показать версию, git-хеш, дату сборки |



\## Установка одной командой



Самый простой способ — команда `install`. Она сама скачает `steam-tunnel.exe`

и `sing-box.exe` с GitHub, установит в `%LOCALAPPDATA%\steam-tunnel\`

и добавит папку в PATH.



```cmd

:: Установить (скачает всё само)

steam-tunnel install



:: Перезапустите терминал, затем:

steam-tunnel init

steam-tunnel up

steam-tunnel status

steam-tunnel down

steam-tunnel uninstall

```



\## Бесплатный proxy (Cloudflare Workers)



Режим `cloudflare` использует Cloudflare Workers — бесплатный edge-proxy

по всему миру. Не требует своего сервера.



### 1. Развернуть worker



```cmd

:: 1. Установить wrangler (нужен Node.js)

npm install -g wrangler



:: 2. Войти в Cloudflare

wrangler login



:: 3. Развернуть worker

wrangler deploy cloudflare-worker.js

```



Получите URL вида: `https://your-worker.your-subdomain.workers.dev`



### 2. Настроить steam-tunnel



```toml

mode = "cloudflare"

worker_url = "https://your-worker.your-subdomain.workers.dev"

```



### 3. Запустить



```cmd

steam-tunnel up

steam-tunnel status

```



\## Пример `explain`



```cmd

> steam-tunnel.exe explain store.steampowered.com

input:    store.steampowered.com

type:     domain

match:    steam domain

outbound: proxy

fragment: yes (tls\_fragment: true)

reason:   matched steam domain rule



> steam-tunnel.exe explain steam.exe

input:    steam.exe

type:     process

match:    steam process

outbound: proxy

fragment: yes (tls\_fragment: true)

reason:   matched steam process rule



> steam-tunnel.exe explain example.com

input:    example.com

type:     domain

match:    none (final rule)

outbound: direct

fragment: no

reason:   no rule matched, traffic goes directly

```



\## Конфигурация



`config.toml` в папке проекта (не коммитится, в `.gitignore`):



```toml

server = ""                  # адрес VPS (только для mode = "split")

port = 443

protocol = "vless-reality"

mode = "split"               # "split" (через VPS) или "fragment" (без сервера)

uuid = ""                    # только для split

public\_key = ""              # только для split

short\_id = ""                # только для split

sni = "www.microsoft.com"    # маскировочный домен для Reality

fragment\_size = 100          # reserved, пока не используется

fragment\_fallback\_ms = 10    # reserved, пока не используется

```



\## Ограничения



\- `fragment` \*\*не помогает\*\* против блокировки по IP и активного зондирования.

&#x20; Это защита от пассивной SNI-фильтрации. Для надёжного обхода используйте `split`.

\- `split` требует свой VPS или подписку. Проект \*\*не предоставляет\*\* серверы.

\- Windows-first: на Linux/macOS код собирается, но пути к `sing-box` и

&#x20; проверка процесса (`kill -0`) менее обкатаны.

\- Тонкая настройка `fragment\_size` / `fragment\_fallback\_ms` пока не применяется

&#x20; (sing-box 1.11+ использует свои дефолты через `tls\_fragment: true`).



\## Дисклеймер



Инструмент для личного использования. Автор не предоставляет инфраструктуру

(серверы, подписки) и не несёт ответственности за применение. Обход блокировок

для личного использования не является нарушением закона; распространение

платных сервисов обхода — отдельная история и не входит в scope проекта.



\## Лицензия



MIT — см. \[LICENSE](LICENSE).

