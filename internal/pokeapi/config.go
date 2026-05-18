package pokeapi

import (
	"time"

	"github.com/raiylen/pokedex/internal/pokecache"
)

type Config struct {
	cache		pokecache.Cache
}

func NewConfig(cacheInterval time.Duration) Config {
	return Config {
		cache: pokecache.NewCache(cacheInterval),
	}
}

