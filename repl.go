package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Markbu8/pokedexcli/internal/pokecache"
)

type config struct {
	Previous      string
	Next          string
	cache         *pokecache.Cache
	caughtPokemon map[string]Pokemon
}
type NamedAPIResourceList struct {
	Count    int                `json:"count"`
	Next     string             `json:"next"`
	Previous string             `json:"previous"`
	Results  []NamedAPIResource `json:"results"`
}
type NamedAPIResource struct {
	Name string
	URL  string
}
type GenerationGameIndex struct {
	Game_index int
	Generation NamedAPIResource
}
type EncounterMethodRate struct {
	Encounter_method NamedAPIResource
	Version_details  []EncounterVersionDetails
}
type EncounterVersionDetails struct {
	Rate    int
	Version NamedAPIResource
}
type PokemonEncounter struct {
	Pokemon         NamedAPIResource
	Version_details []VersionEncounterDetail
}
type VersionEncounterDetail struct {
	Version           NamedAPIResource
	Max_chance        int
	Encounter_details []Encounter
}
type Encounter struct {
	Min_level        int
	Max_level        int
	Condition_values []NamedAPIResource
	Chance           int
	Method           NamedAPIResource
}
type Location struct {
	Id                     int
	Name                   string
	Region                 NamedAPIResource
	Names                  []string
	Encounter_method_rates []GenerationGameIndex
	Areas                  []NamedAPIResource
}
type LocationArea struct {
	Id                     int
	Name                   string
	Game_index             int
	Encounter_method_rates []EncounterMethodRate
	Location               NamedAPIResource
	Names                  []string
	Pokemon_encounters     []PokemonEncounter
}
type cliCommand struct {
	Name        string
	Description string
	Callback    func(*config, []string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			Name:        "exit",
			Description: "Exit the Pokedex",
			Callback:    commandExit,
		},
		"help": {
			Name:        "help",
			Description: "Show list of commands",
			Callback:    commandHelp,
		},
		"map": {
			Name:        "map",
			Description: "displays the names of 20 location areas",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "displays the names of previous 20 location areas",
			Callback:    commandMapB,
		},
		"explore": {
			Name:        "explore",
			Description: "list of all the Pokémon located there",
			Callback:    commandExploreLocation,
		},
		"catch": {
			Name:        "catch",
			Description: "Attempt to catch a Pokémon",
			Callback:    commandcatchPokemon,
		},
		"inspect": {
			Name:        "inspect",
			Description: "Inspect a caught Pokémon",
			Callback:    commandInspectPokemon,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "see all the Pokémon you've caught",
			Callback:    commandpokedex,
		},
	}
}

func commandExit(cfg *config, strs []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, strs []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, cmd := range getCommands() {
		fmt.Printf("  %s: %s\n", cmd.Name, cmd.Description)
	}
	return nil
}

func commandMap(cfg *config, strs []string) error {
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.Next != "" {
		url = cfg.Next
	}
	return fetchLocationAreas(cfg, url)
}
func commandMapB(cfg *config, strs []string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	return fetchLocationAreas(cfg, cfg.Previous)
}

func getcache(cfg *config, url string) ([]byte, error) {
	body, exists := cfg.cache.Get(url)
	if !exists {
		res, err := http.Get(url)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			return nil, err
		}
		cfg.cache.Add(url, data)
		body = data
	}
	return body, nil
}

func fetchLocationAreas(cfg *config, url string) error {
	body, err := getcache(cfg, url)
	if err != nil {
		return err
	}
	page := NamedAPIResourceList{}
	if err := json.Unmarshal(body, &page); err != nil {
		return err
	}
	cfg.Previous = page.Previous
	cfg.Next = page.Next
	for _, area := range page.Results {
		fmt.Println(area.Name)
	}
	return nil
}

type Encounters struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

func commandExploreLocation(cfg *config, strs []string) error {
	if len(strs) == 0 {
		return errors.New("you must provide a location area name")
	}
	name := strs[0]
	url := "https://pokeapi.co/api/v2/location-area/" + name
	body, err := getcache(cfg, url)
	if err != nil {
		return err
	}
	encounters := Encounters{}
	if err := json.Unmarshal(body, &encounters); err != nil {
		return err
	}
	fmt.Println(name)
	if len(encounters.PokemonEncounters) == 0 {
		fmt.Println("No Pokémon found in this area.")
	} else {
		fmt.Printf("Found %d Pokémon in this area:\n", len(encounters.PokemonEncounters))
		for _, area := range encounters.PokemonEncounters {
			fmt.Println(area.Pokemon.Name)
		}
	}
	return nil
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"forms"`
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"game_indices"`
	HeldItems []struct {
		Item struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"item"`
		VersionDetails []struct {
			Rarity  int `json:"rarity"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"held_items"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves                  []struct {
		Move struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt int `json:"level_learned_at"`
			VersionGroup   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version_group"`
			MoveLearnMethod struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"move_learn_method"`
			Order int `json:"order"`
		} `json:"version_group_details"`
	} `json:"moves"`
	Species struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`
	Cries struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

type PokemonSpecies struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	Order                int    `json:"order"`
	GenderRate           int    `json:"gender_rate"`
	CaptureRate          int    `json:"capture_rate"`
	BaseHappiness        int    `json:"base_happiness"`
	IsBaby               bool   `json:"is_baby"`
	IsLegendary          bool   `json:"is_legendary"`
	IsMythical           bool   `json:"is_mythical"`
	HatchCounter         int    `json:"hatch_counter"`
	HasGenderDifferences bool   `json:"has_gender_differences"`
	FormsSwitchable      bool   `json:"forms_switchable"`
	GrowthRate           struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"growth_rate"`
	PokedexNumbers []struct {
		EntryNumber int `json:"entry_number"`
		Pokedex     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokedex"`
	} `json:"pokedex_numbers"`
	EggGroups []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"egg_groups"`
	Color struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"color"`
	Shape struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"shape"`
	EvolvesFromSpecies struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"evolves_from_species"`
	EvolutionChain struct {
		URL string `json:"url"`
	} `json:"evolution_chain"`
	Habitat    interface{} `json:"habitat"`
	Generation struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"generation"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	FlavorTextEntries []struct {
		FlavorText string `json:"flavor_text"`
		Language   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Version struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"flavor_text_entries"`
	FormDescriptions []struct {
		Description string `json:"description"`
		Language    struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"form_descriptions"`
	Genera []struct {
		Genus    string `json:"genus"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"genera"`
	Varieties []struct {
		IsDefault bool `json:"is_default"`
		Pokemon   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"varieties"`
}

func commandcatchPokemon(cfg *config, strs []string) error {
	if len(strs) == 0 {
		return errors.New("you must provide a Pokémon name")
	}
	name := strs[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	body, err := getcache(cfg, url)
	if err != nil {
		return err
	}
	pokemon := Pokemon{}
	if err := json.Unmarshal(body, &pokemon); err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	if pokemon.BaseExperience < rand.Intn(350) {
		fmt.Printf("%s was caught!\n", name)
		cfg.caughtPokemon[name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
	return nil
}

func commandInspectPokemon(cfg *config, strs []string) error {
	if len(strs) == 0 {
		return errors.New("you must provide a Pokémon name")
	}
	name := strs[0]
	pokemon, exists := cfg.caughtPokemon[name]
	if !exists {
		return fmt.Errorf("you haven't caught %s yet", name)
	}
	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\n", pokemon.Name, pokemon.Height, pokemon.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
	return nil
}

func commandpokedex(cfg *config, strs []string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("You haven't caught any Pokémon yet!")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for name := range cfg.caughtPokemon {
		fmt.Printf("  - %s\n", name)
	}
	return nil
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(strings.TrimSpace(text)))
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := config{}
	cfg.cache = pokecache.NewCache(5 * time.Minute)
	cfg.caughtPokemon = make(map[string]Pokemon)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		input := cleanInput(scanner.Text())
		if len(input) > 0 {
			if cmd, exists := getCommands()[input[0]]; exists {
				if err := cmd.Callback(&cfg, input[1:]); err != nil {
					fmt.Printf("Error executing command: %v\n", err)
				}
			} else {
				fmt.Printf("Unknown command: %s\n", input[0])
			}
		} else {
			fmt.Println("Please enter a command.")
		}
	}
}
