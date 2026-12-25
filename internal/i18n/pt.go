package i18n

import (
	"fmt"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

var portuguese = Text{
	Itself:      "Português",
	Tagline:     "Cole o link. A música é sua.",
	Placeholder: "Cole aqui o link de uma música ou playlist",
	ClipHint:    "colar o link que você copiou",

	Search:    "Procurar",
	SearchHow: "enter, e o Apolo procura a música",

	Leave:     "Sair do Apolo?",
	LeaveBusy: "O que está em andamento vai ser cancelado.",
	LeaveYes:  "Sair",
	LeaveNo:   "Ficar",

	Commands: [3]Command{
		{"/configurações", "pastas e idioma"},
		{"/ajuda", "lista os comandos"},
		{"/atualizar", "procura versão nova e mostra o que mudou"},
	},
	CommandsHere: "Comandos",
	NoCommand: Message{
		"Esse comando não existe.",
		"Digite / para ver os que existem.",
	},

	Settings: "Configurações",
	Songs:    "Pasta das músicas",
	Videos:   "Pasta dos vídeos",
	Language: "Idioma",

	Looking:      "Procurando a música",
	LookingList:  "Lendo a playlist",
	Preparing:    "Preparando o Apolo",
	PreparingWhy: "Só na primeira vez.",
	InstallLater: Message{
		"Faltou baixar uma parte do Apolo.",
		"Ele baixa o que falta quando você abrir.",
	},
	PreparingFailed: Message{
		"Não foi possível baixar as ferramentas do Apolo.",
		"Verifique sua internet e cole o link de novo.",
	},
	NoFFmpeg: func(command string) Message {
		return Message{"Falta o ffmpeg neste computador.", "Instale com: " + command}
	},
	NoLink: Message{
		"Isso não parece um link.",
		"Copie o endereço da música no navegador e cole aqui.",
	},
	ManyLinks: Message{
		"Tem mais de um link aqui.",
		"Cole um de cada vez. O link de uma playlist traz todas as músicas dela.",
	},
	Protected: func(service string) Message {
		return Message{
			"O " + service + " criptografa as músicas, então não dá para baixar de lá.",
			"Procure a mesma música no YouTube e cole o link.",
		}
	},

	AskTitle: "Esta música está dentro de uma playlist. O que você quer baixar?",
	AskSong:  "Só a música",
	AskList:  "A playlist inteira",

	Kind:    "Baixar",
	Format:  "Formato",
	Quality: "Qualidade",
	Folder:  "Pasta",
	Tracks:  "Faixas",
	Music:   "Música",
	Video:   "Vídeo",
	Best:    "Melhor",
	About: map[string]string{
		engine.MP3:  "320 kbps. Toca em qualquer aparelho.",
		engine.M4A:  "Som original e o download mais rápido.",
		engine.Opus: "A melhor qualidade em arquivo leve.",
		engine.FLAC: "Para editar. Não melhora o original.",
	},
	AboutVideo: "MP4 com imagem e som.",
	Picked:     func(n, total int) string { return fmt.Sprintf("%d de %d", n, total) },
	Hidden: func(n int) string {
		return plural(n, "faixa indisponível ficou de fora", "faixas indisponíveis ficaram de fora")
	},
	Download: func(n int, video bool) string {
		if video {
			if n == 1 {
				return "Baixar vídeo"
			}
			return fmt.Sprintf("Baixar %d vídeos", n)
		}
		if n == 1 {
			return "Baixar música"
		}
		return fmt.Sprintf("Baixar %d músicas", n)
	},
	Count:    func(n int) string { return plural(n, "faixa", "faixas") },
	Untitled: "Sem título",

	Owned: func(n, total int) string {
		switch {
		case total == 1:
			return "Já está nesta pasta"
		case n == total:
			return "Todas já estão na pasta"
		}
		return plural(n, "já está na pasta", "já estão na pasta")
	},
	Again:      "Baixar de novo",
	OpenFolder: "Abrir a pasta",

	Lyrics:      "Letra",
	No:          "Não",
	Yes:         "Sim",
	AboutLyrics: "sincronizada (lrclib.net)",
	WithLyrics: func(n, total int) string {
		switch {
		case total == 1 && n == 1:
			return "Com letra sincronizada"
		case n == 0:
			return "Letra sincronizada não encontrada"
		}
		return fmt.Sprintf("%d de %d com letra sincronizada", n, total)
	},

	Name:     "Nome",
	FixTags:  "Corrigir os dados da música",
	File:     "Arquivo",
	OnSite:   "No site",
	TagNames: [3]string{"Título", "Artista", "Álbum"},
	NoArtist: "sem artista",
	Optional: "opcional",
	FromSite: "o do site ou o da playlist",

	SaveHere:      "Salvar aqui",
	Computer:      "Onde salvar",
	NewFolder:     "Nova pasta",
	NewFolderName: "Nome da pasta",
	FolderError:   "Não foi possível abrir esta pasta.",
	Places: map[string]string{
		"now":   "Pasta atual",
		"music": "Músicas", "downloads": "Downloads", "videos": "Vídeos", "desktop": "Área de Trabalho",
	},

	Stages: map[engine.Stage]string{
		engine.Waiting:     "Na fila",
		engine.Looking:     "Conectando",
		engine.Downloading: "Baixando",
		engine.Converting:  "Convertendo",
		engine.Tagging:     "Colocando capa e título",
		engine.Reading:     "Buscando a letra",
		engine.Finished:    "Pronta",
		engine.Failed:      "Não baixou",
	},
	Of:         func(done, total string) string { return done + " de " + total },
	Left:       func(time string) string { return "falta " + time },
	DoneOf:     func(done, total int) string { return fmt.Sprintf("%d de %d prontas", done, total) },
	SureCancel: "Aperte esc de novo para cancelar o download",

	Ready: "Pronto",
	Saved: func(n int, video bool) string {
		if video {
			return plural(n, "vídeo salvo em", "vídeos salvos em")
		}
		return plural(n, "música salva em", "músicas salvas em")
	},
	NothingSaved: "Nada foi baixado",
	NotSaved:     func(n int) string { return plural(n, "não baixou", "não baixaram") },
	Reasons: map[engine.Reason]Message{
		engine.Unknown:     {"Algo deu errado com este link.", "Tente de novo. Se continuar, abra uma issue no GitHub com a mensagem abaixo."},
		engine.Offline:     {"Sem conexão com o site.", "Verifique sua internet e tente de novo."},
		engine.Robot:       {"O site desconfiou que você é um robô.", "Espere alguns minutos e desligue a VPN, se estiver usando uma."},
		engine.Private:     {"Este conteúdo é privado.", "Só o dono e quem ele convidou conseguem ver."},
		engine.AgeLimit:    {"Este vídeo tem restrição de idade.", "Procure uma versão sem restrição ou entre com a sua conta."},
		engine.Region:      {"Este conteúdo é bloqueado no seu país.", "Procure outra versão da música."},
		engine.Gone:        {"Este conteúdo não existe mais.", "Confira se o link está completo ou procure outra versão."},
		engine.Unsupported: {"O Apolo não encontrou música neste link.", "Abra a página da música e copie o link de lá."},
		engine.Live:        {"Esta transmissão está ao vivo ou ainda não começou.", "Espere ela terminar e tente de novo."},
		engine.Refused:     {"O site recusou o download.", "Espere um minuto e tente de novo."},
		engine.Disk:        {"Não foi possível gravar na pasta.", "Escolha outra pasta ou libere espaço no disco."},
		engine.Encrypted:   {"Este site criptografa as músicas.", "Procure a mesma música no YouTube e cole o link."},
		engine.NoLogin:     {"O site não reconheceu a sua conta no Firefox.", "Abra o site no Firefox, entre na sua conta e tente de novo."},
		engine.Slow:        {"O site demorou demais para responder.", "Tente de novo ou use um link com menos músicas."},
		engine.Later:       {"Ficou para depois.", "As anteriores falharam. Tente de novo em alguns minutos."},
		engine.Empty:       {"Esta playlist não tem músicas públicas.", "Confira se ela está como pública ou não listada."},
	},
	Halted: "O Apolo parou depois de várias falhas seguidas.",
	Detail: "Detalhe",
	Copy:   "copiar a mensagem",

	NewVersion:   "Atualização disponível",
	FromTo:       func(from, to string) string { return "Da " + from + " para a " + to },
	Updated:      func(version string) string { return "atualizado para " + version },
	YouHave:      func(version string) string { return "Você está na " + version },
	NewsTitle:    "Novidades",
	Updating:     "Atualizando",
	UpdatingWhy:  "O Apolo reabre sozinho.",
	UpdateFailed: Message{"Não foi possível atualizar agora.", "O Apolo continua funcionando na versão que você tem. Tente de novo mais tarde."},

	Seeking:    "Procurando versão nova",
	UpToDate:   "O Apolo está atualizado",
	ThisOne:    "O que mudou nesta versão",
	SeekFailed: Message{"Não foi possível procurar uma versão nova.", "Verifique sua internet e tente de novo em alguns minutos."},
	NotYet:     Message{"Uma versão nova está chegando.", "Os arquivos ainda estão sendo preparados. Tente de novo em alguns minutos."},
	NotLocked:  Message{"Há uma versão nova, mas ainda não é seguro instalar.", "Os arquivos dela ainda podem ser trocados. Avise em github.com/ikerbrandao/Apolo/issues"},
	NotHere:    Message{"Há uma versão nova, mas o Apolo não pode alterar a própria pasta.", "Baixe em github.com/ikerbrandao/Apolo/releases"},
	NotByMe:    Message{"O Apolo não se atualiza sozinho neste computador.", "No Scoop, use scoop update apolo. No Homebrew, use brew upgrade apolo."},

	SignIn: "Entrar com o Firefox",
	LoginWhy: func(site string) string {
		return "O Apolo pode usar a sua conta de " + site + " no Firefox, só nesse site."
	},
	LoginHint: "Dica: se você abrir a sua conta deste site no Firefox, o Apolo consegue usar ela para baixar.",

	Keys: Keys{
		Search: "procurar", Paste: "colar", Quit: "sair", Clear: "limpar", Back: "voltar", Cancel: "cancelar",
		Move: "mover", Change: "mudar", Download: "baixar", Next: "próximo", Toggle: "marcar", All: "marcar ou desmarcar todas",
		Confirm: "confirmar", Open: "abrir", Up: "voltar uma pasta", NewFolder: "nova pasta", Create: "criar",
		Save: "salvar aqui", OpenFolder: "abrir a pasta", Another: "baixar outra", Retry: "tentar de novo", Choose: "escolher", Edit: "alterar",
		SignOut: "parar de usar o Firefox", Update: "Atualizar agora", Later: "agora não",
		Fix: "corrigir", Keep: "salvar", Home: "página inicial", Commands: "comandos",
	},

	Usage: `Apolo baixa músicas e playlists a partir de um link.

  apolo           abre o Apolo
  apolo <link>    abre já com o link

  --setup         baixa agora tudo o que o Apolo usa
  --version       mostra a versão
  --help          mostra esta ajuda
`,
	NoHome: "O Apolo não sabe onde guardar os arquivos dele, porque o sistema não informa a sua pasta pessoal.\n" +
		"Defina HOME (no Windows, APPDATA e LOCALAPPDATA) e abra o Apolo de novo.\n",
}
