# Pokedex-Pokemon-REPL

### High-performance CLI REPL for PokeAPI with local caching and offline reads.

## Overview

- REPL-based CLI to explore PokeAPI resources (pokemon, locations, encounters).
- Deterministic HTTP caching to minimize latency and quota usage.
- Modular architecture with testable services and adapters.

## Usage

Start REPL:

```bash
go run .
```

Example Usage:

```bash
Pokedex > catch pidgey
Throwing a Pokeball at pidgey...
pidgey was caught!
You may now inspect it with the inspect command.
Pokedex > catch caterpie
Throwing a Pokeball at caterpie...
caterpie was caught!
You may now inspect it with the inspect command.
Pokedex > pokedex
Your Pokedex:
 - pidgey
 - caterpie
```

## License

MIT — see LICENSE.

Acknowledgments
Powered by PokeAPI (https://pokeapi.co/). Respect their rate limits.
