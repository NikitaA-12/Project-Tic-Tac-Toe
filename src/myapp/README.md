# Проект "Крестики-Нолики"

## 1. Проверка окружения

Перед началом работы убедитесь, что установлены все необходимые инструменты:

```bash
docker --version
docker-compose --version
go version
make --version
```

Если какая-либо из команд не найдена, установите недостающий инструмент перед продолжением.

---

## 2. Запуск проекта

### 2.1 Запуск базы данных PostgreSQL в Docker

Перейдите в директорию, где находится `docker-compose.yml` — обычно это `src/myapp/`:

```bash
cd src/myapp/
```

#### Вариант 1: Полная переустановка БД (рекомендуется при проблемах с портами или конфликтах)

Если порт **5432** занят:

```bash
# Проверить и освободить порт 5432
sudo lsof -i :5432
sudo lsof -i :5432 -t | xargs sudo kill -9
```

Если порт **8080** занят:

```bash
sudo lsof -i :8080
sudo lsof -i :8080 -t | xargs sudo kill -9
```

Затем выполните:

```bash
# Остановить и удалить все контейнеры
sudo docker stop $(sudo docker ps -aq) 2>/dev/null || true
sudo docker rm $(sudo docker ps -aq) 2>/dev/null || true

# Перезапустить Docker service (если нужно)
sudo systemctl restart docker

# Полная очистка и установка
make clean
make setup-docker-full
make force-init-db
make run-app
```

#### Вариант 2: Стандартная установка (рекомендуется для первого запуска)

```bash
make setup-docker-full
make check-db
make run-app
```

#### Вариант 3: Пошаговая установка

```bash
make init-db          # Инициализация скриптов БД
make setup-docker     # Запуск Docker Compose
make force-init-db    # Принудительная инициализация таблиц
make check-db         # Проверка подключения к БД
make run-app          # Запуск Go-приложения
```

#### Проверка состояния контейнера

```bash
sudo docker-compose ps
```

Ожидаемый результат:

```
Name                      Command              State           Ports         
-------------------------------------------------------------------------------------
tictactoe_postgres   docker-entrypoint.sh postgres   Up      0.0.0.0:5432->5432/tcp
```

#### Проверка здоровья БД

```bash
make health-check
make check-db
```

---

### 2.2 Запуск Go-приложения

Из директории `src/myapp/` выполните:

```bash
make run-app
```

При успешном запуске в логах должны появиться строки:

```
Successfully connected to PostgreSQL in Docker
Database tables initialized successfully  
Test game created successfully
Server started on http://localhost:8080
```

**Примечание:** Если приложение не стартует, проверьте логи на ошибки подключения к БД. Остановите приложение с помощью Ctrl+C для graceful shutdown.

---

## 3. Тестирование и демонстрация функциональности

Для тестирования используйте Postman, HTTPie или curl. Ниже приведены примеры запросов для демонстрации всех пунктов чек-листа. Все защищенные endpoints требуют JWT-токена в заголовке `Authorization: Bearer <token>`.

### 3.1 Авторизации

### Регистрация игрока

1. Откройте Postman и создайте новый запрос.  
2. Установите метод: **POST**  
3. Укажите URL: `http://localhost:8080/auth/signup`  
4. Перейдите во вкладку **Body → raw → JSON**  
5. Вставьте JSON-тело запроса:
   ```json
   {
     "login": "nikita",
     "password": "123456789"
   }
   ```
6. Нажмите **Send**.

Ожидаемый ответ:
```json
{
  "success": true,
  "message": "User registered successfully"
}
```

Если логин уже существует, сервер вернёт код **400** или **409**.

---

### Авторизация игрока

После регистрации необходимо авторизоваться, чтобы получить JWT-токен и UUID пользователя.

1. Создайте новый запрос (**POST**)  
2. URL: `http://localhost:8080/auth/signin`  
3. **Body → raw → JSON**  
   ```json
   {
     "login": "nikita",
     "password": "123456789"
   }
   ```
4. Нажмите **Send**.

Ожидаемый ответ:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user_id": "14b5540b-a268-48e2-afc3-b3cf1aa0b667"
}
```

> **Запомните `user_id` и токен**, они понадобятся для следующих запросов.

---

## 4. Создание новой игры

1. Создайте новый запрос (**POST**)  
2. URL: `http://localhost:8080/game`  
3. Во вкладке **Authorization** выберите **Bearer Token** и вставьте полученный JWT.  
4. В **Body → raw → JSON** вставьте тело запроса:
```json
{  
    "type": "vs_computer"
}
```
5. Нажмите **Send**.

Пример успешного ответа:
```json
{
    "id": "a0751688-4d83-4109-8643-5098f3a8114f",
    "player_x_id": "dc5175ba-4148-47ca-bed2-4e66765b5caf",
    "player_o_id": "00000000-0000-0000-0000-000000000000",
    "current_turn": "dc5175ba-4148-47ca-bed2-4e66765b5caf",
    "board": [
        [
            0,
            0,
            0
        ],
        [
            0,
            0,
            0
        ],
        [
            0,
            0,
            0
        ]
    ],
    "status": "playing",
    "type": "vs_computer",
    "winner_id": "00000000-0000-0000-0000-000000000000",
    "created_at": "2025-10-05T23:24:33.385190758+03:00",
    "updated_at": "2025-10-05T23:24:33.385190958+03:00"
}
```

---

## 5. Выполнение хода в игре

1. Создайте запрос (**POST**)   
2. URL: `http://localhost:8080/game/<game_id>/move`  
   *(замените `<game_id>` на значение из предыдущего ответа)*  
3. Во вкладке **Authorization** выберите **Bearer Token**, вставьте JWT.  
4. В **Body → raw → JSON** вставьте пример хода:

```json
{
  "row": 0,
  "col": 0
}
```

Пример успешного ответа:
```json
{
    "id": "a0751688-4d83-4109-8643-5098f3a8114f",
    "player_x_id": "dc5175ba-4148-47ca-bed2-4e66765b5caf",
    "player_o_id": "00000000-0000-0000-0000-000000000000",
    "current_turn": "dc5175ba-4148-47ca-bed2-4e66765b5caf",
    "board": [
        [
            1,
            0,
            0
        ],
        [
            0,
            2,
            0
        ],
        [
            0,
            0,
            0
        ]
    ],
    "status": "playing",
    "type": "vs_computer",
    "winner_id": "00000000-0000-0000-0000-000000000000",
    "created_at": "2025-10-05T23:24:33.38519+03:00",
    "updated_at": "2025-10-05T23:25:04.464492851+03:00"
}
```

Если токен недействителен, сервер вернёт **401 Unauthorized**.  
Для продолжения игры используйте обновлённую доску из последнего ответа.

---

## 6. Многопользовательская игра

Для проверки работы многопользовательского режима создайте двух пользователей (player1 и player2), как описано в разделе 3.1 Регистрация игрока. 

### 6.1 Создание игры первым игроком

1. Создайте новый запрос (POST)

2. URL: `http://localhost:8080/game`

3. Во вкладке Authorization выберите Bearer Token и вставьте JWT первого игрока (PLAYER1_JWT).

4. В Body → raw → JSON вставьте тело запроса:
```json
{
  "type": "vs_player"
}
```
5. Нажмите Send.

Пример успешного ответа:
```json
{
  "id": "c4219c0e-02a5-4fbb-b8df-fd5e80a7d7a4",
  "player_x_id": "PLAYER1_UUID",
  "player_o_id": "00000000-0000-0000-0000-000000000000",
  "current_turn": "PLAYER1_UUID",
  "board": [
    [0,0,0],
    [0,0,0],
    [0,0,0]
  ],
  "status": "waiting",
  "type": "vs_player",
  "winner_id": "00000000-0000-0000-0000-000000000000",
  "created_at": "2025-10-06T15:12:44.000Z",
  "updated_at": "2025-10-06T15:12:44.000Z"
}
```
Статус игры: waiting — ожидание второго игрока.

### 6.2 Присоединение второго игрока

1. Создайте новый запрос (GET)

2. `URL: http://localhost:8080/games/available`

3. Во вкладке Authorization выберите Bearer Token и вставьте JWT второго игрока (PLAYER2_JWT).

4. Нажмите Send, чтобы получить список доступных игр.

Пример ответа:
```json
[
    {
        "id": "617e212d-b2a2-4d3c-9c97-5c97aa2028c4",
        "player_x_id": "ae690e93-165d-448c-a709-28cef6250fb3",
        "player_o_id": "00000000-0000-0000-0000-000000000000",
        "current_turn": "ae690e93-165d-448c-a709-28cef6250fb3",
        "board": [
            [
                0,
                0,
                0
            ],
            [
                0,
                0,
                0
            ],
            [
                0,
                0,
                0
            ]
        ],
        "status": "waiting",
        "type": "vs_player",
        "winner_id": "00000000-0000-0000-0000-000000000000",
        "created_at": "2025-10-06T18:33:43.525543+03:00",
        "updated_at": "2025-10-06T18:33:43.525555+03:00"
    }
]
```
5. Скопируйте id найденной игры и выполните запрос на присоединение:
POST `http://localhost:8080/game/{game_id}/join`
(замените {game_id} на значение из ответа)

6. В Authorization вставьте JWT второго игрока (PLAYER2_JWT). 

Пример успешного ответа:
```json
{
    "id": "617e212d-b2a2-4d3c-9c97-5c97aa2028c4",
    "player_x_id": "ae690e93-165d-448c-a709-28cef6250fb3",
    "player_o_id": "ffbbee8c-4c4d-4627-a524-56079a5346fe",
    "current_turn": "ae690e93-165d-448c-a709-28cef6250fb3",
    "board": [
        [
            0,
            0,
            0
        ],
        [
            0,
            0,
            0
        ],
        [
            0,
            0,
            0
        ]
    ],
    "status": "playing",
    "type": "vs_player",
    "winner_id": "00000000-0000-0000-0000-000000000000",
    "created_at": "2025-10-06T18:33:43.525543+03:00",
    "updated_at": "2025-10-06T18:45:36.519276214+03:00"
}
```
После присоединения статус игры изменится на playing.

### 6.3 Выполнение ходов

Теперь игроки поочередно делают ходы.

1. Создайте запрос (POST)
2. URL: `http://localhost:8080/game/{game_id}/move`
3. Во вкладке Authorization вставьте токен текущего игрока (PLAYER1_JWT или PLAYER2_JWT).
4. В Body → raw → JSON вставьте пример хода:
```json
{
  "row": 0,
  "col": 0
}
```
5. Нажмите Send.

Пример ответа:
```json
{
    "id": "617e212d-b2a2-4d3c-9c97-5c97aa2028c4",
    "player_x_id": "ae690e93-165d-448c-a709-28cef6250fb3",
    "player_o_id": "ffbbee8c-4c4d-4627-a524-56079a5346fe",
    "current_turn": "ffbbee8c-4c4d-4627-a524-56079a5346fe",
    "board": [
        [
            1,
            0,
            0
        ],
        [
            0,
            0,
            0
        ],
        [
            0,
            0,
            0
        ]
    ],
    "status": "playing",
    "type": "vs_player",
    "winner_id": "00000000-0000-0000-0000-000000000000",
    "created_at": "2025-10-06T18:33:43.525543+03:00",
    "updated_at": "2025-10-06T19:07:14.622213867+03:00"
}
```
current_turn указывает, чей сейчас ход.
При каждом успешном ходе игра обновляется и ход передаётся следующему игроку.

### 6.4 Проверка состояния игры

1. Создайте запрос (GET)
2. URL: `http://localhost:8080/game/{game_id}`
3. Вставьте JWT любого из игроков.
4. Нажмите Send.

Пример ответа:
```json
{
    "id": "617e212d-b2a2-4d3c-9c97-5c97aa2028c4",
    "player_x_id": "ae690e93-165d-448c-a709-28cef6250fb3",
    "player_o_id": "ffbbee8c-4c4d-4627-a524-56079a5346fe",
    "current_turn": "ffbbee8c-4c4d-4627-a524-56079a5346fe",
    "board": [
        [
            1,
            0,
            0
        ],
        [
            0,
            0,
            0
        ],
        [
            0,
            0,
            0
        ]
    ],
    "status": "playing",
    "type": "vs_player",
    "winner_id": "00000000-0000-0000-0000-000000000000",
    "created_at": "2025-10-06T18:33:43.525543+03:00",
    "updated_at": "2025-10-06T19:07:14.622265+03:00"
}
```
Когда игра завершается, статус меняется на finished или draw,
а поле winner_id будет содержать UUID победителя.



```http
### Регистрация пользователя 1
POST http://localhost:8080/auth/signup
Content-Type: application/json

{
  "login": "player1",
  "password": "password123"
}

### Регистрация пользователя 2
POST http://localhost:8080/auth/signup
Content-Type: application/json

{
  "login": "player2",
  "password": "password123"
}

### Авторизация пользователя 1
POST http://localhost:8080/auth/signin
Content-Type: application/json

{
  "login": "player1",
  "password": "password123"
}

> {% 
    client.global.set("player1_token", response.body.token);
    client.global.set("player1_id", response.body.user_id);
%}

### Авторизация пользователя 2
POST http://localhost:8080/auth/signin
Content-Type: application/json

{
  "login": "player2",
  "password": "password123"
}

> {% 
    client.global.set("player2_token", response.body.token);
    client.global.set("player2_id", response.body.user_id);
%}

### Создать игру против компьютера
POST http://localhost:8080/game
Authorization: Bearer {{player1_token}}
Content-Type: application/json

{
  "type": "vs_computer"
}

> {%
    client.global.set("vs_computer_game_id", response.body.id);
%}

### Создать игру против другого игрока
POST http://localhost:8080/game
Authorization: Bearer {{player1_token}}
Content-Type: application/json

{
  "type": "vs_player"
}

> {%
    client.global.set("vs_player_game_id", response.body.id);
%}

### Получить доступные игры для присоединения
GET http://localhost:8080/games/available
Authorization: Bearer {{player2_token}}

### Присоединиться к игре (игрок 2 присоединяется к игре игрока 1)
POST http://localhost:8080/game/{{vs_player_game_id}}/join
Authorization: Bearer {{player2_token}}

### Получить информацию об игре
GET http://localhost:8080/game/{{vs_player_game_id}}
Authorization: Bearer {{player1_token}}

### Сделать ход в игре против компьютера (игрок 1)
POST http://localhost:8080/game/{{vs_computer_game_id}}/move
Authorization: Bearer {{player1_token}}
Content-Type: application/json

{
  "row": 0,
  "col": 1
}

### Сделать ход в многопользовательской игре (игрок 1 - крестики)
POST `http://localhost:8080/game/{{vs_player_game_id}}/move`
Authorization: Bearer {{player1_token}}
Content-Type: application/json

{
  "row": 0,
  "col": 0
}

### Сделать ход в многопользовательской игре (игрок 2 - нолики)
POST http://localhost:8080/game/{{vs_player_game_id}}/move
Authorization: Bearer {{player2_token}}
Content-Type: application/json

{
  "row": 0,
  "col": 1
}

### Получить список игр пользователя 1
GET http://localhost:8080/game
Authorization: Bearer {{player1_token}} 

### Получить список игр пользователя 2
GET http://localhost:8080/game
Authorization: Bearer {{player2_token}}

### Получить информацию о пользователе 1
GET http://localhost:8080/user/{{player1_id}}
Authorization: Bearer {{player1_token}} 

### Получить информацию о пользователе 2
GET http://localhost:8080/user/{{player2_id}}
Authorization: Bearer {{player2_token}}

### Обновление токена (опционально)
POST http://localhost:8080/auth/refresh
Authorization: Bearer {{player1_token}}
```

---

