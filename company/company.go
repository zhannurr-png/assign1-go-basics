package company

import "fmt"

type Employee interface {
	GetDetails() string
}
type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full Time Employee | ID: %d | Name: %s | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-Time Employee | ID: %d | Name: %s | Hourly Rate: %.2f | Hours Worked: %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("Employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No Employees found.")
		return
	}
	for _, employee := range c.employees {
		fmt.Println(employee.GetDetails())
	}
}
