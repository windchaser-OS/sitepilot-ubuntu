# Alojar varios dominios en un servidor

[简体中文](../README.md) · [English](README.en.md) · **Español** · [Français](README.fr.md) · [Deutsch](README.de.md) · [Português](README.pt.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

← [Volver al README de SitePilot](../../docs/i18n/README.es.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> Este ejemplo configura Caddy manualmente en un servidor nuevo. Si ya está instalado SitePilot, añada los sitios desde el panel o la CLI para evitar que dos servicios de Caddy compitan por los puertos 80/443.

El ejemplo está pensado para sitios que administra usted mismo. Se presupone Ubuntu o Debian, systemd, un IPv4 público fijo y Caddy recibiendo directamente las solicitudes públicas. Si aaPanel, 1Panel, Nginx o Apache ya ocupa 80/443, añada los dominios en ese punto de entrada. Los pasos de instalación son para un servidor nuevo.

## 1. Planificar los dominios y el DNS

| Dominio | Zona DNS y host | Acción |
|---|---|---|
| example.com | example.com · `@` | Servir el sitio principal desde su directorio estático |
| www.example.com | example.com · `www` | Redirigir al sitio principal con 308 permanente, conservando ruta y consulta |
| example.org | example.org · `@` | Servir un segundo sitio independiente |
| api.example.com | example.com · `api` | Reenviar al puerto local 3001 |

Cree un registro A por nombre en su proveedor DNS y asigne a todos el mismo IPv4 público real. Algunos paneles dejan vacío el host de la raíz de zona. Añada AAAA solo para IPv6 accesible. Antes de migrar, anote los valores antiguos y el TTL. Cambie al nuevo sitio cuando esté listo. Empiece las pruebas con resolución DNS directa.

Permita TCP 80 y 443 desde Internet en el grupo de seguridad y el cortafuegos del servidor. Conserve el acceso SSH y restrinja sus orígenes. Haga que el backend escuche en `127.0.0.1:3001`. Mantenga privados las bases de datos y los paneles de administración. Con Docker, publique `127.0.0.1:3001:8080` en el host si el contenedor escucha en `0.0.0.0:8080`.

## 2. Preparar archivos

Instale Caddy 2 con su servicio systemd según la [guía oficial de instalación de Caddy](https://caddyserver.com/docs/install#debian-ubuntu-raspbian). Extraiga el ejemplo en el servidor o entre en `examples` del repositorio. Ejecute los comandos donde se encuentran `Caddyfile` y `sites`. Compruebe primero los puertos ocupados.

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

Cambie los dominios, destinos de redirección y directorios de ejemplo en `sites`. También puede renombrar los archivos. Retire la configuración de la API si no hay backend y el bloque www si no se usa. Para mostrar lo mismo sin cambiar la barra de direcciones, enumere los nombres separados por coma y espacio al inicio de un bloque y quite las definiciones repetidas. Pruebe primero con 302 y luego use 308 para evitar que se guarde un destino incorrecto en caché.

Sustituya también los dominios de los comandos. En cada directorio `public` suba solo el resultado público de la compilación, como el contenido de `dist`. Coloque `index.html` directamente dentro. Excluya `.env`, repositorios de código, copias de seguridad y enlaces simbólicos externos. El usuario de Caddy solo necesita recorrer directorios y leer archivos.

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# Comprobar tras la subida
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

Para rutas de cliente de Vue o React, añada `try_files {path} /index.html` antes de `file_server` en el bloque correspondiente. Mantenga los 404 habituales en sitios estáticos sencillos. La API y la web principal tienen orígenes distintos. Si se llama desde el navegador, autorice en el backend el origen concreto de la web cuando sea necesario.

## 3. Cargar por primera vez

El archivo principal importa `sites/*.caddy` mediante una ruta relativa. Estos comandos se reservan para instalaciones nuevas. Guardan una copia de la configuración predeterminada y solo recargan tras validar. Si ya hay sitios en Caddy, integre la línea `import`, conserve los bloques y compruebe que no haya nombres duplicados.

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

Caddy solicita y renueva certificados de dominios aptos y redirige HTTP a HTTPS. La emisión requiere DNS correcto, acceso de red y almacenamiento persistente con escritura. La validación confirma que la configuración puede cargarse. Si falla, restaure la copia o corrija los archivos antes de recargar. Evite reiniciar con errores.

## 4. Probar desde fuera

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

Compruebe la redirección a HTTPS, el destino de www `https://example.com/a?q=9`, las dos portadas y el resultado de la API. Cambie `/health` por un recurso real. Para 502, ejecute primero `curl -i http://127.0.0.1:3001/health` en el servidor. Para 403 revise permisos. Para certificados revise A, AAAA, puertos y registros del servicio.

## 5. Gestión diaria

- Para un sitio nuevo añada DNS, un directorio o puerto propio y un archivo `.caddy`. Antes de cada cambio guarde los originales fuera de `sites`, valide y recargue según el apartado 3 y pruebe los sitios nuevos y anteriores. Cambiar solo archivos web no exige recarga.
- Para revertir restaure la configuración o retire el archivo añadido, valide y recargue. Conserve aparte la versión web anterior. Al retirar un sitio elimine primero el DNS, espere a que caduquen las cachés y después retire el sitio.
- Lea los registros con `sudo journalctl -u caddy -f` y distinga los sitios por el host solicitado. Evite secretos en las URL. Supervise HTTPS, estado y palabras clave de cada dominio, además de disco y memoria.
- Use una cuenta de sistema o contenedor, credenciales de base de datos y cuotas propios para cada sitio dinámico. Separar directorios estáticos facilita la gestión, pero un mismo proceso puede leer varios sitios. Utilice máquinas virtuales separadas para clientes sin confianza mutua.
- Guarde cada día copias cifradas externas de `/etc/caddy`, archivos web, subidas, exportaciones coherentes de bases de datos y el directorio de datos de Caddy. La ruta predeterminada oficial de systemd `/var/lib/caddy/.local/share/caddy` contiene claves privadas. Practique la restauración. Una avería afecta a todos los sitios.

Consulte [HTTPS automático](https://caddyserver.com/docs/automatic-https) · [Gestión del servicio](https://caddyserver.com/docs/running) · [Importar configuración](https://caddyserver.com/docs/caddyfile/directives/import) · [Archivos estáticos](https://caddyserver.com/docs/caddyfile/directives/file_server) · [Proxy inverso](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
