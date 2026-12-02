# Практична робота №4 — REST API «Реєстр пристроїв» на Go

## Мета
Зробити невеликий REST API на Go, який приймає HTTP-запити, зберігає пристрої в пам’яті та повертає дані у форматі JSON.

## Що це за програма
Це HTTP-сервер, який працює на порту **8080** і має три операції:

- отримати список усіх пристроїв;
- створити новий пристрій;
- отримати один пристрій за його `id`.

Дані зберігаються **в пам’яті**. Це означає, що після перезапуску сервера всі створені пристрої зникнуть.

## Що потрібно встановити

### Go
1. Завантажити з офіційного сайту: <https://go.dev/dl/>
2. Встановити **Windows installer** (`.msi`).
3. Перевірити в PowerShell:

```powershell
go version
```

Має бути щось на кшталт:

```text
go version go1.27.4 windows/amd64
```

### Бібліотека Chi
Для маршрутизації використовується `github.com/go-chi/chi/v5`. Вона вже записана в `go.mod`, тому окремо нічого шукати не треба.

При першому запуску Go сам скачає її з інтернету. Якщо хочеться зробити це заздалегідь:

```powershell
go mod download
```


- `main.go` — запускає сервер і підключає маршрути.
- `domain/device.go` — описує, як виглядає пристрій.
- `repository/device_repository.go` — зберігає пристрої та працює з ними.
- `handler/device_handler.go` — приймає HTTP-запити й віддає відповіді.

## Як запустити

```powershell
cd "C:\Users\chris\pr4_go"
go run .
```

Після запуску в консолі буде щось таке:

```text
=== Мережевий реєстр пристроїв (Device Registry API) ===
[СЕРВЕР] Ініціалізація сховища даних (sync.RWMutex: active)
[СЕРВЕР] Маршрути Chi змонтовано на префіксі /api/v1/devices
[СЕРВЕР] HTTP-сервер запущено на порту :8080...
```

Сервер працює, поки його не зупинити через `Ctrl + C`.

## Які є ендпоінти

| Метод | Адреса | Що робить |
|---|---|---|
| `GET` | `/api/v1/devices` | Повертає список усіх пристроїв |
| `POST` | `/api/v1/devices` | Створює новий пристрій |
| `GET` | `/api/v1/devices/{id}` | Повертає один пристрій за `id` |

## Як перевірити через PowerShell

### Отримати список

```powershell
Invoke-RestMethod http://localhost:8080/api/v1/devices
```

Спочатку список буде порожній:

```json
[]
```

### Створити пристрій

```powershell
$body = @{
    name = "router-1"
    ip_address = "10.0.0.1"
    type = "router"
} | ConvertTo-Json

Invoke-RestMethod -Method Post `
    -Uri "http://localhost:8080/api/v1/devices" `
    -Body $body `
    -ContentType "application/json"
```

Відповідь:

```json
{
  "id": "dev-001",
  "name": "router-1",
  "ip_address": "10.0.0.1",
  "type": "router",
  "status": "offline",
  "updated_at": "2026-12-02T17:27:15.6465118Z"
}
```

### Отримати один пристрій

```powershell
Invoke-RestMethod http://localhost:8080/api/v1/devices/dev-001
```

### Перевірити неіснуючий пристрій

```powershell
Invoke-RestMethod http://localhost:8080/api/v1/devices/dev-999
```

Буде помилка `404 Not Found` і JSON з поясненням:

```json
{
  "error": "Device with ID 'dev-999' does not exist in registry"
}
```

## Як перевірити через curl

У PowerShell краще писати `curl.exe`, щоб не було плутанини з вбудованим `curl`.

```powershell
curl.exe http://localhost:8080/api/v1/devices
```

```powershell
curl.exe -X POST http://localhost:8080/api/v1/devices `
  -H "Content-Type: application/json" `
  -d "{\"name\":\"router-1\",\"ip_address\":\"10.0.0.1\",\"type\":\"router\"}"
```

```powershell
curl.exe http://localhost:8080/api/v1/devices/dev-001
```

## Які поля є у пристрою

| Поле | Обов’язкове | Що означає |
|---|---|---|
| `id` | генерується сервером | Унікальний ідентифікатор, наприклад `dev-001` |
| `name` | так | Назва пристрою |
| `ip_address` | так | IP-адреса |
| `type` | так | Тип пристрою, наприклад `router`, `switch`, `server` |
| `status` | ні | Стан пристрою. Якщо не передати — буде `offline` |
| `updated_at` | генерується сервером | Час останнього оновлення |

## Розбір коду

### 1. `main.go` — запуск сервера

```go
repo := repository.NewInMemoryDeviceRepository()
```

Створюється сховище, яке тримає пристрої в пам’яті.

```go
r := chi.NewRouter()
r.Mount("/api/v1/devices", handler.NewDeviceHandler(repo).Routes())
```

`chi.NewRouter()` створює роутер — об’єкт, який вирішує, який код викликати для конкретної адреси.

`r.Mount(...)` підключає всі маршрути пристроїв за префіксом `/api/v1/devices`.

```go
log.Fatal(http.ListenAndServe(":8080", r))
```

`http.ListenAndServe` запускає HTTP-сервер на порту `8080`. `log.Fatal` зупинить програму, якщо сервер не зможе запуститися.

### 2. `domain/device.go` — модель пристрою

```go
type Device struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    IPAddress string    `json:"ip_address"`
    Type      string    `json:"type"`
    Status    string    `json:"status"`
    UpdatedAt time.Time `json:"updated_at"`
}
```

Це структура — простий опис одного пристрою. Те, що написано в лапках після `json:`, визначає назву поля у JSON-відповіді. Наприклад, `IPAddress` у Go буде `ip_address` у JSON.

### 3. `repository/device_repository.go` — зберігання даних

```go
type DeviceRepository interface {
    GetAll() []domain.Device
    GetByID(id string) (domain.Device, bool)
    Create(device domain.Device) error
}
```

Це інтерфейс — список дій, які повинно вміти сховище. Завдяки цьому handler не знає, як саме зберігаються дані. Сьогодні це пам’ять, завтра можна зробити базу даних.

```go
type InMemoryDeviceRepository struct {
    mu      sync.RWMutex
    devices map[string]domain.Device
}
```

- `devices` — це map, де ключ — `id`, а значення — сам пристрій.
- `mu` — «замок», який не дає двом запитам одночасно змінювати дані й зламати їх.

`sync.RWMutex` дозволяє:

- багатьом запитам одночасно **читати** дані;
- тільки одному запиту **змінювати** дані.

Це важливо, бо HTTP-сервер обробляє запити паралельно.

#### `GetAll`

```go
list := make([]domain.Device, 0, len(r.devices))
for _, d := range r.devices {
    list = append(list, d)
}
sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
```

Спочатку всі пристрої з map переносяться в slice (масив). Потім список сортується за `id`, щоб відповідь була стабільною.

#### `GetByID`

```go
d, ok := r.devices[id]
return d, ok
```

Простий пошук у map. Друге значення `ok` показує, чи знайшовся пристрій.

#### `Create`

```go
if _, exists := r.devices[device.ID]; exists {
    return ErrAlreadyExists
}
r.devices[device.ID] = device
```

Спочатку перевіряється, чи немає вже пристрою з таким `id`. Якщо немає — додаємо.

### 4. `handler/device_handler.go` — обробка HTTP

```go
type DeviceHandler struct {
    repo    repository.DeviceRepository
    counter atomic.Int64
}
```

Handler знає про сховище `repo` і має лічильник `counter`, який допомагає створювати `id` на кшталт `dev-001`, `dev-002` тощо.

`atomic.Int64` — безпечний лічильник для паралельних запитів. Якщо два клієнти одночасно створять пристрій, вони не отримають однаковий номер.

#### Маршрути

```go
r.Get("/", h.List)
r.Post("/", h.Create)
r.Get("/{id}", h.GetByID)
```

- `GET /` — список;
- `POST /` — створення;
- `GET /{id}` — один пристрій.

#### `List`

```go
writeJSON(w, http.StatusOK, h.repo.GetAll())
```

Бере всі пристрої зі сховища й віддає їх зі статусом `200 OK`.

#### `GetByID`

```go
id := chi.URLParam(r, "id")
device, ok := h.repo.GetByID(id)
if !ok {
    writeJSON(w, http.StatusNotFound, ...)
    return
}
```

`chi.URLParam` дістає `id` з адреси. Якщо пристрою немає — повертається `404`.

#### `Create`

```go
var req createDeviceRequest
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
    writeJSON(w, http.StatusBadRequest, ...)
    return
}
```

Сервер читає JSON із тіла запиту. Якщо JSON неправильний — `400 Bad Request`.

Далі перевіряються обов’язкові поля:

```go
if strings.TrimSpace(req.Name) == "" { missing = append(missing, "name") }
```

Якщо чогось не вистачає — сервер повертає `400` і пише, яких полів немає.

Якщо `status` не передали:

```go
status := req.Status
if status == "" {
    status = "offline"
}
```

Тоді статус автоматично стає `offline`.

`id` створюється так:

```go
ID: fmt.Sprintf("dev-%03d", h.counter.Add(1))
```

`%03d` означає «число з трьома цифрами, з нулями спереду». Тому виходить `dev-001`, а не `dev-1`.

Після створення:

```go
writeJSON(w, http.StatusCreated, device)
```

Повертається `201 Created` — тобто «новий об’єкт успішно створено».

#### `writeJSON`

```go
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(status)
enc := json.NewEncoder(w)
enc.SetIndent("", "  ")
_ = enc.Encode(v)
```

Ця функція:

- каже клієнту, що відповідь у JSON;
- ставить потрібний статус-код;
- перетворює Go-структуру в JSON;
- робить відповідь читабельною з відступами.

## Статус-коди

| Код | Коли використовується |
|---|---|
| `200 OK` | Список або один пристрій успішно отримано |
| `201 Created` | Новий пристрій успішно створено |
| `400 Bad Request` | Неправильний JSON або не вистачає обов’язкових полів |
| `404 Not Found` | Пристрою з таким `id` немає |
| `409 Conflict` | Пристрій з таким `id` уже існує |

## Обмеження цієї версії

- Дані зберігаються тільки в пам’яті.
- Після перезапуску сервера все зникає.
- Немає оновлення (`PUT`/`PATCH`) і видалення (`DELETE`).
- Немає бази даних.
- Немає авторизації.

Це нормально для навчальної практичної: головне — показати структуру REST API і роботу з HTTP.

## Висновок
Практична показує, як на Go зібрати простий REST API: окремо описати модель, окремо сховище, окремо обробники запитів. Завдяки `chi` маршрути виглядають чисто, а завдяки `sync.RWMutex` та `atomic.Int64` сервер коректно працює навіть тоді, коли запити приходять одночасно.
