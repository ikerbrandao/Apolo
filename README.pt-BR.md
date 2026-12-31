<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/banner-dark.svg">
    <img src="assets/banner-light.svg" alt="David" width="582">
  </picture>
</p>

<p align="center">
  <b>Cole o link. A música é sua.</b><br>
  Um baixador de músicas para o terminal que dispensa manual.
</p>

<p align="center">
  <a href="https://github.com/ikerbrandao/David/actions/workflows/ci.yml"><img src="https://github.com/ikerbrandao/David/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/ikerbrandao/David/releases/latest"><img src="https://img.shields.io/github/v/release/ikerbrandao/David?color=DB8F0A&label=vers%C3%A3o" alt="Última versão"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-MIT-1F3A7A" alt="Licença MIT"></a>
</p>

<p align="center">
  <a href="README.md">English</a> &nbsp; <b>Português</b>
</p>

<p align="center">
  <img src="assets/tour.gif" alt="Digitando david, colando um link, escolhendo MP3, vendo a música baixar e abrindo as configurações com uma barra" width="860">
</p>

Os sites de download escondem o botão atrás de anúncios e redirecionamentos, e metade das vezes não tem música nenhuma no final. Por trás de quase todos está o [yt-dlp](https://github.com/yt-dlp/yt-dlp), um programa excelente com centenas de opções.

O David dá um rosto a ele. Você digita `david`, cola o link e aperta enter.

## Instalar

**Windows.** Abra o PowerShell e rode:

```powershell
irm https://raw.githubusercontent.com/ikerbrandao/David/main/install.ps1 | iex
```

Depois digite `david`, no PowerShell ou no cmd. `DAVID` e `David` também funcionam. É só isso: o instalador já traz o yt-dlp, o ffmpeg e o Deno, cerca de 150 MB, e o David abre pronto para usar. Dali em diante ele mantém os três atualizados.

**macOS e Linux.** Com o [Homebrew](https://brew.sh):

```sh
brew tap ikerbrandao/david https://github.com/ikerbrandao/David
brew install ikerbrandao/david/david
```

Ele já traz o ffmpeg, e o David baixa o resto na primeira vez que você abrir. Para atualizar, `brew upgrade david`.

<details>
<summary>Scoop, sem Homebrew e compilar do código</summary>

<br>

Com o [Scoop](https://scoop.sh) no Windows, em que `scoop update david` atualiza:

```powershell
scoop bucket add david https://github.com/ikerbrandao/David
scoop install david
```

No Linux e no macOS sem Homebrew, instale o ffmpeg pelo gerenciador de pacotes, como em `sudo apt install ffmpeg`. Depois pegue o David na [última versão](https://github.com/ikerbrandao/David/releases/latest) e coloque em uma pasta sua que esteja no PATH, como `~/.local/bin`, ou compile com [Go](https://go.dev/dl/):

```sh
go install github.com/ikerbrandao/David/cmd/david@latest
```

O Linux diferencia `DAVID` de `david`. Na primeira vez que você abre, o David cria atalhos ao lado dele mesmo, e passa a atender pelos dois e por qualquer outra mistura de maiúsculas.

</details>

<details>
<summary>Desinstalar</summary>

<br>

```powershell
Remove-Item -Recurse "$env:LOCALAPPDATA\Programs\David", "$env:LOCALAPPDATA\David", "$env:APPDATA\David"
```

Suas músicas continuam onde estão. A pasta também continua listada no seu PATH, o que não atrapalha nada.

Se você instalou com o Scoop ou o Homebrew: `scoop uninstall david` ou `brew uninstall david`.

</details>

## Usar

1. **Cole.** Uma música, um álbum ou uma playlist pública. Enter procura. Se você já copiou um link, o primeiro enter cola ele.
2. **Escolha.** Música ou vídeo, formato, qualidade e pasta, com as setas do teclado. Suas escolhas ficam lembradas.
3. **Baixe.** Músicas vão para `Músicas\David` e vídeos para `Vídeos\David`, a não ser que você escolha outras pastas. Cada playlist ganha a sua.

Não tem mais nada para aprender. As teclas que funcionam estão sempre no pé da tela, tudo também responde ao clique, e `david <link>` pula o primeiro passo.

Para o resto, digite `/` na tela inicial:

| Comando | O que faz |
|---|---|
| `/configurações` | As pastas das músicas e dos vídeos, e o idioma |
| `/ajuda` | Lista os comandos |
| `/atualizar` | Procura versão nova e mostra o que mudou, quando você quiser |

Os acentos são opcionais.

### Playlists

<img src="assets/playlist.png" alt="Uma playlist baixando, três faixas por vez" width="49%"> <img src="assets/tracks.png" alt="Escolhendo quais faixas da playlist baixar" width="49%">

São três faixas por vez, numeradas na ordem. Desmarque as que você não quer, e se alguma falhar, uma tecla tenta de novo só essas. Se o site bloquear você no meio, o David para de insistir, e a mesma tecla continua mais tarde.

**A playlist cresceu?** Cole o mesmo link. O David vê o que já está na pasta e baixa só as músicas novas, mesmo que elas tenham mudado de ordem ou que você tenha baixado as outras com uma versão antiga. As que você já tem ficam com o número delas, e as novas vêm em seguida.

## O que você recebe

| Formato | Bom para |
|---|---|
| **MP3** 320 kbps | Qualquer aparelho: som do carro, celular, TV |
| **M4A** | O som original do site, em geral sem reconverter. O mais rápido |
| **Opus** | A melhor qualidade que o YouTube oferece, em arquivo pequeno |
| **FLAC** | Edição. Não deixa o som melhor que o original |
| **MP4** vídeo | O maior tamanho disponível, ou 1080p, 720p e 480p |

As músicas vêm com título, artista e capa quadrada, então aparecem direito no seu player. As de uma playlist levam também o nome dela e o número da faixa, e assim ficam juntas e na ordem.

Sobre qualidade: o YouTube transmite som a mais ou menos 130 a 160 kbps. Um MP3 de 320 preserva o que está lá; nenhum programa consegue acrescentar o que não está.

### Letras

Ligue a **Letra** e o David salva a versão sincronizada ao lado da música, em um arquivo `.lrc` com o mesmo nome. Players como MusicBee, Poweramp e Musicolet acompanham o canto linha por linha. Elas vêm do [LRCLIB](https://lrclib.net), um acervo gratuito que tem a maioria das músicas conhecidas, mas não todas. O David só aceita a letra de uma gravação com a mesma duração da sua, para ela não sair do ritmo.

### Nomes

"Scott Joplin - Maple Leaf Rag (Official Video) [4K]" é salva como *Maple Leaf Rag*, de *Scott Joplin*. O David tira a propaganda e deixa o que importa, como "(Ao Vivo)" ou "(Remix)". Se ele errar, ou se você souber o álbum, corrija antes de baixar: escolha **Nome**, ou aperte `e` em uma faixa da playlist.

## Por que é bom de usar

- **Nenhum comando para decorar.** Uma palavra abre, e enter, esc e as setas fazem o resto.
- **Rápido.** Um único programa de 10 MB escrito em Go, na tela num piscar de olhos. A busca da música já adianta o download.
- **Pastas limpas.** Arquivo pela metade fica fora de vista e some se você cancelar no meio. Uma música nunca toma o lugar de outra que por acaso tem o mesmo nome.
- **Erros que ajudam.** "Este conteúdo é bloqueado no seu país. Procure outra versão da música.", e não quarenta linhas de Python.
- **Em casa no seu terminal.** Logo em pixel art, capa em uma moldura, progresso na barra de tarefas e cores que acompanham o fundo claro ou escuro. No console antigo, usa símbolos mais simples.
- **Sempre atual, sem insistir.** Quando sai uma versão nova, a primeira tela avisa em uma linha. Uma tecla mostra o que mudou, enter atualiza e o David reabre sozinho. "Agora não" vale por uma semana para aquela versão, e `/atualizar` traz a página de volta.
- **Português e inglês,** conforme o idioma do sistema, ou a sua escolha em `/configurações`.
- **Privado.** Sem cadastro e sem telemetria. A área de transferência só é lida para oferecer um link, e nunca sai do seu computador, assim como a lista do que você baixou, que serve para reconhecer as músicas. O login do navegador só é usado se você permitir, site por site, e uma tecla desfaz isso. Se você ligar as letras, o LRCLIB recebe o título e o artista de cada música.

## Perguntas

<details>
<summary><b>Quais sites funcionam?</b></summary>
<br>

YouTube, YouTube Music, SoundCloud, Bandcamp e [muitos outros](https://github.com/yt-dlp/yt-dlp/blob/master/supportedsites.md). Spotify, Deezer, Apple Music, Tidal e Amazon Music criptografam as músicas, então não funcionam.

</details>

<details>
<summary><b>Apareceu que o site desconfiou que eu sou um robô</b></summary>
<br>

O YouTube faz isso com redes de muito tráfego, principalmente VPNs. Desligue a VPN ou espere alguns minutos.

Se continuar, entre na sua conta do YouTube pelo Firefox. O David então oferece usar essa conta, e só faz isso no YouTube e nos links que não funcionam sem ela. Também serve para vídeos com restrição de idade e para as suas playlists privadas. Precisa ser o Firefox: no Windows, o Chrome e o Edge trancam o login para outros programas. Use com moderação, porque o YouTube pode suspender uma conta que baixa demais.

</details>

<details>
<summary><b>A capa aparece em pixels grandes</b></summary>
<br>

A logo é assim de propósito, a capa não. Seu terminal não mostra imagens. O [Windows Terminal](https://aka.ms/terminal) 1.22 ou mais novo mostra.

</details>

<details>
<summary><b>Como seleciono um texto fora da caixa?</b></summary>
<br>

Segure shift enquanto arrasta. Sem o shift, o mouse seleciona só dentro da caixa de texto, para um arrasto sem querer não pintar a tela inteira.

</details>

<details>
<summary><b>Dá para desligar as animações ou trocar o idioma?</b></summary>
<br>

O idioma fica em `/configurações`. Enquanto você não escolher um lá, o David segue o do sistema, ou a variável de ambiente `DAVID_LANG=pt` ou `DAVID_LANG=en`. Para parar as animações, defina `DAVID_STILL=1`. Com `DAVID_NO_UPDATE=1`, o David não procura versões novas no GitHub, o que ele faz ao abrir e enquanto fica aberto, mais ou menos a cada 15 minutos.

</details>

<details>
<summary><b>Eu tinha o Apolo. Para onde ele foi?</b></summary>
<br>

O David é o Apolo com outro nome, desde a versão 1.7. O Apolo se atualiza para ele como para qualquer outra versão, ou com `scoop update apolo` ou `brew upgrade`. As suas configurações e a lista do que você já baixou vêm junto, as músicas novas continuam indo para a pasta de antes, e digitar `apolo` ainda abre o programa.

Se for desinstalar, o programa pode ainda estar em `%LOCALAPPDATA%\Programs\Apolo`.

</details>

<details>
<summary><b>Onde o David guarda as coisas dele?</b></summary>
<br>

As ferramentas ficam em `%LOCALAPPDATA%\David` e as preferências em `%APPDATA%\David`. As ferramentas vêm das versões oficiais de cada projeto, e cada download é conferido com a soma SHA-256 publicada. As versões novas do yt-dlp chegam assim que saem, e o ffmpeg e o Deno são renovados uma vez por mês. O próprio David só se atualiza para versões travadas pelo GitHub, em que ninguém consegue trocar os arquivos.

</details>

## Contribuir

Relatos de erros, ideias e traduções são bem-vindos. O [CONTRIBUTING.md](CONTRIBUTING.md) explica como o código é organizado (em inglês); adicionar um idioma leva um arquivo só. Quer um lugar para começar? Estas são [boas primeiras tarefas](https://github.com/ikerbrandao/David/labels/good%20first%20issue). Perguntas vão para as [discussões](https://github.com/ikerbrandao/David/discussions).

Se o David te poupou de mais um botão falso de download, uma estrela ajuda outras pessoas a encontrá-lo.

## Uso justo

Baixe o que você tem direito de baixar: o seu próprio trabalho, música em domínio público ou com licença livre, e o que a lei do seu país e os termos do site permitirem. Artistas vivem de música, então apoie os que você ama.

## Agradecimentos

Ao [yt-dlp](https://github.com/yt-dlp/yt-dlp) e ao [FFmpeg](https://ffmpeg.org), que fazem o trabalho pesado, ao [Deno](https://deno.com) e ao [Bubble Tea](https://github.com/charmbracelet/bubbletea), pelo terminal. O David usa a [licença MIT](LICENSE).
