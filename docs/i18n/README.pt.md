# SitePilot · Gerencie vários domínios no Ubuntu

[简体中文](../../README.md) · [English](README.en.md) · [Español](README.es.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · **Português** · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [العربية](README.ar.md)

**Hospede vários sites em um único servidor Ubuntu com um só endereço IPv4 público.** No navegador, informe o domínio e envie um HTML ou ZIP, ou escolha um aplicativo local. O SitePilot gera, valida e carrega a configuração do Caddy. O painel escuta apenas na interface de loopback. Acesse-o por um túnel SSH ou gerencie os sites pelo menu numerado do terminal.

**1.4.1 · Prévia** · [Experimentar o painel offline](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) · [Baixar a calculadora de recursos](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) · [Pacotes e guia offline](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1) · [Histórico de commits](https://github.com/windchaser-OS/sitepilot-ubuntu/commits/main/) · [Release v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/releases/tag/v1.4.1)

Na página do arquivo no GitHub, escolha **Download raw file**. Abra o HTML baixado no navegador. O painel offline lê o tamanho dos arquivos escolhidos e simula recursos, sites e verificações. Os arquivos permanecem no seu dispositivo. Recarregue a página para reiniciar a demonstração. Para baixar backups reais, entre no painel do Ubuntu. Não é necessário instalar um iniciador no Windows. As capturas de tela e o guia incluído estão em chinês. É possível trocar o idioma do painel e da linha de comando.

**No dia a dia.** Confira o tamanho do site, de cada página e a capacidade restante antes de publicar. Com **Atualizar site** você substitui a página inicial ou outra página e mantém as demais. Em **Manutenção**, consulte CPU, memória, disco, taxas de rede, visualizações, tráfego e registros de acesso. Execute verificações, baixe qualquer uma das duas versões, reverta alterações, ative ou desative sites e valide e recarregue as rotas.

## Qual configuração de servidor escolher?

**Conte os sites independentes, depois estime o tamanho das páginas e o tráfego.** Se `example.com` e `www.example.com` servem os mesmos arquivos, conte o armazenamento uma vez e some o tráfego dos dois nomes. `/about` e `/posts/1` são caminhos dentro de um site.

Estas **estimativas iniciais** consideram sites estáticos de baixo tráfego, 100 visualizações por site por dia e um mês de 30 dias. Cada linha usa o limite superior da faixa de sites. O pico soma as páginas carregadas por segundo em todos os sites. O disco e a banda incluem 30% de margem.

| Sites | CPU / RAM | Uma versão descompactada por site | Dados por página | Pico total | Disco previsto | Saída em 30 dias | Envio recomendado |
|---|---|---|---|---|---|---|---|
| 1–10 | 1 vCPU / 1 GiB | 10 MiB | 0.5 MiB | 1 página/s | 27 GiB | 14.65 GiB | ≥ 5.45 Mbps |
| 11–50 | 1 vCPU / 2 GiB | 20 MiB | 1 MiB | 2 páginas/s | 29 GiB | 146.48 GiB | ≥ 21.81 Mbps |
| 51–100 | 2 vCPU / 2 GiB | 50 MiB | 2 MiB | 3 páginas/s | 39 GiB | 585.94 GiB | ≥ 65.43 Mbps |
| 101–200 | 2 vCPU / 4 GiB | 100 MiB | 5 MiB | 4 páginas/s | 77 GiB | 2929.69 GiB | ≥ 218.10 Mbps |

- **Instalações pequenas.** Uma imagem mínima do Ubuntu na nuvem com alguns sites leves pode caber em 1 GiB. Para uma instalação nova ou para ter espaço para atualizações e tarefas em segundo plano, comece com pelo menos 2 GiB e consulte os [requisitos do Ubuntu](https://ubuntu.com/server/docs/reference/installation/system-requirements/). CPU e RAM são referências para planejamento. A vazão e o tempo de resposta dependem da carga.
- **Proxy reverso.** Some à camada web da tabela os picos de CPU e memória e o armazenamento persistente dos aplicativos, caches e bancos de dados. Um aplicativo servindo dez domínios conta uma vez. Dez aplicativos independentes contam separadamente. Se os aplicativos pedem 2 GiB e a camada web precisa de 2 GiB, comece com 4 GiB.
- **Limites.** Até 200 sites, inclusive os desativados, 1 a 20 domínios por site, 32 MiB por envio e até 100 MiB e 3000 entradas por ZIP descompactado. Imagens e vídeos costumam ter pouca redução de tamanho. Considere um proxy reverso ou armazenamento externo de objetos para sites grandes.
- **Testes.** Em VMs Ubuntu separadas, verificamos o conteúdo de 200 sites estáticos e de 200 rotas de proxy para um aplicativo. As duas rejeitaram o site 201. Outro teste vinculou 20 domínios a um único site. Veja as [medições e os dados brutos](../benchmarks.md). Ainda não testamos 4000 domínios com certificados públicos ativos.

## Conferir o tamanho do envio e a capacidade restante

1. **Abra o painel.** O resumo exibe quantos sites estáticos adicionais devem caber, o tamanho de referência, o recurso limitante, o espaço livre em disco, a memória disponível e os núcleos de CPU. Ele usa a média das versões estáticas atuais ou uma amostra de 10 MiB quando ainda não há nenhuma.
2. **Escolha um HTML ou ZIP.** A prévia em azul usa a capacidade atual do painel autenticado para estimar quantos outros sites daquele tamanho caberão após a publicação. O arquivo ainda está no dispositivo. Atualizações reutilizam a vaga existente. Expanda **Tamanho das páginas** para ver os bytes de cada HTML. A prévia do ZIP lê as entradas do diretório. Ao publicar, o servidor valida os arquivos e mede os tamanhos reais.
3. **Após publicar**, selecione o tamanho em azul na lista de sites para ver as duas versões, o tamanho dos HTMLs e os totais por página com os recursos locais identificados. Abra **Detalhes da capacidade** para comparar os limites. A capacidade é atualizada aproximadamente a cada minuto com a aba visível, ao voltar à aba e após ações. Use **Atualizar lista** para atualizar na hora.

![Prévia local de um site com duas páginas e estimativa de vagas](../size-upload.png)

**Recursos compartilhados.** Um site de teste de 2 MiB contém dois HTMLs de apenas 2 KiB e 1 KiB. Ambos usam a mesma imagem de 1 MiB. Considere essa transferência no acesso a qualquer uma das páginas. A imagem ocupa espaço no servidor uma vez só, portanto somar os dois totais superestimaria o disco.

![Tamanho do HTML e total com recursos locais identificados](../size-pages.png)

O SitePilot segue uma vez por página as referências locais a imagens, scripts, estilos e fontes comuns. Não executa scripts nem acessa URLs externas. Analisa até 2 MiB por HTML ou CSS e 8 MiB por consulta de detalhes, com limites de referências e de percurso. Sinaliza possíveis subestimativas e informa os bytes reais do HTML. Recursos externos, chamadas dinâmicas, cache, compressão e reprodução de vídeo afetam o tráfego de rede.

### Como é calculado o número de sites restantes

O painel usa a menor estimativa entre os limites. Em nossa VM Ubuntu, quatro sites de 1, 10, 50 e 99 MiB tiveram média de 40 MiB. Com cerca de 5.86 GiB livres, a estimativa foi de **mais 60 sites estáticos semelhantes**. Ao selecionar um site de 99 MiB, a prévia indicou **mais 23 desse tamanho após a publicação**. Veja os [dados dos testes e capturas de tela](../benchmarks.md).

| Restrição | Regra interna para baixo tráfego |
|---|---|
| Vagas | 200 menos todos os sites existentes, inclusive desativados e proxies. Os aliases compartilham uma vaga |
| CPU | Abaixo de 1 núcleo, multiplique os núcleos por 50 e arredonde para baixo. De 1 a menos de 2 núcleos, admita 50 sites. A partir de 2, admita 200. Desconte os existentes |
| RAM | As faixas de 1, 2 e 4 GiB admitem 10, 100 e 200 sites, com cerca de 10% de tolerância para reservas do sistema. Abaixo da primeira faixa, aguarde antes de adicionar sites. Desconte os atuais e verifique a memória disponível. Reserve o maior valor entre 15% da RAM total e 256 MiB e preveja 4 MiB por novo site estático |
| Disco | Reserve o maior valor entre 15% do total e 512 MiB, mais 64 MiB temporários. O espaço livre já desconta arquivos existentes. Preveja segundas versões dos sites atuais e uma atualização do maior site. Conte duas versões com diretórios por site novo. Arredonde arquivos e diretórios para cima em blocos do sistema de arquivos |
| Inodes | Quando disponíveis, reserve 5% e conte arquivos e diretórios das segundas versões, de uma atualização completa e de duas versões por site novo |

No Ubuntu, o SitePilot lê os [blocos e inodes disponíveis](https://man7.org/linux/man-pages/man2/statfs.2.html) no sistema de arquivos dos sites, a [memória do sistema](https://man7.org/linux/man-pages/man5/proc_meminfo.5.html) e a capacidade de CPU acessível ao processo. Verifica os limites visíveis dos grupos superiores em [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html). Se faltarem dados essenciais, omite a estimativa. Após uma atualização do programa, mede os sites existentes automaticamente.

![Comparação de capacidade por recurso](../size-server.png)

**Se a estimativa for zero**, verifique o recurso limitante antes de liberar espaço, ampliar a capacidade ou reduzir a carga. A recomendação nunca desliga sites. O limite do programa é de 200 sites. Avalie picos, certificados, bancos de dados e carga dos aplicativos separadamente. Use a calculadora abaixo antes de contratar um servidor.

### Dimensionar o servidor a partir das suas páginas

Abra **Capacidade** no painel ou baixe a calculadora independente. Insira um grupo por tipo de site. Carregue páginas representativas com a aba Rede das ferramentas do navegador aberta. Inclua HTML, imagens, fontes, scripts e respostas de APIs. Meça a primeira visita e as seguintes separadamente e pondere pela proporção esperada de cada uma. Com CDN, use os relatórios de tráfego da origem. Calcule à parte streaming, downloads e conexões persistentes.

| Estimativa | Cálculo |
|---|---|
| Saída em 30 dias (GiB) | Some `sites × visualizações diárias por site × MiB por página` dos grupos e multiplique por 30 ÷ 1024 |
| Envio recomendado (Mbps) | Some `pico do grupo em páginas/s × MiB por página` e multiplique por 8.388608 × 1.3. Supõe picos simultâneos |
| Duas versões estáticas (MiB) | Some `sites × MiB descompactados por versão` e multiplique por 2. A primeira publicação ocupa uma versão |
| Disco previsto (GiB) | Arredonde para cima `(sistema e outros arquivos em GiB + (duas versões em MiB + maior site em MiB + 64 MiB) ÷ 1024) × 1.3` |

Ajuste os 20 GiB do exemplo para o sistema, registros, backups e arquivos mantidos de sites removidos. A publicação grava em um diretório novo e só remove a versão mais antiga após ter êxito. Reserve espaço para a maior atualização e mais 64 MiB temporários. Ao usar muitos arquivos pequenos, acompanhe blocos e inodes. 1 MiB = 1.048.576 bytes, 1 GiB = 1024 MiB. Mbps é decimal.

**Para 10 sites** com 100 visualizações por dia cada e 2 MiB por visualização, preveja cerca de 58.59 GiB em 30 dias. Com pico conjunto de 3 páginas/s, planeje 65.43 Mbps de envio. Diminuir a transferência para 0.25 MiB reduz os valores para cerca de 7.32 GiB/mês e 8.18 Mbps com o mesmo número de acessos.

![Adicionar grupos de sites de tamanhos diferentes à calculadora](../capacity.png)

## Recursos

![SitePilot no Ubuntu por um túnel SSH](../dashboard.png)

| Uso | O que o SitePilot faz | O que você fornece |
|---|---|---|
| Sites estáticos | Descompacta, associa domínios, mantém a versão anterior e aceita fallback de SPA | HTML público ou ZIP dos arquivos prontos |
| Proxy reverso | Detecta portas locais permitidas e grava regras de proxy após confirmação | Aplicativo HTTP em execução |
| HTTPS público | O Caddy solicita e renova certificados de domínios elegíveis e redireciona HTTP | DNS correto e portas acessíveis |
| Operação | Verificações, atualização de página ou site, download das versões, reversão, ativação, desativação, recarga e estimativas de capacidade | Token de administrador. SSH e sudo para redefinir o token e manter o sistema |
| Monitoramento e registros | Coleta a cada 3 segundos. Agrupa aliases e conta requisições, visualizações, erros e bytes dos corpos HTTP nas duas direções | Dispensa script de rastreamento. Informe os limites do plano para ver porcentagens de banda |
| Administração remota | Painel e terminal usam a mesma API local em `127.0.0.1:9180` | Conta SSH e servidor que permita encaminhamento local |

Projetado para um único administrador. Quem possui o token controla todos os sites. Todos usam a mesma conta de serviço. O escopo não inclui isolamento entre clientes, registro de domínios, hospedagem de DNS, bancos de dados, supervisão de aplicativos, balanceamento em cluster ou alta disponibilidade. Você cuida das regras de firewall da nuvem, do DNS e da migração dos serviços web existentes.

Escolha o modo claro ou escuro inspirado no macOS ou acompanhe o sistema. Mude o idioma pelo globo no canto superior direito do login ou na barra lateral. O navegador memoriza a escolha. No celular, as ferramentas aparecem como ícones.

![Modo escuro](../dark.png)

## Como vários sites compartilham um IPv4

Considere dois sites estáticos e um aplicativo. Os quatro registros A usam o mesmo IPv4 público. Substitua o endereço de exemplo `203.0.113.10` pelo IP público acessível do servidor.

| Zona DNS | Host | Valor do registro A | Domínio no SitePilot | Destino |
|---|---|---|---|---|
| example.com | @ | 203.0.113.10 | example.com | Site estático A |
| example.com | www | 203.0.113.10 | www.example.com | Alias do site A |
| example.org | @ | 203.0.113.10 | example.org | Site B independente |
| example.com | api | 203.0.113.10 | api.example.com | Encaminhar para `127.0.0.1:3001` |

~~~text
Navegador do visitante
    │  ① O DNS resolve cada nome para o mesmo IPv4
    ▼
203.0.113.10 ─── TCP 80 / 443 ─── Caddy
                                   │  ② TLS escolhe o certificado pelo SNI
                                   │  ③ Roteamento pelo nome solicitado
                                   ├── example.com / www.example.com  →  Site A
                                   ├── example.org                    →  Site B
                                   └── api.example.com                →  Aplicativo local em 3001

Navegador do administrador → local 127.0.0.1:19180
    │  túnel SSH criptografado
    ▼
servidor 127.0.0.1:9180 → SitePilot ── validar e recarregar ──▶ Caddy
~~~

1. **O DNS localiza o endereço.** Vários [registros DNS do tipo A](https://www.cloudflare.com/learning/dns/dns-records/dns-a-record/) podem apontar para um único IPv4. Informe só o IP no registro A. A URL e o protocolo determinam o caminho e a porta.
2. **O HTTPS seleciona um certificado.** Durante a negociação TLS, o navegador normalmente informa o nome via [SNI](https://www.rfc-editor.org/rfc/rfc6066.html#section-3). O Caddy escolhe um certificado que cubra o nome e o cliente o verifica.
3. **O HTTP identifica o site.** Para `https://example.org/posts/1`, o HTTP/1.1 costuma enviar `Host: example.org`. HTTP/2 e HTTP/3 podem usar [`:authority`](https://www.rfc-editor.org/rfc/rfc9110.html#section-7.2). [O Caddy compara o nome do host](https://caddyserver.com/docs/caddyfile/concepts) e busca o recurso no site B. O acesso direto pelo IP pode não corresponder a nenhum site.
4. **O proxy chega ao aplicativo.** Para `api.example.com/orders?id=7`, o Caddy acessa `http://127.0.0.1:3001/orders?id=7` internamente e devolve a resposta. O domínio público permanece na barra de endereços. O backend pode escutar apenas na interface de loopback. Veja [reverse_proxy do Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy).
5. **A administração é separada.** Fechar o túnel SSH mantém os sites publicados em funcionamento. O túnel de administração por si só não torna o servidor público.

### O que acontece ao publicar

Ambos os clientes enviam mudanças à API local. Ela valida o token, a revisão da configuração, a exclusividade dos domínios e os limites dos arquivos. Prepara os arquivos em um novo diretório, gera uma versão candidata do Caddyfile e executa `caddy validate` e depois `caddy reload` por um socket Unix local. Em caso de êxito, substitui a configuração e mantém os arquivos anteriores. Em caso de falha, tenta restaurar a configuração anterior e exibe um erro. Edições desatualizadas são rejeitadas. Atualize a tela, confira e envie novamente.

O exemplo ilustra o roteamento. O SitePilot gerencia os diretórios reais por identificadores de site e versão.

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

## Instalação quando decidir implantar

Para explorar sem instalar, baixe e abra [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html). As próximas etapas ativam serviços do systemd. Faça backup dos sites existentes e planeje o uso das portas primeiro.

### 1. Conferir a arquitetura e as portas no Ubuntu

Recomendamos Ubuntu Server 24.04 LTS com systemd e acesso sudo. Há pacotes para amd64 e arm64. As medições de capacidade foram feitas em amd64. Execute os comandos em ordem.

~~~bash
dpkg --print-architecture
ps -p 1 -o comm=
sudo ss -lntp '( sport = :80 or sport = :443 or sport = :9180 )'
~~~

Espere `amd64` ou `arm64` e depois `systemd`. Se as três portas estiverem livres, o último comando mostrará apenas o cabeçalho. Antes de alterar algo, identifique Nginx, Apache ou outro processo nas portas 80, 443 ou 9180. O SitePilot executa um serviço Caddy separado e não assume a configuração existente.

### Instalar pelo repositório APT (recomendado)

Execute os comandos no Ubuntu. Se não houver curl, execute antes `sudo apt update && sudo apt install ca-certificates curl`. Os comandos verificam o arquivo da fonte e restringem a chave a este repositório. O APT escolhe e verifica o pacote da sua arquitetura. Pare se houver erro de assinatura ou de soma de verificação.

Para baixar o deb no diretório atual sem instalar, substitua `sudo apt install sitepilot` e as linhas seguintes do bloco por `apt download sitepilot`.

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

Após a verificação, vá para a etapa 4 e guarde o primeiro token. Adicione o repositório uma única vez. Se o servidor não conseguir acessar o GitHub, siga as etapas 2 e 3.

### 2. Baixar e copiar o pacote

Abra [packages/v1.4.1](https://github.com/windchaser-OS/sitepilot-ubuntu/tree/packages/v1.4.1), selecione o arquivo e escolha **Download raw file**.

| Arquivo | Finalidade |
|---|---|
| [sitepilot_1.4.1_amd64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_amd64.deb) | Servidores Intel ou AMD x86-64 |
| [sitepilot_1.4.1_arm64.deb](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/sitepilot_1.4.1_arm64.deb) | Servidores ARM de 64 bits |
| [SHA256SUMS](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SHA256SUMS) | Somas SHA-256 para conferir os downloads |
| [SitePilot-README.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-README.html) | Documentação e exemplos offline em dez idiomas |
| [SitePilot-Guide.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Guide.html) | Guia offline em chinês com índice, comandos e capturas de tela |
| [SitePilot-Preview.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Preview.html) | Simulação local no navegador sem token do servidor |
| [SitePilot-Capacity.html](https://github.com/windchaser-OS/sitepilot-ubuntu/blob/packages/v1.4.1/SitePilot-Capacity.html) | Calculadora independente de recursos e banda |

Abra o PowerShell ou um terminal **na pasta de downloads do seu computador**. Substitua `USER`, `SERVER` e `22` por seu usuário SSH, endereço do servidor e porta. Em ARM, troque `amd64` por `arm64`. Pule a cópia se os arquivos já estiverem no servidor. Na primeira conexão, confirme a impressão digital da chave SSH do servidor com o provedor.

~~~bash
scp -P 22 sitepilot_1.4.1_amd64.deb SHA256SUMS USER@SERVER:/tmp/
ssh -p 22 USER@SERVER
~~~

`scp` usa `-P` maiúsculo para a porta. `ssh` usa `-p` minúsculo. A transferência concluída deve mostrar 100%. Depois de entrar, continue no terminal do Ubuntu.

### 3. Verificar e instalar com APT

~~~bash
cd /tmp
pkg="sitepilot_1.4.1_$(dpkg --print-architecture).deb"
grep -F "  $pkg" SHA256SUMS | sha256sum -c -
~~~

Confira o nome do arquivo seguido de `OK`. Se faltar o arquivo ou a entrada da soma de verificação, ou se a verificação falhar, confirme a versão e a origem antes de continuar. Com a integridade verificada, execute estes comandos.

~~~bash
sudo apt update
sudo apt install "./$pkg"
sitepilot doctor
sudo sitepilot menu
~~~

O terminal oculta a senha de sudo durante a digitação. Revise as mudanças propostas pelo APT antes de confirmar. Mantenha `./` para que o APT instale o deb local e resolva as dependências. Se todas estiverem disponíveis, pode pular a atualização do índice. A execução dispensa Docker, Python, Node.js e ambiente gráfico. A instalação não adiciona fontes de terceiros ao APT. O script opcional `setup.sh` no código-fonte verifica pacotes do próprio diretório.

Espere **quatro verificações bem-sucedidas** para systemd, Caddy, serviço de administração e autenticação do painel. Sem sites, o Caddy pode deixar 80/443 livres. Verifique DNS público, certificados e aplicativos separadamente.

### 4. Primeiro acesso e redefinição do token

- Na instalação, `sitepilot keygen` gera **48 caracteres hexadecimais** com a fonte segura de aleatoriedade do sistema. Na primeira execução interativa de `sudo sitepilot menu`, o terminal exibe o token e lembra você de salvá-lo. Guarde-o imediatamente em um gerenciador de senhas. Os registros da instalação omitem esse valor.
- Escolha **11** ou execute `sudo sitepilot token` para ver o token atual. Mantenha-o fora de mensagens, Git, links e capturas de tela. O terminal interativo lembra você de salvá-lo. Redirecionar a saída do comando explícito `token` grava o valor puro.
- Escolha **12** ou execute `sudo sitepilot reset-token`. Digite `RESET` em maiúsculas para confirmar. Qualquer outra entrada cancela. O SitePilot gera um novo token e reinicia o serviço de administração. Se der certo, os tokens antigos expiram e os navegadores precisarão entrar de novo na próxima chamada de API. O Caddy continua funcionando.
- Use **13** para instruções SSH, **14** para salvar o idioma do terminal, **15** para capacidade e tamanhos, **16–18** para atualizar páginas, exportar backups e recarregar, **19–20** para métricas e acessos e **0** para sair. `sudo sitepilot` também abre o menu.

## Abrir o painel no seu computador por SSH

**Abra outro terminal no seu computador** e substitua o usuário, o host e a porta SSH. Inicie o encaminhamento localmente, fora da sessão SSH remota.

~~~bash
ssh -NT -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -L 127.0.0.1:19180:127.0.0.1:9180 -p 22 USER@SERVER
~~~

1. Autentique-se e mantenha a janela aberta. É normal que o terminal permaneça sem saída após a autenticação.
2. Abra [http://127.0.0.1:19180/](http://127.0.0.1:19180/) no seu computador, cole o token salvo e escolha **Entrar**. Quando aparecer **Caddy conectado**, já pode criar sites.
3. Ao terminar, escolha **Sair** e pressione `Ctrl+C` na janela do túnel. Se a porta local 19180 estiver ocupada, troque-a no comando e no navegador por uma livre, como 19181. Mantenha a porta 9180 do servidor.

O [encaminhamento local do OpenSSH](https://man.openbsd.org/ssh.1#L) vincula 19180 ao loopback do seu computador. O navegador local usa HTTP. O SSH criptografa o trecho entre as máquinas e o servidor se conecta ao próprio 127.0.0.1:9180. Mantenha o painel e a administração do Caddy fora da internet pública. Um navegador no próprio Ubuntu pode acessar diretamente a [porta local 9180](http://127.0.0.1:9180/).

![Entrada e seletor de idioma](../login.png)

## Da primeira página à configuração automática do proxy

### 1. Testar um site sem comprar um domínio

Na lista vazia de sites, escolha **Testar exemplo**. Mantenha `hello.test`, arquivos estáticos e apenas HTTP. Escolha **Salvar ajustes**. Execute o comando abaixo no Ubuntu e procure `SitePilot OK`.

~~~bash
curl -H "Host: hello.test" http://127.0.0.1/
~~~

Se necessário, instale curl com `sudo apt install curl`. `.test` é reservado para testes. Navegadores geralmente precisam de um mapeamento local. Quem alcançar a porta 80 e enviar o Host correto poderá acessar o site mesmo sem DNS público. Use somente conteúdo público.

![Editor com vários domínios](../editor.png)

![Ubuntu retorna a página inicial de exemplo esperada](../check.png)

### 2. Publicar seus arquivos

1. Para uma página, selecione `.html` ou `.htm`. Ela se torna `index.html`. Para um site maior, compacte em ZIP os arquivos prontos com a página inicial na raiz ou em uma única pasta externa comum. Exclua segredos, código-fonte do backend, `.env`, `.git` e `__MACOSX`.
2. Escolha **Enviar arquivos** e informe o domínio ou uma URL raiz como `blog.test` ou `https://example.org/`. Omita subcaminhos, consultas e portas. Domínios novos sem protocolo usam HTTPS por padrão, exceto `.test`, que usa HTTP. Informar `http://` explicitamente pede acesso sem criptografia.
3. Arraste o arquivo, confira o tamanho das páginas e a capacidade e escolha **Publicar**. Se o site já existir, aparecerá **Atualizar site**. Confira o que será substituído. Os aliases compartilham o conteúdo. Ao editar, deixar o campo de arquivo vazio mantém os arquivos atuais.
4. Em **Configuração avançada** ou **Editar**, separe vários nomes de domínio sem protocolo com espaços ou vírgulas para servir o mesmo site, como `example.com, www.example.com`. Em HTML simples, deixe desativado o fallback de SPA. Ative-o para rotas de cliente em Vue ou React ao recarregar caminhos internos.
5. Escolha **Verificar**. Para sites estáticos, o servidor faz uma requisição local usando o domínio e compara o tamanho e o SHA-256 da página inicial. Verifique imagens, scripts e certificados por fora do servidor com o domínio real.

![Painel de envio](../quick.png)

![Verificação local de site estático](../verified.png)

### 3. Configurar um proxy reverso automaticamente

Inicie o aplicativo HTTP neste servidor com Node.js, Python, Go ou outro ambiente. Para um contêiner, publique a porta no loopback do host. Confira com os dois comandos.

~~~bash
curl -i http://127.0.0.1:3001/
sudo sitepilot apps
~~~

Escolha **Conectar app** e digite `api.example.com`. O painel envia requisições HTTP HEAD às portas locais permitidas. Seleciona um resultado único automaticamente ou pede que escolha entre vários. Se nenhuma responder, inicie o aplicativo e escolha **Buscar**. Selecione **Criar proxy** e confirme o destino. A publicação rápida o verifica novamente antes de salvar.

**Uma resposta HTTP só comprova que um serviço respondeu.** Um caminho raiz com 404 ou 405 pode ter endpoints funcionais em outros caminhos. Confirme que o aplicativo pode ser público. Mantenha restritos os consoles privados e as APIs internas sem autenticação. A verificação do proxy consulta `HEAD /` na entrada. Teste também os caminhos reais. O formulário avançado permite escolher uma porta autorizada diretamente.

A lista padrão é `3000 3001 8000 8080`. Separe as portas em `/etc/sitepilot/ports` com espaços ou quebras de linha. A faixa aceita é 1024–65535, exceto 2019 e 9180. Execute `sudo systemctl restart sitepilot` e atualize o painel. Desative o site relacionado antes de retirar uma porta. Remover a porta da lista por si só mantém os proxies existentes ativos.

![Escolha de um serviço local detectado](../proxy.png)

![Verificação da entrada do proxy](../proxy-check.png)

### 4. Usar domínio real e HTTPS

Adicione os registros A no provedor DNS. O domínio raiz costuma usar `@` e os subdomínios usam `www` ou `api`. Só adicione AAAA se o IPv6 funcionar. Confira endereço público, NAT, grupo de segurança da nuvem, firewall e TCP 80/443. Preserve o acesso à porta SSH. Os domínios públicos não precisam acessar 19180, 9180 ou portas internas dos aplicativos.

Selecione HTTPS e aguarde o DNS e a emissão. O [HTTPS automático do Caddy](https://caddyserver.com/docs/automatic-https) obtém e renova certificados quando os requisitos são atendidos. Confira de outra máquina. No Windows PowerShell, use `curl.exe` se necessário.

~~~bash
nslookup example.com
curl -I http://example.com/
curl -i https://example.com/
~~~

Confira o DNS, o redirecionamento HTTP e a resposta HTTPS real. Uma CDN pode devolver um IP de borda. Para diagnosticar problemas, teste a origem separadamente. Respeite avisos de certificado. **Ativo** confirma somente que a rota está ativa.

### 5. Usar o celular

Crie o mesmo túnel em um cliente SSH móvel com encaminhamento local e abra a URL local nesse dispositivo. O 127.0.0.1 do computador pertence só a ele. Em telas pequenas, o ícone de terminal mostra a ajuda SSH, o gráfico abre a calculadora e o globo muda o idioma.

![Gerenciamento de sites em tela estreita](../mobile.png)

## Atualizações, backups e reversão

Localize o domínio em **Lista de sites** e escolha **Atualizar site**. Você também pode começar em **Manutenção** ou digitar o nome principal ou um alias no campo de publicação. O DNS permanece igual. Faça backup primeiro, principalmente se for substituir vários arquivos.

### Praticar com o exemplo

Na seção de atualização do guia offline, salve `garden-v1.zip` e `news-v2.html`. Os dois estão incluídos no guia. O [código do exemplo](../../examples/update) também está disponível. Mantenha o ZIP de instalação do servidor separado dos arquivos que envia para os sites.

1. Abra o painel offline pelo guia. Digite `garden.test`, selecione **garden-v1.zip** e expanda a prévia de tamanhos. Confira se há duas páginas e três arquivos e escolha **Publicar**.
2. Localize `garden.test`, escolha **Atualizar site** e selecione **news-v2.html**. Em **Escopo da atualização**, escolha `news/index.html` e confirme. A página inicial e a folha de estilos compartilhada permanecem intactas.
3. Revise a ação em **Manutenção** e escolha **Restaurar**. O painel offline simula o estado sem executar as páginas enviadas. No Ubuntu, quem visita `/news/` vê o aviso mudar de sábado para domingo e voltar após a reversão. Configure a resolução local de `.test` no dispositivo do visitante.

![Ao recarregar o artigo no Ubuntu, aparece o aviso de domingo](../garden-preview.png)

### Escolher o que atualizar

| Objetivo | Selecionar | Confirmar no painel |
|---|---|---|
| Substituir a página inicial | Novo HTML | Sites com vários arquivos usam **Substituir apenas index.html e manter os outros arquivos** por padrão. Em um site de arquivo único, a página inicial é substituída diretamente |
| Atualizar um artigo | Novo HTML com qualquer nome | Em **Escopo da atualização**, escolha `docs/index.html` ou outra página existente. Confira a URL, como `/docs/` |
| Mudar imagens, estilos ou scripts, ou adicionar páginas | ZIP do site completo | O ZIP substitui o site inteiro. Arquivos ausentes somem da nova versão |
| Transformar um site de vários arquivos em um só arquivo | Um HTML | Selecione expressamente **Substituir o site inteiro e remover os demais arquivos** |
| Mudar apenas domínios ou protocolo | Nenhum arquivo | Escolha **Editar** e salve. Os arquivos permanecem intactos |

![Substituir docs/index.html e preservar os demais arquivos](../page-update.png)

1. Confira endereço, página de destino, novo tamanho total e aliases. Escolha **Atualizar site**, revise a confirmação e envie. Cancelar mantém o site anterior.
2. O painel solicita o site localmente pelo domínio via Caddy e compara a página inicial ou a página selecionada com o envio. Após a verificação, recarregue a URL pública, confira imagens e estilos, inspecione o cache da CDN se houver e verifique o certificado HTTPS externamente.
3. Se a versão apresentar problemas, escolha **Restaurar** em **Manutenção** e confirme. Verifique o nome principal e os aliases novamente. A operação troca a versão estática atual pela anterior e preserva os domínios e o protocolo. São mantidas duas versões. Publicações posteriores podem descartar arquivos mais antigos.
4. Para restaurar um ZIP de site baixado, escolha **Atualizar site** no site original, envie o arquivo completo, confirme e verifique. Valem os mesmos limites de envio. **Nunca envie o backup de um servidor como ZIP de site.**

### Manutenção

![Verificação ao vivo de dois domínios, backups e ações recentes](../operations.png)

- **Verificações de integridade** mostram a API do painel, a conexão com a administração do Caddy e a consistência da configuração salva. Investigue divergências por SSH. Teste o acesso público separadamente.
- **Verificar todos** verifica todos os domínios e aliases ativos, até quatro de cada vez. Mostra progresso e falhas e pode ser interrompida. A verificação estática compara a página inicial. O teste de proxy usa `HEAD /` e informa respostas como 502 quando o backend está fora do ar.
- **Backup atual** e **Backup anterior** baixam os arquivos estáticos escolhidos em um ZIP. Ficam de fora tokens, configuração, certificados, bancos de dados e backends. O botão da versão anterior aparece quando ela existe. Guarde cópias de longo prazo fora do servidor junto com backups completos do sistema.
- **Validar e recarregar** pede confirmação e recarrega as rotas salvas, mantendo arquivos e servidor em execução. **Pausar** suspende todos os nomes de um site e conserva seus arquivos e vaga. **Ativar** restabelece o serviço.
- **Atividade recente** mostra as últimas 50 alterações e recargas dos dois clientes, com horário, ação, domínio principal, resultado e revisão. Não inclui tentativas de login rejeitadas, prévias, downloads ou cancelamentos. Use SSH para registros detalhados dos serviços, atualizações, redefinição de token e reinicializações.

## Monitoramento em tempo real, tráfego por site e registros de acesso

Entre e abra **Manutenção**. As três abas mostram o último minuto de atividade do servidor. O painel offline simula recursos, tráfego e registros localmente. O rótulo **Servidor simulado** permanece visível mesmo em pausa.

![Gráficos de recursos, utilização de banda e classificação de quatro sites durante uma transferência de 20 MiB no Ubuntu](../monitor-transfer.png)

Neste teste isolado, solicitar o HTML e o recurso de `size4.test` acrescentou uma visualização, duas requisições e 20 MiB de dados de resposta. Os outros três sites permaneceram iguais. Usamos como referência 100 Mbps de envio e 200 Mbps de recebimento.

### Interpretar a carga do servidor

| Métrica | Fonte | Interpretação |
|---|---|---|
| CPU | Duas leituras de `/proc/stat` com a variação do tempo total dos núcleos menos o tempo ocioso e de espera por E/S | 0–100% da máquina toda. Um núcleo ocupado de dois disponíveis representa cerca de 50% |
| **Memória** | `MemTotal − MemAvailable` com bytes usados e totais | A memória disponível considera o cache recuperável do Linux. A capacidade também leva em conta cotas do serviço |
| **Disco dos sites** | `statfs` no sistema de arquivos de `/var/lib/sitepilot/www`. Blocos usados são o total menos os livres | Inclui toda a partição. A capacidade usa o espaço disponível à conta de serviço após as reservas |
| **Largura de banda** | Verde contínuo ↑ enviado, azul tracejado ↓ recebido. Variação dos contadores de bytes dividida pelo tempo decorrido | Alterna entre B/s, KiB/s e MiB/s. Inclui SSH e outros tráfegos da máquina. Prefere interfaces com dispositivo associado ou soma as demais, exceto loopback |

1. O servidor coleta a cada 3 segundos e mantém até 21 pontos. CPU e taxas de rede exigem duas leituras válidas. `—` indica dados ausentes. Os horários seguem o fuso local do navegador. Os gráficos usam SVG local sem análise externa.
2. Expanda **Limites e utilização do link**. Para 100 Mbps de envio e 200 Mbps de recebimento, digite `100` e `200`. Os valores valem para a sessão da página e somem quando você recarrega ou sai. Deixe em branco para ver apenas as taxas.
3. A utilização é `bytes/s × 8 ÷ (limite em Mbps × 1.000.000) × 100%`. Enviar 10 MiB/s equivale a cerca de 83.89 Mbps ou 83.9% de 100 Mbps. Velocidades de links virtuais podem diferir do plano. Vários adaptadores, tráfego interno ou picos podem ultrapassar 100%.
4. Escolha **Pausar** para examinar um instante. Mudar filtros ainda consulta os dados. Ocultar a aba ou fechar a janela interrompe as consultas enquanto o servidor continua coletando. Coleta e consultas são independentes, por isso requisições concluídas podem surgir alguns segundos depois. Se desconectar, veja avisos e a hora da última atualização.

Consulte o [sistema de arquivos proc do Linux](https://docs.kernel.org/filesystems/proc.html) e as [estatísticas das interfaces de rede](https://docs.kernel.org/networking/statistics.html) para entender os contadores.

### Identificar sites movimentados e grandes transferências

Em **Tráfego**, selecione a hora atual, hoje ou os últimos 7 dias. Ordene por visualizações, requisições, erros, bytes recebidos ou enviados em ordem decrescente. As horas e os dias usam **UTC**. Sete dias incluem hoje e os seis anteriores. O painel mostra quando a coleta começou. Dados anteriores não registrados são irrecuperáveis. Aliases compartilham um identificador de site. Atualizações e reversões preservam os contadores. Sites removidos saem dos totais e sites recriados recebem um novo identificador.

- **Visualizações** conta requisições GET com sucesso 2xx que retornam HTML ou XHTML, inclusive de robôs. A métrica não mede visitantes únicos. Navegação interna de SPA, respostas 304 e cache do navegador ou da CDN podem não gerar visualização.
- **Requisições** inclui páginas, imagens, CSS, chamadas de API, requisições HEAD e falhas concluídas. Uma página e cinco imagens carregadas com sucesso da origem contam como uma visualização e seis requisições. **Erros** inclui 4xx e 5xx. Hosts sem correspondência, redirecionamentos HTTPS automáticos antes do roteamento e sondas internas ficam de fora.
- **Tráfego** soma os bytes dos corpos de requisição lidos pelo Caddy e dos corpos de resposta enviados. Os totais por site excluem cabeçalhos, TLS, retransmissões, túnel administrativo, chamadas internas ao backend e outros aplicativos. Veja a taxa do servidor para avaliar a carga total e a classificação de saída para identificar sites pesados. Seu provedor define o tráfego cobrado.

![Sites estáticos e com proxy no Ubuntu por SSH](../monitor-traffic.png)

### Investigar requisições incomuns

![Registros recentes filtrados por site, status HTTP e caminho](../monitor-logs.png)

1. Em **Sites** ou **Tráfego**, escolha **Acessos** ao lado de um site para pré-selecioná-lo. A aba superior permite consultar todos os sites.
2. Selecione `4xx` e procure `/missing` para localizar arquivos ausentes. Confira o arquivo compactado e as maiúsculas e minúsculas do nome. Para `5xx`, identifique domínio, hora e caminho. Um `502` no proxy exige verificar o processo do backend, a porta e os caminhos públicos previstos.
3. As linhas exibem hora local do navegador, status, método, caminho original, domínio correspondente, rede de origem, duração e bytes dos corpos nas duas direções. **Limpar filtros** volta a mostrar todos os sites do período. Procure um alias específico pelo nome.
4. Os filtros pesquisam os **100 registros disponíveis mais recentes por site** e retornam até 100 no total. Os contadores do período são independentes e podem ser bem maiores. Caminhos longos aparecem abreviados. Evite segredos e dados pessoais nos caminhos.

### Fontes e retenção dos registros

Os [registros de acesso do Caddy](https://caddyserver.com/docs/caddyfile/directives/log) e [log_append](https://caddyserver.com/docs/caddyfile/directives/log_append) gravam o identificador do site e campos da requisição. [log_skip](https://caddyserver.com/docs/caddyfile/directives/log_skip) exclui verificações locais com a marca da sonda integrada. Mesmo com proxy, não é preciso script no cliente. Os registros omitem cabeçalhos de requisição e resposta e parâmetros de consulta. A origem direta é reduzida a /24 em IPv4 e /48 em IPv6. Uma CDN pode aparecer como rede de origem.

O serviço lê os arquivos privados incrementalmente. Salva totais e posições de leitura a cada 30 segundos aproximadamente e no encerramento normal. Os registros brutos são rotacionados aos 8 MiB ou após 24 horas. Até três arquivos permanecem por no máximo 168 horas. Tráfego alto pode reduzir esse prazo. Ao reiniciar, o serviço reconstrói os registros recentes a partir dos arquivos disponíveis e conta os acessos ainda não lidos. Paradas longas, disco cheio, corrupção ou rotação antecipada podem deixar lacunas. Em caso de atraso ou falhas, verifique o disco e os dois serviços. Essas estatísticas de curto prazo são inadequadas para auditoria completa ou cobrança.

## Menu numerado e comandos

Execute `sudo sitepilot` ou `sudo sitepilot menu` no Ubuntu. Digite um número e pressione Enter. Os caminhos de envio indicam **arquivos no servidor**. Para arquivos no seu computador, use o navegador.

| Nº | Ação | Comando no Ubuntu |
|---|---|---|
| 1 | Listar sites, domínios e revisão da configuração | `sudo sitepilot list` |
| 2 | Criar ou substituir um site inteiro. Para uma página, veja 16 | `sudo sitepilot publish blog.test /tmp/index.html` |
| 3 | Configurar um proxy reverso | `sudo sitepilot proxy api.test 3001` |
| 4 | Procurar aplicativos nas portas permitidas | `sudo sitepilot apps` |
| 5 | Verificar página inicial e DNS. O comando aceita um caminho opcional de página | `sudo sitepilot verify blog.test` |
| 6 | Ativar site desativado | `sudo sitepilot enable blog.test` |
| 7 | Desativar todos os domínios de um site | `sudo sitepilot disable blog.test` |
| 8 | Trocar os arquivos atuais pelos anteriores | `sudo sitepilot rollback blog.test` |
| 9 | Desvincular todos os nomes e manter os arquivos em disco | `sudo sitepilot remove blog.test` |
| 10 | Verificar os serviços | `sitepilot doctor` |
| 11 | Exibir o token atual | `sudo sitepilot token` |
| 12 | Gerar novo token após confirmação | `sudo sitepilot reset-token` |
| 13 | Exibir as instruções de encaminhamento SSH local | `sitepilot tunnel` |
| 14 | Salvar o idioma do terminal | `sudo sitepilot --lang en menu` para inglês nesta sessão |
| 15 | Recursos, tamanhos dos sites, páginas e vagas restantes | `sudo sitepilot capacity` |
| 16 | Substituir só uma página HTML existente | `sudo sitepilot page blog.test docs/index.html /tmp/article.html` |
| 17 | Exportar uma versão. Troque `previous` por `current` para os arquivos em uso | `sudo sitepilot backup blog.test previous` |
| 18 | Confirmar, validar e recarregar todas as rotas salvas | `sudo sitepilot reload` |
| 19 | Métricas do servidor e tráfego de hoje | `sudo sitepilot monitor` com `hour`, `day` ou `week` como opção |
| 20 | Acessos recentes por domínio principal ou alias. Enter para todos | `sudo sitepilot logs blog.test` omita o domínio para todos os sites |
| 0 | Sair sem parar os sites | `sitepilot --help` para a ajuda dos comandos |

A opção 19 exibe os valores do momento. Execute `sudo watch -n 3 sitepilot monitor day` no Ubuntu para acompanhar continuamente. Pare com Ctrl+C. A opção 20 mostra até 100 registros recentes dos últimos 7 dias. Os horários do terminal usam UTC.

**Atualizar uma página.** Na opção 16, selecione o HTML existente pelo número, digite o caminho do novo HTML no Ubuntu, confira as alterações e digite `y`. Todos os aliases são atualizados juntos. O programa verifica os sites ativos após publicar. Repita a verificação com `sudo sitepilot verify blog.test docs/index.html`. O comando `publish` continua substituindo o site inteiro.

A opção 17 cria um ZIP com sufixo aleatório e modo 0600 no diretório atual do servidor. Use um diretório privado fora da raiz web. Antes de mostrar o nome do arquivo, o terminal verifica tamanhos, integridade do ZIP e se a página inicial tem conteúdo.

**Exercício no terminal.** Crie duas páginas em um diretório temporário de um servidor de testes. `mktemp` evita sobrescrever os arquivos existentes. Os dois domínios de teste devem estar livres.

~~~bash
work=$(mktemp -d)
printf '<h1>Hello from A</h1>\n' > "$work/a.html"
printf '<h1>Hello from B</h1>\n' > "$work/b.html"
sudo sitepilot publish a.test "$work/a.html"
sudo sitepilot publish b.test "$work/b.html"
curl -H 'Host: a.test' http://127.0.0.1/
curl -H 'Host: b.test' http://127.0.0.1/
~~~

Ambas as requisições chegam a 127.0.0.1 e devem retornar A e B, respectivamente. Confira os domínios e digite `y` para confirmar atualizações, proxies, ativação, desativação ou reversão. Para remover, informe o nome principal completo. Omitir a porta do proxy inicia a detecção e permite escolher se várias responderem. O terminal preserva os aliases e as rotas atuais. Use o painel para adicionar vários aliases, alterar protocolos ou configurar o fallback de SPA.

![Dicas de SSH e linha de comando](../commands.png)

### Dez idiomas

O navegador lembra a escolha local. A opção 14 salva a preferência do terminal do servidor em `/etc/sitepilot/language`. A prioridade é `--lang`, `SITEPILOT_LANG`, preferência salva e depois chinês. Nomes de comandos, `y` e `RESET` ficam iguais. O árabe é exibido da direita para a esquerda, com comandos, domínios e portas da esquerda para a direita. As traduções incluem o painel, as mensagens de verificação e o terminal. APT, sistema operacional e ferramentas externas usam suas próprias configurações.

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

## Manutenção, atualizações e solução de problemas

### Dados e permissões

| Local | Função |
|---|---|
| `sitepilot.service` | Processo administrativo sob a conta restrita `sitepilot`, acessível apenas em `127.0.0.1:9180` |
| `sitepilot-edge.service` | Serviço Caddy separado com portas dos sites e socket administrativo `/run/sitepilot-edge/admin.sock` |
| `/etc/sitepilot/token` | Token restrito a root, modo 0600. O serviço lê uma cópia via LoadCredential do systemd |
| `/etc/sitepilot/ports` | Portas HTTP locais permitidas para publicação |
| `/var/lib/sitepilot/Caddyfile` | Estado dos sites, revisões e rotas geradas. Evite alterações manuais e restaurações parciais |
| `/var/lib/sitepilot/operations.json` | Últimas 50 ações, modo 0600. Pode não existir antes da primeira ação |
| `/var/lib/sitepilot/access/access.log` | Registro privado do Caddy fora das raízes web. Arquivo 0600, diretório 0700 |
| `/var/lib/sitepilot/traffic.json` | Contadores e posições de leitura de sete dias do calendário UTC, modo 0600. Sem caminhos de requisições individuais |
| `/var/lib/sitepilot/www/` | Arquivos estáticos organizados por identificador de site e versão |
| `/var/lib/sitepilot/data/` | Certificados, chaves e dados de execução do Caddy. Trate os backups como confidenciais |
| `/usr/bin/sitepilot`, `/usr/lib/sitepilot/caddy` | Executável de administração e Caddy 2.11.9 incluído |

O navegador guarda o token no sessionStorage da aba. Saia ao usar dispositivos compartilhados. Publique somente conteúdo público. Mantenha tokens, chaves privadas e backups fora dos ZIPs dos sites e do Git. A remoção de um site mantém DNS, certificados e arquivos. Confira o disco após várias remoções. Uma falha do servidor afeta todos os sites. Guarde backups fora dele e pratique a recuperação.

### Verificações rotineiras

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

| Sintoma | O que verificar |
|---|---|
| Janela SSH silenciosa | `-N` não executa comando remoto. Mantenha a janela aberta e acesse a porta local 19180. Se a porta estiver ocupada, escolha outra local |
| Erro de conexão ou 403 | Confira túnel, `http://127.0.0.1:19180/` e permissões para encaminhar portas por SSH. Execute `sitepilot doctor` no servidor |
| Erro 401 no login | A opção 11 mostra o token. Procure espaços. Se foi exposto, redefina com 12 e entre novamente em todos os navegadores |
| Gateway de sites desconectado | Verifique 80/443 e os registros de `sitepilot-edge`. Resolva conflitos antes de restaurar o serviço |
| Zero visualizações | Confirme que as requisições chegam ao servidor. Veja os últimos 7 dias em **Tráfego**. Sondas ficam de fora. Imagens e chamadas de API não contam como visualizações |
| Registros vazios ou atrasados | Limpe os filtros e aguarde duas atualizações. Confira a permissão de escrita do Caddy em `/var/lib/sitepilot/access`, o disco, o relógio e os registros dos dois serviços |
| Taxa de rede ausente | Aguarde duas coletas. Confira as interfaces ativas exceto loopback com `ip -s link`. Informe os limites nas duas direções para obter porcentagens |
| Resposta DNS incorreta | Compare registros A/AAAA, TTL, caches e configuração da CDN com consultas externas |
| Página inicial 404 ou recursos faltando | Confira domínio, estrutura do ZIP, maiúsculas e minúsculas e caminhos de compilação. Use `curl -H` apenas em testes HTTP locais |
| Certificado pendente | Confira IP público, encaminhamento, hora e registros ACME. Evite repetir pedidos de emissão |
| Proxy 502 ou aplicativo não detectado | Teste `127.0.0.1:PORT` localmente, depois verifique o endereço de escuta, a lista de portas permitidas e o caminho real do aplicativo |
| Falha no envio | Verifique tamanhos compactado e descompactado, número de arquivos, página inicial, caminhos ocultos, links simbólicos e disco livre. Envie o site pronto |
| Conteúdo antigo após a atualização | Confira o escopo, o caminho, o domínio e os testes locais, depois os caches do navegador, do service worker e da CDN |
| Capacidade ausente ou zero | Se ausente, atualize e confira acesso aos diretórios, contadores do sistema e configuração. Se zero, abra **Detalhes da capacidade** e confira `df -h` e `df -i` |
| Falha ao baixar backup | Confira disponibilidade da versão, permissões de leitura, espaço temporário e destino. Exporte uma versão por vez |
| Dados alterados | Outra aba ou o terminal salvou mudanças. Atualize e revise antes de reenviar |

Se os serviços estiverem desativados e as portas livres, execute `sudo systemctl enable --now sitepilot-edge sitepilot` seguido de `sitepilot doctor`.

### Backup, recuperação e atualização

Pause as publicações. No Ubuntu, crie um arquivo acessível apenas a root, confira a soma de verificação, criptografe-o e guarde uma cópia em outro local. Ele contém token, chaves e caminhos de acesso. A gravação de registros pode continuar durante o backup online. Para uma cópia consistente, pare os dois serviços em uma janela de manutenção, reinicie-os e verifique.

~~~bash
sudo sh -c 'umask 077 && tar -C / -czf /root/sitepilot-$(date +%F-%H%M%S).tar.gz etc/sitepilot var/lib/sitepilot'
sudo ls -lh /root/sitepilot-*.tar.gz
~~~

- **Atualização · APT** Com o repositório ativo, faça um backup e execute `sudo apt update && sudo apt install --only-upgrade sitepilot`. Para um deb local, adicione o repositório ou continue baixando as atualizações manualmente.
- **Atualização · .deb** Faça backup e valide o novo deb conforme indicado acima. Execute `sudo apt install ./sitepilot_1.4.1_amd64.deb` para a arquitetura adequada. Planeje as reinicializações dos serviços e depois execute `sitepilot doctor`, `sudo sitepilot list` e `sudo sitepilot verify example.com` e confira de fora.
- **Da versão 1.3.0 à 1.4.0.** O instalador só acrescenta registros às rotas idênticas à configuração gerada anteriormente. Preserva sites, aliases, versões, token, conteúdo e alterações manuais. Atualize o navegador, confira a consistência em **Manutenção**, acesse a URL pública e consulte os registros alguns segundos depois.
- **Recuperação.** Prefira uma instância Ubuntu limpa e isolada com versão compatível. Pare os dois serviços, confira o arquivo e restaure `etc/sitepilot` e `var/lib/sitepilot` juntos de um backup confiável. Salve os dados atuais antes de sobrescrevê-los. Verifique se o token pertence a root com modo 0600 e se os diretórios dos sites pertencem a sitepilot. Inicie o Caddy e depois o painel. Confira cada site e troque o token antigo.
- **Desinstalação.** `sudo apt remove sitepilot` interrompe os sites hospedados e mantém os dados e o token. `sudo apt purge sitepilot` também remove o token, o idioma do terminal e as opções de portas. Sites e certificados ficam em `/var/lib/sitepilot`. Ao reinstalar, o programa lê as rotas mantidas. Confira quais sites devem voltar ao ar.

## Desenvolvimento e testes

O ramo principal contém o código-fonte e as capturas de tela. `packages/v1.4.1` contém os arquivos de distribuição. O serviço Go usa a biblioteca padrão e [golang.org/x/net/html](https://pkg.go.dev/golang.org/x/net/html) v0.65.0 para referências HTML locais. Recursos web e idiomas estão incorporados. Para compilar, use Go 1.26+, Python 3 e acesso à rede. O script verifica o SHA-256 do arquivo do Caddy para cada arquitetura. Esta versão usou Go 1.27.5. Os pacotes incluem licenças de terceiros.

~~~bash
go test -count=1 ./...
go vet ./...
python3 build.py
python3 -m pip install Markdown markdown-it-py beautifulsoup4
python3 guide.py
~~~

Instale as dependências Python em um ambiente virtual na máquina de desenvolvimento. `build.py` gera os dois pacotes deb. `guide.py` gera o guia, a prévia, a calculadora e as somas de verificação. Os testes de navegador esperam `python` no PATH. Defina `CHROME_PATH` para usar uma instalação existente do Chrome.

~~~bash
python tests/readme.py
python -m pip install playwright
python -m playwright install chromium
SITEPILOT_BROWSER=1 go test -count=1 -run TestBrowser -timeout 2m
python tests/offline.py
python tests/sample.py
python tests/distribution.py
~~~

**Leitor offline opcional.** Na raiz do repositório, execute `python3 -m pip install markdown-it-py beautifulsoup4` e depois `python3 docs/reader/build.py`. Abra `dist/SitePilot-README.html` no navegador para ler os dois guias em dez idiomas com as capturas incluídas. Os downloads de pacotes e links externos requerem conexão. Após configurar o navegador, teste o leitor com `python tests/readme_browser.py`.

| Código | Responsabilidade |
|---|---|
| [main.go](../../main.go), [manager.go](../../manager.go), [sites.go](../../sites.go) | API local, concorrência, estado dos sites e configuração |
| [publish.go](../../publish.go), [applications.go](../../applications.go), [verify.go](../../verify.go) | Validação de arquivos, detecção de aplicativos e verificação de sites |
| [storage.go](../../storage.go), [resources.go](../../resources.go), [capacity.go](../../capacity.go), [host_linux.go](../../host_linux.go) | Tamanho das versões, análise de recursos, capacidade, recursos do Linux e cotas |
| [page_update.go](../../page_update.go), [operations.go](../../operations.go) | Substituição de páginas, histórico, verificação da configuração e backups |
| [monitor.go](../../monitor.go), [monitor_api.go](../../monitor_api.go), [web/monitor.js](../../web/monitor.js) | Coleta, consultas autenticadas, gráficos e filtros de registros |
| [access_config.go](../../access_config.go), [traffic.go](../../traffic.go), [ledger.go](../../ledger.go), [cli_monitor.go](../../cli_monitor.go) | Registros do Caddy, contadores, reinicializações, rotação e relatórios no terminal |
| [cli.go](../../cli.go), [cli_operations.go](../../cli_operations.go), [credentials.go](../../credentials.go), [cli_language.go](../../cli_language.go) | Comandos, operações, menus, renovação de token e idiomas |
| [web](../../web), [locales](../../locales) | Painel, calculadora e dez idiomas |
| [packaging](../../packaging), [build.py](../../build.py) · [APT · 中文](../apt.md) | Unidades do systemd, instalação e compilação para duas arquiteturas |
| [Testes](../../tests), [medições](../benchmarks.md) | Instalação no Ubuntu, atualizações, navegadores, terminal, roteamento e capacidade |

**Use apenas máquinas virtuais descartáveis.** `tests/ubuntu.py` altera sites e reinicia serviços. `tests/cli_ubuntu.py` e `tests/rotate_live.py` trocam tokens. `tests/upgrade.py` instala atualizações. `tests/capacity.py` cria muitos sites. `tests/monitor_guest.py` e `tests/rotation_guest.py` geram tráfego controlado e reiniciam o painel. `tests/tunnel.py` pode publicar sites e executar verificações. Defina `SITEPILOT_DISPOSABLE=yes` apenas em um ambiente vazio e descartável. Nunca execute esses testes em produção.

O [exemplo de configuração manual](../../examples/i18n/README.pt.md) ilustra o roteamento do Caddy. Evite iniciar um segundo Caddy nas mesmas portas em um servidor SitePilot.
