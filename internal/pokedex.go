package internal

type Pokemon struct {
	Name   string
	Height int
	Weight int
	Stats  map[string]int
	Types  []string
}

type Pokedex struct {
	Pokemons map[string]Pokemon
}

// you have not caught that pokemon
func NewPokeDex() Pokedex {
	return Pokedex{
		Pokemons: make(map[string]Pokemon),
	}
}

func (p *Pokedex) Add(pokemon Pokemon) {
	p.Pokemons[pokemon.Name] = pokemon
}

func (p *Pokedex) Get(name string) (Pokemon, bool) {
	pokemon, ok := p.Pokemons[name]
	return pokemon, ok
}
