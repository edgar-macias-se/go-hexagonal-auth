# 🛡️ Go Secure Authentication Service

Un microservicio de autenticación robusto, escalable y listo para producción, escrito en **Go** siguiendo principios de **Arquitectura Hexagonal**.

Diseñado con la seguridad como prioridad, implementando las mejores prácticas de **OWASP** para la gestión de identidad, sesiones y protección contra ataques.

---

## 🚀 Key Security Highlights

Este no es solo un login básico. Este proyecto implementa capas de defensa en profundidad:

- **🔒 Arquitectura Hexagonal (Ports & Adapters):** Desacoplamiento total entre la lógica de negocio, la base de datos y la API HTTP. Código testable y mantenible.
- **🔑 Estrategia de Tokens Duales (JWT):**
  - **Access Token (15 min):** JWT firmado (HS256) de vida corta para minimizar riesgos en caso de robo.
  - **Refresh Token (7 días):** Token opaco rotativo almacenado en BD para renovar sesiones sin exponer credenciales.
- **🛡️ Protección contra Fuerza Bruta (Rate Limiting):** Middleware distribuido usando **Redis**. Bloquea IPs/Usuarios tras 5 intentos fallidos por 15 minutos.
- **🚫 Revocación de Tokens (Blacklisting):** Sistema de Logout real. Los JWTs se invalidan instantáneamente usando una lista negra en Redis con TTL automático.
- **🔐 Almacenamiento Seguro de Contraseñas:** Hashing con **Bcrypt** (Coste 14) para resistir ataques de rainbow tables y fuerza bruta.
- **🐳 Docker Multistage Build:** Imagen final basada en `distroless` (sin shell, sin herramientas) para reducir la superficie de ataque (<20MB).

---

## 🛠️ Tech Stack

- **Lenguaje:** Go (Golang) 1.23
- **Framework Web:** Gin Gonic
- **Base de Datos:** PostgreSQL 15
- **Caché & Rate Limiting:** Redis 7
- **ORM:** GORM
- **Configuración:** Viper
- **Infraestructura:** Docker & Docker Compose

---

## 📂 Estructura del Proyecto

El código sigue una estructura limpia y modular:

```text
.
├── cmd/api/            # Punto de entrada (Main)
├── internal/
│   ├── adapters/       # Implementaciones (Handlers HTTP, Repositorios Postgres/Redis)
│   ├── core/
│   │   ├── domain/     # Entidades del negocio (User, Token)
│   │   ├── ports/      # Interfaces (Contratos de Repositorios y Servicios)
│   │   └── services/   # Lógica de negocio pura (Auth, Hashing, Validaciones)
│   ├── config/         # Carga de variables de entorno
│   └── utils/          # Utilidades (Generador de random strings)
└── docker-compose.yml  # Orquestación de servicios
```

---

## ⚡ Quick Start

No necesitas instalar Go ni Postgres. Solo necesitas **Docker**.

### 1\. Clonar y Configurar

```bash
git clone [https://github.com/tu-usuario/auth-service.git](https://github.com/tu-usuario/auth-service.git)
cd auth-service

# Crear el archivo de entorno (Crea tu propio .env basado en este ejemplo)
echo "PORT=8080
DB_HOST=postgres
DB_USER=postgres
DB_PASSWORD=mysecretpassword
DB_NAME=auth_db
DB_PORT=5432
REDIS_HOST=redis
REDIS_PORT=6379
JWT_SECRET=cambia_esto_por_un_secreto_muy_largo_y_seguro" > .env
```

### 2\. Ejecutar con Docker Compose

```bash
docker compose up --build
```

La aplicación estará lista en `http://localhost:8080`.

---

## 🔌 API Endpoints

| Método | Endpoint         | Descripción                                     | Auth Requerida |
| :----- | :--------------- | :---------------------------------------------- | :------------- |
| `POST` | `/auth/register` | Crea un nuevo usuario                           | ❌ No          |
| `POST` | `/auth/login`    | Retorna Access y Refresh Tokens                 | ❌ No          |
| `POST` | `/auth/refresh`  | Obtiene nuevo Access Token usando Refresh Token | ❌ No          |
| `POST` | `/auth/logout`   | Invalida el token actual (Blacklist)            | ⚠️ Sí (Header) |
| `GET`  | `/api/profile`   | Ruta de ejemplo protegida                       | ✅ Sí (Bearer) |

### Ejemplo de uso (cURL)

**Registro:**

```bash
curl -X POST http://localhost:8080/auth/register \
-d '{"email": "user@example.com", "password": "securePass123", "role": "user"}'
```

**Login:**

```bash
curl -X POST http://localhost:8080/auth/login \
-d '{"email": "user@example.com", "password": "securePass123"}'
```

---

## 📝 Roadmap & Mejoras Futuras

- [ ] Implementar Tests Unitarios (Testify/Mockery).
- [ ] Añadir Logger estructurado (Zap/Logrus).
- [ ] Implementar recuperación de contraseña (Email Service).
- [ ] Soporte para OAuth2 (Google/GitHub Login).

---

Desarrollado con ❤️ y Go.
