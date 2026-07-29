package cfg

import (
	"log"

	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
)

var environment *Environment

// Env retorna o singleton de configuração.
// Carrega .env automaticamente se existir.
func Env() *Environment {
	if environment == nil {
		_ = godotenv.Load()
		environment = new(Environment)
		if err := env.Parse(environment); err != nil {
			log.Printf("Error loading environment variables: %v\n", err)
		}
	}
	return environment
}
