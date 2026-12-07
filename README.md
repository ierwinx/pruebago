# Control Escolar — Laravel for Go

Aplicación de control escolar (alumnos, calificaciones, boletas en PDF, bitácora, tokens de API y dispositivos) hecha con **[Laravel for Go](https://laravel.com/go/docs)** en el backend e **Inertia + React + TypeScript + Tailwind** en el frontend.

Es la versión en Go de un mismo proyecto que también existe en Rust ([pruebarust](https://github.com/ierwinx/pruebarust)), para comparar los dos frameworks con la misma aplicación.

## Requisitos

- Go (la versión que indica `go.mod`)
- Node.js y npm
- PostgreSQL

## Instalación

```bash
cp .env.example .env
go run . key:generate      # escribe APP_KEY en .env
npm install && npm run build
go run . migrate --seed
```

## Servidor HTTPS en el puerto 443

Al iniciar el servidor, la aplicación levanta HTTPS en el puerto **443** con un certificado autofirmado:

```bash
go run .            # o: laravel dev
```

```
Certificado autofirmado creado en storage/certs/localhost.crt
HTTPS en https://localhost → http://127.0.0.1:8000
Server running at `http://127.0.0.1:8000`. Press Ctrl+C to stop.
```

Abre **https://localhost**.

### Cómo funciona

Laravel for Go (v0.2) solo sirve HTTP y no deja conectar TLS a su servidor, que es el que se encarga del apagado ordenado, las *ticks* y el trabajo en segundo plano. Por eso [`https/https.go`](https/https.go) recibe HTTPS en el puerto 443 dentro del mismo proceso y reenvía cada petición al servidor del framework en `127.0.0.1:SERVER_PORT`, agregando los encabezados `X-Forwarded-For`, `-Host` y `-Proto`. `bootstrap/app.go` confía en esos encabezados solo cuando vienen de loopback, así que la app sabe que la petición es segura: las cookies salen con `Secure` y las respuestas llevan HSTS.

| Variable | Valor por defecto | Para qué sirve |
|---|---|---|
| `HTTPS_PORT` | *(vacío)* | Puerto HTTPS. Si está vacío, solo se sirve HTTP. |
| `HTTPS_HOST` | *(todas las interfaces)* | Dirección donde escucha HTTPS. |
| `HTTPS_CERT` | `storage/certs/localhost.crt` | Certificado (PEM). Se genera si no existe. |
| `HTTPS_KEY` | `storage/certs/localhost.key` | Llave privada (PEM). |
| `SERVER_PORT` | `8000` | Puerto HTTP interno del framework. |

- **macOS** deja abrir el puerto 443 sin `sudo` solo si se escucha en todas las interfaces, por eso `HTTPS_HOST` va vacío. Si lo fijas a `127.0.0.1`, necesitarás `sudo`.
- El certificado es **autofirmado**: el navegador mostrará una advertencia. Para que macOS confíe en él:

  ```bash
  sudo security add-trusted-cert -d -r trustRoot -k /Library/Keychains/System.keychain storage/certs/localhost.crt
  ```

- `storage/certs/` está en `.gitignore`: la llave privada nunca se sube al repositorio.
- En producción usa un certificado real (por ejemplo, Let's Encrypt) o un balanceador que termine TLS.

> **Postgres.app:** si la primera petición tarda ~30 s y falla, Postgres.app está esperando que permitas la conexión del binario nuevo. Acepta el aviso o desactiva *"Ask for permission when apps connect"* en sus ajustes.

## Comandos útiles

```bash
go test ./...          # pruebas
go vet ./...           # análisis estático
go run . route:list    # rutas
go run . queue:work    # worker de colas
npm run types:check    # TypeScript
```

## ¿Por qué Laravel for Go?

### Ventajas de Go como lenguaje

- **Un solo binario estático.** `go build` produce un ejecutable sin dependencias; desplegar es copiar un archivo. La compilación cruzada es directa con `GOOS`/`GOARCH`.
- **Compilación muy rápida.** El ciclo editar → compilar → probar se siente como un lenguaje interpretado, y con `laravel dev` la app se recarga sola.
- **Concurrencia simple.** Cada petición corre en su propia goroutine; las goroutines y los canales hacen fácil el trabajo concurrente sin *callbacks* ni `async`.
- **Bajo consumo de memoria y arranque instantáneo**, ideal para contenedores y escalar a cero.
- **Biblioteca estándar muy completa**: `net/http`, `crypto/tls`, `crypto/x509`… El servidor HTTPS de este proyecto usa solo la biblioteca estándar, incluida la generación del certificado.
- **Lenguaje pequeño y legible.** Se aprende rápido y el código de distintos equipos se parece, gracias también a `gofmt`.

### Ventajas del framework

- **Todo incluido, al estilo Laravel**: rutas, validación, ORM, migraciones, *seeders* y *factories*, sesiones, caché, colas, *workflows* durables, eventos, correo, SMS, notificaciones, *broadcasting* e Inertia.
- **Productividad conocida.** Si vienes de Laravel en PHP, los conceptos (middleware, políticas, `migrate`, `queue:work`) se sienten familiares.
- **Seguridad por defecto**: CSRF, cookies cifradas, *hashing* de contraseñas, limitación de peticiones y validación de proxies de confianza.
- **Pruebas de primera clase**: cliente HTTP de pruebas y *fakes* de colas, correo y demás subsistemas.
- **Integración con Inertia + React**: una SPA sin tener que construir ni versionar una API aparte.
- **Apagado ordenado**: termina las peticiones en curso antes de cerrar.

### Desventajas a considerar

- **Framework joven (v0.2).** La API puede cambiar entre versiones y hay menos ejemplos y paquetes que en Laravel para PHP o en frameworks de Go como Gin o Echo.
- **No sirve TLS por sí mismo**; por eso este proyecto agrega su propio frente HTTPS.
- **No es Laravel para PHP**: los conceptos se parecen, pero la API es distinta y no se puede copiar código de PHP.
- **Go es más verboso** en el manejo de errores (`if err != nil`) y menos expresivo con los tipos que Rust.

## Licencia

MIT. Consulta [LICENSE.md](LICENSE.md).
