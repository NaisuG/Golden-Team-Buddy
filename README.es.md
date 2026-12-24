# Golden Team Buddy

[English version](README.md)

Planificador de escritorio para composiciones de Teamfight Tactics. Eliges un punto de partida (campeones en tablero y banca) y GTB arma hasta tres composiciones hacia las que avanzar, cada una con una alternativa cercana, para estudiar opciones antes o después de una partida.

GTB no lee el cliente del juego ni la partida en curso. Solo trabaja con los campeones que ingresas y con datos estáticos del set.

## Tecnologías

- Go y [Wails v2](https://wails.io)
- JavaScript (Vite) para la interfaz
- Python (solo librería estándar) para el pipeline de datos

## Cómo funciona

El motor (`internal/engine`) parte de un equipo vacío y agrega un campeón a la vez con un **beam search**: en cada paso conserva los 10 mejores equipos parciales en vez de uno solo, así que un comienzo más lento todavía puede ganar. Los equipos se comparan criterio por criterio, y solo se pasa al siguiente si hay empate exacto:

1. **Fuerza de traits**: breakpoints que realmente se alcanzan.
2. **Tablero conservado**: campeones que ya están en el tablero y aportan a un trait activo.
3. **Sinergia**: similitud coseno promedio entre los vectores de traits de los campeones. Se construyen a mano desde la lista de traits, no son embeddings entrenados.

Solo se consideran campeones que la tienda puede ofrecer al nivel actual. La misma entrada da siempre la misma salida.

### Decisiones de diseño

| Decisión | Por qué |
| --- | --- |
| Los traits son todo o nada | En el juego, dos campeones de un trait que necesita tres no dan ningún bono. Dar puntaje parcial llevaba a tableros llenos de traits a medias. |
| Criterios en cascada, no suma ponderada | Con pesos, una sinergia alta podía compensar un trait que nunca se activó. |
| Tablero y banca son cosas distintas | Los campeones en banca no activan traits, y haber comprado uno no obliga a jugarlo. |
| Los campeones que ya tienes no se fuerzan | Compiten como cualquier otro, así que el motor puede sugerir mandar uno a la banca. |
| Todos los campeones cuentan como desbloqueados | GTB no modela el estado de la partida, y las condiciones de desbloqueo se cumplen durante ella. |
| Datos embebidos en el binario | Sin base de datos, sin conexión y sin nada que instalar. |

Los comentarios del motor entran en más detalle: "Algorithm" explica cómo funciona una técnica y por qué se usó, y "Design decision" registra una decisión sobre cómo debe comportarse la herramienta.

### Límites conocidos

- Todos los campeones se tratan como ya desbloqueados. En el Set 19, 32 de los 94 solo aparecen al cumplir una condición durante la partida, así que una sugerencia puede incluir uno que todavía no puedes comprar.
- Las dos versiones de Akali pueden sugerirse juntas, algo que el juego no permite.
- El tablero actual pesa poco frente a la fuerza de traits, así que el motor suele sugerir cambiar la mayor parte.
- El valor de un trait depende de la posición del breakpoint, no de su color.
- El nivel se toma de la cantidad de campeones en el tablero.
- En el juego, K/DA cuenta niveles de estrella. Aquí cada campeón cuenta como uno.
- En el juego, Baron Nashor ocupa dos espacios del equipo. Aquí ocupa uno.

## Estructura del proyecto

```
app.go, main.go        Entrada de Wails y bindings con el frontend
internal/catalog       Modelo de datos, carga y validación del catálogo embebido
internal/engine        Probabilidades de tienda, puntaje y búsqueda
internal/board         Tablero y banca
frontend/              Interfaz
scripts/etl/           Pipeline de datos (etl.py), datos de traits y tests
cmd/checkdata/         Ejecuta el motor desde la consola
```

## Desarrollo

```bash
wails dev      # abre la app
wails build    # compila el ejecutable
```

```bash
go test ./...
python -m unittest discover -s scripts/etl
```

Para probar el motor desde la consola, con o sin tablero inicial (keys del catálogo, ej. `DA_Sett19`):

```bash
go run ./cmd/checkdata [key ...]
```

## Datos

El catálogo de `internal/catalog/data/` se genera con:

```bash
python scripts/etl/etl.py            # set 19, última versión de Data Dragon
python scripts/etl/etl.py --offline  # lo rehace con lo que ya está en scripts/etl/raw/
```

Fuentes:

- [Data Dragon](https://developer.riotgames.com/docs/tft), oficial de Riot: campeones del set, costos, imágenes y lista de traits.
- `scripts/etl/set19.json`, mantenido en este repo: los traits de cada campeón y los breakpoints. Riot no los publica, y CommunityDragon no tiene datos desde el Set 19, cuando TFT pasó a su propio cliente. Las páginas usadas para armarlo y contrastarlo están en su campo `sources`.

El pipeline no escribe nada si las dos fuentes no cuadran (un campeón que falta o sobra, un trait que no existe, un color desconocido). Un test de Go (`TestEmbeddedCatalogIsValid`) revisa además el catálogo embebido.

Para un set nuevo, crea `scripts/etl/set<N>.json` y corre `etl.py --set <N>`. Si un parche cambia un trait, edita ese archivo y vuelve a correrlo.

## Autoría

Golden Team Buddy es mi proyecto personal: la aplicación en Go, la integración con Wails, la interfaz y el pipeline de datos.

Los algoritmos de búsqueda y puntaje se desarrollaron con ayuda de IA, bajo mis propias decisiones de diseño: las de la tabla de arriba, marcadas como "Design decision" en el código.

## Políticas de Riot

GTB se diseñó en torno a la [política de desarrolladores de TFT](https://support-developer.riotgames.com/hc/en-us/articles/22698732381587-Teamfight-Tactics):

- Está pensado para usarse fuera de la partida: no lee el cliente, la memoria del juego ni el estado de la partida, no es un overlay y no sigue a los rivales.
- Muestra varias opciones (tres composiciones y sus alternativas) en vez de dictar una sola jugada.
- No usa la API de Riot ni claves de API, no muestra win rates y no es comercial.

Pendiente antes de distribuir el ejecutable: registrar el producto en el [Developer Portal](https://developer.riotgames.com), que la política exige a todo producto que sirva a jugadores, use o no la API.

## Aviso legal

Golden Team Buddy isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are trademarks or registered trademarks of Riot Games, Inc.

Proyecto personal sin fines comerciales.
