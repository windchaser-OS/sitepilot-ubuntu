# SitePilot · Gestión de varios dominios en Ubuntu

[简体中文](../../README.md) · [English](README.en.md) · **Español** · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

**Aloja varios sitios en un servidor Ubuntu con una sola IPv4 pública.** Escribe un dominio en el navegador y sube un HTML o ZIP, o elige una aplicación local. SitePilot genera, valida y carga la configuración de Caddy. El panel solo escucha en la interfaz de bucle local. Para administrarlo a distancia usa un túnel SSH o el menú numérico de la terminal.

**1.4.1 · Versión de prueba** · [Probar el panel sin conexión](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [Descargar la calculadora](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [Paquetes y manual sin conexión](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [Historial de cambios](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

En GitHub pulsa **Download raw file** y abre el HTML descargado en tu navegador. La demo mide los archivos seleccionados y simula los recursos, sitios y comprobaciones. No sube archivos ni se conecta al servidor. Recarga para restablecerla. Para descargar copias reales inicia sesión en el panel de Ubuntu. No necesitas un lanzador de Windows. El manual descargable y las capturas están en chino. El panel y la terminal permiten cambiar de idioma.

**Uso diario.** Antes de publicar consulta el tamaño del sitio y de cada página y el espacio que quedaría. Usa **Actualizar sitio** para cambiar la portada u otra página conservando el resto. En **Mantenimiento** puedes ver CPU, memoria, disco, velocidades, visitas, tráfico y registros, comprobar sitios, descargar ambas versiones, revertir cambios, activar o desactivar sitios y validar y recargar las rutas.

## Cómo elegir un servidor

**Cuenta primero los sitios independientes y estima el tamaño y tráfico de sus páginas.** Si `example.com` y `www.example.com` comparten archivos, suma el tráfico de ambos y cuenta el espacio una sola vez. `/about` y `/posts/1` son rutas del mismo sitio.

Estas **estimaciones iniciales** para sitios estáticos de poco tráfico usan el máximo de cada intervalo, 100 vistas diarias por sitio y 30 días al mes. El pico suma las páginas por segundo de todos los sitios. Se añade un margen del 30% para disco y ancho de banda.

| Sitios | CPU / RAM | Una versión descomprimida por sitio | Transferencia por página | Pico total | Disco previsto | Salida en 30 días | Subida recomendada |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 pág./s | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 pág./s | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 pág./s | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 pág./s | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **Instalación pequeña.** Con una imagen mínima de Ubuntu en la nube y pocos sitios ligeros puedes evaluar 1 GiB. Para instalar desde cero y dejar margen a las actualizaciones y tareas de fondo, considera 2 GiB o más y revisa los [requisitos de Ubuntu](https://ubuntu.com/server/docs/reference/installation/system-requirements/). Las cifras de CPU y RAM no garantizan rendimiento ni latencia.
- **Proxy inverso.** Añade a la tabla los máximos de CPU y memoria y el almacenamiento persistente de aplicaciones, cachés y bases de datos. Una aplicación compartida por diez dominios cuenta una vez. Diez aplicaciones independientes se suman. Si necesitan 2 GiB y la entrada otros 2 GiB, parte de 4 GiB.
- **Límites.** Hasta 200 sitios incluidos los desactivados, 1–20 dominios por sitio y 32 MiB por subida. El ZIP admite 100 MiB descomprimidos y 3000 entradas. Las imágenes y los vídeos suelen comprimirse poco. Para sitios grandes considera un proxy inverso o almacenamiento de objetos externo.
- **Pruebas.** En máquinas virtuales Ubuntu separadas se comprobó el contenido de 200 sitios estáticos y 200 rutas de proxy a una aplicación. Ambas rechazaron el sitio 201. También se probaron 20 dominios en un sitio. Consulta las [mediciones y datos originales](../benchmarks.md). No se probaron 4000 dominios con certificados públicos simultáneos.

## Tamaño de la subida y capacidad restante

1. **Abre el panel.** Arriba verás cuántos sitios estáticos más cabrían, la muestra, el recurso limitante, disco y memoria disponibles y núcleos de CPU. Se usa el tamaño medio de las versiones actuales de los sitios estáticos. Sin sitios estáticos se toman 10 MiB como ejemplo.
2. **Elige un HTML o ZIP.** La vista previa azul consulta los recursos del servidor desde la sesión abierta y estima cuántos sitios del mismo tamaño cabrán después de publicar. El archivo sigue en tu equipo. Una actualización reutiliza la plaza existente. Abre **Tamaño de las páginas** para ver los bytes por HTML. La vista previa usa el directorio del ZIP. Al publicar, el servidor valida y mide los archivos reales.
3. **Después de publicar**, pulsa el tamaño azul para ver las dos versiones, los HTML y los totales con recursos locales reconocidos. En **Detalles de capacidad** compara los límites. La capacidad se actualiza cada minuto con la página visible, al volver a la pestaña y tras cada operación. Para hacerlo manualmente pulsa **Actualizar lista**.

![Comprobación local de un sitio de dos páginas y previsión de plazas](../size-upload.png)

**Recursos compartidos.** En un sitio de prueba de 2 MiB, los HTML de 2 KiB y 1 KiB usan una misma imagen de 1 MiB. Inclúyela en la transferencia de cada página. En el disco solo hay una copia. Sumar los totales de ambas páginas sobreestimaría el espacio.

![Tamaño del HTML y total con los recursos locales detectados](../size-pages.png)

El análisis sigue referencias locales habituales a imágenes, scripts, estilos y fuentes una vez por página. No ejecuta scripts ni solicita direcciones externas. Limita la lectura a 2 MiB por HTML o CSS y 8 MiB por consulta, además de limitar referencias y recorridos. Al alcanzar un límite avisa de posibles subestimaciones. Los bytes del HTML son reales. Enlaces externos, peticiones dinámicas, caché, compresión y reproducción de vídeo influyen en el tráfico.

### Cómo se calcula el número de sitios adicionales

El panel usa el menor de los resultados por recurso. En la máquina Ubuntu de prueba, cuatro sitios de 1, 10, 50 y 99 MiB tenían una media de 40 MiB. Con 5.86 GiB libres se estimaron **60 sitios estáticos más**. Al elegir otro de 99 MiB la vista previa indicó **23 sitios más de ese tamaño después de publicar**. Consulta las [mediciones y capturas](../benchmarks.md).

| Restricción | Criterio para poco tráfico |
|---|---|
| Plazas | 200 menos los sitios existentes, incluidos los desactivados y los de proxy. Los alias comparten plaza |
| CPU | Con menos de 1 núcleo se multiplica por 50 y se redondea hacia abajo. De 1 a menos de 2 núcleos se prevén 50 sitios. Desde 2 se prevén 200. Se restan los sitios existentes |
| Memoria | Los niveles de 1, 2 y 4 GiB admiten 10, 100 y 200 sitios con una tolerancia del 10% para el sistema. Por debajo del mínimo conviene esperar. Tras restar los sitios existentes se comprueba la RAM disponible. Se reserva el 15% del total, al menos 256 MiB, y se asignan 4 MiB por sitio estático adicional |
| Disco | Del espacio libre se reserva el 15% del total, al menos 512 MiB, y 64 MiB temporales. Los archivos actuales ya están descontados. Se prevén segundas versiones, una actualización del sitio mayor y dos versiones con directorios por nuevo sitio. Se redondea a bloques del sistema de archivos |
| Inodos | Si se conocen, se reserva el 5% y se cuentan archivos y directorios para las segundas versiones, una actualización completa y dos versiones de cada nuevo sitio |

Ubuntu proporciona [bloques e inodos disponibles](https://man7.org/linux/man-pages/man2/statfs.2.html) en el sistema de archivos de los sitios, [memoria del sistema](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html) y CPU accesible al proceso. También se revisan los límites superiores visibles de [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html). Si faltan datos esenciales no se muestra una estimación. Los sitios anteriores se miden al actualizar sin volver a subirlos.

![Comparación de la capacidad por recurso](../size-server.png)

**Si la estimación es 0**, revisa el recurso limitante para decidir si limpiar, ampliar o reducir la carga. El aviso no detiene sitios. El máximo es 200. Calcula por separado picos, certificados, bases de datos y aplicaciones. Antes de contratar un servidor usa la calculadora manual.

### Calcula tus necesidades reales

Abre **Capacidad** o descarga la calculadora independiente. Crea un grupo por tipo de sitio. Con la pestaña Red de las herramientas del navegador mide páginas representativas, incluyendo HTML, imágenes, fuentes, scripts y respuestas de API. Pondera las primeras visitas y las repetidas según su frecuencia. Con CDN consulta las transferencias desde el origen. Estima aparte vídeos en directo, descargas y conexiones persistentes.

| Magnitud | Cálculo |
|---|---|
| Salida en 30 días (GiB) | Suma `sitios × vistas diarias por sitio × MiB por página` de todos los grupos y multiplica por 30 ÷ 1024 |
| Subida recomendada (Mbps) | Suma `pico del grupo en páginas/s × MiB por página` y multiplica por 8.388608 × 1.3. Se suponen picos simultáneos |
| Dos versiones (MiB) | Suma `sitios × MiB descomprimidos por versión` y multiplica por 2. La primera publicación solo ocupa una versión |
| Disco previsto (GiB) | Redondea hacia arriba `(sistema y otros archivos en GiB + (dos versiones en MiB + sitio mayor en MiB + 64 MiB) ÷ 1024) × 1.3` |

Ajusta los 20 GiB de ejemplo para el sistema, registros, copias y archivos de sitios eliminados. Se publica en un directorio nuevo y se limpia la versión más antigua tras el éxito. Por eso se añade una actualización del sitio más grande y 64 MiB temporales. Vigila bloques e inodos si hay muchos archivos pequeños. 1 MiB = 1,048,576 bytes, 1 GiB = 1024 MiB. Los Mbps son decimales.

**Para 10 sitios** con 100 vistas diarias por sitio y 2 MiB por visita, calcula 58.59 GiB en 30 días. Con un pico de 3 páginas/s se recomiendan 65.43 Mbps. A 0.25 MiB por página bastarían unos 7.32 GiB/mes y 8.18 Mbps para las mismas visitas.

![Calculadora con grupos de sitios de distintos tamaños](../capacity.png)

## Funciones

![Acceso a SitePilot en Ubuntu por túnel SSH](../dashboard.png)

| Uso | Qué hace SitePilot | Qué necesitas |
|---|---|---|
| Sitio estático | Descomprime, enruta por dominio, conserva la versión anterior y admite rutas de aplicaciones de página única | HTML público o ZIP con el sitio compilado |
| Proxy inverso | Detecta puertos permitidos y configura el proxy tras confirmar | Aplicación HTTP en marcha |
| HTTPS público | Caddy solicita y renueva certificados para dominios aptos y gestiona redirecciones | DNS correcto y entrada accesible |
| Mantenimiento | Comprobaciones, actualizaciones, dos copias, reversión, activación, recarga y cálculo de capacidad | Token de administración. Usa SSH y sudo para renovarlo y mantener el sistema |
| Monitorización | Muestras cada 3 segundos. Agrupa alias y mide solicitudes, vistas, errores y bytes de los cuerpos HTTP | Sin scripts de seguimiento. Introduce límites del proveedor para ver porcentajes |
| Administración remota | Panel y terminal comparten la API local en `127.0.0.1:9180` | Cuenta SSH y reenvío local permitido |

Está pensado para un administrador. Cualquiera con el token controla todos los sitios. Comparten cuenta de servicio y carecen de aislamiento entre clientes. El registro de dominios, DNS, bases de datos, gestión de procesos, reparto de carga en clúster y alta disponibilidad quedan fuera del programa. Tendrás que gestionar el cortafuegos, las entradas DNS y las migraciones.

Puedes elegir el tema claro u oscuro de estilo macOS o seguir el sistema. El icono del globo de la pantalla de acceso o la barra lateral cambia el idioma. El navegador lo recuerda. En móviles se muestran iconos.

![Modo oscuro](../dark.png)

## Cómo distingue el servidor varios sitios con una IPv4

Supongamos dos sitios estáticos y una aplicación. Los cuatro registros A usan la misma IPv4 pública. Sustituye `203.0.113.10` por la dirección pública accesible de tu servidor.

| Zona DNS | Nombre | Valor A | Dominio en SitePilot | Destino |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | Portada estática A |
| example.com | www | 203.0.113.10 | www.example.com | Alias del sitio A |
| example.org | @ | 203.0.113.10 | example.org | Sitio independiente B |
| example.com | api | 203.0.113.10 | api.example.com | Reenvío a `127.0.0.1:3001` |

~~~text
Navegador del visitante
    │  ① DNS devuelve la misma IPv4
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② SNI permite elegir el certificado TLS
                                   │  ③ Ruta según el dominio solicitado
                                   ├── example.com / www.example.com  →  Sitio A
                                   ├── example.org                    →  Sitio B
                                   └── api.example.com                →  Aplicación local 3001

Navegador del administrador → equipo local 127.0.0.1:19180
    │  túnel SSH cifrado
    ▼
servidor 127.0.0.1:9180 → SitePilot ── validar y recargar ──▶ Caddy
~~~

1. **DNS localiza la dirección.** Varios [registros A](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/) pueden apuntar a la misma IPv4. En el registro solo se indica la IP. La URL y el protocolo determinan ruta y puerto.
2. **HTTPS selecciona el certificado.** Durante la negociación TLS el navegador suele enviar el nombre mediante [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3). Caddy elige un certificado válido para ese nombre y el cliente comprueba la coincidencia.
3. **HTTP identifica el dominio.** Para `https://example.org/posts/1`, HTTP/1.1 suele enviar `Host: example.org`. HTTP/2 y HTTP/3 pueden usar [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2). [Caddy selecciona el sitio por nombre](https://caddyserver.com/docs/caddyfile/concepts) y busca el recurso en B. Acceder directamente por IP podría no coincidir con ningún sitio.
4. **El proxy contacta con la aplicación.** Para `api.example.com/orders?id=7`, Caddy solicita `http://127.0.0.1:3001/orders?id=7` internamente y devuelve la respuesta. El dominio permanece en el navegador y el puerto interno puede escuchar solo en bucle local. Consulta [reverse_proxy de Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).
5. **La gestión tiene su propia conexión.** Al cerrar el túnel los sitios siguen funcionando. El túnel de administración por sí solo no da acceso público al servidor.

### Qué ocurre al publicar

El navegador y la terminal envían los cambios a la API local. Esta verifica token, revisión, dominios únicos y límites, prepara un directorio y genera un Caddyfile provisional. Ejecuta `caddy validate` y después `caddy reload` mediante un socket Unix local. Si todo va bien sustituye la configuración y conserva la versión anterior. Si falla intenta recuperarla y muestra el error. Las ediciones desactualizadas se rechazan. Actualiza la vista y revisa antes de repetir.

El ejemplo simplifica las rutas. SitePilot mantiene los directorios reales mediante identificadores de sitio y versión.

~~~caddyfile
example.com, www.example.com {
    root * /var/lib/sitepilot/www/SITE_A/VERSION_A
    file_server
}
example.org {
    root * /var/lib/sitepilot/www/SITE_B/VERSION_B
    file_server
}
api.example.com {
    reverse_proxy 127.0.0.1:3001
}
~~~

## Instalación cuando decidas desplegar

Para explorar basta con descargar y abrir [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html). Los pasos siguientes activan servicios systemd. Antes de empezar haz copias de los sitios existentes y planifica los puertos.

### 1. Comprueba arquitectura y puertos en Ubuntu

Se recomienda Ubuntu Server 24.04 LTS con systemd y permisos de sudo. Hay paquetes para amd64 y arm64. La capacidad se midió en amd64. Ejecuta los comandos en orden.

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

El primero debe indicar `amd64` o `arm64` y el segundo `systemd`. Con los puertos libres, el tercero solo imprime el encabezado. Si Nginx, Apache u otro proceso escucha en 80, 443 o 9180, averigua su función antes de tocarlo. SitePilot usa su propio servicio Caddy y conserva las configuraciones existentes.

### Instalar desde el repositorio APT (recomendado)

Ejecuta los comandos en Ubuntu. Si falta curl, ejecuta primero `sudo apt update && sudo apt install ca-certificates curl`. Los comandos verifican el archivo de origen y limitan la clave a este repositorio. APT selecciona y verifica el paquete de tu arquitectura. Si falla la suma de comprobación o la firma, detente.

Para descargar el deb en el directorio actual sin instalarlo, sustituye `sudo apt install sitepilot` y las líneas siguientes del bloque por `apt download sitepilot`.

~~~bash
src=$(mktemp) &&
curl -fsSL https://raw.githubusercontent.com/windchaser-OS/sitepilot-ubuntu/apt/sitepilot.sources -o "$src" &&
echo "3b82454dbc115965ce89d70ee677311a59cba4b4ead419cd3f99f3847251b918  $src" | sha256sum -c - &&
sudo install -m 0644 "$src" /etc/apt/sources.list.d/sitepilot.sources &&
rm -f "$src" &&
sudo apt update &&
sudo apt install sitepilot &&
sitepilot doctor &&
sudo sitepilot menu
~~~

Tras la comprobación, pasa al paso 4 y guarda el primer token. Añade el repositorio solo una vez. Si tu servidor no puede acceder a GitHub, sigue los pasos 2 y 3.

### 2. Descarga y copia el paquete

Abre [packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1), elige el archivo y pulsa **Download raw file**.

| Archivo | Uso |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Servidores Intel o AMD x86-64 |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | Servidores ARM de 64 bits |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | Comprobar la integridad de las descargas con SHA-256 |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | Guías y ejemplos sin conexión en diez idiomas |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | Manual en chino con índice, comandos y capturas |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | Simulación en el navegador sin leer el token del servidor |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | Calculadora independiente de recursos y ancho de banda |

Abre PowerShell o la terminal **en la carpeta de descargas de tu ordenador**. Sustituye `USER`, `SERVER` y `22` por el usuario SSH, la dirección del servidor y el puerto. En ARM cambia `amd64` por `arm64`. Si los archivos ya están en el servidor omite la copia. En la primera conexión contrasta la huella SSH con el proveedor.

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

`scp` usa `-P` en mayúscula para el puerto y `ssh` usa `-p` en minúscula. La subida debe llegar al 100%. Tras entrar, continúa en la terminal de Ubuntu.

### 3. Verifica e instala con APT

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

Debes ver el nombre del archivo y `OK`. Si falta el archivo, la línea válida o falla la comprobación, revisa la versión y el origen de la descarga. Cuando hayas comprobado la integridad, continúa.

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

Al escribir la contraseña de sudo no se muestran caracteres. Revisa los cambios de APT antes de confirmar. Conserva `./` para instalar el deb local y resolver dependencias. Si ya están instaladas puedes omitir la actualización del índice. El programa funciona sin Docker, Python, Node.js ni escritorio. No agrega repositorios APT externos. El script opcional `setup.sh` del código fuente comprueba el paquete en su directorio.

Deben pasar **4 comprobaciones** sobre systemd, Caddy, el servicio de gestión y la autenticación del panel. Sin sitios, Caddy puede dejar 80/443 libres. Verifica aparte los DNS públicos, certificados y aplicaciones.

### 4. Primer acceso y renovación del token

- El instalador usa `sitepilot keygen` y la fuente aleatoria segura del sistema para generar **48 caracteres hexadecimales**. La primera sesión interactiva de `sudo sitepilot menu` muestra el token y recuerda guardarlo. Guárdalo de inmediato en un gestor de contraseñas. Se omite de los registros de instalación.
- Elige **11** o usa `sudo sitepilot token` para verlo. No lo compartas ni lo incluyas en Git, enlaces o capturas. La terminal interactiva recuerda guardarlo. Al redirigir la salida de `token` se obtiene el valor sin formato.
- Elige **12** o ejecuta `sudo sitepilot reset-token` y confirma con `RESET` en mayúsculas. Otro texto cancela la operación. El nuevo token reinicia el servicio de gestión. Tras el cambio los tokens anteriores caducan y el navegador vuelve a pedir acceso en la siguiente petición a la API. Caddy sigue funcionando.
- Usa **13** para instrucciones SSH, **14** para guardar el idioma, **15** para consultar capacidad, **16–18** para actualizar una página, exportar o recargar, **19–20** para métricas y accesos y **0** para salir. `sudo sitepilot` también abre el menú.

## Abre el panel desde tu ordenador por SSH

**Abre otra terminal en tu ordenador** y sustituye el usuario, la dirección y el puerto. Ejecuta el comando de reenvío en local, fuera de la sesión SSH remota.

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. Autentícate y deja abierta la ventana. Es normal que no aparezca ningún mensaje más.
2. Abre [http://127.0.0.1:19180/](http://127.0.0.1:19180/) en tu navegador, pega el token y pulsa **Iniciar sesión**. Cuando veas **Caddy conectado** podrás crear sitios.
3. Al terminar pulsa **Cerrar sesión** y después `Ctrl+C` en la ventana del túnel. Si 19180 está ocupado, cambia el primer puerto del comando y la dirección del navegador a uno libre, por ejemplo 19181. Conserva 9180 en el servidor.

El [reenvío local de OpenSSH](https://man.openbsd.org/ssh.1#L) escucha en el puerto 19180 del bucle local. El navegador usa HTTP en tu equipo y SSH cifra el tramo entre equipos. El servidor se conecta a su propio 127.0.0.1:9180. Mantén el panel y la administración de Caddy fuera de Internet. Un navegador en el mismo Ubuntu puede abrir el [puerto local 9180](http://127.0.0.1:9180/).

![Acceso y selección de idioma](../login.png)

## De la primera página al proxy automático

### 1. Prueba sin comprar dominio

En la lista vacía pulsa **Probar ejemplo**. Conserva `hello.test`, archivos estáticos y solo HTTP. Pulsa **Guardar cambios**. Ejecuta el comando en Ubuntu y busca `SitePilot OK`.

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

Si falta curl, ejecuta `sudo apt install curl`. `.test` está reservado para pruebas y suele requerir resolución local. Aunque no tengas DNS público, quien llegue al puerto 80 con el Host correcto podría acceder. Usa solo archivos públicos.

![Formulario con varios dominios](../editor.png)

![Comprobación de la portada de prueba en Ubuntu](../check.png)

### 2. Publica tus archivos

1. Una página `.html` o `.htm` se guarda como `index.html`. Para varios archivos comprime el sitio compilado con la portada en la raíz del ZIP o en una única carpeta exterior común. Excluye claves, código del servidor, `.env`, `.git` y `__MACOSX`.
2. Elige **Subir archivos** e introduce el dominio o URL raíz, por ejemplo `blog.test` o `https://example.org/`. Omite rutas, consultas y puertos. Los dominios nuevos sin esquema usan HTTPS salvo `.test`, que usa HTTP. Indicar `http://` activa el acceso sin cifrar.
3. Arrastra el archivo, revisa tamaño y capacidad y pulsa **Publicar**. Si el dominio ya existe verás **Actualizar sitio**. Confirma qué quieres cambiar. Los alias comparten contenido. Editar sin archivo nuevo conserva el actual.
4. Para compartir archivos usa **Configuración avanzada** o **Editar** con dominios separados por espacios o comas, como `example.com, www.example.com`. Deja desactivada la redirección de rutas de SPA para HTML normal. Actívala si Vue o React gestionan las rutas del navegador y quieres recargar subrutas.
5. Pulsa **Verificar**. Para sitios estáticos el servidor solicita localmente la portada usando el dominio y compara longitud y SHA-256. Verifica también imágenes, scripts y certificado desde otra máquina con el dominio real.

![Subida de archivos](../quick.png)

![Verificación local de un sitio estático](../verified.png)

### 3. Configura el proxy inverso automáticamente

Inicia la aplicación HTTP de Node.js, Python, Go u otro entorno en el mismo servidor. Para contenedores publica el puerto en el bucle local del anfitrión. Comprueba el puerto.

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

Elige **Conectar app** y escribe `api.example.com`. El panel envía solicitudes HTTP HEAD a los puertos permitidos. Si responde uno se selecciona automáticamente. Si responden varios elige uno. Si no responde ninguno inicia la aplicación y pulsa **Buscar**. Elige **Crear proxy**, revisa el destino y confirma. La publicación rápida lo vuelve a comprobar antes de guardar.

**Una respuesta HTTP solo indica que hay un servicio escuchando.** Otras rutas pueden funcionar aunque la raíz devuelva 404 o 405. Verifica que la aplicación pueda ser pública. Evita exponer paneles privados o API internas sin autenticación. La comprobación del proxy solo revisa `HEAD /`. Prueba también las rutas reales. El formulario avanzado permite elegir manualmente un puerto autorizado.

Los puertos iniciales son `3000 3001 8000 8080`. En `/etc/sitepilot/ports` sepáralos con espacios o saltos de línea. Se admiten 1024–65535 excepto 2019 y 9180. Ejecuta `sudo systemctl restart sitepilot` y actualiza el panel. Antes de retirar un puerto desactiva el sitio correspondiente. Quitarlo de la lista no cancela los proxies existentes.

![Selección de un servicio local](../proxy.png)

![Prueba de la entrada del proxy](../proxy-check.png)

### 4. Pasa al dominio real y a HTTPS

Crea los registros A anteriores en tu proveedor DNS. Para el dominio raíz se suele usar `@` y para subdominios `www` o `api`. Configura AAAA solo si IPv6 funciona. Revisa IP pública, NAT, grupo de seguridad, cortafuegos y TCP 80 y 443. Mantén SSH disponible. Los visitantes no necesitan los puertos 19180, 9180 ni los de las aplicaciones.

Selecciona HTTPS y espera a que se propaguen los DNS y se emita el certificado. [HTTPS automático de Caddy](https://caddyserver.com/docs/automatic-https) obtiene y renueva certificados si se cumplen los requisitos. Prueba desde otro equipo. En PowerShell puedes usar `curl.exe`.

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

Comprueba la IP, la redirección de HTTP y la respuesta de HTTPS. Con una CDN puede aparecer la IP del nodo. Prueba el origen por separado. No ignores advertencias de certificados. **Activo** solo indica que se aplicó la ruta.

### 5. Consulta desde el móvil

Crea el mismo túnel en una aplicación SSH con reenvío local y abre la URL local en el navegador del mismo dispositivo. La dirección 127.0.0.1 del ordenador solo funciona en ese ordenador. En pantallas pequeñas el terminal muestra la ayuda SSH, el gráfico abre la calculadora y el globo cambia el idioma.

![Gestión en pantalla móvil](../mobile.png)

## Actualizaciones, copias y reversión

Busca el dominio en **Lista de sitios** y pulsa **Actualizar sitio**. También puedes entrar por **Mantenimiento** o escribir el nombre principal o un alias en el cuadro de publicación. No hace falta cambiar los DNS. Haz una copia antes de reemplazar archivos.

### Practica con el ejemplo

En el apartado de actualizaciones del manual sin conexión guarda `garden-v1.zip` y `news-v2.html`. Están incluidos en el manual. También puedes consultar los [archivos de ejemplo](../../examples/update). Evita subir el ZIP de instalación del servidor.

1. Abre el panel sin conexión desde el manual. Escribe `garden.test`, elige **garden-v1.zip** y amplía la vista previa. Comprueba que hay dos páginas y tres archivos y pulsa **Publicar**.
2. Busca `garden.test`, pulsa **Actualizar sitio** y elige **news-v2.html**. En **Alcance de la actualización** selecciona `news/index.html` y confirma. Se conservan la portada y el estilo común.
3. Consulta el historial en **Mantenimiento** y pulsa **Restaurar**. La demo simula el estado sin ejecutar los archivos. En Ubuntu, al abrir `/news/` el aviso pasa del sábado al domingo y vuelve al sábado tras revertir. En el navegador del visitante debes configurar la resolución local de `.test`.

![El visitante ve el aviso del domingo al actualizar solo el artículo en Ubuntu](../garden-preview.png)

### Elige el alcance

| Objetivo | Archivo | Confirmación |
|---|---|---|
| Cambiar la portada | HTML nuevo | Con varios archivos se preselecciona **Reemplazar solo index.html y conservar los demás archivos**. Si solo hay uno se sustituye la portada |
| Cambiar un artículo | HTML nuevo con cualquier nombre | En **Alcance de la actualización** selecciona `docs/index.html` u otra página existente. Verifica su dirección, por ejemplo `/docs/` |
| Cambiar imágenes, estilos, scripts o añadir páginas | ZIP con el sitio completo | Reemplaza el sitio. Los archivos ausentes no aparecerán en la nueva versión |
| Convertir un sitio en un único archivo | Un HTML | Selecciona expresamente **Reemplazar el sitio completo y retirar los demás archivos** |
| Cambiar dominios o protocolo | Ningún archivo nuevo | Pulsa **Editar** y guarda. Se conserva el contenido |

![Actualizar docs/index.html conservando los demás archivos](../page-update.png)

1. Revisa dirección, página elegida, tamaño resultante y alias. Pulsa **Actualizar sitio**, lee el aviso y confirma. Cancelar mantiene el sitio actual.
2. El panel consulta Caddy en el servidor con ese dominio y compara la portada o página elegida con la versión subida. Tras la verificación local recarga la URL real y revisa imágenes, estilos, caché de CDN y certificado HTTPS desde fuera.
3. Para corregir un problema selecciona **Restaurar** en **Mantenimiento**, confirma y prueba el dominio principal y los alias. Se intercambian las dos versiones estáticas sin cambiar dominios ni protocolo. Solo se mantienen dos. Otra publicación puede eliminar archivos antiguos.
4. Para recuperar un ZIP descargado pulsa **Actualizar sitio** en el sitio original, sube el ZIP completo, confirma y verifica. Se aplican los mismos límites. **Nunca subas la copia del servidor entero como ZIP de un sitio.**

### Mantenimiento

![Comprobación de dos dominios, copias y acciones recientes](../operations.png)

- **Estado.** Comprueba la API del panel, la conexión a la administración de Caddy y la coherencia de la configuración. Investiga discrepancias por SSH y prueba también el acceso público.
- **Verificar todos** comprueba todos los dominios y alias activos, hasta 4 a la vez. Muestra progreso y fallos y se puede interrumpir. Compara la portada estática o la respuesta a `HEAD /` en el proxy. Si el servidor de destino falla puede aparecer 502.
- **Copiar actual** y **Copiar anterior** descargan archivos estáticos en ZIP sin token, configuración, certificados, bases de datos ni aplicación de destino. La segunda opción aparece cuando existe una versión anterior. Conserva copias externas y una copia integral del servidor.
- **Validar y recargar** pide confirmación y recarga las rutas guardadas conservando archivos y servicio. **Pausar** suspende todos los nombres del sitio y mantiene sus archivos y plaza. **Activar** lo restablece.
- **Actividad reciente** muestra los últimos 50 cambios o recargas desde la web y la terminal con fecha, acción, dominio principal, resultado y revisión. Excluye accesos rechazados, vistas previas, descargas y cancelaciones. Usa SSH para registros del sistema, actualizaciones, renovación del token y reinicios.

## Monitorización en tiempo real, tráfico y registros

Inicia sesión y abre **Mantenimiento**. Las tres pestañas muestran las curvas del último minuto. La demo simula recursos, tráfico y accesos. La indicación **Servidor simulado** permanece visible al pausar.

![Recursos, porcentaje de ancho de banda y tráfico de cuatro sitios al transferir 20 MiB en Ubuntu](../monitor-transfer.png)

En esta prueba aislada, descargar el HTML y su recurso en `size4.test` sumó 1 vista, 2 peticiones y 20 MiB de salida. Los demás sitios no cambiaron. Se usaron referencias de 100 Mbps de subida y 200 Mbps de bajada.

### Interpreta la carga del servidor

| Métrica | Origen | Interpretación |
|---|---|---|
| CPU | Cambio del tiempo de todos los núcleos entre dos lecturas de `/proc/stat`, descontando inactividad y espera de E/S | 0–100% del servidor. Un núcleo al máximo de dos supone cerca del 50% |
| **Memoria** | `MemTotal − MemAvailable`, con memoria utilizada y total | La memoria disponible refleja la caché recuperable. La estimación de capacidad también contempla cuotas del servicio |
| **Disco de sitios** | `statfs` en el sistema de archivos de `/var/lib/sitepilot/www`. Se restan bloques libres del total | Incluye todo lo que hay en la partición. La previsión usa espacio disponible para la cuenta del servicio menos las reservas |
| **Ancho de banda** | Verde continuo ↑ envío, azul discontinuo ↓ recepción. Diferencia de bytes dividida por tiempo real | B/s, KiB/s o MiB/s. Incluye SSH y demás tráfico del servidor. Se priorizan interfaces asociadas a dispositivos. Si faltan se suman todas salvo el bucle local |

1. Se toma una muestra cada 3 segundos y se conservan hasta 21 puntos. CPU y red requieren dos muestras válidas. `—` indica datos pendientes. Se usa la hora local del navegador y gráficos SVG locales sin análisis externo.
2. Abre **Límites y uso de la conexión**. Para 100 Mbps de subida y 200 Mbps de bajada escribe `100` y `200`. Los valores solo duran esta sesión de la página y desaparecen al recargar o salir. Déjalos vacíos para ver solo las velocidades.
3. El porcentaje es `bytes/s × 8 ÷ (límite en Mbps × 1,000,000) × 100%`. Una subida de 10 MiB/s equivale a 83.89 Mbps, un 83.9% de 100 Mbps. La interfaz virtual puede diferir del plan. Varias interfaces, tráfico interno y ráfagas pueden superar el 100%.
4. Pulsa **Pausar** para leer con calma. Cambiar filtros sigue solicitando datos. Al ocultar la pestaña o cerrar el panel el navegador deja de consultar, pero el servidor continúa. El muestreo y la consulta independientes pueden causar unos segundos de retraso. Si falla la conexión comprueba el aviso y la última hora de actualización.

Consulta el [sistema de archivos proc de Linux](https://docs.kernel.org/filesystems/proc.html) y las [estadísticas de las interfaces](https://docs.kernel.org/networking/statistics.html).

### Identifica los sitios con más visitas o tráfico

En **Tráfico** selecciona la hora actual, hoy o los últimos 7 días. Ordena de mayor a menor por vistas, solicitudes, errores, entrada o salida. Horas y días se delimitan en **UTC**. Los 7 días incluyen hoy y los 6 anteriores. El panel muestra el inicio real de los datos. No se recuperan visitas previas sin registrar. Los alias comparten ID. Actualizar o revertir conserva los contadores. Al eliminar un sitio sale de la estadística y al crearlo de nuevo recibe otro ID.

- **Vistas** contabiliza solicitudes GET de HTML o XHTML con estado 2xx, incluidos robots. No cuenta visitantes únicos. La navegación interna de SPA, las respuestas 304 y la caché local o de CDN pueden no sumar vistas.
- **Peticiones** incluye páginas, imágenes, CSS, API, HEAD y fallos completados. Una página con 5 imágenes obtenidas del origen suma 1 vista y 6 solicitudes. **Errores** agrupa 4xx y 5xx. Se excluyen dominios sin ruta, redirecciones automáticas a HTTPS previas al enrutamiento y comprobaciones internas.
- **Tráfico.** Se cuentan bytes de los cuerpos que Caddy lee y devuelve. Se excluyen cabeceras, TLS, retransmisiones, túnel, comunicación interna y otras aplicaciones. Consulta la velocidad global para ver carga y ordena las salidas por sitio para localizar consumo. El proveedor aplica sus propias reglas de facturación.

![Tráfico de sitios estáticos y con proxy en Ubuntu mediante SSH](../monitor-traffic.png)

### Investiga accesos anómalos

![Registros por sitio, estado y ruta solicitada](../monitor-logs.png)

1. Desde **Sitios** o **Tráfico** pulsa **Accesos** junto al sitio para filtrarlo. La pestaña superior permite ver todos.
2. Selecciona `4xx` y busca `/missing` para localizar archivos ausentes. Comprueba el ZIP y las mayúsculas de los enlaces. Para `5xx` identifica dominio, hora y ruta. Ante `502` en un proxy revisa proceso, puerto y rutas públicas previstas.
3. Cada fila indica hora local del navegador, código HTTP, método, ruta original, dominio, subred de origen, duración y tamaños de entrada y salida. **Limpiar filtros** recupera todos los sitios del periodo. Busca el nombre de un alias para aislarlo.
4. El filtro usa los últimos **100 registros por sitio** y muestra hasta 100 en total. Los contadores son independientes y pueden ser mayores. Las rutas largas se acortan al mostrarlas. Evita secretos y datos personales en rutas.

### Origen y retención de registros

Los [registros de Caddy](https://caddyserver.com/docs/caddyfile/directives/log) y [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append) guardan ID y campos de la petición. [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip) excluye las pruebas locales con la marca interna. También funciona con proxies y sin JavaScript en el sitio. Se omiten cabeceras de petición y respuesta y parámetros de consulta. La IP directa se reduce a /24 en IPv4 y /48 en IPv6. Con CDN puede aparecer la red del nodo.

El servicio lee archivos privados de forma incremental y guarda totales y posiciones cada 30 segundos aproximadamente y al detenerse normalmente. Los archivos rotan al alcanzar 8 MiB o 24 horas. Se conservan hasta 3 archivos anteriores durante un máximo de 168 horas. El tráfico intenso acorta el plazo. Al reiniciar se reconstruyen entradas recientes y se suman las pendientes. Paradas largas, disco lleno, corrupción o rotación antes de la lectura pueden dejar lagunas. Ante retrasos o cifras incompletas revisa el disco y ambos servicios. Estas cifras no sirven como auditoría integral ni para facturar.

## Menú numérico y comandos

Ejecuta `sudo sitepilot` o `sudo sitepilot menu` en Ubuntu. Escribe el número y pulsa Intro. Las rutas de subida apuntan a **archivos del servidor**. Para elegir archivos de tu equipo usa el navegador.

| N.º | Función | Comando en Ubuntu |
|---|---|---|
| 1 | Sitios, dominios y revisión | `sudo sitepilot list` |
| 2 | Crear o reemplazar el sitio completo. Para una página usa 16 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | Configurar proxy inverso | `sudo sitepilot proxy api.test 3001` |
| 4 | Buscar aplicaciones en puertos permitidos | `sudo sitepilot apps` |
| 5 | Comprobar portada y DNS. Admite una ruta de página | `sudo sitepilot verify blog.test` |
| 6 | Activar un sitio | `sudo sitepilot enable blog.test` |
| 7 | Desactivar todos sus dominios | `sudo sitepilot disable blog.test` |
| 8 | Intercambiar la versión actual y la anterior | `sudo sitepilot rollback blog.test` |
| 9 | Desvincular nombres y mantener archivos | `sudo sitepilot remove blog.test` |
| 10 | Comprobar servicios | `sitepilot doctor` |
| 11 | Ver el token | `sudo sitepilot token` |
| 12 | Generar otro token con confirmación | `sudo sitepilot reset-token` |
| 13 | Mostrar instrucciones SSH | `sitepilot tunnel` |
| 14 | Guardar el idioma del menú | `sudo sitepilot --lang en menu` para usar inglés temporalmente |
| 15 | Recursos, tamaños, páginas y plazas disponibles | `sudo sitepilot capacity` |
| 16 | Reemplazar solo una página HTML existente | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | Exportar una versión. Cambia `previous` por `current` para la actual | `sudo sitepilot backup blog.test previous` |
| 18 | Confirmar, validar y recargar las rutas guardadas | `sudo sitepilot reload` |
| 19 | Recursos y tráfico de hoy | `sudo sitepilot monitor` admite `hour`, `day` o `week` |
| 20 | Accesos por dominio principal o alias. Intro para todos | `sudo sitepilot logs blog.test` omite el dominio para todos |
| 0 | Salir sin detener los sitios | `sitepilot --help` muestra la ayuda |

La opción 19 muestra una medición. Para actualizarla continuamente usa `sudo watch -n 3 sitepilot monitor day` en Ubuntu. Detén con Ctrl+C. La opción 20 presenta hasta 100 entradas recientes de los últimos 7 días. La terminal usa UTC.

**Actualización de una página.** En la opción 16 elige el HTML existente por número, escribe la ruta del nuevo archivo en Ubuntu, comprueba y confirma con `y`. Se actualizan todos los alias. Los sitios activos se verifican al publicar. Puedes repetir con `sudo sitepilot verify blog.test docs/index.html`. `publish` sustituye el sitio completo.

La opción 17 genera un ZIP de sufijo aleatorio y permisos 0600 en el directorio actual del servidor. Elige un directorio privado fuera del sitio. Se verifica longitud, integridad del ZIP y portada no vacía antes de mostrar el nombre.

**Prueba desde la terminal.** En un servidor de prueba crea dos páginas en un directorio temporal. `mktemp` evita sobrescrituras. Ambos dominios de prueba deben estar libres.

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

Las solicitudes llegan a 127.0.0.1 y deben devolver A y B. Revisa el dominio y confirma con `y` las actualizaciones, proxies, activaciones, desactivaciones o reversiones. Para eliminar un sitio escribe el dominio principal completo. Si omites el puerto del proxy se detecta y se pregunta si hay varios. La terminal conserva alias y rutas existentes. Usa la web para añadir varios alias, cambiar el protocolo o activar el enrutamiento de SPA.

![Ayuda de SSH y terminal](../commands.png)

### Diez idiomas

El navegador recuerda tu selección. La opción 14 guarda la preferencia de la terminal en `/etc/sitepilot/language`. El orden de prioridad es `--lang`, `SITEPILOT_LANG`, preferencia guardada y chino. Los nombres de comandos, `y` y `RESET` no cambian. El árabe se lee de derecha a izquierda, salvo comandos, dominios y puertos. Los idiomas cubren panel, verificaciones y terminal. APT, el sistema y las utilidades externas usan su propia configuración.

| Código | Idioma | Código | Idioma |
|---|---|---|---|
| zh | 简体中文 | en | English |
| es | Español | fr | Français |
| de | Deutsch | pt | Português |
| ru | Русский | ja | 日本語 |
| ko | 한국어 | ar | العربية |

~~~bash
sitepilot --lang en --help
sudo sitepilot --lang ja menu
sitepilot --lang es tunnel
~~~

## Mantenimiento, actualización y diagnóstico

### Datos y permisos

| Ubicación | Función |
|---|---|
| `sitepilot.service` | Proceso de gestión con la cuenta restringida `sitepilot`. Solo escucha en `127.0.0.1:9180` |
| `sitepilot-edge.service` | Servicio Caddy independiente, con entrada web y socket de gestión `/run/sitepilot-edge/admin.sock` |
| `/etc/sitepilot/token` | Token de root, modo 0600. systemd entrega una copia mediante LoadCredential |
| `/etc/sitepilot/ports` | Puertos HTTP locales permitidos |
| `/var/lib/sitepilot/Caddyfile` | Estado, revisiones y rutas. Evita ediciones manuales y restauraciones parciales |
| `/var/lib/sitepilot/operations.json` | Últimas 50 operaciones, modo 0600. Puede faltar antes del primer cambio |
| `/var/lib/sitepilot/access/access.log` | Registro privado de Caddy fuera de los sitios. Archivo 0600, directorio 0700 |
| `/var/lib/sitepilot/traffic.json` | Contadores de 7 días UTC y posiciones de lectura sin rutas individuales, modo 0600 |
| `/var/lib/sitepilot/www/` | Archivos estáticos por ID y versión |
| `/var/lib/sitepilot/data/` | Certificados, claves y datos de Caddy. Protege las copias |
| `/usr/bin/sitepilot`, `/usr/lib/sitepilot/caddy` | Programa de gestión y Caddy 2.11.9 incluido |

El token se guarda en sessionStorage de la pestaña. Cierra la sesión en equipos compartidos. Publica solo archivos públicos. Mantén tokens, claves privadas y copias fuera de los ZIP de sitios y de Git. Eliminar un sitio conserva DNS, certificados y archivos. Vigila el espacio retenido tras varias eliminaciones. Un fallo del servidor afecta a todos los sitios. Guarda copias externas y ensaya la recuperación.

### Comprobaciones habituales

~~~bash
sitepilot doctor
sudo sitepilot list
sudo sitepilot capacity
sudo sitepilot monitor week
sudo sitepilot logs
sudo systemctl status sitepilot sitepilot-edge --no-pager
sudo journalctl -u sitepilot -n 40 --no-pager
sudo journalctl -u sitepilot-edge -n 60 --no-pager
sudo du -sh /var/lib/sitepilot/www /var/lib/sitepilot/data
df -h /var/lib/sitepilot
df -i /var/lib/sitepilot
~~~

| Síntoma | Qué revisar |
|---|---|
| SSH sin salida | `-N` no inicia un comando remoto. Mantén la ventana y abre 19180 en local. Si falla el enlace cambia el puerto local |
| Error de conexión o 403 | Comprueba el túnel, `http://127.0.0.1:19180/` y el permiso de reenvío. Ejecuta `sitepilot doctor` en Ubuntu |
| Error 401 al entrar | Revisa el token sin espacios con 11. Si se filtró renueva con 12 y vuelve a iniciar sesión en los navegadores |
| Entrada web sin conexión | Revisa conflictos en 80/443 y registros de `sitepilot-edge` antes de reactivar |
| 0 visitas | Confirma que las peticiones llegan al servidor. En **Tráfico** revisa peticiones de 7 días. Las comprobaciones se excluyen y las imágenes o API no suman vistas |
| Registros vacíos o retrasados | Borra filtros y espera dos actualizaciones. Revisa Caddy, escritura en `/var/lib/sitepilot/access`, disco, reloj y registros de ambos servicios |
| Velocidad sin datos | Espera dos muestras. Comprueba interfaces activas fuera del bucle local con `ip -s link`. Indica ambos límites para porcentajes |
| DNS incorrecto | Compara A/AAAA, TTL, caché local y CDN con consultas externas |
| Portada 404 o faltan recursos | Revisa dominio, estructura ZIP, mayúsculas y rutas de compilación. Usa `curl -H` solo para HTTP local |
| Certificado pendiente | Revisa IP pública, reenvío, hora y registros ACME. Evita repetir solicitudes |
| Proxy 502 o aplicación ausente | Prueba `127.0.0.1:PORT` en el servidor. Revisa interfaz, puertos permitidos y ruta real |
| Subida fallida | Revisa tamaños, cantidad de archivos, portada, rutas ocultas, enlaces simbólicos y espacio. Sube el sitio compilado |
| Aún aparece la página anterior | Comprueba alcance, ruta, dominio, verificación local y cachés del navegador, service worker o CDN |
| Capacidad ausente o 0 | Actualiza y revisa acceso a directorios, recursos y configuración. Para 0 consulta **Detalles de capacidad**, `df -h` y `df -i` |
| Falla la descarga de la copia | Comprueba versión, permisos y espacio temporal y de destino. Exporta una versión a la vez |
| Datos modificados | Otra pestaña o terminal guardó cambios. Actualiza y revisa antes de confirmar de nuevo |

Si los servicios están desactivados y los puertos libres, ejecuta `sudo systemctl enable --now sitepilot-edge sitepilot` y luego `sitepilot doctor`.

### Copias, restauración y actualización

Pausa las publicaciones. Crea un archivo solo para root, verifica la suma, cífralo y guárdalo en otro equipo. Contiene token, claves y rutas de acceso. Durante una copia en línea siguen entrando peticiones. Para una instantánea coherente detén los dos servicios en una ventana de mantenimiento y después reinícialos y verifica.

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **Actualizar · APT** Con el repositorio activo, crea una copia de seguridad y ejecuta `sudo apt update && sudo apt install --only-upgrade sitepilot`. Para un deb local, añade primero el repositorio o sigue descargando las actualizaciones manualmente.
- **Actualizar · .deb** Haz una copia y comprueba el deb. Ejecuta `sudo apt install ./sitepilot_1.4.1_amd64.deb` adaptado a tu arquitectura. Programa los reinicios y después prueba `sitepilot doctor`, `sudo sitepilot list`, `sudo sitepilot verify example.com` y el acceso externo.
- **De 1.3.0 a 1.4.0.** El instalador añade registros solo si la configuración coincide exactamente con la generada anteriormente. Conserva sitios, alias, versiones, token y páginas. No sobrescribe cambios manuales. Recarga el panel, verifica la coherencia en **Mantenimiento**, visita una URL real y revisa los registros unos segundos después.
- **Restaurar.** En un Ubuntu aislado y vacío instala una versión compatible. Detén panel y entrada, inspecciona el archivo y conserva los datos actuales antes de sobrescribir. Recupera `etc/sitepilot` y `var/lib/sitepilot` juntos desde una copia fiable. Comprueba que root posee el token con modo 0600 y que sitepilot posee los directorios. Inicia Caddy y luego el panel. Verifica los sitios y renueva el token.
- **Desinstalar.** `sudo apt remove sitepilot` detiene los sitios y conserva datos y token. `sudo apt purge sitepilot` elimina además token, idioma y puertos, pero deja sitios y certificados en `/var/lib/sitepilot`. Al reinstalar se leen las rutas guardadas. Revisa qué sitios deben volver.

## Desarrollo y pruebas

La rama principal incluye código y capturas. `packages/v1.4.1` contiene archivos distribuibles. El servicio Go usa la biblioteca estándar y [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0 para referencias HTML locales. Interfaz, estilos e idiomas van integrados. La compilación requiere Go 1.26 o superior, Python 3 y red. El script verifica SHA-256 de Caddy por arquitectura. Esta versión usó Go 1.27.5. Se incluyen licencias de terceros.

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

Instala las dependencias Python en un entorno virtual de desarrollo. `build.py` genera ambos deb y `guide.py` crea manual, demo, calculadora y sumas. Las pruebas del navegador requieren `python` en PATH. Usa `CHROME_PATH` para indicar un Chrome instalado.

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**Lector sin conexión opcional.** Desde la raíz del repositorio ejecute `python3 -m pip install markdown-it-py beautifulsoup4` y luego `python3 docs/reader/build.py`. Abra `dist/SitePilot-README.html` en el navegador para leer las dos guías en diez idiomas con las capturas integradas. Las descargas de paquetes y los enlaces externos necesitan conexión. Tras preparar el navegador, pruebe el lector con `python tests/readme_browser.py`.

| Código | Responsabilidad |
|---|---|
| [main.go](../../main.go), [manager.go](../../manager.go), [sites.go](../../sites.go) | API local, concurrencia, estado y configuración |
| [publish.go](../../publish.go), [applications.go](../../applications.go), [verify.go](../../verify.go) | Archivos, detección y verificación de dominios |
| [storage.go](../../storage.go), [resources.go](../../resources.go), [capacity.go](../../capacity.go), [host_linux.go](../../host_linux.go) | Tamaños, recursos locales, capacidad, Linux y cuotas |
| [page_update.go](../../page_update.go), [operations.go](../../operations.go) | Edición de páginas, historial, configuración y copias |
| [monitor.go](../../monitor.go), [monitor_api.go](../../monitor_api.go), [web/monitor.js](../../web/monitor.js) | Muestreo, consultas autenticadas, gráficos y filtros |
| [access_config.go](../../access_config.go), [traffic.go](../../traffic.go), [ledger.go](../../ledger.go), [cli_monitor.go](../../cli_monitor.go) | Registros de Caddy, contadores, reinicios, rotación y terminal |
| [cli.go](../../cli.go), [cli_operations.go](../../cli_operations.go), [credentials.go](../../credentials.go), [cli_language.go](../../cli_language.go) | Comandos, mantenimiento, menús, tokens e idiomas |
| [web](../../web), [locales](../../locales) | Interfaz, calculadora y diez idiomas |
| [packaging](../../packaging), [build.py](../../build.py) · [APT · 中文](../apt.md) | Unidades systemd, instalación y compilación para dos arquitecturas |
| [Pruebas](../../tests), [mediciones](../benchmarks.md) | Instalación, actualización, navegador, terminal, rutas y capacidad |

**Aislamiento.** `tests/ubuntu.py` modifica sitios y reinicia servicios. `tests/cli_ubuntu.py` y `tests/rotate_live.py` renuevan tokens. `tests/upgrade.py` actualiza paquetes. `tests/capacity.py` crea muchos sitios. `tests/monitor_guest.py` y `tests/rotation_guest.py` generan tráfico controlado y reinician la gestión. `tests/tunnel.py` puede publicar y comprobar sitios reales. Usa `SITEPILOT_DISPOSABLE=yes` solo en máquinas vacías y desechables. Nunca ejecutes estas pruebas en producción.

El [ejemplo manual](../../examples/i18n/README.es.md) ilustra el funcionamiento de Caddy. Evita iniciar otro Caddy en los mismos puertos que SitePilot.
