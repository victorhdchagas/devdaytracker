package models

import (
	"time"
)

// Activity representa uma atividade rastreada
type Activity struct {
	ID               int
	Category         string
	SpecificActivity string
	Date             string
	Duration         int
	LastCheck        *time.Time
}

// ActivityKey representa uma chave única para uma atividade
type ActivityKey struct {
	Category         string
	SpecificActivity string
}

// String retorna a representação string da chave
func (ak ActivityKey) String() string {
	if ak.SpecificActivity != "" {
		return ak.Category + ":" + ak.SpecificActivity
	}
	return ak.Category
}

type ActivityInterval struct {
	Interval  int
	AudioFile string
}
