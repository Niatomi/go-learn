package main

import (
	"fmt"
	"strings"
)

type ownable interface {
	getOwner() owner
}

type gas_car struct {
	name string
	mpg  float32
	owner
}

type owner struct {
	firstName string
	lastName  string
}

func (e gas_car) getOwner() owner {
	return e.owner
}

func getOwner(e ownable) owner {
	return e.getOwner()
}

func (e owner) fullName() string {
	var stringBuilder strings.Builder
	for i := range e.firstName {
		stringBuilder.WriteByte(e.firstName[i])
	}
	stringBuilder.WriteRune(' ')
	for i := range e.lastName {
		stringBuilder.WriteByte(e.lastName[i])
	}
	return stringBuilder.String()
}

func main() {
	ownedBy := owner{"me", "also me"}
	nivaCar := gas_car{name: "Niva 4x4", mpg: 1488.8, owner: ownedBy}
	fmt.Println(nivaCar)
	fmt.Println(ownedBy.fullName())
	fmt.Println(getOwner(nivaCar))
}
