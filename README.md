# LegalGen - Generador de Documentos Legales

SaaS para generación de documentos legales para freelancers y pequeñas empresas en Latinoamérica.

## 🚀 Quick Start

### Desarrollo Local

```bash
# Backend
cd legalgen
go mod tidy
go run cmd/server/main.go

# Frontend
cd frontend
npm install
npm run dev
```

### Producción (Docker)

```bash
docker-compose up -d
```

## 📋 Documentos Soportados

- Contrato de Prestación de Servicios
- Acuerdo de Confidencialidad (NDA)
- Factura / Recibo Profesional
- Términos y Condiciones
- Política de Privacidad
- Acuerdo de Terminación


## 📡 Endpoints API

| Método | Endpoint | Descripción |
|--------|----------|-------------|
| POST | /api/auth/register | Registro usuario |
| POST | /api/auth/login | Login |
| GET | /api/user/usage | Ver documentos usados |
| GET | /api/documents | Tipos disponibles |
| POST | /api/generate/contract | Generar contrato |
| POST | /api/generate/nda | Generar NDA |
| POST | /api/generate/invoice | Generar factura |
| POST | /api/generate/terms | Generar T&C |
| POST | /api/generate/privacy | Generar privacidad |
| POST | /api/generate/termination | Generar terminación |

## 🔐 Planes

- **Free**: 3 documentos (lifetime)
- **Premium**: Ilimitado (admin puede upgrading)

## 📁 Estructura del Proyecto

```
legalgen/
├── cmd/server/           # Entry point API
├── internal/
│   ├── config/           # Configuración
│   ├── db/               # PostgreSQL
│   ├── handlers/        # Endpoints
│   ├── middleware/       # Auth JWT
│   ├── models/           # Modelos datos
│   └── services/        # Lógica + PDF
├── frontend/            # React app
├── .github/workflows/  # CI/CD
└── docker-compose.yml
```

## 🐳 Docker

```bash
# Construir imagen
docker build -t legalgen .

# Ejecutar
docker-compose up -d

# Ver logs
docker-compose logs -f
```

## License

MIT