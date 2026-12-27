# Detached HEAD

Um roguelike onde a masmorra é o histórico de um repositório git.

Você aponta o jogo pra qualquer repo e ele vira um mapa: pastas viram praças, arquivos viram salas,
e dá pra entrar em cada arquivo: lá dentro, cada função do código vira uma câmara. O objetivo é descer
pelo tempo, commit por commit, até a origem do repositório no primeiro commit.

```
go run . ~/algum/repo
```

Ou joga no navegador: **https://nogaretti.github.io/detached-head/**

## A história

03:12, o pager vibra. Produção fora do ar, o histórico do repositório corrompido, commits antigos
vazando glitch. Você é o plantonista, ninguém mais atende, e você não lembra de nada da noite passada.

No reflog, as últimas entradas são de ontem de madrugada: um force push, um reset pro primeiro commit.
O nome do autor não dá pra ler.

Quem aparece pra ajudar é o **ORIG_HEAD**, um fantasminha que o git cria pra guardar onde o HEAD tava
antes de uma operação perigosa, e que pelo jeito existe faz tempo demais. Ele te guia pelo histórico até
o primeiro commit, flutuando do seu lado pelo mapa. No caminho ele vai puxando assunto
(comenta as mensagens de commit de verdade do repo, reclama do reflog), e quanto mais fundo vocês descem,
mais pesado fica o que ele deixa escapar. A história maior é contada em cutscenes (com faixa de cinema, legenda e
cartão de capítulo), algumas delas acontecendo no próprio mapa.

No fim tem um boss, com cena de entrada e fases. Quem ele é fica pra quem jogar, mas a luta termina numa
escolha, e essa escolha mais os paradoxos que você deixou no caminho dão três finais diferentes. O jogo lembra
de como a última partida terminou, e quem tá lá dentro também.

Na primeira partida dá pra fazer o **tutorial**: um repo de mentira com duas eras onde o ORIG ensina
cada coisa na hora em que ela aparece.

## Como o repo vira masmorra

| no git | no jogo |
|---|---|
| pasta | praça (roxo) ligada à pasta mãe |
| arquivo | sala, maior quanto mais linhas tem. o `>` no meio é a porta |
| função / classe / título | câmara dentro do arquivo, na ordem do código |
| commits | eras: o histórico é dividido em 8 "fotos" |
| arquivos que mais mudaram | onde o hash do commit anterior pode estar (placa amarela) |
| arquivo grande | bug mais forte (letra maiúscula), mora na maior função |
| arquivo apagado | eco perdido no reflog |

## Viagem no tempo

Pra voltar uma era (`,`) você precisa do **hash do commit anterior** `¤`. Ele fica escondido dentro
de um dos 5 arquivos (de código, de preferência) que mais mudaram entre as duas eras, que aparecem com
a placa amarela, e sempre tem um bug guardando. Avançar pro futuro (`.`) é sempre livre.

Dá pra viajar de dentro de um arquivo: você aparece na versão antiga dele, na mesma função se ela
já existia. Se o arquivo ainda nem existia, cai no reflog.

Você chega na outra era **na mesma posição**. Se aquele lugar não existia naquela época
(o arquivo ainda não tinha sido criado, por exemplo), você cai no **reflog**: uma caverna
entre os commits, cheia de ecos de arquivos apagados. Pra sair tem que achar o portal `Ω`.

## Cada era tem uma regra

As eras do meio não são iguais. O jogo olha o commit de verdade (a mensagem, a hora, os arquivos que ele mexeu
e o tamanho da mudança) e tira dali uma regra, que aparece no letreiro da chegada e na pausa:

| commit | o que muda |
|---|---|
| de correção | bugs mais fracos, mas cada um vem com uma regressão junto |
| em duas frentes | o hash tá em dois arquivos: num tem cofre, no outro tem luta |
| gigante | mais suspeitos, todos com hotfix, e bug que dá mais xp |
| de documentação | só dois suspeitos, nenhum warning |
| pequeno | um suspeito só, com um bug teimoso |
| de madrugada | escuro: você enxerga pouco, e os bugs também |
| de novidade | bugs recém-nascidos: pouca vida, mordida forte |
| de teste | cofre de testes, e as lutas começam com 4 de foco |

## Cofres

Em boa parte das eras o hash não fica largado no chão: fica trancado num cofre (a porta de metal com `#`)
dentro do arquivo, e o cofre só abre resolvendo um puzzle. São dois tipos, alternando conforme a era:

- **merge conflict**: empurrar os blocos de conflito (`<<<` `===` `>>>`) até os marcadores, estilo sokoban.
  São 7 desenhados à mão (e espelhados), e quanto mais fundo no passado, mais difíceis
- **testes quebrados**: uma grade de testes vermelhos e verdes. Consertar um teste inverte os vizinhos
  em cruz (teste frágil é assim), e o portão abre quando tudo fica verde. Pisando num teste, um contorno
  mostra quem vai inverter, e se você se enrolar o ORIG marca um teste da solução

`backspace` desfaz e `r` recomeça. Todo puzzle é testado por um resolvedor (BFS) que joga a solução
pelos comandos de verdade, então não tem cofre impossível.

## Batalha

Esbarrar num bug abre a batalha por turnos. A intenção dele aparece antes da sua vez
(atacar, ataque forte, se replicar...), e você escolhe:

| ação | foco | |
|---|---|---|
| depurar | - | ataque normal |
| git blame | +1 | dá foco, e o próximo depurar é crítico |
| git revert | 1 | desfaz o que o bug fizer nesse turno. se era um golpe especial, devolve 2 de foco |
| --force | 1 | dano enorme, mas te machuca |
| git stash | 3 | guarda o bug sem matar, só com ele na metade da vida ou menos |
| git merge | - | só no boss, quando ele tá fraco |

O foco é da luta: toda luta começa com 2, e ele não volta andando no mapa. No passado, o depurar deixa
o bug por um fio antes de matar, pra você escolher entre apagar e guardar. O `--force` não pergunta.

Cada bug mostra uma linha de código de verdade da função onde ele mora. Quanto mais antiga a era,
mais teimoso o bug (bug legado é mais difícil de matar, todo mundo sabe).

Corrigir bug dá experiência e promove: estagiário, júnior, pleno, sênior, staff. Cada nível dá mais vida
e ataque.

Corrigir (matar) um bug no passado faz ele sumir daquela era em diante, mas cria um **paradoxo**.
Cada paradoxo vira um glitch `Ж` nas eras do futuro, e o chão dessas eras começa a corromper.
O `git stash` é o jeito de passar sem mudar a história, mas não dá experiência.

## Café

Descansar custa. `z` toma um café e cura metade da vida, mas você começa com 2 canecas, guarda no máximo 3, e só
ganha outra chegando numa era nova. Sem café dá pra cochilar: cura um quarto, e um glitch te acha dormindo.
Andando a vida volta sozinha só até a metade.

## A subida

Achar a origem não é o fim: o HEAD ainda tá solto, e você sobe de volta com `.`, era por era. Cada bug que você
apagou do passado deixou um **buraco** uma era acima, e a era só libera a subida com o buraco fechado. Quem poupou
todo mundo não abre nenhum. Os bugs guardados vêm junto: na subida o `git stash` vira `stash pop`, que solta um deles
pra lutar do seu lado. Se você cair, o ORIG te puxa pro começo da era em vez de perder a partida.

O merge também cobra: em até 3 eras as duas histórias não batem e aparece um **conflito**. Ele alterna de lado: no
seu, a luta é normal; no dele, o golpe comum pega só a metade e a pancada vem forte, então é hora de `git revert` ou
`stash pop`. Cada conflito resolvido abre uma lembrança em duas versões, e você escolhe qual fica no histórico.

## Controles

| tecla | ação |
|---|---|
| setas / wasd / hjkl | andar (yubn nas diagonais) |
| esbarrar num bug | batalha (no menu: setas + enter, ou os números) |
| enter | entrar / sair do arquivo pela escada |
| t | anda sozinho até o objetivo (para se aparecer bug) |
| z | toma um café: cura metade da vida |
| espaço | esperar um turno |
| `,` `.` | passado / futuro |
| backspace / r | desfaz / recomeça o puzzle do cofre |
| m | minimapa |
| `-` `=` | zoom |
| esc | pausa |

## Rodando

Precisa de Go 1.27+. No Linux o Ebitengine precisa dos headers de X11/GL (no Arch já vem com `libx11`, `libxrandr`, `libxcursor`, `libxinerama`, `libxi`, `mesa`).

```
go run .                     # o próprio repo do jogo como masmorra
go run . -eras 4 ~/repo      # menos eras
go run ./cmd/eras ~/repo     # mostra como o histórico foi dividido
go run ./cmd/mapa ~/repo     # imprime o mapa do HEAD em ascii
go run ./cmd/mapa -arquivo main.go ~/repo   # o interior de um arquivo
go test ./...
```

### Onde fica a memória

O jogo guarda se você já fez o treino e, pra cada repo, quantas partidas acabaram no loop e qual foi o último final.
Os repos são identificados pelo hash do primeiro commit, e nada sai da sua máquina. No desktop é o
`detached-head/memoria.json` da pasta de configuração do usuário (`~/.config` no Linux), e no navegador é o
`localStorage`. Apagar isso é começar da primeira noite.

## Versão do navegador

O navegador não tem como ler um repo do disco, então o `cmd/pack` empacota as eras e o conteúdo
dos arquivos num `.pack` (gob + gzip, uns 150 KB pro próprio jogo). A versão web é o mesmo código
compilado pra WebAssembly, que baixa o pacote com o `fetch()` do navegador.

```
go run ./cmd/pack -o meu.pack ~/repo     # empacota um repo
go run . -pack meu.pack                  # joga o pacote no desktop
scripts/build-web.sh ~/outro/repo        # monta o site em dist/
```

A cada push na `main`, um GitHub Action roda os testes, monta o site e publica no GitHub Pages.

## Arte

Toda a arte é desenhada pixel a pixel no próprio código, em `internal/art`: cada sprite 16x16 é uma
lista de strings, uma letra por pixel, numa paleta própria. O teste do pacote garante que todo
desenho tem o tamanho certo e só usa cores da paleta.

- você é um dev de capuz; os bugs são besouros com a cor da linguagem do arquivo (com chifres se o
  arquivo for grande); o warning é um cone, o glitch é um Ж que se desmancha, o reflexo é você em vermelho
- o dev tem três vistas (frente, costas e lado) com passo, e desliza de um tile pro outro levantando poeira
- as paredes são em 3/4: o topo é liso e a face virada pro chão tem "linhas de código" de tracinhos coloridos
  com indentação, às vezes com um monitor piscando. O chão ganha a cor da linguagem do arquivo e umas coisas
  largadas (papel, cabo, caneca, disquete), e fica mais rachado nas eras antigas
- as câmaras grandes têm pilares, que viram racks de servidor com led piscando
- o logo da tela de título usa uma fonte em blocos 5x7 própria, e o fundo é um gráfico de commits animado
- o texto usa a [bitmapfont](https://github.com/hajimehoshi/bitmapfont) (Apache 2.0)

## Por dentro

- **Posição estável entre eras.** Antes de montar qualquer era, o gerador junta todos os arquivos que já existiram
  no histórico e dá a cada um um slot fixo usando o hash FNV do caminho. Cada era só acende as salas que existiam
  naquele commit, então um arquivo está sempre no mesmo lugar e a viagem no tempo faz sentido.
  A sala cresce em volta de um centro fixo, então mesmo mudando de tamanho entre eras ela não sai do lugar
  (tem um teste só pra isso, que pegou esse bug).
- **Leitura do histórico** com [go-git](https://github.com/go-git/go-git), seguindo só o primeiro pai de cada commit
  pra ter uma linha do tempo reta. As linhas são contadas uma vez por blob, já que arquivo que não mudou tem o mesmo hash
  em todos os commits. O repo do flutter (89 mil commits) carrega em ~15s, repos normais em menos de 1s.
- **Interior dos arquivos** gerado a partir do código de verdade daquela era: regex por linguagem
  (Go, Python, JS/TS, C/C++, Rust, Shell, Lua, QML, Markdown) acha as funções e seções,
  e quando tem função demais junta sempre o par de vizinhas menor, pra função grande ficar com nome próprio.
- **Reflog** gerado com autômato celular, com flood fill pra descartar as partes desconectadas
  e um túnel garantindo que o portal sempre é alcançável.
- **Som todo sintetizado no código** (onda quadrada, triangular, ruído e um bumbo de seno), sem nenhum arquivo
  de áudio: os efeitos e a trilha, que tem três músicas em loop (exploração, boss e cinema) trocando com fade.
- **Escala pela janela.** A fonte e o zoom saem do tamanho da janela em pixels de verdade, então cabe mais ou menos
  o mesmo tanto de coisa num notebook, num monitor 4k ou numa aba pequena do navegador.
- **Lógica separada da renderização.** `world`, `dungeon` e `run` são Go puro e testável;
  só o pacote `game` conhece o [Ebitengine](https://ebitengine.org).

```
internal/
  history/   le o repo e divide em eras
  pack/      empacota as eras pro navegador
  art/       paleta, sprites e tiles desenhados no código
  puzzle/    os cofres e o resolvedor deles
  tutorial/  o repo de mentira do treino
  dungeon/   gera as masmorras e o reflog
  world/     mapa e movimento
  grid/      navegação dos menus em tabela
  run/       estado da partida: viagem no tempo, combate, paradoxos
  save/      o que o jogo lembra entre partidas
  game/      janela, input e desenho
```

## Ideias pra depois

- mais comandos git na batalha (`cherry-pick`)
- um terceiro cofre: `git bisect`, achar o commit ruim com poucas tentativas
- NPCs dos contribuidores falando com as mensagens de commit
