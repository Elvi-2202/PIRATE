package pirate

import (
	"errors"
	"strings"
)

type Pirate struct {
	Name  string
	Prime string
	Img   string
}

type Saver interface {
	Save(p *Pirate) error
}

func New(name, prime, img string) (*Pirate, error) {
	if name == "" {
		return nil, errors.New("le nom ne peut pas être vide")
	}

	if strings.ToUpper(name) != name {
		return nil, errors.New("le nom du pirate doit être entièrement en majuscules")
	}

	return &Pirate{
		Name:  name,
		Prime: prime,
		Img:   img,
	}, nil
}