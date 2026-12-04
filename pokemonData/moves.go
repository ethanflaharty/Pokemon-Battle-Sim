package pokemondata

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	battledata "pokemonBattleSim/battleSystem/battleData"
)

func CalculateStatusMove(user, target *Pokemon, move Move, bs *battledata.BattleState) {
	switch move.Name {
	case "Growth":
		Growth(user, *bs)
	case "Growl":
		Growl(target)
	case "Iron Defense":
		IronDefense(user)
	case "Tail Whip":
		TailWhip(target)
	case "Amnesia":
		Amnesia(user)
	case "Agility":
		Agility(user)
	case "Scary Face":
		ScaryFace(target)
	case "Hone Claws":
		HoneClaws(user)
	case "Sand Attack":
		SandAttack(target)
	case "Double Team":
		DoubleTeam(user)
	case "Will-O-Wisp":
		WillOWisp(target, *bs)
	case "Poison Powder":
		PoisonPowder(target, *bs)
	case "Toxic":
		Toxic(target, *bs)
	case "Stun Spore":
		StunSpore(target, *bs)
	case "Sleep Powder":
		SleepPowder(target, *bs)
	case "Sunny Day":
		SunnyDay(bs)
	case "Rain Dance":
		RainDance(bs)
	case "Sandstorm":
		Sandstorm(bs)
	case "Snowscape":
		Snowscape(bs)
	case "Electric Terrain":
		ElectricTerrain(bs)
	case "Grassy Terrain":
		GrassyTerrain(bs)
	case "Misty Terrain":
		MistyTerrain(bs)
	case "Psychic Terrain":
		PsychicTerrain(bs)
	case "Protect":
		Protect(user)
	default:
		fmt.Println("specified status move not implemented yet")
	}
}

func Protect(p *Pokemon) {
	if p.ProtectedTurnCount >= 6 {
		p.Protected = false
		fmt.Println("But it failed!")
		return
	}

	threshold := int(100.0 / math.Pow(3, float64(p.ProtectedTurnCount)))
	if rand.IntN(100) < threshold {
		p.Protected = true
		return
	}

	p.Protected = false
	fmt.Println("But it failed!")
}

func PsychicTerrain(bs *battledata.BattleState) {
	switch bs.Conditions.Terrain {
	case battledata.Psych:
		fmt.Println("But it failed!")
	default:
		bs.Conditions.Terrain = battledata.Psych
		bs.Conditions.TerrainTurns = 5
		fmt.Println("The battlefield turned into Psychic Terrain!")
	}
}

func MistyTerrain(bs *battledata.BattleState) {
	switch bs.Conditions.Terrain {
	case battledata.Misty:
		fmt.Println("But it failed!")
	default:
		bs.Conditions.Terrain = battledata.Misty
		bs.Conditions.TerrainTurns = 5
		fmt.Println("Mist swirled around the battlefield!")
	}
}

func GrassyTerrain(bs *battledata.BattleState) {
	switch bs.Conditions.Terrain {
	case battledata.Grassy:
		fmt.Println("But it failed!")
	default:
		bs.Conditions.Terrain = battledata.Grassy
		bs.Conditions.TerrainTurns = 5
		fmt.Println("The battlefield turned into a grass field!")
	}
}

func ElectricTerrain(bs *battledata.BattleState) {
	switch bs.Conditions.Terrain {
	case battledata.Elec:
		fmt.Println("But it failed!")
	default:
		bs.Conditions.Terrain = battledata.Elec
		bs.Conditions.TerrainTurns = 5
		fmt.Println("An electric current ran across the battlefield!")
	}
}

func Snowscape(bs *battledata.BattleState) {
	switch bs.Conditions.Weather {
	case battledata.Snow:
		fmt.Println("But it failed!")
	case battledata.ExtremeHarshSunlight:
		fmt.Println("The Snowscape failed!")
		fmt.Println("The extremely harsh sunlight is so strong, it can't be blown away!")
	case battledata.HeavyRain:
		fmt.Println("The Snowscape failed!")
		fmt.Println("There is no relief from this heavy rain!")
	case battledata.StrongWinds:
		fmt.Println("The Snowscape failed!")
		fmt.Println("A mysterious air current is protecting Flying-type Pokémon!")
	default:
		bs.Conditions.WeatherTurns = 5
		bs.Conditions.Weather = battledata.Snow
		fmt.Println("It started to snow!")
	}
}

func Sandstorm(bs *battledata.BattleState) {
	switch bs.Conditions.Weather {
	case battledata.Sandstorm:
		fmt.Println("But it failed!")
	case battledata.ExtremeHarshSunlight:
		fmt.Println("The Sandstorm failed!")
		fmt.Println("The extremely harsh sunlight is so strong, it can't be blown away!")
	case battledata.HeavyRain:
		fmt.Println("The Sandstorm failed!")
		fmt.Println("There is no relief from this heavy rain!")
	case battledata.StrongWinds:
		fmt.Println("The Sandstrom failed!")
		fmt.Println("A mysterious air current is protecting Flying-type Pokémon!")
	default:
		bs.Conditions.WeatherTurns = 5
		bs.Conditions.Weather = battledata.Sandstorm
		fmt.Println("A sandstorm kicked up!")
	}
}

func RainDance(bs *battledata.BattleState) {
	switch bs.Conditions.Weather {
	case battledata.Rain:
		fmt.Println("But it failed!")
	case battledata.ExtremeHarshSunlight:
		fmt.Println("The Rain Dance failed!")
		fmt.Println("The extremely harsh sunlight is so strong, it can't be blown away!")
	case battledata.HeavyRain:
		fmt.Println("The Rain Dance failed!")
		fmt.Println("There is no relief from this heavy rain!")
	case battledata.StrongWinds:
		fmt.Println("The Rain Dance failed!")
		fmt.Println("A mysterious air current is protecting Flying-type Pokémon!")
	default:
		bs.Conditions.WeatherTurns = 5
		bs.Conditions.Weather = battledata.Rain
		fmt.Println("It started to rain!")
	}
}

func SunnyDay(bs *battledata.BattleState) {
	switch bs.Conditions.Weather {
	case battledata.HarshSunlight:
		fmt.Println("But it failed!")
	case battledata.ExtremeHarshSunlight:
		fmt.Println("The Sunny Day failed!")
		fmt.Println("The extremely harsh sunlight is so strong, it can't be blown away!")
	case battledata.HeavyRain:
		fmt.Println("The Sunny Day failed!")
		fmt.Println("There is no relief from this heavy rain!")
	case battledata.StrongWinds:
		fmt.Println("The Sunny Day failed!")
		fmt.Println("A mysterious air current is protecting Flying-type Pokémon!")
	default:
		bs.Conditions.WeatherTurns = 5
		bs.Conditions.Weather = battledata.HarshSunlight
		fmt.Println("The sunlight turned harsh!")
	}
}

func SleepPowder(p *Pokemon, bs battledata.BattleState) {
	if len(p.Types) == 2 {
		if p.Types[0] == Grass || p.Types[1] == Grass {
			fmt.Printf("It doesn't affect %v\n", p.Name)
			return
		}
	}
	if p.Types[0] == Grass {
		fmt.Printf("It doesn't affect %v\n", p.Name)
		return
	}

	result := p.ApplyStatus(Sleep, bs)
	if result == true {
		fmt.Printf("%v fell asleep!\n", p.Name)
	}
}

func StunSpore(p *Pokemon, bs battledata.BattleState) {
	if len(p.Types) == 2 {
		if p.Types[0] == Grass || p.Types[1] == Grass {
			fmt.Printf("It doesn't affect %v\n", p.Name)
			return
		}
	}
	if p.Types[0] == Grass {
		fmt.Printf("It doesn't affect %v\n", p.Name)
		return
	}

	result := p.ApplyStatus(Paralysis, bs)
	if result == true {
		fmt.Printf("%v is paralyzed, so it may be unable to move!\n", p.Name)
	}
}

func Toxic(p *Pokemon, bs battledata.BattleState) {
	result := p.ApplyStatus(PoisonBad, bs)
	if result == true {
		fmt.Printf("%v was badly poisoned!\n", p.Name)
	}
}

func PoisonPowder(p *Pokemon, bs battledata.BattleState) {
	result := p.ApplyStatus(PoisonReg, bs)
	if result == true {
		fmt.Printf("%v was poisoned!\n", p.Name)
	}
}

func WillOWisp(p *Pokemon, bs battledata.BattleState) {
	result := p.ApplyStatus(Burn, bs)
	if result == true {
		fmt.Printf("%v was burned!\n", p.Name)
	}
}

func DoubleTeam(p *Pokemon) {
	if p.StatStages.Evasion == 6 {
		fmt.Printf("%v Evasion won't go any higher!\n", p.Name)
		return
	} else {
		p.ChangeStatStage(Evasion, 1)
		fmt.Printf("%v Evasion rose!\n", p.Name)
		return
	}
}

func SandAttack(p *Pokemon) {
	if p.StatStages.Accuracy == -6 {
		fmt.Printf("%v Accuracy won't go any lower!\n", p.Name)
		return
	} else {
		p.ChangeStatStage(Accuracy, -1)
		fmt.Printf("%v Accuracy fell!\n", p.Name)
		return
	}
}

func HoneClaws(p *Pokemon) {
	if p.StatStages.Attack == 6 && p.StatStages.Accuracy == 6 {
		fmt.Printf("%v Attack won't go any higher!\n", p.Name)
		fmt.Printf("%v Accuracy won't go any higher!\n", p.Name)
		return
	} else if p.StatStages.Attack == 6 && p.StatStages.Accuracy != 6 {
		fmt.Printf("%v Attack won't go any higher!\n", p.Name)
		p.ChangeStatStage(Accuracy, 1)
		fmt.Printf("%v Accuracy rose!\n", p.Name)
		return
	} else if p.StatStages.Attack != 6 && p.StatStages.Accuracy == 6 {
		p.ChangeStatStage(Attack, 1)
		fmt.Printf("%v Attack rose!\n", p.Name)
		fmt.Printf("%v Accuracy won't go any higher!\n", p.Name)
		return
	} else {
		p.ChangeStatStage(Attack, 1)
		p.ChangeStatStage(Accuracy, 1)
		fmt.Printf("%v Attack rose!\n", p.Name)
		fmt.Printf("%v Accuracy rose!\n", p.Name)
		return
	}
}

func ScaryFace(p *Pokemon) {
	if p.StatStages.Speed == -6 {
		fmt.Printf("%v Speed won't go any lower!\n", p.Name)
		return
	}
	p.ChangeStatStage(Speed, -2)
	fmt.Printf("%v Speed harshly fell!\n", p.Name)
}

func Agility(p *Pokemon) {
	if p.StatStages.Speed == 6 {
		fmt.Printf("%v Speed won't go any higher!\n", p.Name)
		return
	}
	p.ChangeStatStage(Speed, 2)
	fmt.Printf("%v Speed rose sharply!\n", p.Name)
}

func Amnesia(p *Pokemon) {
	if p.StatStages.SpDefense == 6 {
		fmt.Printf("%v Special Defense won't go any higher!\n", p.Name)
		return
	}
	p.ChangeStatStage(SpDefense, 2)
	fmt.Printf("%v Special Defense rose sharply!\n", p.Name)
}

func TailWhip(p *Pokemon) {
	if p.StatStages.Defense == -6 {
		fmt.Printf("%v Defense won't go any lower!\n", p.Name)
		return
	} else {
		p.ChangeStatStage(Defense, -1)
		fmt.Printf("%v Defense fell!\n", p.Name)
		return
	}
}

func IronDefense(p *Pokemon) {
	if p.StatStages.Defense == 6 {
		fmt.Printf("%v Defense won't go any higher!\n", p.Name)
		return
	}
	p.ChangeStatStage(Defense, 2)
	fmt.Printf("%v Defense rose sharply!\n", p.Name)
}

func Growth(p *Pokemon, bs battledata.BattleState) {
	amount := 1

	switch bs.Conditions.Weather {
	case battledata.HarshSunlight, battledata.ExtremeHarshSunlight:
		amount = 2
	}

	if p.StatStages.Attack == 6 {
		fmt.Printf("%v Attack won't go any higher!\n", p.Name)
	} else {
		p.ChangeStatStage(Attack, amount)
		fmt.Printf("%v Attack rose!\n", p.Name)
	}

	if p.StatStages.SpAttack == 6 {
		fmt.Printf("%v Special Attack won't go any higher!\n", p.Name)
	} else {
		p.ChangeStatStage(SpAttack, amount)
		fmt.Printf("%v Special Attack rose!\n", p.Name)
	}
}

func Growl(p *Pokemon) {
	if p.StatStages.Attack == -6 {
		fmt.Printf("%v Attack won't go any lower!\n", p.Name)
		return
	} else {
		p.ChangeStatStage(Attack, -1)
		fmt.Printf("%v Attack fell!\n", p.Name)
		return
	}
}

func typeConversion(typeName string) (Type, error) {
	switch typeName {
	case "Normal":
		return Normal, nil
	case "Fire":
		return Fire, nil
	case "Water":
		return Water, nil
	case "Electric":
		return Electric, nil
	case "Grass":
		return Grass, nil
	case "Ice":
		return Ice, nil
	case "Fighting":
		return Fighting, nil
	case "Poison":
		return Poison, nil
	case "Ground":
		return Ground, nil
	case "Flying":
		return Flying, nil
	case "Psychic":
		return Psychic, nil
	case "Bug":
		return Bug, nil
	case "Rock":
		return Rock, nil
	case "Ghost":
		return Ghost, nil
	case "Dragon":
		return Dragon, nil
	case "Dark":
		return Dark, nil
	case "Steel":
		return Steel, nil
	case "Fairy":
		return Fairy, nil
	default:
		return Normal, fmt.Errorf("type not recognized")
	}
}

func categoryConversion(category string) (MoveCategory, error) {
	switch category {
	case "Physical":
		return Physical, nil
	case "Special":
		return Special, nil
	case "Status":
		return Status, nil
	default:
		return Status, fmt.Errorf("category not recognized")
	}
}

func GetMove(name string) (Move, error) {
	info, exists := movesData[name]
	if !exists {
		return Move{}, fmt.Errorf("move does not exist")
	}

	moveType, err := typeConversion(info.Type)
	if err != nil {
		return Move{}, err
	}
	category, err := categoryConversion(info.Category)
	if err != nil {
		return Move{}, err
	}

	pokemonMove := Move{
		Name:        name,
		Power:       info.Power,
		Type:        moveType,
		Category:    category,
		Accuracy:    info.Accuracy,
		NeverMisses: info.Accuracy == 0,
		Priority:    info.Priority,
		TotalPP:     info.PP,
		PPLeft:      info.PP,
	}

	return pokemonMove, nil
}

func LoadMoves() error {
	data, err := os.ReadFile("persistentData/moves.json")
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, &movesData)
	if err != nil {
		return err
	}

	return nil
}

type MoveCategory int

const (
	Physical MoveCategory = iota
	Special
	Status
)

var movesData map[string]moveJSON

type moveJSON struct {
	Power    int    `json:"power"`
	Type     string `json:"type"`
	Category string `json:"category"`
	Accuracy int    `json:"accuracy"`
	Priority int    `json:"priority"`
	PP       int    `json:"pp"`
}

type Move struct {
	Name     string
	Power    int
	Type     Type
	Category MoveCategory

	Accuracy    int
	NeverMisses bool
	Priority    int

	TotalPP int
	PPLeft  int
}

func (p *Pokemon) AddMove(move Move) error {
	if len(p.Moves) >= 4 {
		return fmt.Errorf("%v already has 4 moves!", p.Name)
	}

	p.Moves = append(p.Moves, move)
	return nil
}
