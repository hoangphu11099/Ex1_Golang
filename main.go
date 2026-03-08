package main

// sử dụng array
func main() {
	var names [100]string = [100]string{"BlackCoffe", "Espresso", "Latte"}
	var prices [100]int = [100]int{39_000, 65_000, 60_000}
	var length int = 3

	show(names, prices, length)
	names, prices, length = add(names, prices, length, "BlackCoffe", 39_000)
	names, prices, length = add(names, prices, length, "BlackCoffe", 39_000)
	names, prices, length = add(names, prices, length, "BlackCoffe", 39_000)
	names, prices, length = add(names, prices, length, "BlackCoffe", 39_000)

	names, prices = edit(names, prices, 3, "Macchiato", 55_000)
	names, prices = edit(names, prices, 4, "Iced Latte", 65_000)
	names, prices, length = delete(names, prices, length, 6)
	show(names, prices, length)

}