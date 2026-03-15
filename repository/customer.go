package repository

type Customer struct {
	CustomerID  int    `json:"customer_id" gorm:"primaryKey;autoIncrement;column:customer_id"`
	Name        string `json:"name"`
	DateOfBirth string `json:"date_of_birth"`
	City        string `json:"city"`
	ZipCode     string `json:"zipcode"`
	Status      int    `json:"status"`
}

type CustomerRepository interface {
	GetAll() ([]Customer, error)
	GetById(int) (*Customer, error)
	GetByName(string) (*Customer, error)
	Create(Customer) (*Customer, error)
}
