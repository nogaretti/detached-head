// Package save guarda o que o jogo lembra de uma partida pra outra. É pouca coisa e nunca é essencial:
// se não der pra ler ou gravar, o jogo segue como se fosse a primeira noite.
package save

import "encoding/json"

// como a última partida terminou
const (
	EndReset = "reset"  // apagou o reflexo e o loop continuou
	EndScars = "buraco" // fez merge e fechou os buracos na volta
	EndClean = "limpo"  // fez merge sem ter apagado ninguém
)

// Repo é o que ficou de um repositório.
type Repo struct {
	Loops int    `json:"loops"` // partidas que terminaram no reset
	Last  string `json:"last"`  // o último final visto
}

// Data é a memória inteira. Os repos são identificados pelo hash do primeiro commit, que não muda
// quando a pasta muda de lugar nem quando o histórico cresce.
type Data struct {
	Trained bool            `json:"trained"`
	Repos   map[string]Repo `json:"repos"`
}

// Finish anota o final de uma partida.
func (d *Data) Finish(repo, end string) {
	r := d.Repos[repo]
	r.Last = end
	if end == EndReset {
		r.Loops++
	}
	d.Repos[repo] = r
}

func Load() Data {
	b, _ := read()
	return decode(b)
}

func (d Data) Store() error {
	b, err := json.Marshal(d)
	if err != nil {
		return err
	}
	return write(b)
}

// arquivo vazio, estragado ou mexido à mão vira memória em branco, nunca erro
func decode(b []byte) Data {
	var d Data
	if json.Unmarshal(b, &d) != nil {
		d = Data{}
	}
	if d.Repos == nil {
		d.Repos = map[string]Repo{}
	}
	for k, r := range d.Repos {
		if r.Loops < 0 {
			r.Loops = 0
			d.Repos[k] = r
		}
	}
	return d
}
