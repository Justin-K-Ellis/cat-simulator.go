package catService

import "fmt"

type Cat struct {
	Name string
	Color string 
	Sex string 
	IsNeutered bool
	HappinessLevel int
	IsPurring bool
}

func Create(name string, color string, sex string) Cat {
	cat := Cat {
		Name: name,
		Color: color,
		Sex: sex,
		IsNeutered: false,
		HappinessLevel: 1,
		IsPurring: false,
	}

	return cat
}

func UpdateName(cat *Cat, newName string) {
	cat.Name = newName
}

func Describe(cat *Cat) string {
	description := fmt.Sprintf("%v is a %v cat and has a happiness level of %v.", cat.Name, cat.Color, cat.HappinessLevel)
	return description
}