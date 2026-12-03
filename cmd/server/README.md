=== cf-splitgate-server ===

репо: https://github.com/LeksLuter/orbit-server-exit
ветка по умолчанию: main

Этот репозиторий — минимальный серверный выход Гатики для Flux Orbit.
Сервер — один предсобранный Linux-бинарник (amd64, statically linked),
слушающий один TCP-порт. Go в среде развёртывания не нужен.

Запуск (Orbit):
  cmd/server/server --config orbit-server.json [--listen 0.0.0.0:8443] [--prefer-ipv4]

Клиент подключается по TLS 1.3 с общим ключом (PSK) и открывает
потоки к публичным адресам. Трафик между вашим устройством и этим
выходом идёт через Туннель Гатики (см. реальный проект cf-splitgate).

Настройки Orbit:
  - ORBIT_RUNTIME: go (предсобранный бинарник, запускается как процесс)
  - BUILD_COMMAND: (пусто — бинарник уже в репо)
  - RUN_COMMAND: cmd/server/server --config orbit-server.json
  - APP_PORT: 8443

Конфиг сервера — orbit-server.json (НЕ коммитится в репо, передаётся орбиту
отдельно как секрет/файл конфигурации):
  - listen: адрес прослушивания, например 0.0.0.0:8443
  - psk: общий ключ (клиент получает его целиком из конфига)
  - cert_file / key_file: сертификат TLS
  - prefer_ipv4: открывать только IPv4-адреса цели
  - max_conns: лимит одновременных соединений
  - allow_ports / deny_ports: разрешённые/запрещённые порты

Флаги сервера:
  --config        путь к orbit-server.json (по умолчанию orbit-server.json)
  --listen        переопределить адрес прослушивания
  --prefer-ipv4   открывать только IPv4-адреса цели

Сервер готов к развёртыванию на Flux Orbit как Orbit-приложение (процесс, не статика).
