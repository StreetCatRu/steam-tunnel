\# ARCHITECTURE



\## Компоненты



\- \*\*CLI (cobra)\*\* — команды `init/up/down/status/explain/install/uninstall`.

\- \*\*config\*\* — чтение/запись `config.toml` (TOML + структура + keyring в будущем).

\- \*\*singbox\*\* — генерация `sing-box.json` и управление процессом (`Start/Stop/IsRunning`).

\- \*\*policy\*\* — движок правил и `explain` (то же, что уходит в sing-box, но в Go).

\- \*\*installer\*\* — установка/удаление на Windows: копирование бинарников, PATH, start menu.



\## Потоки



1\. `up` → `config.Load` → `singbox.WriteConfig` → `singbox.Start`.

2\. `down` → `singbox.Stop` (через pid-файл, с проверкой живого процесса).

3\. `status` → `singbox.IsRunning` (честно, через `tasklist`/`kill -0`).

4\. `explain` → `policy.Explain` (без запуска sing-box).

5\. `install` → `installer.Install` (копирует бинарники в LOCALAPPDATA, добавляет PATH).

6\. `uninstall` → `installer.Uninstall` (удаляет бинарники, PATH, start menu).



\## Режимы



\- `split`: outbound `vless` + Reality + uTLS; правила → `proxy`.

\- `fragment`: outbound `direct`; правила → `proxy` + `tls\_fragment: true`.



\## Дорожная карта



\- v0.1 — текущее: `init/up/down/status/explain`, `split` + `fragment`, честный `IsRunning`.

\- v0.2 — `docs/SERVER.md` (Xray+Reality), `setup-server`, парсинг `vless://`-ссылок.

\- v0.3 — пул серверов, health-check через туннель, автовыбор режима.

\- v1.0 — GUI (Tauri), профили, релизы с подписью.

