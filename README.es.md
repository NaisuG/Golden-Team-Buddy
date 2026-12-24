# Golden Team Buddy

[English version](README.md)

Planificador de escritorio para composiciones de Teamfight Tactics. Eliges un punto de partida (campeones en tablero y banca) y GTB sugiere hasta tres formas de continuarlo y, si tu banca lo permite, un pivoteo, para estudiar opciones antes o después de una partida.

GTB no lee el cliente del juego ni la partida en curso. Solo trabaja con los campeones que ingresas y con datos estáticos del set.

![Un tablero de nivel 7 con sus traits, la banca, la lista de campeones y las variantes sugeridas](docs/screenshots/planner.png)

*El tablero y la banca al centro, los traits que activan a la izquierda y las variantes sugeridas a la derecha. Cada una muestra quién entra y quién sale.*

| | |
| --- | --- |
| ![La cuarta variante, un pivoteo alrededor de los campeones de la banca](docs/screenshots/pivot.png) | ![Un tablero de nivel 9, con campeones de costo 5 al 15% en la tienda](docs/screenshots/level-9.png) |
| *El pivoteo: un equipo nuevo armado alrededor de la banca, con una alternativa igual de buena.* | *Nivel 9: los campeones se agrupan por costo y muestran las probabilidades de tienda del nivel actual.* |

## Cómo ejecutarlo

Necesitas [Go](https://go.dev/dl/) 1.25 o superior, [Node.js](https://nodejs.org) 22.12 o superior, y Windows 10 u 11 con [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/), que Windows 11 ya incluye.

```bash
git clone https://github.com/NaisuG/Golden-Team-Buddy.git
cd Golden-Team-Buddy
go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0
wails dev
```

La primera vez tarda un poco más porque descarga las dependencias. Si falta algo, `wails doctor` dice qué.

Para obtener un ejecutable, usa `wails build`: queda en `build/bin/`. Wails también funciona en macOS y Linux, pero GTB solo se ha probado en Windows.

Luego haz clic en los campeones para llenar el tablero, clic derecho para mandarlos a la banca, y presiona **Generate variants**.

## Tecnologías

- Go y [Wails v2](https://wails.io)
- TypeScript (Vite, sin framework) para la interfaz
- Python (solo librería estándar) para el pipeline de datos

## Cómo funciona

El motor (`internal/engine`) sugiere dos tipos de composición:

- **Continuaciones** (hasta tres), que parten del tablero. La primera cambia como máximo un campeón, la segunda dos y la tercera tres.
- **Un pivoteo**, cuando hay al menos dos campeones en la banca. Se arma alrededor de al menos la mitad de la banca y puede soltar todo el tablero.

Cada una muestra quién sale y quién entra, con una alternativa cuando hay otra igual de buena.

Para armarlas, prueba todas las formas de elegir qué campeones se quedan y llena los espacios restantes con un **beam search**: agrega un campeón a la vez y conserva los 10 mejores equipos parciales en vez de uno solo, así que un comienzo más lento todavía puede ganar. Los equipos se comparan criterio por criterio, y solo se pasa al siguiente si hay empate exacto:

1. **Fuerza**: breakpoints que realmente se alcanzan, más el costo de los campeones, que pesa más a niveles altos.
2. **Conservados**: campeones del punto de partida que aportan a un trait activo.
3. **Sinergia**: similitud coseno promedio entre los vectores de traits de los campeones. Se construyen a mano desde la lista de traits, no son embeddings entrenados.

Solo se consideran campeones cuyo costo tiene al menos 5% de probabilidad por espacio de tienda al nivel actual, además de los que ya están en el tablero o la banca. El nivel es la cantidad de campeones en el tablero, porque el juego te obliga a llenarlo. La misma entrada da siempre la misma salida.

### Decisiones de diseño

| Decisión | Por qué |
| --- | --- |
| Los traits son todo o nada | En el juego, dos campeones de un trait que necesita tres no dan ningún bono. Dar puntaje parcial llevaba a tableros llenos de traits a medias. |
| Cambios limitados al tablero | La composición más fuerte no sirve en una partida si implica vender todo lo que tienes. |
| El pivoteo depende de la banca | Los campeones que guardas en la banca son los que permiten cambiar de dirección. |
| El costo cuenta, y más a niveles altos | Cambiar un campeón de costo 4 por uno de costo 1 al final de la partida es mal negocio, aunque complete un trait. |
| La sinergia solo desempata | Dentro de una suma ponderada podía compensar un trait que nunca se activó. |
| Tablero y banca son cosas distintas | Los campeones en banca no activan traits, y haber comprado uno no obliga a jugarlo. |
| Los campeones que ya tienes no se fuerzan | El motor puede sugerir reemplazar uno, dentro del límite de cada composición. |
| No se sugieren costos con menos de 5% en la tienda | Un plan no debería depender de una tienda con suerte. Los campeones que ya tienes siempre se consideran. |
| Todos los campeones cuentan como desbloqueados | GTB no modela el estado de la partida, y las condiciones de desbloqueo se cumplen durante ella. |
| Datos embebidos en el binario | Sin base de datos y sin nada que instalar. Solo las imágenes necesitan conexión. |

Los comentarios del motor entran en más detalle: "Algorithm" explica cómo funciona una técnica y por qué se usó, y "Design decision" registra una decisión sobre cómo debe comportarse la herramienta.

### Límites conocidos

- Todos los campeones se tratan como ya desbloqueados. En el Set 19, 32 de los 94 solo aparecen al cumplir una condición durante la partida, así que una sugerencia puede incluir uno que todavía no puedes comprar.
- Las dos versiones de Akali pueden sugerirse juntas, algo que el juego no permite.
- El peso del costo se ajustó evaluando las sugerencias como jugador, no con datos de partidas.
- Las probabilidades de tienda solo deciden qué campeones se consideran. Entre esos, no se prefiere al más probable.
- El valor de un trait depende de la posición del breakpoint, no de su color.
- En el juego, K/DA cuenta niveles de estrella. Aquí cada campeón cuenta como uno.
- En el juego, Baron Nashor ocupa dos espacios del equipo. Aquí ocupa uno.

## Estructura del proyecto

```
app.go, main.go        Entrada de Wails y bindings con el frontend
internal/catalog       Modelo de datos, carga y validación del catálogo embebido
internal/engine        Probabilidades de tienda, puntaje, búsqueda y resumen del tablero
internal/board         Tablero y banca
frontend/              Interfaz, con su propio README
docs/screenshots/      Imágenes de este README
scripts/etl/           Pipeline de datos (etl.py), datos de traits y tests
cmd/checkdata/         Ejecuta el motor desde la consola
```

## Desarrollo

```bash
go test ./...
npm --prefix frontend test
python -m unittest discover -s scripts/etl
```

Para probar el motor desde la consola, con o sin tablero inicial (keys del catálogo, ej. `DA_Sett19`):

```bash
go run ./cmd/checkdata [-bench clave,clave] [clave ...]
```

### Versiones

Por ahora no hay un ejecutable para descargar: GTB se comparte como código fuente. El pipeline para publicarlo está listo en `.github/workflows/release.yml`: al subir un tag como `v2.0.0` se ejecutan los tests, se compila el ejecutable de Windows y se agrega a una release con su SHA-256.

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
- Muestra varias opciones (varias composiciones y sus alternativas) en vez de dictar una sola jugada.
- No usa la API de Riot ni claves de API, no muestra win rates y no es comercial.

La política también pide registrar en el [Developer Portal](https://developer.riotgames.com) todo producto que sirva a jugadores, use o no la API. GTB no está registrado, así que no se distribuye un ejecutable.

## Aviso legal

Golden Team Buddy isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are trademarks or registered trademarks of Riot Games, Inc.

Proyecto personal sin fines comerciales.
