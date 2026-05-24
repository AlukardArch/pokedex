package main

import (
	"time"

	"github.com/AlukardArch/pokedexcli/internal/pokecache"
)

func main() {
	cfg := &config{
		cache:   pokecache.NewCache(5 * time.Second),
		pokedex: make(map[string]Pokemon),
	}
	startRepl(cfg)
}
