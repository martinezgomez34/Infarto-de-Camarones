# Proyecto: Infarto de Camarones (Simulación Concurrente)

Este proyecto es un videojuego 2D interactivo desarrollado en **Go** con la biblioteca **EbitenEngine**. El objetivo principal es demostrar y visualizar un sistema concurrente utilizando goroutines, canales y el patrón de diseño **Fan-out / Fan-in**.

## El Juego

El jugador controla un personaje que debe recoger "camarones" (ítems).
* Aparecen múltiples camarones en pantalla (máx 10).
* Cada camarón recogido **no** suma puntos al instante. En su lugar, se envía como un "trabajo" a un pool de workers.
* Si el jugador logra "procesar" 50 camarones, el personaje "fallece" de un infarto, terminando el juego.


## Requisitos Previos

Para ejecutar este proyecto, necesitas:

1.  **Go** (versión 1.18 o superior).
2.  Las dependencias de EbitenEngine para tu sistema operativo 

## Cómo Ejecutar

1.  Clona o descarga este repositorio.
2.  Abre una terminal en el directorio del proyecto (donde están los 5 archivos `.go`).
3.  Ejecuta el siguiente comando:

    ```bash
    go run .
    ```

4.  El juego se compilará y se iniciará. También verás la salida de `log` en tu terminal, mostrando a los workers iniciando y procesando trabajos.

---

## Patrón de Concurrencia Implementado: Fan-out / Fan-in

Esta es la arquitectura central del proyecto.

1.  **Productor (El Jugador):**
    * La goroutine principal (el juego) actúa como productor.
    * Cuando el jugador colisiona con un ítem, envía un trabajo (`int`) al canal `jobs`.
    * Esto se hace con un `select` no bloqueante para no congelar el juego.

2.  **Fan-out (Distribución):**
    * Al iniciar, el programa lanza **3 goroutines worker** (`worker.go`).
    * Las 3 goroutines escuchan *simultáneamente* del **único** canal `jobs`.
    * Cuando un trabajo llega, el primer worker disponible lo toma y simula un procesamiento (`time.Sleep` de 1 segundo).

3.  **Fan-in :**
    * Una vez que un worker termina su "procesamiento", envía el resultado (`int`) al **único** canal `results`.
    * Múltiples workers están enviando sus resultados a este mismo canal.

4.  **Consumidor (El Score):**
    * La goroutine principal (el juego), al final de su bucle `Update`, revisa el canal `results` (de forma no bloqueante).
    * Si hay un resultado, lo toma, lo suma al `score` total y actualiza el HUD.

### Visualización del Patrón

El patrón se visualiza en tiempo real en el HUD (esquina superior izquierda):

* **Score:** Muestra los resultados ya **completados** (Consumidor/Fan-in).
* **Items en proceso:** Muestra cuántos trabajos están *actualmente* siendo procesados por los workers (máx. 3).
* **Trabajos en cola:** Muestra cuántos ítems ha recogido el jugador que están *esperando* en el canal `jobs` porque los 3 workers están ocupados.

### Sincronización y Cierre Limpio

Para evitar fugas de goroutines y asegurar un cierre ordenado:
* Se usa un `sync.WaitGroup` para que la función `main` espere a que todas las goroutines `worker` terminen antes de cerrar el programa.
* Se usa un `context.Context` con `cancel()` para propagar una señal de "apagado" a todos los workers cuando el usuario cierra la ventana.

## Referencias

Este proyecto hizo uso en los ejemplos y conceptos **BASICOS** de la documentación oficial de EbitenEngine.

* EbitenEngine Authors. (s.f.). *Example: Animation*. Recuperado de: `https://ebitengine.org/en/examples/animation.html`
* EbitenEngine Authors. (s.f.). *Example: Flood fill with solid colors*. Recuperado de: `https://ebitengine.org/en/examples/flood.html`