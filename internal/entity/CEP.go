package entity

import "errors"

type CEP string

func NewCEP(cep string) (CEP, error) {
	if !isValidCEP(cep) {
		return CEP("00000000"), errors.New("invalid zipcode")
	}
	return CEP(cep), nil
}

func isValidCEP(cep string) bool {
	if len(cep) != 8 {
		return false
	}

	for _, ch := range cep {
		if ch < '0' || ch > '9' {
			return false
		}
	}

	return true
}
