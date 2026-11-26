package main

import "fmt"

// 1.
type InformacionProducto interface {
	MostrarInfo() string
}

// 2.
type ProductoBase struct {
	ID       int
	Nombre   string
	Precio   float64
	Cantidad int
}

func (p ProductoBase) MostrarInfo() string {
	return fmt.Sprintf("ID: %d | Nombre: %s | Precio: $%.2f | Cantidad: %d",
		p.ID, p.Nombre, p.Precio, p.Cantidad)
}

type Electronico struct {
	ProductoBase
	GarantiaMeses int
}

func (e Electronico) MostrarInfo() string {
	return fmt.Sprintf("%s | Garantía: %d meses",
		e.ProductoBase.MostrarInfo(), e.GarantiaMeses)
}

type Alimento struct {
	ProductoBase
	FechaExpiracion string
}

func (a Alimento) MostrarInfo() string {
	return fmt.Sprintf("%s | Expira: %s",
		a.ProductoBase.MostrarInfo(), a.FechaExpiracion)
}
// 4.
func NuevoProductoElectronico(id int, nombre string, precio float64, cantidad int, garantia int) Electronico {
	return Electronico{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		GarantiaMeses: garantia,
	}
}

func NuevoProductoAlimento(id int, nombre string, precio float64, cantidad int, fechaExp string) Alimento {
	return Alimento{
		ProductoBase: ProductoBase{
			ID:       id,
			Nombre:   nombre,
			Precio:   precio,
			Cantidad: cantidad,
		},
		FechaExpiracion: fechaExp,
	}
}

// 5.
type Inventario struct {
	productos []InformacionProducto
}

func (inv *Inventario) AgregarProducto(p InformacionProducto) {
	inv.productos = append(inv.productos, p)
}

func (inv Inventario) ListarProductos() {
	fmt.Println("=== INVENTARIO DE LA TIENDA ===")
	for _, p := range inv.productos {
		fmt.Println(p.MostrarInfo())
	}
}

func main() {

	var tienda Inventario

	laptop := NuevoProductoElectronico(1, "Laptop Lenovo", 850.50, 5, 12)
	audifonos := NuevoProductoElectronico(2, "Audífonos Bluetooth", 45.00, 15, 6)
	leche := NuevoProductoAlimento(3, "Leche Entera 1L", 1.25, 30, "15/12/2026")
	atun := NuevoProductoAlimento(4, "Atún en lata", 1.80, 50, "20/08/2027")

	tienda.AgregarProducto(laptop)
	tienda.AgregarProducto(audifonos)
	tienda.AgregarProducto(leche)
	tienda.AgregarProducto(atun)

	tienda.ListarProductos()
}