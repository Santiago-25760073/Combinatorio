// Nombre: Santiago Arturo Vargas Lopez, N.Control:25760073
package main

import (
	"fmt"
	"sort"
	// TODO: agrega los imports que necesites
)

// Producto representa un artículo del catálogo de la cafetería.
type Producto struct {
	Nombre      string
	Precio      float64
	Categoria   string
	Descripcion string
}

// catalogo contiene todos los productos disponibles.
// No modifiques esta variable.
var catalogo = []Producto{
	{Nombre: "Agua mineral", Precio: 20.00, Categoria: "Bebida", Descripcion: "Botella 600ml sin gas"},
	{Nombre: "Té verde", Precio: 30.00, Categoria: "Bebida", Descripcion: "Infusión caliente"},
	{Nombre: "Café Americano", Precio: 35.00, Categoria: "Bebida", Descripcion: "Café negro doble shot"},
	{Nombre: "Jugo de naranja", Precio: 45.00, Categoria: "Bebida", Descripcion: "Natural exprimido 355ml"},
	{Nombre: "Pastel de chocolate", Precio: 55.00, Categoria: "Postre", Descripcion: "Rebanada individual 120g"},
	{Nombre: "Burrito de res", Precio: 75.00, Categoria: "Comida", Descripcion: "Tortilla, carne, frijoles"},
	{Nombre: "Sandwich de pollo", Precio: 85.00, Categoria: "Comida", Descripcion: "Pan integral, pollo, verduras"},
	{Nombre: "Ensalada César", Precio: 95.00, Categoria: "Comida", Descripcion: "Lechuga romana, crutones"},
	{Nombre: "Pizza personal", Precio: 110.00, Categoria: "Comida", Descripcion: "4 rebanadas, queso y jitomate"},
	{Nombre: "Combo del día", Precio: 130.00, Categoria: "Combo", Descripcion: "Plato fuerte + bebida + postre"},
}

// encontrarCombinaciones recibe el catálogo y un presupuesto y
// devuelve todas las combinaciones de productos distintos que
// se pueden comprar sin exceder ese monto.
// Cada producto puede aparecer solo una vez por combinación.
func encontrarCombinaciones(productos []Producto, presupuesto float64) [][]Producto {
	var resultado [][]Producto
	// TODO: implementa el algoritmo aquí.
	// Sugerencia: usa backtracking o itera con dos ciclos anidados.
	// Recuerda que para evitar combinaciones duplicadas el índice
	// de inicio en cada nivel de recursión debe avanzar.
	var backtrack func(inicio int, actual []Producto, gastoActual float64)
	backtrack = func(inicio int, actual []Producto, gastoActual float64) {
		// si tenemos al menos un producto, guardamos la combianacion actual
		if len(actual) > 0 {
			copia := make([]Producto, len(actual))
			copy(copia, actual)
			resultado = append(resultado, copia)
		}
		// Interamos desde 'inicio' para no reutilizar productos anteriores
		for i := inicio; i < len(productos); i++ {
			p := productos[i]
			// Solo seguimos si el producto cabe en el presupuesto restante
			if gastoActual+p.Precio <= presupuesto {
				backtrack(i+1, append(actual, p), gastoActual+p.Precio)
			}
		}
	}
	backtrack(0, []Producto{}, 0)
	return resultado
}

func totalCombinacion(combo []Producto) float64 {
	total := 0.0
	for _, p := range combo {
		total += p.Precio
	}
	return total
}

// imprimirResultados muestra en consola el resumen de combinaciones.
func imprimirResultados(combis [][]Producto, presupuesto float64) {
	// TODO: implementa la presentación de resultados.
	// Debe mostrar:
	//   - Total de combinaciones encontradas
	//   - Agrupación por cantidad de productos
	//   - Detalle de cada combinación con total y cambio
	//   - La combinación de mayor valor
	fmt.Printf("\nPresupuesto: $%.2f\n", presupuesto)
	fmt.Printf("Total de combinaciones: %d\n", len(combis))

	if len(combis) == 0 {
		fmt.Println("\nNo se encontraron combinaciones con ese presupuesto.")
		return

	}
	// Agrupar por cantidad de producto
	grupos := make(map[int][]int)
	for i, combo := range combis {
		grupos[len(combo)] = append(grupos[len(combo)], i)
	}

	cantidades := make([]int, 0, len(grupos))
	for k := range grupos {
		cantidades = append(cantidades, k)
	}
	sort.Ints(cantidades)

	fmt.Println("\nPor cantidad de productos:")
	for _, n := range cantidades {
		etiqueta := "producto"
		if n > 1 {
			etiqueta = "productos"
		}
		fmt.Printf(" %d %s: %d combinacion(es)\n", n, etiqueta, len(grupos[n]))
	}

	for i, combo := range combis {
		total := totalCombinacion(combo)
		cambio := presupuesto - total
		etiqueta := "producto"
		if len(combo) > 1 {
			etiqueta = "productos"
		}
		fmt.Printf("[%d] %d %s — Total: $%.2f — Cambio: $%.2f\n",
			i+1, len(combo), etiqueta, total, cambio)
		for _, p := range combo { // ← range sobre combo, no cambio
			fmt.Printf("     • %-22s $%.2f\n", p.Nombre, p.Precio)
		}

	}

	// Mejor combinaciones (mayor gasto)
	mejorIdx := 0
	mejorTotal := totalCombinacion(combis[0])
	for i, combo := range combis {
		if t := totalCombinacion(combo); t > mejorTotal {
			mejorTotal = t
			mejorIdx = i
		}
	}

	mejor := combis[mejorIdx]
	fmt.Println("\nMejor combinacion (mayor gasto):")
	for _, p := range mejor {
		fmt.Printf(" %-22s $%.2f\n", p.Nombre, p.Precio)
	}
	fmt.Printf(" Total: $%.2f cambio: $%.2f\n", mejorTotal, presupuesto-mejorTotal)
}

func main() {
	// TODO: solicitar el presupuesto al usuario con fmt.Scan
	var presupuesto float64
	fmt.Print("Ingresa tu presupuesto: $")
	// TODO: leer el valor ingresado
	fmt.Scan(&presupuesto)

	if presupuesto <= 0 {
		fmt.Println("Error: el presupuesto debe ser mayor a $0.00")
		return
	}

	minPrecio := catalogo[0].Precio
	for _, p := range catalogo {
		if p.Precio < minPrecio {
			minPrecio = p.Precio
		}
	}

	if presupuesto < minPrecio {
		fmt.Printf("Error: con $%.2f no alcanza para ningun producto (minimo $%.2f)\n", presupuesto, minPrecio)
		return
	}
	// TODO: llamar a encontrarCombinaciones
	combis := encontrarCombinaciones(catalogo, presupuesto)
	// TODO: llamar a imprimirResultados
	imprimirResultados(combis, presupuesto)
}
