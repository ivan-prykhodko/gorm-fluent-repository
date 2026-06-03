package repository

import "fmt"

type QueryNameGenerator struct {
	incrementedAssociation int
	incrementedName        int
}

func NewQueryNameGenerator() *QueryNameGenerator {
	return &QueryNameGenerator{
		incrementedAssociation: 0,
		incrementedName:        0,
	}
}

func CloneQueryNameGenerator(g *QueryNameGenerator) *QueryNameGenerator {
	return &QueryNameGenerator{
		incrementedAssociation: g.incrementedAssociation,
		incrementedName:        g.incrementedName,
	}
}

func (g QueryNameGenerator) GenerateJoinAlias(association string) string {
	g.incrementedAssociation += 1
	return fmt.Sprintf("%s_%d", association, g.incrementedAssociation)
}

func (g QueryNameGenerator) GenerateParameterName(name string) string {
	g.incrementedName += 1
	return fmt.Sprintf("%s_%d", name, g.incrementedName)
}
