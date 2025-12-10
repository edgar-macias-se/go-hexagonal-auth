package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config estructura que guarda todas nuestras variables
type Config struct {
	Port       string `mapstructure:"PORT"`
	DBHost     string `mapstructure:"DB_HOST"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBPort     string `mapstructure:"DB_PORT"`
	JWTSecret  string `mapstructure:"JWT_SECRET"` 
  RedisHost     string `mapstructure:"REDIS_HOST"`
  RedisPort     string `mapstructure:"REDIS_PORT"`
  RedisPassword string `mapstructure:"REDIS_PASSWORD"`
  RedisDB       int    `mapstructure:"REDIS_DB"`
}

// LoadConfig lee el archivo .env y lo carga en la estructura
func LoadConfig() (*Config, error) {
	viper.AddConfigPath(".")    // Busca en la raíz
	viper.SetConfigName(".env") // Nombre del archivo
	viper.SetConfigType("env")  // Tipo de archivo

	viper.AutomaticEnv() // También lee variables del sistema (útil para Docker en producción)

	err := viper.ReadInConfig()
	if err != nil {
		// Si no encuentra el archivo .env, no pasa nada (quizás estamos en prod usando vars de sistema)
		log.Println("No .env file found, relying on system env variables")
	}

	var config Config
	err = viper.Unmarshal(&config) // Mágicamente pasa del archivo a la struct
	if err != nil {
		return nil, err
	}

	return &config, nil
}
