Quick Start

клонируйте репозиторий:﻿

bash
git clone 
cd avito task

запустите сервис: make dockerRun

Сервис будет доступен по адресу: http://localhost:8080.


Проект следует принципам чистой архитектуры:﻿

cmd/ — точка входа приложения﻿

internal/ports/ — HTTP обработчики и маршрутизация﻿

internal/domain/ — бизнес-логика и интерфейсы﻿

internal/service/ — реализация бизнес-логики﻿

internal/storage/ — работа с БД и репозитории﻿

pkg/ — переиспользуемые пакеты

Основные возможности
API Endpoints

POST /team/add — создание команды﻿

GET /team/get — получение команды﻿

POST /teams/{team_name}/deactivate — массовая деактивация команды (дополнительное задание)﻿

POST /pullRequest/create — создание PR с автоматическим назначением ревьюеров﻿

POST /pullRequest/merge — merge PR (идемпотентная операция)﻿

POST /pullRequest/reassign — переназначение ревьюера﻿

POST /pullRequest/safeReassign — безопасное переназначение неактивных ревьюеров (дополнительное задание)﻿

POST /users/setIsActive — установка статуса активности пользователя﻿

GET /users/getReview — получение списка PR пользователя﻿

GET /stats — статистика по пользователям, PR и командам (дополнительное задание)﻿

Тестирование
Unit тесты

bash
make testAll

База данных

PostgreSQL с миграциями через migrate/migrate

Миграции применяются автоматически при запуске через docker-compose.﻿
Технологии

    Go 1.25.3

— язык программирования﻿

PostgreSQL
— база данных﻿

Gin ﻿
— HTTP framework﻿

oapi-codegen
— генерация кода из OpenAPI

Docker & Docker Compose﻿
— контейнеризация﻿
Нагрузочное тестирование

Для запуска:

bash
make dockerRun - проект полностью запуститься сам


[translate:Ну честное слово, когда составляете задачку то составляйте нормально, тут не понятно что можно от себя добавить а что нет, стремно что решение не примут, но как я понял, я и так завалил это, так как времени не хватило]
