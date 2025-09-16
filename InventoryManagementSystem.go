package main

import (
	"fmt"
	"strings"
)

// Item represents a product in the inventory
type Item struct {
	Name     string
	Quantity int
	Price    float64
}

// inventory stores all items as a slice of Item
var inventory []Item

// addItem prompts the user to enter product details and adds it to the inventory
func addItem() {
	var name string
	var quantity int
	var price float64

	fmt.Println("Enter Product Name")
	fmt.Scanln(&name)
	fmt.Println("Enter your Quantity")
	fmt.Scanln(&quantity)
	fmt.Println("Enter your Price")
	fmt.Scanln(&price)

	// Create a new Item from user input
	item := Item{
		Name:     name,
		Quantity: quantity,
		Price:    price,
	}

	// Append the new item to the inventory
	inventory = append(inventory, item)
	fmt.Println("Item successfully added!")
}

// updateQuantity changes the quantity of an existing item by name
func updateQuantity() {
	var name string
	var newQuantity int

	fmt.Println("Enter your Name")
	fmt.Scanln(&name)
	fmt.Println("Enter your Quantity")
	fmt.Scanln(&newQuantity)

	// Loop through inventory to find the matching item (case-insensitive)
	for i, item := range inventory {
		if strings.EqualFold(item.Name, name) {
			inventory[i].Quantity = newQuantity
			fmt.Println("Quantity updated for:", name, "\n")
			return
		}
	}

	fmt.Println("Item not found:", name, "\n")
}

// deleteItem removes an item from the inventory by name
func deleteItem() {
	var name string

	fmt.Println("Enter Product name")
	fmt.Scanln(&name)

	// Loop to find and remove the item
	for i, item := range inventory {
		if strings.EqualFold(item.Name, name) {
			// Remove the item by slicing around it
			inventory = append(inventory[:i], inventory[i+1:]...)
			fmt.Println("Item deleted:", name)
			return
		}
	}

	fmt.Println("Item not found:", name)
}

// viewInventory prints all items in the inventory
func viewInventory() {
	if len(inventory) == 0 {
		fmt.Println("No items found.")
		return
	}

	fmt.Println("\nInventory:")
	for _, item := range inventory {
		fmt.Printf("- %s: Quantity=%d, Price=₦%.2f\n", item.Name, item.Quantity, item.Price)
		fmt.Println()
	}
}

// totalInventoryValue calculates and displays the total value of all items=
func totalInventoryValue() {
	var total float64

	// Loop through each item and sum up Quantity × Price
	for _, item := range inventory {
		total += float64(item.Quantity) * item.Price
	}

	fmt.Printf("Total Inventory value: ₦%.2f\n\n", total)
}

func main() {
	for {
		// Main menu
		fmt.Println("---Welcome to Kolade's Inventory Management System---")
		fmt.Println("1. Add item")
		fmt.Println("2. Update Quantity")
		fmt.Println("3. Delete item")
		fmt.Println("4. View Inventory")
		fmt.Println("5. Total Inventory value")
		fmt.Println("6. Exit")

		var choice int

		fmt.Print("Enter your Choice: ")
		fmt.Scanln(&choice)

		// Switch case to handle user choice
		switch choice {
		case 1:
			addItem()
		case 2:
			updateQuantity()
		case 3:
			deleteItem()
		case 4:
			viewInventory()
		case 5:
			totalInventoryValue()
		case 6:
			fmt.Println("Exiting, bye!")
			return
		default:
			fmt.Println("Invalid Choice!")
		}
	}
}
