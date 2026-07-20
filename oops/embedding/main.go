package main

type Address struct {
	Street string
	City   string
	State  string
	Zip    string
}

func (a Address) FullAddress() string {
	return a.Street + ", " + a.City + ", " + a.State + " " + a.Zip
}

type ContactInfo struct {
	Email string
	Phone string
}

func (c ContactInfo) FullContact() string {
	return "Email: " + c.Email + ", Phone: " + c.Phone
}

type Company struct {
	Name string
	Address
	ContactInfo
	BusinessType string
}

func (c Company) PrintDetails() {
	println("Company Name:", c.Name)
	println("Business Type:", c.BusinessType)
	println("Address:", c.Address.FullAddress())
	println("Contact Info:", c.ContactInfo.FullContact())
}

type CompanyWithOwnEmail struct {
	Name string
	Address
	ContactInfo
	BusinessType string
	Email        string
}

func main() {

	company := Company{
		Name: "Tech Solutions Inc.",
		Address: Address{
			Street: "123 Tech Ave",
			City:   "Innovate City",
			State:  "CA",
			Zip:    "90001",
		},
		ContactInfo: ContactInfo{
			Email: "<EMAIL>",
			Phone: "555-1234",
		},
		BusinessType: "Software Development",
	}

	company.PrintDetails()
	println("\n Direct access to the email of the company: ", company.City)
	println("\n Direct access to the email of the company: ", company.Email)

	companyWithOwnEmail := CompanyWithOwnEmail{
		Name: "Tech Solutions Inc.",
		Address: Address{
			Street: "123 Tech Ave",
			City:   "Innovate City",
			State:  "CA",
			Zip:    "90001",
		},
		ContactInfo: ContactInfo{
			Email: "<EMAIL>",
			Phone: "555-1234",
		},
		BusinessType: "Software Development",
		Email:        "<OWN_EMAIL>",
	}

	println("\n Direct access to the email of the company with own email: ", companyWithOwnEmail.Email)

}
