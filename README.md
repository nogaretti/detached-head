# Detached HEAD

Um roguelike onde a masmorra é o histórico de um repositório git.

Você aponta o jogo pra qualquer repo e ele vira um mapa: pastas viram praças, arquivos viram salas,
e cada arquivo pode ter um bug morando nele. O objetivo é descer pelo tempo, commit por commit,
até a origem do repositório no primeiro commit.

```
go run . ~/algum/repo
```

## Como o repo vira masmorra

| no git | no jogo |
|---|---|
| pasta | praça (roxo) ligada à pasta mãe |
| arquivo | sala, maior quanto mais linhas tem |
| commits | eras: o histórico é dividido em 8 "fotos" |
| arquivo grande | bug mais forte (letra maiúscula) |
| arquivo apagado | eco perdido no reflog |

## Viagem no tempo

`,` volta uma era, `.` avança. Cada viagem gasta uma carga de tempo, que recarrega andando.

Você chega na outra era **na mesma posição**. Se aquele lugar não existia naquela época
(o arquivo ainda não tinha sido criado, por exemplo), você cai no **reflog**: uma caverna
entre os commits, cheia de ecos de arquivos apagados. Pra sair tem que achar o portal `Ω`.

Matar um bug no passado faz ele sumir daquela era em diante, mas cria um **paradoxo**.
Cada paradoxo vira um glitch `Ж` nas eras do futuro, e o chão dessas eras começa a corromper.

## Controles

| tecla | ação |
|---|---|
| setas / wasd / hjkl | andar (yubn nas diagonais) |
| esbarrar num monstro | atacar |
| espaço | esperar um turno |
| `,` `.` | passado / futuro |
| r | recomeçar (depois de morrer) |
| q / esc | sair |

## Rodando

Precisa de Go 1.27+. No Linux o Ebitengine precisa dos headers de X11/GL (no Arch já vem com `libx11`, `libxrandr`, `libxcursor`, `libxinerama`, `libxi`, `mesa`).

```
go run .                     # o próprio repo do jogo como masmorra
go run . -eras 4 ~/repo      # menos eras
go run ./cmd/eras ~/repo     # mostra como o histórico foi dividido
go run ./cmd/mapa ~/repo     # imprime o mapa do HEAD em ascii
go test ./...
```

## Por dentro

- **Posição estável entre eras.** Antes de montar qualquer era, o gerador junta todos os arquivos que já existiram
  no histórico e dá a cada um um slot fixo usando o hash FNV do caminho. Cada era só acende as salas que existiam
  naquele commit, então um arquivo está sempre no mesmo lugar e a viagem no tempo faz sentido.
  A sala cresce em volta de um centro fixo, então mesmo mudando de tamanho entre eras ela não sai do lugar
  (tem um teste só pra isso, que pegou esse bug).
- **Leitura do histórico** com [go-git](https://github.com/go-git/go-git), seguindo só o primeiro pai de cada commit
  pra ter uma linha do tempo reta. As linhas são contadas uma vez por blob, já que arquivo que não mudou tem o mesmo hash
  em todos os commits. O repo do flutter (89 mil commits) carrega em ~15s, repos normais em menos de 1s.
- **Reflog** gerado com autômato celular, com flood fill pra descartar as partes desconectadas
  e um túnel garantindo que o portal sempre é alcançável.
- **Lógica separada da renderização.** `world`, `dungeon` e `run` são Go puro e testável;
  só o pacote `game` conhece o [Ebitengine](https://ebitengine.org).

```
internal/
  history/   le o repo e divide em eras
  dungeon/   gera as masmorras e o reflog
  world/     mapa e movimento
  run/       estado da partida: viagem no tempo, combate, paradoxos
  game/      janela, input e desenho
```

## Ideias pra depois

- itens com comandos git (`stash`, `revert`, `cherry-pick`, `--force`)
- bioma por linguagem
- NPCs dos contribuidores falando com as mensagens de commit
- versão web (WebAssembly)
