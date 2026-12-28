# Аналитика цен · продвинутый уровень

Сервис на Go принимает архив с CSV, добавляет цены в PostgreSQL и возвращает все записи в ZIP. HTTP обслуживает стандартная библиотека Go. Для транзакционной загрузки используется PostgreSQL COPY через lib/pq. При ошибке в CSV вся загрузка откатывается.

## Локальный запуск

Нужны Go 1.23.3 или новее, Bash, PostgreSQL с psql, для тестов — curl, zip, unzip, tar и grep. Команды выполняются из корня репозитория в Bash. Для Windows подходят Git Bash с установленными утилитами или WSL.

Для новой выделенной учебной базы запустите в psql от администратора один раз, если роль и база ещё не созданы:

```sql
CREATE ROLE validator LOGIN PASSWORD 'val1dat0r';
CREATE DATABASE "project-sem-1" OWNER validator;
```

В GitHub Actions база и роль уже созданы как сервис PostgreSQL. Скрипт подготовки загружает зависимости Go, собирает сервер и создаёт таблицу prices без удаления предыдущих данных.

```bash
bash scripts/prepare.sh
bash scripts/run.sh
```

По умолчанию API слушает 127.0.0.1:8080. Остановить локальный процесс можно через Ctrl+C. После изменения исходников повторите подготовку. В CI сервер запускается в фоне. Для запуска без Bash при наличии базы и роли выполните `go run .`.

Параметры окружения — `HTTP_ADDR`, `POSTGRES_HOST` (localhost), `POSTGRES_PORT` (5432), `POSTGRES_USER` (validator), `POSTGRES_PASSWORD` (учебный пароль выше), `POSTGRES_DB` (project-sem-1) и `POSTGRES_SSLMODE` (disable для локальной базы). Используйте отдельную учебную базу. У API нет авторизации.

## Запросы

POST /api/v0/prices принимает одно вложение в поле file или архив в теле запроса. Принимаются ZIP по умолчанию, `?type=zip` и `?type=tar` без gzip. Архив до 32 МиБ, один CSV до 64 МиБ, UTF-8. Заголовок — `id,name,category,price,create_date`. Дата имеет вид 2024-01-31, цена записана с десятичной точкой. Повторный импорт добавляет строки заново.

```bash
api=http://127.0.0.1:8080/api/v0/prices
curl -fsS -F 'file=@sample_data.zip' "$api"
tar -cf bin/prices.tar -C sample_data data.csv
curl -fsS -F 'file=@bin/prices.tar' "$api?type=tar"
curl -fsS "$api" -o bin/export.zip
unzip -p bin/export.zip data.csv
```

На пустой базе первый запрос возвращает `{"total_items":12,"total_categories":5,"total_price":4740.39}`. total_items считает строки текущей загрузки. total_categories и total_price описывают всю таблицу после импорта. GET без параметров возвращает ZIP с data.csv в корне. Неподдерживаемый тип, повреждённый архив или неверный заголовок CSV дают HTTP 400.

## Проверка

```bash
go test ./...
go vet ./...
bash scripts/tests.sh 2
```

Сначала запустите сервер. Штатный скрипт использует localhost:8080 и учебную PostgreSQL на 5432, добавляет тестовые строки. Запускайте его на отдельной учебной базе. В GitHub Actions проверьте именно шаг Test Level 2. Итоговый зелёный статус всего workflow возможен при успехе любого уровня.

## Удалённое развёртывание

Для отдельной учебной ВМ Debian/Ubuntu с systemd, доступом в сеть, уже проверенным ключом хоста в known_hosts и правом sudo без пароля. Нужны ssh и scp на локальной машине. Укажите параметры в текущем сеансе Bash, ключ не копируйте в проект.

```bash
read -rp 'IPv4 учебной ВМ: ' VM_IP
read -rp 'Пользователь SSH: ' VM_USER
read -rp 'Путь к ключу SSH: ' SSH_KEY
export VM_IP VM_USER SSH_KEY
bash scripts/run.sh --deploy
```

Скрипт определяет архитектуру, собирает Linux-бинарник и передаёт его и install-vm.sh по SSH. На учебной ВМ устанавливает PostgreSQL, создаёт недостающие роль и БД, устанавливает службу semester-prices, проверяет GET и печатает IP. Существующий пароль роли не изменяется. Повторный запуск обновляет службу. На общей или рабочей машине этот сценарий не предназначен для запуска.

Сервис доступен внутри ВМ. Для доступа с компьютера откройте туннель и используйте локальный порт 18080:

```bash
ssh -i "$SSH_KEY" -N -L 18080:127.0.0.1:8080 "$VM_USER@$VM_IP"
```

В другом окне — `curl -fsS http://127.0.0.1:18080/api/v0/prices -o vm-export.zip`. Для диагностики на ВМ выполните `sudo journalctl -u semester-prices -n 50`.
