# Banking Transactions API (Go + GORM + PostgreSQL)

REST API que permite crear transacciones y consultarlas por rango de fecha con saldo acumulado (running balance).

## Herramientas que se utilizo

| Tecnología  | Uso                        |
|-------------|----------------------------|
| Go 1.21+    | Lenguaje                   |
| Gorilla Mux | Router HTTP                |
| GORM        | ORM                        |
| PostgreSQL  | Base de datos              |
| godotenv    | Variables de entorno       |


# 🚀 Instalación y ejecución

### 1️⃣ Clonar repositorio
```bash
git clone https://github.com/KevinQuirogaa/BankingAPIGo.git
cd BankingAPIGo
```

### 2️⃣  Configurar variables de entorno
Crear o modifciar el archivo .env en la raíz del proyecto:

```.env
DB_HOST=localhost
DB_PORT=5432
DB_USER=tu_usuario
DB_PASSWORD=tu_password
DB_NAME=BankingDb
DB_SSLMODE=disable
```

### 3️⃣   Ejecutar la aplicación
Al ejecutar la aplicacion por defecto esta con el puerto :3000
```bash
go run main.go
go run .
```

# 📊 Instrucciones para probar los endpoints

| Método | URL                                             | Descripción                                    |
|--------|-------------------------------------------------|------------------------------------------------|
| POST   | `/transactions`                                | Crear transacción                              |
| GET    | `/transactions?from=YYYY-MM-DD&to=YYYY-MM-DD`  | Listar por rango con running balance           |

## 📌 Endpoint: Crear transacción

**Método:** `POST`  
**URL:** `/transactions`  
**Descripción:** Crea una nueva transacción en el sistema.  

### 📝 Body (raw JSON)
```json
{
    "account_id": 10,
    "amount": 1000,
    "currency": "COP",
    "type": "withdrawal",
    "description": "Transport"
}
```

## 📌 Endpoint: Listar transacciones por rango de fechas

**Método:** `GET`  
**URL:** `/transactions?from=YYYY-MM-DD&to=YYYY-MM-DD`  
**Descripción:** Obtiene todas las transacciones en el rango de fechas especificado e incluye el *running balance*.  

### 📝 Parámetros de consulta (query params)
- `from` → Fecha inicial (formato `YYYY-MM-DD`)  
- `to` → Fecha final (formato `YYYY-MM-DD`)  

### 📥 Ejemplo de Request
```http
GET /transactions?from=2025-08-25&to=2025-08-25
```

### 📝 Ejemplo de respuuesta (raw JSON)
```json
{
    {
        "id": 11,
        "account_id": 0,
        "amount": 1000,
        "currency": "COP",
        "type": "withdrawal",
        "description": "Transport",
        "created_at": "2025-08-25T10:59:09.413596-05:00",
        "running_balance": 701087.46
    },
    {
        "id": 10,
        "account_id": 0,
        "amount": 1000,
        "currency": "COP",
        "type": "withdrawal",
        "description": "Transport",
        "created_at": "2025-08-25T09:45:08.707039-05:00",
        "running_balance": 702087.46
    },
    {
        "id": 9,
        "account_id": 0,
        "amount": 12.3,
        "currency": "EUR",
        "type": "withdrawal",
        "description": "Lunch",
        "created_at": "2025-08-25T09:44:59.429904-05:00",
        "running_balance": 703087.46
    },
}
