package main

import "fmt"

type Contact struct {
	ID    int
	Name  string
	Email string
	Phone string
}

var contactList []Contact
var contactIndexByName map[string]int
var nextID int = 1

func init() {
	contactList = make([]Contact, 0)
	contactIndexByName = make(map[string]int)
}

func addContact(name, email, phone string) {
	if _, exists := contactIndexByName[name]; exists {
		fmt.Println("Contact with name", name, "already exists.")
		return
	}

	contact := Contact{
		ID:    nextID,
		Name:  name,
		Email: email,
		Phone: phone,
	}

	contactList = append(contactList, contact)
	contactIndexByName[name] = len(contactList) - 1
	nextID++
	fmt.Println("Contact added:", contact)
}

func findContact(name string) *Contact {
	if index, exists := contactIndexByName[name]; exists {
		return &contactList[index]
	}
	fmt.Println("Contact with name", name, "not found.")
	return nil
}

func listContacts() {
	fmt.Println("Contact List:")
	for _, contact := range contactList {
		fmt.Printf("ID: %d, Name: %s, Email: %s, Phone: %s\n", contact.ID, contact.Name, contact.Email, contact.Phone)
	}

}

func main() {
	addContact("Shakthi", "test1@example.com", "123-456-7890")
	addContact("vel", "test2@example.com", "098-765-4321")
	addContact("S", "test3@example.com", "555-555-5555")
	listContacts()

	shakthi := findContact("Shakthi")
	if shakthi != nil {
		fmt.Println("Found contact:", *shakthi)
	}

	nonExistent := findContact("NonExistent")
	if nonExistent == nil {
		fmt.Println("Contact not found.")
	}
}
