# Golden Team Buddy

Planificador de composiciones para Teamfight Tactics, de escritorio. Eliges un punto de partida (campeones en tablero y banca) y GTB arma hasta tres composiciones hacia las que avanzar, cada una con una posible sub-variante, para estudiar opciones antes o después de jugar.

GTB no lee el cliente ni la partida en curso: trabaja solo con los campeones que tú ingresas y con datos estáticos del set.

## Stack

- Go + [Wails v2](https://wails.io)
- JavaScript (Vite) para la interfaz
- Python (solo librería estándar) para el ETL de datos

## Cómo funciona

El motor (`internal/engine`) arma las composiciones con un beam search. Cada línea se compara en cascada:

1. Fuerza de traits: breakpoints cruzados.
2. Campeones del tablero que aportan a un trait activo (la banca no tiene preferencia, solo cuenta como gratis).
3. Sinergia promedio entre pares de campeones: similitud coseno entre vectores multi-hot de traits (vectores construidos a partir de los traits de cada campeón, no embeddings entrenados).

Solo se consideran campeones que pueden aparecer en tienda al nivel actual.

## Estructura

```
app.go, main.go        Entrada de Wails y bindings con el frontend
internal/catalog       Modelo de datos, carga y validación del catálogo embebido
internal/engine        Probabilidades, puntaje y búsqueda
internal/board         Tablero y banca
frontend/              Interfaz
scripts/etl/           Descarga, cruce y validación de datos (etl.py) y sus tests
cmd/checkdata/         Prueba rápida del motor por consola
```

## Desarrollo

```bash
wails dev
```

```bash
go test ./...
python -m unittest discover -s scripts/etl
```

```bash
wails build
```

Probar el motor por consola, con o sin tablero inicial (keys del catálogo, con la forma `TFT19_<Campeón>`):

```bash
go run ./cmd/checkdata [key ...]
```

## Próximas versiones

Puntos abiertos del motor, que se abordan en el revamp:

- Lo que ya tienes en el tablero pesa poco frente a la fuerza de traits, así que muchas veces sugiere cambiar casi todo.
- El puntaje de un trait depende de cuántos breakpoints tiene y no de su color (bronce, plata, oro, cromático).
- El nivel se calcula a partir de la cantidad de campeones en el tablero, en vez de ser un dato propio.
- Traits que cambian en cada partida usan breakpoints genéricos.

## Datos

El catálogo va embebido en el binario (`internal/catalog/data/`), así que la app no necesita conexión ni base de datos. Se genera con:

```bash
python scripts/etl/etl.py            # set 19, última versión de Data Dragon
python scripts/etl/etl.py --set 20   # al cambiar de set
python scripts/etl/etl.py --offline  # rehace la salida con lo ya descargado en scripts/etl/raw/
```

Fuentes:

- [Data Dragon](https://developer.riotgames.com/docs/tft), oficial de Riot: qué campeones salen en la tienda del set, con su nombre, costo e imagen.
- [CommunityDragon](https://www.communitydragon.org), extraída de los archivos del juego (no oficial): los traits de cada campeón y los breakpoints, que Data Dragon no publica.

El ETL cruza las dos fuentes y no escribe nada si no cuadran (un campeón de la tienda que CommunityDragon no conoce, un trait inexistente, un color de breakpoint desconocido). Al terminar imprime la tabla de breakpoints para revisarla contra el juego. Además, un test de Go (`TestEmbeddedCatalogIsValid`) valida el catálogo embebido en cada build.

## Cumplimiento con las políticas de Riot

GTB se diseñó contra la [política de desarrolladores de TFT](https://support-developer.riotgames.com/hc/en-us/articles/22698732381587-Teamfight-Tactics):

- Es un planificador de uso fuera de partida: no lee el cliente, la memoria del juego ni el estado de la partida, no es overlay y no sigue a rivales.
- Muestra varias opciones (tres composiciones y sub-variantes) en lugar de dictar una sola jugada.
- No usa la API de Riot ni claves de API, no muestra win rates y no es comercial.

Pendiente antes de distribuir el ejecutable al público: registrar el producto en el [Developer Portal](https://developer.riotgames.com), que la política exige a todo producto que sirva a jugadores, use o no la API.

## Aviso legal

Golden Team Buddy isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are trademarks or registered trademarks of Riot Games, Inc.

Proyecto personal sin fines comerciales.
