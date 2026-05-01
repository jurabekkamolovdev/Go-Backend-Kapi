package regos

import (
	parser "kapilka/regos/pars_regos_response"

	"gorm.io/gorm"
)

func WorkWithREGOS(db *gorm.DB) {
	go func() {
		parser.Parser(db)
	}()
}
