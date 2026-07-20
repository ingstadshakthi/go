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

type Person struct {
	Name            string
	Age             int
	ShippingAddress Address // Composition: Person has a ShippingAddress
	BillingAddress  Address // Composition: Person has a BillingAddress
}

func (p Person) PrintDetails() {
	println("Name:", p.Name)
	println("Age:", p.Age)
	println("Shipping Address:", p.ShippingAddress.FullAddress())
	println("Billing Address:", p.BillingAddress.FullAddress())
}

func main() {
	person := Person{
		Name: "John Doe",
		Age:  30,
		ShippingAddress: Address{
			Street: "123 Main St",
			City:   "Anytown",
			State:  "CA",
			Zip:    "12345",
		},
		BillingAddress: Address{
			Street: "456 Elm St",
			City:   "Othertown",
			State:  "NY",
			Zip:    "67890",
		},
	}

	person.PrintDetails()

	// Both shipping and billing addresses are same

	mainAddress := Address{
		Street: "789 Oak St",
		City:   "Sometown",
		State:  "TX",
		Zip:    "54321",
	}

	person2 := Person{
		Name:            "Jane Smith",
		Age:             28,
		ShippingAddress: mainAddress,
		BillingAddress:  mainAddress,
	}
	person2.PrintDetails()

}
