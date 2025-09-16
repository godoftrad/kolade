package main

import "fmt"

//define the nested structs

type Employee struct {
	Name     string
	Position string
}

type Department struct {
	Name      string
	Employees []Employee
}

type Company struct {
	Name        string
	Departments []Department
}

func main() {
	// Create a company with nested departments and employees
	company := Company{
		Name: "TechNova Inc.",
		Departments: []Department{
			{
				Name: "Engineering",
				Employees: []Employee{
					{Name: "KolaDe", Position: "Backend Developer"},
					{Name: "OlaGoke", Position: "Frontend Developer"},
				},
			},
			{
				Name: "Marketing",
				Employees: []Employee{
					{Name: "OLaShile", Position: "Data Analyst"},
					{Name: "Kolade", Position: "Software Engineering "},
				},
			},
		},
	}

	// Print all departments and their employees
	fmt.Println("Company:", company.Name)
	for _, dept := range company.Departments {
		fmt.Println(" Department:", dept.Name)
		for _, emp := range dept.Employees {
			fmt.Printf("  - %s (%s)\n", emp.Name, emp.Position)
		}
	}
}
