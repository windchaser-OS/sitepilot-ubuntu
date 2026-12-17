# Hospedar vários domínios em um servidor

[简体中文](../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · **Português** · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

← [Voltar ao README do SitePilot](../../docs/i18n/README.pt.md) · [Caddyfile](../Caddyfile) · [sites/](../sites/)

> Este exemplo configura o Caddy manualmente em um servidor novo. Se o SitePilot estiver instalado, adicione os sites pelo painel ou terminal para evitar que dois serviços Caddy disputem as portas 80/443.

O exemplo serve para sites que você mesmo administra. Pressupõe Ubuntu ou Debian, systemd, IPv4 público fixo e Caddy recebendo diretamente as requisições públicas. Se aaPanel, 1Panel, Nginx ou Apache já usa 80/443, adicione os domínios nessa entrada. As etapas de instalação são para um servidor novo.

## 1. Planejar os domínios e o DNS

| Domínio | Zona DNS e host | Ação |
|---|---|---|
| example.com | example.com · `@` | Servir o site principal do diretório estático |
| www.example.com | example.com · `www` | Redirecionar permanentemente com 308 para o site principal, mantendo caminho e consulta |
| example.org | example.org · `@` | Servir um segundo site independente |
| api.example.com | example.com · `api` | Encaminhar para a porta local 3001 |

Adicione um registro A para cada nome no provedor DNS, todos com o mesmo IPv4 público real. Alguns painéis usam um host em branco para a raiz da zona. Adicione AAAA apenas para IPv6 acessível. Antes de migrar, registre as respostas antigas e o TTL. Mude quando o novo site estiver pronto. Comece os testes com resolução DNS direta.

Permita TCP 80 e 443 da internet no grupo de segurança da nuvem e no firewall do servidor. Preserve o acesso SSH e restrinja suas origens. Configure o backend para escutar em `127.0.0.1:3001`. Mantenha bancos de dados e interfaces administrativas privados. Com Docker, publique `127.0.0.1:3001:8080` no host se o aplicativo escutar em `0.0.0.0:8080` dentro do contêiner.

## 2. Preparar arquivos

Use o [guia oficial de instalação do Caddy](https://caddyserver.com/docs/install#debian-ubuntu-raspbian) para instalar o Caddy 2 com o serviço systemd. Extraia o exemplo no servidor ou entre em `examples` no repositório. Execute os comandos no diretório com `Caddyfile` e `sites`. Primeiro confira as portas ocupadas.

~~~bash
sudo ss -lntp | grep -E ':(80|443|3001)\b'
~~~

Em `sites`, troque os domínios de exemplo, os destinos de redirecionamento e os diretórios. Também pode renomear os arquivos. Retire a configuração da API se não houver backend e o bloco www se não for usado. Para mostrar o mesmo conteúdo mantendo cada endereço no navegador, coloque os nomes separados por vírgula e espaço no início de um bloco e elimine duplicatas. Teste primeiro com 302 antes de usar 308 para evitar um destino incorreto em cache.

Substitua também os domínios nos comandos. Envie para cada pasta `public` apenas os arquivos públicos gerados, como o conteúdo de `dist`. Coloque `index.html` diretamente nela. Exclua `.env`, repositórios de código, backups e links simbólicos externos. O usuário do Caddy só precisa atravessar diretórios e ler arquivos.

~~~bash
sudo mkdir -p /srv/www/{example.com,example.org}/public
# Verificar após o envio
sudo -u caddy test -r /srv/www/example.com/public/index.html && echo 'Site A OK'
sudo -u caddy test -r /srv/www/example.org/public/index.html && echo 'Site B OK'
~~~

Para roteamento do lado do cliente em Vue ou React, acrescente `try_files {path} /index.html` antes de `file_server` no bloco correspondente. Mantenha os 404 normais em sites estáticos simples. O subdomínio da API e o site têm origens distintas. Para chamadas do navegador, autorize no backend a origem específica do site conforme necessário.

## 3. Primeiro carregamento

A configuração principal importa `sites/*.caddy` por caminho relativo. Use estes comandos apenas em uma instalação nova. Eles salvam a configuração padrão e só recarregam após validar. Se o Caddy já serve sites, incorpore a linha `import`, preserve os blocos anteriores e verifique domínios duplicados.

~~~bash
sudo cp -a /etc/caddy/Caddyfile /etc/caddy/Caddyfile.before-$(date +%Y%m%d-%H%M%S)
sudo install -d -m 755 /etc/caddy/sites
sudo install -m 644 sites/*.caddy /etc/caddy/sites/
sudo install -m 644 Caddyfile /etc/caddy/Caddyfile
sudo -u caddy caddy validate --config /etc/caddy/Caddyfile && sudo systemctl reload caddy
sudo journalctl -u caddy -n 60 --no-pager
~~~

O Caddy solicita e renova certificados dos domínios elegíveis e redireciona HTTP para HTTPS. A emissão requer DNS correto, conectividade e armazenamento persistente com escrita. A validação confirma apenas que a configuração pode ser carregada. Se falhar, restaure a cópia ou corrija os arquivos antes de recarregar. Evite reiniciar com configuração inválida.

## 4. Testar de fora

~~~bash
curl -I http://example.com
curl -I 'https://www.example.com/a?q=9'
curl -fsS https://example.com/
curl -fsS https://example.org/
curl -i https://api.example.com/health
~~~

Confira o redirecionamento para HTTPS, o destino de www `https://example.com/a?q=9`, as duas páginas iniciais e a resposta da API. Troque `/health` por um endpoint real. Para 502, execute primeiro `curl -i http://127.0.0.1:3001/health` no servidor. Para 403, confira permissões. Para certificados, examine A, AAAA, portas e registros do serviço.

## 5. Gestão diária

- Para um site novo adicione DNS, diretório ou porta própria e um arquivo `.caddy`. Antes de alterar, faça backup dos originais fora de `sites`, valide e recarregue conforme a seção 3 e teste sites novos e antigos. Alterar apenas os arquivos web dispensa recarga.
- Para reverter, restaure a configuração original ou retire o arquivo adicionado, valide e recarregue. Guarde a versão anterior do site separadamente. Para retirar um site, remova o DNS, espere o cache expirar e depois remova o site.
- Consulte `sudo journalctl -u caddy -f` e diferencie sites pelo host da requisição. Mantenha segredos fora das URLs. Monitore HTTPS, códigos e palavras-chave por domínio, além do disco e da memória.
- Use conta de sistema ou contêiner, credenciais de banco e limites de recursos próprios para cada site dinâmico. Diretórios estáticos separados facilitam a gestão, mas um processo comum ainda pode ler vários sites. Use VMs separadas para clientes sem confiança mútua.
- Faça diariamente backups criptografados fora do servidor de `/etc/caddy`, arquivos dos sites, envios, exportações consistentes dos bancos e do diretório de dados do Caddy. O padrão oficial no systemd `/var/lib/caddy/.local/share/caddy` contém chaves privadas. Pratique a recuperação regularmente. Uma falha do servidor afeta todos os sites.

Consulte [HTTPS automático](https://caddyserver.com/docs/automatic-https) · [Gestão do serviço](https://caddyserver.com/docs/running) · [Importação](https://caddyserver.com/docs/caddyfile/directives/import) · [Arquivos estáticos](https://caddyserver.com/docs/caddyfile/directives/file_server) · [Proxy reverso](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy)
