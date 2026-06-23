package catService

import (
	"errors"
	"fmt"
)

type Cat struct {
	Name           string
	Color          string
	Sex            string
	IsNeutered     bool
	HappinessLevel int
	IsPurring      bool
}

func Create(name string, color string, sex string) Cat {
	cat := Cat{
		Name:           name,
		Color:          color,
		Sex:            sex,
		IsNeutered:     false,
		HappinessLevel: 1,
		IsPurring:      false,
	}

	return cat
}

func UpdateName(cat *Cat, newName string) {
	cat.Name = newName
}

func Feed(cat *Cat) {
	err := UpdateHappiness(cat, "increase", 2)
	if err != nil {
		fmt.Println("Error, unable to feed cat.")
		fmt.Println(err)
	}
	fmt.Printf("%v liked really that.\n", cat.Name)
}

func Pet(cat *Cat) {
	err := UpdateHappiness(cat, "increase", 1)
	if err != nil {
		fmt.Println("Error, unable to pet cat.")
		fmt.Println(err)
	}
	fmt.Printf("%v liked that.", cat.Name)
}

func UpdateHappiness(cat *Cat, mode string, amount int) error {
	if mode != "increase" && mode != "decrease" {
		return errors.New("Mode must be either 'increase' or 'decrease'.")
	} else if mode == "increase" {
		cat.HappinessLevel += amount
		if cat.HappinessLevel >= 5 {
			updatePurring(cat, "start")
		}
		return nil
	} else {
		cat.HappinessLevel -= amount
		if cat.HappinessLevel < 5 {
			updatePurring(cat, "stop")
		}
		return nil
	}
}

func Neuter(cat *Cat) {
	if cat.IsNeutered {
		fmt.Printf("%v is already neutered!", cat.Name)
	} else {
		cat.IsNeutered = true
		cat.HappinessLevel = 0
		fmt.Printf("%v: Meeooowwww!", cat.Name)
		updatePurring(cat, "stop")
	}
}

func updatePurring(cat *Cat, mode string) {
	if cat.IsPurring && mode == "stop" {
		cat.IsPurring = false
		fmt.Printf("%v stopped purring :(", cat.Name)
	}
	if !cat.IsPurring && mode == "start" {
		cat.IsPurring = true
		fmt.Printf("%v started purring!", cat.Name)
	}
}

func Describe(cat *Cat) string {
	var pronoun string
	var haveHas string
	var purringStatus string

	switch cat.Sex {
	case "male":
		pronoun = "he"
	case "female":
		pronoun = "she"
	default:
		pronoun = "they"
	}

	if pronoun == "they" {
		haveHas = "have"
	} else {
		haveHas = "has"
	}

	if cat.IsPurring {
		purringStatus = "is purring"
	} else {
		purringStatus = "is not purring"
	}

	description := fmt.Sprintf(
		"%v is a %v cat and %v %v a happiness level of %v. ",
		cat.Name, cat.Color, pronoun, haveHas, cat.HappinessLevel,
	)
	description += fmt.Sprintf(
		"Currently, %v %v.\n", pronoun, purringStatus,
	)
	return description
}
